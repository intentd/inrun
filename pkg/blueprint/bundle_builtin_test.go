package blueprint

import "testing"

// The gateway loads the Blueprint from the bundle's ConfigMap, where a
// kind-only built-in is written out in full. Building its scheme must not
// register the built-in as Unstructured over its typed registration.
func TestNewSchemeRegistry_BundledBuiltIn(t *testing.T) {
	bp, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: deployment-gate
spec:
  kinds:
    deployment:
      apiTypes:
        group: apps
        version: v1
        kind: Deployment
        plural: deployments
        apiPath: /apis
      labelSelector:
        inrun.dev/gate: enabled
`), t.TempDir())
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}
	bp.UseUnstructured()

	if _, err := NewSchemeRegistry(bp); err != nil {
		t.Fatalf("NewSchemeRegistry: %v", err)
	}
	if crd := bp.EnabledCRDs()["deployment"]; !crd.IsBuiltIn {
		t.Error("expected the bundled Deployment entry to be a built-in")
	}
}

// A built-in's labelSelector and namespace rules reach its admission entries
// as their scope; a custom kind's entries have none.
func TestAdmissionScope_BuiltIn(t *testing.T) {
	bp, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: configmap-apps
spec:
  kinds:
    app:
      apiTypes:
        kind: ConfigMap
      labelSelector:
        acme.dev/app: "true"
      admission:
        validation:
          rules:
            - field: data.image
              exists: true
              action: deny
              message: "an app needs data.image"
      operatorBox:
        runtime:
          allowedNamespaces:
            - team-a
`), t.TempDir())
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}

	gvrs := bp.AdmissionRegistry().ValidationGVRs()
	if len(gvrs) != 1 {
		t.Fatalf("expected 1 validation entry, got %d", len(gvrs))
	}
	scope := gvrs[0].Scope
	if scope == nil {
		t.Fatal("expected the ConfigMap entry to carry a scope")
	}
	if scope.Labels["acme.dev/app"] != "true" {
		t.Errorf("scope labels: %v", scope.Labels)
	}
	if len(scope.Allowed) != 1 || scope.Allowed[0] != "team-a" {
		t.Errorf("scope allowed namespaces: %v", scope.Allowed)
	}
}

// A core built-in kind is admitted under apiVersion v1, with its scope.
func TestAdmittedKinds_CoreBuiltIn(t *testing.T) {
	bp, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: configmap-apps
security:
  webhooks:
    admission:
      enabled: true
spec:
  kinds:
    app:
      apiTypes:
        kind: ConfigMap
      labelSelector:
        acme.dev/app: "true"
      admission:
        validation:
          rules:
            - field: data.image
              exists: true
              action: deny
`), t.TempDir())
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}
	k, ok := bp.AdmittedKinds()["/ConfigMap"]
	if !ok {
		t.Fatalf("admitted kinds = %v, want /ConfigMap", bp.AdmittedKinds())
	}
	if k.APIVersion != "v1" || !k.Namespaced {
		t.Errorf("admitted kind = %+v, want apiVersion v1, namespaced", k)
	}
	if k.Scope == nil || k.Scope.Labels["acme.dev/app"] != "true" {
		t.Errorf("scope = %+v, want the labelSelector", k.Scope)
	}
}

// A kind with only namespace rules is admitted too: a create of it passes
// through the namespace-protection webhook.
func TestAdmittedKinds_NamespaceProtected(t *testing.T) {
	bp, err := ParseFile("../gateway/webhook/fixture/protection/namespace/blueprint.yaml")
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	kinds := bp.AdmittedKinds()
	for _, k := range []string{"security.inrun.dev/App", "security.inrun.dev/Database", "security.inrun.dev/Cache"} {
		if _, ok := kinds[k]; !ok {
			t.Errorf("admitted kinds = %v, want %s", kinds, k)
		}
	}
}

// Admits decides as the registered selectors do.
func TestAdmissionScope_Admits(t *testing.T) {
	s := &AdmissionScope{Labels: map[string]string{"inrun.dev/gate": "enabled"}, Restricted: []string{"kube-system"}}
	gated := map[string]string{"inrun.dev/gate": "enabled"}
	for _, tc := range []struct {
		name      string
		labels    map[string]string
		namespace string
		want      bool
	}{
		{"labelled, in scope", gated, "team-a", true},
		{"unlabelled", nil, "team-a", false},
		{"other value", map[string]string{"inrun.dev/gate": "off"}, "team-a", false},
		{"restricted namespace", gated, "kube-system", false},
		{"Inrun's namespace", gated, "inrun-system", false},
		{"cluster-scoped", gated, "", true},
	} {
		if got, why := s.Admits(tc.labels, tc.namespace, "inrun-system"); got != tc.want {
			t.Errorf("%s: Admits = %v (%s), want %v", tc.name, got, why, tc.want)
		}
	}
	allowed := &AdmissionScope{Allowed: []string{"team-a"}}
	if ok, _ := allowed.Admits(nil, "team-b", "inrun-system"); ok {
		t.Error("a namespace outside allowedNamespaces is admitted")
	}
	var custom *AdmissionScope
	if ok, _ := custom.Admits(nil, "anywhere", "inrun-system"); !ok {
		t.Error("a custom kind's nil scope does not admit")
	}
}
