package types

import (
	"reflect"
	"strings"
	"testing"

	"github.com/intentd/tools/cluster"
	"gopkg.in/yaml.v3"
)

// Compile-time guards. A custom UnmarshalYAML only runs when it satisfies the
// Unmarshaler of the yaml library the decoder uses (gopkg.in/yaml.v3). A type
// whose method takes a *yaml.Node from another module (go.yaml.in/yaml/v3)
// compiles fine but is silently ignored, and its short forms stop parsing.
var (
	_ yaml.Unmarshaler = (*cluster.Service)(nil)
	_ yaml.Unmarshaler = (*Prepare)(nil)
	_ yaml.Unmarshaler = (*ProvisionApplyEntry)(nil)
)

// Provision is embedded inline in E2ESpec and Prepare. If it had an
// UnmarshalYAML, Go would promote it to both, and yaml would decode the whole
// parent mapping as a bare Provision, rejecting spec.cluster, spec.services
// and prepare.ecosystem.
func TestProvision_HasNoUnmarshalYAML(t *testing.T) {
	unmarshaler := reflect.TypeOf((*yaml.Unmarshaler)(nil)).Elem()
	if reflect.TypeOf(&Provision{}).Implements(unmarshaler) {
		t.Fatal("Provision implements yaml.Unmarshaler; it would be promoted to every type that embeds it inline")
	}
}

func decodeE2ESpec(t *testing.T, spec string) E2E {
	t.Helper()
	doc := "apiVersion: inrun.dev/v1\nkind: E2E\nmetadata:\n  name: t\nspec:\n" + spec
	var e E2E
	if err := strictUnmarshal([]byte(doc), &e); err != nil {
		t.Fatalf("decode:\n%s\nerr: %v", doc, err)
	}
	return e
}

func TestE2ESpec_Unmarshal(t *testing.T) {
	e := decodeE2ESpec(t, `
  cluster:
    provider: none
    name: c1
    reuse: true
  services:
    web: nginx:1.27
    app:
      image: my-app:ci-123
      build:
        context: ./app
        dockerfile: Dockerfile.dev
      ports: [8080]
  apply:
    - ./ns.yaml
    - path: ./secret.yaml
      wait:
        - kind: Secret
          name: s
  helm:
    - chart: ./chart
  wait:
    - kind: Deployment
      name: d
  steps:
    - name: install
      apply:
        - ./workload.yaml
  checks:
    - name: it works
      commands:
        - run: "true"
`)
	spec := e.Spec
	if spec.Cluster.Provider != ProviderNone || spec.Cluster.Name != "c1" || !spec.Cluster.Reuse {
		t.Errorf("cluster = %+v", spec.Cluster)
	}

	if len(spec.Services) != 2 {
		t.Fatalf("services = %+v, want 2", spec.Services)
	}
	// A service runs as a Deployment by default, as in Compose: the short
	// form has Deploy too.
	if got := spec.Services[0]; got.Name != "web" || got.Image != "nginx:1.27" || got.Build != nil || got.Deploy == nil {
		t.Errorf("services.web (short form) = %+v", got)
	}
	img := spec.Services[1]
	if img.Name != "app" || img.Image != "my-app:ci-123" || img.Build == nil || img.Build.Context != "./app" ||
		img.Build.Dockerfile != "Dockerfile.dev" || img.Deploy == nil || img.Deploy.Ports[0].Port != 8080 {
		t.Errorf("services.app (long form) = %+v build=%+v deploy=%+v", img, img.Build, img.Deploy)
	}

	if len(spec.Apply) != 2 || spec.Apply[0].Path != "./ns.yaml" ||
		spec.Apply[1].Path != "./secret.yaml" || len(spec.Apply[1].Wait) != 1 {
		t.Errorf("apply = %+v", spec.Apply)
	}
	if len(spec.Helm) != 1 || spec.Helm[0].Chart != "./chart" {
		t.Errorf("helm = %+v", spec.Helm)
	}
	if len(spec.Wait) != 1 || spec.Wait[0].Name != "d" {
		t.Errorf("wait = %+v", spec.Wait)
	}
	if len(spec.Steps) != 1 || spec.Steps[0].Name != "install" || spec.Steps[0].Apply[0].Path != "./workload.yaml" {
		t.Errorf("steps = %+v", spec.Steps)
	}
	if len(spec.Checks) != 1 || spec.Checks[0].Name != "it works" {
		t.Errorf("checks = %+v", spec.Checks)
	}
}

// The old shape is refused by name, so an old file fails clearly instead of
// running with parts of it dropped.
func TestE2ESpec_RejectsTheOldKeys(t *testing.T) {
	for _, key := range []string{"environment", "prepare", "expect"} {
		t.Run(key, func(t *testing.T) {
			var spec E2ESpec
			err := strictUnmarshal([]byte(key+": {}\n"), &spec)
			if err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("err = %v, want it to name %q", err, key)
			}
		})
	}
}

func TestPrepare_Unmarshal(t *testing.T) {
	var p Prepare
	src := `
ecosystem: {}
apply:
  - ./workload.yaml
helm:
  - chart: ./chart
`
	if err := strictUnmarshal([]byte(src), &p); err != nil {
		t.Fatal(err)
	}
	if p.Ecosystem == nil {
		t.Error("ecosystem dropped")
	}
	if len(p.Apply) != 1 || p.Apply[0].Path != "./workload.yaml" || len(p.Helm) != 1 {
		t.Errorf("prepare = %+v", p)
	}
}

func TestPrepare_UnmarshalListShorthand(t *testing.T) {
	var p Prepare
	if err := strictUnmarshal([]byte("- ./a.yaml\n- ./b.yaml\n"), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Apply) != 2 || p.Apply[1].Path != "./b.yaml" {
		t.Errorf("apply = %+v", p.Apply)
	}
}

// Strictness must survive the custom unmarshalers: a typo is an error, not a
// silently dropped field.
func TestE2ESpecAndPrepare_RejectUnknownFields(t *testing.T) {
	tests := []struct {
		name  string
		out   any
		src   string
		field string
	}{
		{"spec", &E2ESpec{}, "cluster: {provider: none}\nclustr: {}\n", "clustr"},
		{"spec.cluster", &E2ESpec{}, "cluster: {provder: none}\n", "provder"},
		{"spec.services.x", &E2ESpec{}, "services:\n  x:\n    image: x\n    biuld: {}\n", "biuld"},
		{"prepare", &Prepare{}, "ecosystem: {}\napplly: []\n", "applly"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := strictUnmarshal([]byte(tt.src), tt.out)
			if err == nil || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("err = %v, want it to name %q", err, tt.field)
			}
		})
	}
}
