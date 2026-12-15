package registration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/tools/kubeclient/kubefake"
)

func deletionGVR(group, version, resource string) blueprint.GVREntry {
	return blueprint.GVREntry{Key: group + "/" + version + "/" + resource, Group: group, Version: version, Resource: resource, Operations: []string{"DELETE"}}
}

func registeredProtection(t *testing.T, policy string, gvrs ...blueprint.GVREntry) map[string]admissionv1.ValidatingWebhook {
	t.Helper()
	ctx := context.Background()
	client := kubefake.NewClientset()
	opts := Options{ServiceName: "inrun-gateway", ServiceNamespace: "inrun-system", Port: 8443}
	require.NoError(t, RegisterDeletionProtectionWebhook(ctx, client, gvrs, []byte("CA"), opts, policy))

	config, err := client.AdmissionregistrationV1().ValidatingWebhookConfigurations().Get(ctx, DeletionProtectionConfigName, metav1.GetOptions{})
	require.NoError(t, err)
	byName := map[string]admissionv1.ValidatingWebhook{}
	for _, w := range config.Webhooks {
		byName[w.Name] = w
	}
	return byName
}

// CRDs, Inrun's own objects and the declared kinds each get their webhook;
// a built-in kind's is narrowed to its scope, and every declared kind's to
// the deletion-protection label.
func TestRegisterDeletionProtectionWebhook_Webhooks(t *testing.T) {
	internal := deletionGVR("apps", "v1", "deployments")
	internal.Internal = true
	secrets := deletionGVR("", "v1", "secrets")
	secrets.Scope = &blueprint.AdmissionScope{Labels: map[string]string{"acme.dev/app": "true"}, Allowed: []string{"team-a"}}

	webhooks := registeredProtection(t, "Fail",
		deletionGVR("apiextensions.k8s.io", "v1", "customresourcedefinitions"),
		internal,
		secrets,
		deletionGVR("demo.inrun.dev", "v1", "apps"),
	)
	require.Len(t, webhooks, 4, "%v", webhooks)

	crds := webhooks["protect.crds.inrun.dev"]
	assert.Nil(t, crds.ObjectSelector)
	assert.Equal(t, []string{"customresourcedefinitions"}, crds.Rules[0].Resources)

	own := webhooks["protect.resources.inrun.dev"]
	assert.Equal(t, inrunmeta.InrunResourceLabels(), own.ObjectSelector.MatchLabels, "Inrun's own objects only")
	assert.Equal(t, []string{"deployments"}, own.Rules[0].Resources)

	custom := webhooks["protect.objects.inrun.dev"]
	assert.Equal(t, map[string]string{inrunmeta.DeletionProtectionLabel: inrunmeta.DeletionProtectionValue}, custom.ObjectSelector.MatchLabels)
	assert.Nil(t, custom.NamespaceSelector)
	assert.Equal(t, []string{"apps"}, custom.Rules[0].Resources)

	secret := webhooks["secrets.core.protect.objects.inrun.dev"]
	assert.Equal(t, map[string]string{
		inrunmeta.DeletionProtectionLabel: inrunmeta.DeletionProtectionValue,
		"acme.dev/app":                    "true",
	}, secret.ObjectSelector.MatchLabels)
	assert.Equal(t, []metav1.LabelSelectorRequirement{
		{Key: "kubernetes.io/metadata.name", Operator: metav1.LabelSelectorOpNotIn, Values: []string{"inrun-system"}},
		{Key: "kubernetes.io/metadata.name", Operator: metav1.LabelSelectorOpIn, Values: []string{"team-a"}},
	}, secret.NamespaceSelector.MatchExpressions)
	assert.Equal(t, []string{""}, secret.Rules[0].APIGroups)
	assert.Equal(t, []admissionv1.OperationType{admissionv1.Delete}, secret.Rules[0].Operations)
}

// Every protection webhook takes the Blueprint's failure policy.
func TestRegisterDeletionProtectionWebhook_FailurePolicy(t *testing.T) {
	gvrs := []blueprint.GVREntry{
		deletionGVR("apiextensions.k8s.io", "v1", "customresourcedefinitions"),
		deletionGVR("", "v1", "secrets"),
	}
	gvrs[1].Scope = &blueprint.AdmissionScope{}
	for policy, want := range map[string]admissionv1.FailurePolicyType{"Fail": admissionv1.Fail, "Ignore": admissionv1.Ignore} {
		for name, w := range registeredProtection(t, policy, gvrs...) {
			assert.Equal(t, want, *w.FailurePolicy, "%s with %s", name, policy)
		}
	}
}
