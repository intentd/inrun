package registration

import (
	"context"
	"fmt"
	"time"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/utils/ptr"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
)

// RegisterDeletionProtectionWebhook creates or updates the deletion-protection
// configuration, every webhook in it with the Blueprint's failure policy:
//
//   - protect.crds.inrun.dev: DELETE on CRDs; the handler narrows to this
//     Blueprint's.
//   - protect.resources.inrun.dev: DELETE on Inrun's own control-plane objects,
//     selected by Inrun's own labels.
//   - the declared kinds, as admission splits them (scopeGroups): custom kinds
//     share protect.objects.inrun.dev; each built-in kind gets its own,
//     <resource>.<group>.protect.objects.inrun.dev, narrowed to its scope.
//     Only objects carrying the deletion-protection label are sent.
func RegisterDeletionProtectionWebhook(ctx context.Context, client kubernetes.Interface, gvrs []blueprint.GVREntry, caBundle []byte, opts Options, failurePolicy string) error {
	var crdGVRs, internalGVRs, kindGVRs []blueprint.GVREntry
	for _, gvr := range gvrs {
		switch {
		case gvr.Resource == "customresourcedefinitions":
			crdGVRs = append(crdGVRs, gvr)
		case gvr.Internal:
			internalGVRs = append(internalGVRs, gvr)
		default:
			kindGVRs = append(kindGVRs, gvr)
		}
	}

	webhook := func(name string, gvrs []blueprint.GVREntry) admissionv1.ValidatingWebhook {
		return admissionv1.ValidatingWebhook{
			Name: name,
			ClientConfig: admissionv1.WebhookClientConfig{
				Service:  serviceRef(opts, "/deletion-protection"),
				CABundle: caBundle,
			},
			Rules:                   buildRules(gvrs),
			FailurePolicy:           ptr.To(FailurePolicy(failurePolicy)),
			MatchPolicy:             ptr.To(admissionv1.Exact),
			AdmissionReviewVersions: []string{"v1"},
			SideEffects:             ptr.To(admissionv1.SideEffectClassNone),
			TimeoutSeconds:          ptr.To[int32](5),
		}
	}

	webhooks := make([]admissionv1.ValidatingWebhook, 0, 2+len(kindGVRs))
	if len(crdGVRs) > 0 {
		webhooks = append(webhooks, webhook("protect.crds.inrun.dev", crdGVRs))
	}
	if len(internalGVRs) > 0 {
		w := webhook("protect.resources.inrun.dev", internalGVRs)
		w.ObjectSelector = inrunmeta.InrunResourceSelector().DeepCopy()
		webhooks = append(webhooks, w)
	}
	for _, group := range scopeGroups(kindGVRs, "protect.objects.inrun.dev", opts.ServiceNamespace) {
		w := webhook(group.name, group.gvrs)
		w.NamespaceSelector = group.namespaces
		w.ObjectSelector = protectedObjects(group.objects)
		webhooks = append(webhooks, w)
	}

	config := &admissionv1.ValidatingWebhookConfiguration{
		ObjectMeta: metav1.ObjectMeta{
			Name:   DeletionProtectionConfigName,
			Labels: opts.InrunResourceLabels,
		},
		Webhooks: webhooks,
	}

	// Replicas starting together race to create it; back off and try again.
	for i := 0; i < 5; i++ {
		err := applyValidating(ctx, client, config)
		if err == nil {
			return nil
		}
		if !errors.IsAlreadyExists(err) && !errors.IsConflict(err) {
			return err
		}
		time.Sleep(time.Duration(100*(1<<i)) * time.Millisecond)
	}
	return fmt.Errorf("failed to register deletion protection webhook after retries")
}

// protectedObjects adds the deletion-protection label to a kind's object
// selector: of the objects in scope, only labelled ones are protected.
func protectedObjects(scope *metav1.LabelSelector) *metav1.LabelSelector {
	selector := inrunmeta.DeletionProtectionSelector()
	if scope != nil {
		for k, v := range scope.MatchLabels {
			if _, ok := selector.MatchLabels[k]; !ok {
				selector.MatchLabels[k] = v
			}
		}
		selector.MatchExpressions = append(selector.MatchExpressions, scope.MatchExpressions...)
	}
	return selector
}

// RegisterNamespaceProtectionWebhook creates or updates the namespace-protection
// configuration: CREATE and UPDATE on CRDs that declare allowedNamespaces or
// restrictedNamespaces, with the Blueprint's own failure policy.
func RegisterNamespaceProtectionWebhook(ctx context.Context, client kubernetes.Interface, gvrs []blueprint.GVREntry, caBundle []byte, opts Options, failurePolicy string) error {
	config := &admissionv1.ValidatingWebhookConfiguration{
		ObjectMeta: metav1.ObjectMeta{
			Name:   NamespaceProtectionConfigName,
			Labels: opts.InrunResourceLabels,
		},
		Webhooks: []admissionv1.ValidatingWebhook{{
			Name: "namespace-protect.inrun.dev",
			ClientConfig: admissionv1.WebhookClientConfig{
				Service:  serviceRef(opts, "/namespace-protection"),
				CABundle: caBundle,
			},
			Rules:                   buildRules(gvrs),
			FailurePolicy:           ptr.To(FailurePolicy(failurePolicy)),
			MatchPolicy:             ptr.To(admissionv1.Exact),
			AdmissionReviewVersions: []string{"v1"},
			SideEffects:             ptr.To(admissionv1.SideEffectClassNone),
			TimeoutSeconds:          ptr.To[int32](5),
		}},
	}
	return applyValidating(ctx, client, config)
}

// RegisterStrictModeWebhook creates or updates the strict-mode configuration:
// UPDATE on any resource carrying the deletion-protection label. The selector
// matches when either the old or the new object has the label, so removing
// the label is caught too.
func RegisterStrictModeWebhook(ctx context.Context, client kubernetes.Interface, caBundle []byte, opts Options) error {
	updateAny := admissionv1.RuleWithOperations{
		Operations: []admissionv1.OperationType{admissionv1.Update},
		Rule: admissionv1.Rule{
			APIGroups:   []string{"*"},
			APIVersions: []string{"*"},
			Resources:   []string{"*"},
		},
	}

	config := &admissionv1.ValidatingWebhookConfiguration{
		ObjectMeta: metav1.ObjectMeta{
			Name:   StrictModeConfigName,
			Labels: opts.InrunResourceLabels,
		},
		Webhooks: []admissionv1.ValidatingWebhook{{
			Name: "strict-mode.inrun.dev",
			ClientConfig: admissionv1.WebhookClientConfig{
				Service:  serviceRef(opts, "/strict-mode-protection"),
				CABundle: caBundle,
			},
			ObjectSelector:          inrunmeta.DeletionProtectionSelector(),
			Rules:                   []admissionv1.RuleWithOperations{updateAny},
			FailurePolicy:           ptr.To(admissionv1.Fail),
			MatchPolicy:             ptr.To(admissionv1.Equivalent),
			AdmissionReviewVersions: []string{"v1"},
			SideEffects:             ptr.To(admissionv1.SideEffectClassNone),
			TimeoutSeconds:          ptr.To[int32](5),
		}},
	}
	return applyValidating(ctx, client, config)
}
