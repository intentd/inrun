package registration

import (
	"context"
	"fmt"
	"maps"
	"slices"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/utils/ptr"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/tools/logger"
	"github.com/intentd/tools/retry"
)

// AdmissionRegistry is the part of blueprint.AdmissionRegistry registration reads.
type AdmissionRegistry interface {
	ValidationGVRs() []blueprint.GVREntry
	MutationGVRs() []blueprint.GVREntry
}

// RegisterAdmissionWebhooks creates or updates the validating and mutating
// configurations for the CRDs in registry that declare rules.
func RegisterAdmissionWebhooks(ctx context.Context, client kubernetes.Interface, registry AdmissionRegistry, opts Options) error {
	caBundle, err := ReadCABundle(opts.TLSCertFile)
	if err != nil {
		return fmt.Errorf("webhook registration: reading CA bundle: %w", err)
	}

	caller := registrar
	if opts.Caller != "" {
		caller = opts.Caller
	}

	if gvrs := registry.ValidationGVRs(); len(gvrs) > 0 {
		if err := applyValidating(ctx, client, validatingConfig(gvrs, caBundle, opts)); err != nil {
			return fmt.Errorf("webhook registration: validating: %w", err)
		}
		logApplied(caller, ValidatingConfigName, "ValidatingWebhookConfiguration", len(gvrs))
	}

	if gvrs := registry.MutationGVRs(); len(gvrs) > 0 {
		if err := applyMutating(ctx, client, mutatingConfig(gvrs, caBundle, opts)); err != nil {
			return fmt.Errorf("webhook registration: mutating: %w", err)
		}
		logApplied(caller, MutatingConfigName, "MutatingWebhookConfiguration", len(gvrs))
	}

	return nil
}

// UnregisterAdmissionWebhooks removes the admission configurations opts selects.
func UnregisterAdmissionWebhooks(ctx context.Context, client kubernetes.Interface, opts CleanupOptions) error {
	retryOpts := retry.Options{Attempts: maxAttempts, Delay: delayBetweenAttempts}

	if opts.Validating {
		if err := retry.RetryBackoff(func() error {
			return RemoveValidatingWebhook(ctx, client, ValidatingConfigName)
		}, retryOpts); err != nil {
			return fmt.Errorf("webhook cleanup: validating: %w", err)
		}
		logger.Info().Str("config", ValidatingConfigName).Msg("webhook: ValidatingWebhookConfiguration unregistered")
	}

	if opts.Mutating {
		if err := retry.RetryBackoff(func() error {
			return removeMutatingWebhook(ctx, client, MutatingConfigName)
		}, retryOpts); err != nil {
			return fmt.Errorf("webhook cleanup: mutating: %w", err)
		}
		logger.Info().Str("config", MutatingConfigName).Msg("webhook: MutatingWebhookConfiguration unregistered")
	}

	return nil
}

// logApplied logs a registration at startup and stays quiet on the
// housekeeper's syncs.
func logApplied(caller, config, kind string, crds int) {
	if caller == CallerHousekeeper {
		logger.Debug().Int("crds", crds).Str("config", config).Msgf("%s: %s in sync", caller, kind)
		return
	}
	logger.Info().Int("crds", crds).Str("config", config).Msgf("%s: %s registered", caller, kind)
}

func validatingConfig(gvrs []blueprint.GVREntry, caBundle []byte, opts Options) *admissionv1.ValidatingWebhookConfiguration {
	var webhooks []admissionv1.ValidatingWebhook
	for _, group := range scopeGroups(gvrs, "validate.inrun.dev", opts.ServiceNamespace) {
		webhooks = append(webhooks, admissionv1.ValidatingWebhook{
			Name: group.name,
			ClientConfig: admissionv1.WebhookClientConfig{
				Service:  serviceRef(opts, "/validate"),
				CABundle: caBundle,
			},
			Rules:                   buildRules(group.gvrs),
			NamespaceSelector:       group.namespaces,
			ObjectSelector:          group.objects,
			FailurePolicy:           ptr.To(opts.FailurePolicy),
			MatchPolicy:             ptr.To(admissionv1.Exact),
			AdmissionReviewVersions: []string{"v1"},
			SideEffects:             ptr.To(admissionv1.SideEffectClassNone),
			TimeoutSeconds:          ptr.To[int32](5),
		})
	}
	return &admissionv1.ValidatingWebhookConfiguration{
		ObjectMeta: metav1.ObjectMeta{
			Name:   ValidatingConfigName,
			Labels: opts.InrunResourceLabels,
		},
		Webhooks: webhooks,
	}
}

func mutatingConfig(gvrs []blueprint.GVREntry, caBundle []byte, opts Options) *admissionv1.MutatingWebhookConfiguration {
	var webhooks []admissionv1.MutatingWebhook
	for _, group := range scopeGroups(gvrs, "mutate.inrun.dev", opts.ServiceNamespace) {
		webhooks = append(webhooks, admissionv1.MutatingWebhook{
			Name: group.name,
			ClientConfig: admissionv1.WebhookClientConfig{
				Service:  serviceRef(opts, "/mutate"),
				CABundle: caBundle,
			},
			Rules:                   buildRules(group.gvrs),
			NamespaceSelector:       group.namespaces,
			ObjectSelector:          group.objects,
			FailurePolicy:           ptr.To(opts.FailurePolicy),
			MatchPolicy:             ptr.To(admissionv1.Exact),
			AdmissionReviewVersions: []string{"v1"},
			SideEffects:             ptr.To(admissionv1.SideEffectClassNone),
			TimeoutSeconds:          ptr.To[int32](5),
			ReinvocationPolicy:      ptr.To(admissionv1.IfNeededReinvocationPolicy),
		})
	}
	return &admissionv1.MutatingWebhookConfiguration{
		ObjectMeta: metav1.ObjectMeta{
			Name:   MutatingConfigName,
			Labels: opts.InrunResourceLabels,
		},
		Webhooks: webhooks,
	}
}

// webhookGroup is one webhook of a configuration: the kinds it covers and
// the objects of them the API server sends.
type webhookGroup struct {
	name       string
	gvrs       []blueprint.GVREntry
	namespaces *metav1.LabelSelector
	objects    *metav1.LabelSelector
}

// scopeGroups splits gvrs into webhooks. Custom kinds share one webhook named
// base, with no selectors: all their objects are the Blueprint's. Each built-in
// kind gets its own, named <resource>.<group>.<base>, narrowed to its scope and
// never sent objects from Inrun's own namespace, so a gate on a kind the
// cluster uses everywhere can't stop the cluster or Inrun itself.
func scopeGroups(gvrs []blueprint.GVREntry, base, inrunNamespace string) []webhookGroup {
	var groups []webhookGroup
	var custom []blueprint.GVREntry
	for _, gvr := range gvrs {
		if gvr.Scope == nil {
			custom = append(custom, gvr)
			continue
		}
		group := gvr.Group
		if group == "" {
			group = "core"
		}
		groups = append(groups, webhookGroup{
			name:       fmt.Sprintf("%s.%s.%s", gvr.Resource, group, base),
			gvrs:       []blueprint.GVREntry{gvr},
			namespaces: namespaceSelector(gvr.Scope, inrunNamespace),
			objects:    objectSelector(gvr.Scope),
		})
	}
	if len(custom) > 0 {
		groups = append([]webhookGroup{{name: base, gvrs: custom}}, groups...)
	}
	return groups
}

// namespaceSelector selects the namespaces in scope: the allowed ones when
// any are declared, never the restricted ones or Inrun's own.
func namespaceSelector(scope *blueprint.AdmissionScope, inrunNamespace string) *metav1.LabelSelector {
	excluded := []string{}
	for _, ns := range append([]string{inrunNamespace}, scope.Restricted...) {
		if ns != "" && !slices.Contains(excluded, ns) {
			excluded = append(excluded, ns)
		}
	}
	selector := &metav1.LabelSelector{}
	if len(excluded) > 0 {
		selector.MatchExpressions = append(selector.MatchExpressions, metav1.LabelSelectorRequirement{
			Key: corev1.LabelMetadataName, Operator: metav1.LabelSelectorOpNotIn, Values: excluded,
		})
	}
	if len(scope.Allowed) > 0 {
		selector.MatchExpressions = append(selector.MatchExpressions, metav1.LabelSelectorRequirement{
			Key: corev1.LabelMetadataName, Operator: metav1.LabelSelectorOpIn, Values: slices.Clone(scope.Allowed),
		})
	}
	return selector
}

// objectSelector selects the objects with the scope's labels; nil selects all.
func objectSelector(scope *blueprint.AdmissionScope) *metav1.LabelSelector {
	if len(scope.Labels) == 0 {
		return nil
	}
	return &metav1.LabelSelector{MatchLabels: maps.Clone(scope.Labels)}
}
