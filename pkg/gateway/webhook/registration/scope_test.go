package registration

import (
	"reflect"
	"testing"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/intentd/inrun/pkg/blueprint"
)

// A built-in kind gets its own webhook, sent only the objects in the
// Blueprint's scope and never those in Inrun's namespace; custom kinds keep
// the shared, unscoped webhook.
func TestValidatingConfig_ScopesBuiltIns(t *testing.T) {
	website := blueprint.GVREntry{Key: "demo.inrun.dev/v1/websites", Group: "demo.inrun.dev", Version: "v1", Resource: "websites", Operations: []string{"CREATE"}}
	configmap := blueprint.GVREntry{
		Key: "v1/configmaps", Version: "v1", Resource: "configmaps", Operations: []string{"CREATE", "UPDATE"},
		Scope: &blueprint.AdmissionScope{
			Labels:     map[string]string{"acme.dev/app": "true"},
			Allowed:    []string{"team-a"},
			Restricted: []string{"inrun-system", "default"},
		},
	}
	opts := Options{ServiceName: "inrun-gateway", ServiceNamespace: "inrun-system", Port: 8443, FailurePolicy: admissionv1.Fail}

	cfg := validatingConfig([]blueprint.GVREntry{configmap, website}, []byte("CA"), opts)

	if len(cfg.Webhooks) != 2 {
		t.Fatalf("expected 2 webhooks, got %d", len(cfg.Webhooks))
	}
	shared, scoped := cfg.Webhooks[0], cfg.Webhooks[1]

	if shared.Name != "validate.inrun.dev" || shared.NamespaceSelector != nil || shared.ObjectSelector != nil {
		t.Errorf("custom kinds' webhook: got name %q, namespaceSelector %v, objectSelector %v", shared.Name, shared.NamespaceSelector, shared.ObjectSelector)
	}
	if got := shared.Rules[0].Resources; !reflect.DeepEqual(got, []string{"websites"}) {
		t.Errorf("custom kinds' webhook resources: %v", got)
	}

	if scoped.Name != "configmaps.core.validate.inrun.dev" {
		t.Errorf("built-in webhook name: %q", scoped.Name)
	}
	if got := scoped.Rules[0].Resources; !reflect.DeepEqual(got, []string{"configmaps"}) {
		t.Errorf("built-in webhook resources: %v", got)
	}
	wantObjects := &metav1.LabelSelector{MatchLabels: map[string]string{"acme.dev/app": "true"}}
	if !reflect.DeepEqual(scoped.ObjectSelector, wantObjects) {
		t.Errorf("objectSelector: got %v, want %v", scoped.ObjectSelector, wantObjects)
	}
	wantNamespaces := &metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{
		{Key: "kubernetes.io/metadata.name", Operator: metav1.LabelSelectorOpNotIn, Values: []string{"inrun-system", "default"}},
		{Key: "kubernetes.io/metadata.name", Operator: metav1.LabelSelectorOpIn, Values: []string{"team-a"}},
	}}
	if !reflect.DeepEqual(scoped.NamespaceSelector, wantNamespaces) {
		t.Errorf("namespaceSelector: got %v, want %v", scoped.NamespaceSelector, wantNamespaces)
	}
}

// A built-in with no labels or namespace rules is still kept out of Inrun's
// namespace, so a gate on every Deployment can't block Inrun's own upgrade.
func TestValidatingConfig_BuiltInWithoutScopeSkipsInrunNamespace(t *testing.T) {
	deployment := blueprint.GVREntry{Key: "apps/v1/deployments", Group: "apps", Version: "v1", Resource: "deployments", Operations: []string{"CREATE"}, Scope: &blueprint.AdmissionScope{}}

	cfg := validatingConfig([]blueprint.GVREntry{deployment}, nil, Options{ServiceNamespace: "inrun-system"})

	if len(cfg.Webhooks) != 1 {
		t.Fatalf("expected 1 webhook, got %d", len(cfg.Webhooks))
	}
	w := cfg.Webhooks[0]
	if w.Name != "deployments.apps.validate.inrun.dev" || w.ObjectSelector != nil {
		t.Errorf("got name %q, objectSelector %v", w.Name, w.ObjectSelector)
	}
	want := &metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{
		{Key: "kubernetes.io/metadata.name", Operator: metav1.LabelSelectorOpNotIn, Values: []string{"inrun-system"}},
	}}
	if !reflect.DeepEqual(w.NamespaceSelector, want) {
		t.Errorf("namespaceSelector: got %v, want %v", w.NamespaceSelector, want)
	}
}
