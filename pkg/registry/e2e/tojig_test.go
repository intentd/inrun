package e2e

import (
	"context"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/jig"
	"github.com/intentd/tools/structured/structuredtest"
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	structuredtest.WriteFile(t, path, content)
	return path
}

// A test without a blueprint maps to plain jig: no Inrun steps, the CR
// applied and deleted as steps, each after: remapped to its step. Mapping
// asks no cluster anything.
func TestToJig_PlainTestMapsCRLifecycle(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "cr.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: x\n")
	path := write(t, dir, "e2e.yaml", `apiVersion: inrun.dev/v1
kind: E2E
metadata:
  name: plain
spec:
  object: cr.yaml
  checks:
    - name: setup
      commands:
        - run: "true"
    - name: applied
      after: object-applied
      commands:
        - run: "true"
    - name: deleted
      after: object-deleted
      commands:
        - run: "true"
`)
	r, err := New(path, Options{})
	if err != nil {
		t.Fatal(err)
	}
	s, cleanup, err := r.ToJig(context.Background())
	defer cleanup()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, st := range s.Steps {
		names = append(names, st.Name)
	}
	if len(names) != 2 || names[0] != "object" || names[1] != "object-deleted" {
		t.Fatalf("steps = %v, want [cr object-deleted]", names)
	}
	want := map[string]jig.After{"setup": jig.AfterStart, "applied": "object", "deleted": "object-deleted"}
	for _, x := range s.Checks {
		if x.After != want[x.Name] {
			t.Errorf("%s: after = %q, want %q", x.Name, x.After, want[x.Name])
		}
	}
}

// inrun e2e runs a plain jig.yaml as it is.
func TestRunFromFile_PlainJigTest(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	path := write(t, dir, "jig.yaml", `name: plain-jig
cluster:
  provider: none
checks:
  - name: runs
    timeout: 5s
    commands:
      - run: touch `+marker+`
`)
	if _, err := RunFromFile(context.Background(), path, Options{}); err != nil {
		t.Fatal(err)
	}
	if !exists(marker) {
		t.Fatal("the expectation did not run")
	}
}

// The dev server goes after the bundle, which creates its namespace: an
// aggregator (imports only) gets no dev-server step of its own.
func TestMap_NoDevServerWithoutBlueprint(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "child.yaml", "apiVersion: inrun.dev/v1\nkind: E2E\nmetadata:\n  name: child\nspec:\n  environment:\n    cluster:\n      provider: none\n  expect:\n    - name: e\n      commands:\n        - run: \"true\"\n")
	path := write(t, dir, "e2e.yaml", "apiVersion: inrun.dev/v1\nkind: E2E\nmetadata:\n  name: suite\nimports:\n  - ./child.yaml\n")
	r, err := New(path, Options{DevServer: true})
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Map()
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range s.Steps {
		if st.Name == stepDevServer {
			t.Fatalf("the aggregator got a %s step: %+v", stepDevServer, s.Steps)
		}
	}
}

// Expectations keep the file's order: one without after: written after a
// object-applied one runs with the CR applied, as http-auth's wrong-token checks
// do, not back before it.
func TestMap_AfterMovesForwardOnly(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "cr.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: x\n")
	path := write(t, dir, "e2e.yaml", `apiVersion: inrun.dev/v1
kind: E2E
metadata:
  name: order
spec:
  object: cr.yaml
  checks:
    - name: before
      commands: [{run: "true"}]
    - name: applied
      after: object-applied
      commands: [{run: "true"}]
    - name: still applied
      commands: [{run: "true"}]
    - name: setup again
      after: setup-complete
      commands: [{run: "true"}]
    - name: deleted
      after: object-deleted
      commands: [{run: "true"}]
    - name: after deleted
      commands: [{run: "true"}]
`)
	r, err := New(path, Options{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Map()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]jig.After{
		"before": jig.AfterStart, "applied": "object", "still applied": "object",
		"setup again": "object", "deleted": "object-deleted", "after deleted": "object-deleted",
	}
	for _, x := range s.Checks {
		if x.After != want[x.Name] {
			t.Errorf("%s: after = %q, want %q", x.Name, x.After, want[x.Name])
		}
	}
}

// A step's apply and helm expand their includes through jig's types, each
// path resolved from the file that holds it.
func TestMap_StepIncludes(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "include/helm/cert-manager.yaml", "helm:\n  - { repo: https://charts.jetstack.io, chart: cert-manager, valueFiles: [./values.yaml] }\n")
	write(t, dir, "include/setup.yaml", "apply:\n  - ./namespaces.yaml\n")
	path := write(t, dir, "e2e.yaml", `apiVersion: inrun.dev/v1
kind: E2E
metadata:
  name: includes
spec:
  steps:
    - name: install
      apply:
        - include: ./include/setup.yaml
    - name: cert-manager
      helm:
        include: ./include/helm/cert-manager.yaml
  checks:
    - name: e
      commands: [{run: "true"}]
`)
	r, err := New(path, Options{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Map()
	if err != nil {
		t.Fatal(err)
	}
	steps := map[string]jig.Step{}
	for _, st := range s.Steps {
		steps[st.Name] = st
	}
	apply := steps["install"].Apply
	if len(apply) != 1 || apply[0].Path != filepath.Join(dir, "include", "namespaces.yaml") {
		t.Fatalf("install: %+v", apply)
	}
	helm := steps["cert-manager"].Helm
	if helm == nil || helm.Chart != "cert-manager" || helm.ValueFiles[0] != filepath.Join(dir, "include", "helm", "values.yaml") {
		t.Fatalf("cert-manager: %+v", helm)
	}
}

// --set keys nest at their dots, as helm --set nests them: the chart's
// values go to Helm as a values file.
func TestSetValues_NestsAtTheDots(t *testing.T) {
	got, err := setValues([]string{"--set", "image.tag=dev", "--set=image.pullPolicy=Never", "--set", "replicas=2"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"image":    map[string]interface{}{"tag": "dev", "pullPolicy": "Never"},
		"replicas": "2",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("setValues = %v, want %v", got, want)
	}
}

// With admission webhooks, a step after Inrun waits for them, before the
// CR: the probe is the CR renamed, in inrun-system and annotated, sent as a
// server-side dry run until the gateway answers it.
func TestMap_AdmissionProbeBeforeTheCR(t *testing.T) {
	r, err := New("fixture/unique/e2e.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.admittedKinds["testground.inrun.dev/Website"]; !ok {
		t.Fatalf("admitted kinds = %v, want testground.inrun.dev/Website", r.admittedKinds)
	}
	s, err := r.Map()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, st := range s.Steps {
		names = append(names, st.Name)
	}
	probe, cr := slices.Index(names, stepAdmission), slices.Index(names, stepCR)
	if probe < 0 || probe != slices.Index(names, stepInrun)+1 || cr != probe+1 {
		t.Fatalf("steps = %v, want %s right after %s and before %s", names, stepAdmission, stepInrun, stepCR)
	}
	run := s.Steps[probe].Commands[0].Run
	for _, want := range []string{
		"kubectl apply --dry-run=server",
		inrunmeta.AdmissionProbeMessage,
		"name: inrun-admission-probe",
		"namespace: inrun-system",
		inrunmeta.AnnotationAdmissionProbe,
		"domain: a.example.com",
	} {
		if !strings.Contains(run, want) {
			t.Errorf("probe step lacks %q:\n%s", want, run)
		}
	}
}

// The probe is the first document of an admitted kind: others in the CR
// files are skipped, and none of the CR's own metadata or status is kept.
func TestAdmissionProbe_FirstAdmittedDocument(t *testing.T) {
	dir := t.TempDir()
	cr := write(t, dir, "cr.yaml", `apiVersion: v1
kind: Namespace
metadata:
  name: team-a
---
apiVersion: example.com/v1
kind: Site
metadata:
  name: site
  namespace: team-a
  labels:
    a: b
spec:
  domain: a.example.com
status:
  phase: Ready
`)
	site := blueprint.AdmittedKind{APIVersion: "example.com/v1", Kind: "Site", Namespaced: true}
	r := &Runner{crFiles: []string{cr}, admittedKinds: map[string]blueprint.AdmittedKind{"example.com/Site": site}}
	got, err := r.admissionProbe()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"apiVersion": "example.com/v1",
		"kind":       "Site",
		"metadata": map[string]interface{}{
			"name":        "inrun-admission-probe",
			"namespace":   "inrun-system",
			"annotations": map[string]interface{}{inrunmeta.AnnotationAdmissionProbe: "true"},
		},
		"spec": map[string]interface{}{"domain": "a.example.com"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("probe = %v, want %v", got, want)
	}
}

// When no CR document has an admitted kind, as when the CR is a
// placeholder, the probe is an admitted kind with an empty spec, in
// inrun-system only when namespaced.
func TestAdmissionProbe_EmptySpecWithoutAnAdmittedCR(t *testing.T) {
	dir := t.TempDir()
	cr := write(t, dir, "cr.yaml", "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: placeholder\n")
	r := &Runner{crFiles: []string{cr}, admittedKinds: map[string]blueprint.AdmittedKind{
		"example.com/Cluster": {APIVersion: "example.com/v1", Kind: "Cluster"},
	}}
	got, err := r.admissionProbe()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"apiVersion": "example.com/v1",
		"kind":       "Cluster",
		"metadata": map[string]interface{}{
			"name":        "inrun-admission-probe",
			"annotations": map[string]interface{}{inrunmeta.AnnotationAdmissionProbe: "true"},
		},
		"spec": map[string]interface{}{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("probe = %v, want %v", got, want)
	}
}

// A built-in kind's webhook sees only its scope: the probe carries the
// scope's labels, in the CR's namespace when the scope admits it.
func TestAdmissionProbe_BuiltInInScope(t *testing.T) {
	dir := t.TempDir()
	cr := write(t, dir, "cr.yaml", `apiVersion: v1
kind: ConfigMap
metadata:
  name: payments
  namespace: team-a
data:
  image: nginx:1.25
`)
	cm := blueprint.AdmittedKind{APIVersion: "v1", Kind: "ConfigMap", Namespaced: true, Scope: &blueprint.AdmissionScope{
		Labels:  map[string]string{"acme.dev/app": "true"},
		Allowed: []string{"team-b", "team-a"},
	}}
	r := &Runner{crFiles: []string{cr}, admittedKinds: map[string]blueprint.AdmittedKind{"/ConfigMap": cm}}
	got, err := r.admissionProbe()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"apiVersion": "v1",
		"kind":       "ConfigMap",
		"metadata": map[string]interface{}{
			"name":        "inrun-admission-probe",
			"namespace":   "team-a",
			"labels":      map[string]interface{}{"acme.dev/app": "true"},
			"annotations": map[string]interface{}{inrunmeta.AnnotationAdmissionProbe: "true"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("probe = %v, want %v", got, want)
	}
}

// Without a CR in scope, a built-in kind's probe goes to the first allowed
// namespace, else default, and has no spec.
func TestAdmissionProbe_BuiltInNamespace(t *testing.T) {
	dir := t.TempDir()
	cr := write(t, dir, "cr.yaml", "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: placeholder\n")
	for _, tc := range []struct {
		scope blueprint.AdmissionScope
		want  string
	}{
		{blueprint.AdmissionScope{Allowed: []string{"team-a"}}, "team-a"},
		{blueprint.AdmissionScope{Restricted: []string{"kube-system"}}, "default"},
	} {
		cm := blueprint.AdmittedKind{APIVersion: "v1", Kind: "ConfigMap", Namespaced: true, Scope: &tc.scope}
		r := &Runner{crFiles: []string{cr}, admittedKinds: map[string]blueprint.AdmittedKind{"/ConfigMap": cm}}
		got, err := r.admissionProbe()
		if err != nil {
			t.Fatal(err)
		}
		meta := got["metadata"].(map[string]interface{})
		if meta["namespace"] != tc.want {
			t.Errorf("scope %+v: namespace = %v, want %s", tc.scope, meta["namespace"], tc.want)
		}
		if _, ok := got["spec"]; ok {
			t.Errorf("scope %+v: probe has a spec: %v", tc.scope, got)
		}
	}
}
