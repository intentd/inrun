package e2e

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/tools/inruncluster"
	"github.com/intentd/inrun/pkg/types"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/jig"
)

// Map maps the Inrun e2e test to a jig test, offline, the way
// declarationFor maps a migration for KOME: Inrun's own parts become
// ordinary steps. The files Inrun writes at run time (the bundle, the dev
// server manifest) are named and marked Generated, so jig.Validate doesn't
// look for them, and nothing asks a cluster anything. inrun validate checks
// and prints what Map returns; ToJig makes it runnable.
//
// The steps, in order: the CRDs; the bundle; the e2e prepare's manifests and
// charts; the dev server; Inrun, installed or upgraded; the wait for its
// admission webhooks; the CRs (cr); their deletion (object-deleted). A server dry run installs nothing, so it gets only
// the CR steps. Expectations after setup-complete run after the step before
// cr, object-applied after cr, object-deleted after object-deleted.
func (r *Runner) Map() (*jig.Declaration, error) {
	e := r.e2e.Spec
	d := &jig.Declaration{
		Name:        r.e2e.Metadata.Name,
		Description: r.e2e.Metadata.Description,
		Env:         e.Env,
		Functions:   jigFunctions(e.Functions),
		Cluster:     e.Cluster,
		Services:    e.Services,
		Data:        e.Data,
		Provision:   e.Provision,
		OnFailure:   e.OnFailure,
		Finally:     e.Finally,
		Imports:     r.e2e.Imports,
		Dir:         r.e2eDir,
		WhenData:    loadCRData(&r.e2e.Spec, r.e2eDir),
	}
	// Services, apply entries and Helm releases expand their includes, then
	// each service with forEach once per row, as jig does reading its own.
	if err := d.ExpandIncludes(r.e2eDir); err != nil {
		return nil, err
	}
	if err := d.ExpandForEach(jigFunctions(e.Functions).Functions()); err != nil {
		return nil, err
	}
	steps := append(jig.Steps(nil), e.Steps...)
	if err := steps.ExpandIncludes(r.e2eDir); err != nil {
		return nil, err
	}
	expects, err := e.Checks.ExpandIncludes(r.e2eDir)
	if err != nil {
		return nil, err
	}

	install := e.RequiresCluster() && !r.opts.DryRun
	if install {
		crds, err := r.crdPaths()
		if err != nil {
			return nil, err
		}
		if len(crds) > 0 {
			d.Steps = append(d.Steps, jig.Step{Name: stepCRDs, Apply: entries(crds)})
		}
		if r.blueprintFile != "" {
			// Kept for the imports after this one: it holds inrun-system,
			// and each import applies its own over it.
			d.Steps = append(d.Steps, jig.Step{Name: stepBundle, Keep: true, Apply: jig.ApplyEntries{
				{Path: "the bundle of " + r.rel(r.blueprintFile), Generated: true},
			}})
		}
		// The test's own steps: after the CRDs and the bundle, before the CR.
		d.Steps = append(d.Steps, steps...)
		// After the bundle, which creates inrun-system: an aggregator, or a
		// test without a blueprint, has no namespace to put it in.
		if r.devServer && r.blueprintFile != "" {
			d.Steps = append(d.Steps, jig.Step{
				Name:  stepDevServer,
				Apply: jig.ApplyEntries{{Path: "the dev server manifest", Generated: true}},
				Wait:  jig.Waits{{Kind: "Deployment", Name: devServerName, Namespace: devServerNamespace, Ready: true, Timeout: "120s"}},
			})
		}
		if r.blueprintFile != "" {
			step, err := r.inrunStep()
			if err != nil {
				return nil, err
			}
			d.Steps = append(d.Steps, step)
			probe, ok, err := r.admissionProbeStep()
			if err != nil {
				return nil, err
			}
			if ok {
				d.Steps = append(d.Steps, probe)
			}
		}
	}

	setup := jig.AfterStart
	if n := len(d.Steps); n > 0 {
		setup = jig.After(d.Steps[n-1].Name)
	}
	crApplied, crDeleted := jig.AfterSteps, jig.AfterSteps
	cluster := e.RequiresCluster()
	if cluster && len(r.crFiles) > 0 && !r.noRuntime {
		d.Steps = append(d.Steps, jig.Step{Name: stepCR, Apply: entries(r.crFiles)})
		crApplied = stepCR
		for _, x := range expects {
			if x.After == types.AfterCRDeleted {
				d.Steps = append(d.Steps, jig.Step{Name: stepCRDeleted, Delete: r.crFiles})
				crDeleted = stepCRDeleted
				break
			}
		}
	}
	// Expectations run in the file's order: after: moves the run forward
	// (the first object-applied applies the CR, the first object-deleted deletes it)
	// and never back, so one without after:, or with setup-complete, written
	// after a object-applied one still runs with the CR applied.
	points := []jig.After{setup, crApplied, crDeleted}
	phase := 0
	for _, x := range expects {
		switch x.After {
		case types.AfterCRApplied:
			phase = max(phase, 1)
		case types.AfterCRDeleted:
			phase = 2
		}
		x.After = points[phase]
		d.Checks = append(d.Checks, x)
	}
	return d, nil
}

// The steps Map emits.
const (
	stepCRDs      = "schemas"
	stepBundle    = "bundle"
	stepDevServer = "dev-server"
	stepInrun     = "inrun"
	stepAdmission = "admission-webhooks"
	stepCR        = "object"
	stepCRDeleted = "object-deleted"
)

// ToJig is Map made runnable: the OCI imports pulled, the bundle generated
// and the dev server manifest written in place of their names, and Inrun
// restarted after its upgrade when it is already running (an import on its
// parent's cluster), so it reads the new bundle. The cleanup removes the
// files it wrote.
func (r *Runner) ToJig(ctx context.Context) (*jig.Declaration, func(), error) {
	var files []string
	cleanup := func() {
		for _, f := range files {
			os.Remove(f)
		}
	}
	d, err := r.Map()
	if err != nil {
		return nil, cleanup, err
	}
	for i := range d.Steps {
		st := &d.Steps[i]
		switch st.Name {
		case stepBundle:
			if err := r.pullOCIImports(ctx); err != nil {
				return nil, cleanup, fmt.Errorf("pulling OCI imports: %w", err)
			}
			bundle, err := r.generateBundle(ctx)
			if err != nil {
				return nil, cleanup, fmt.Errorf("generate bundle: %w", err)
			}
			files = append(files, bundle)
			st.Apply = entries([]string{bundle})
		case stepDevServer:
			manifest, err := writeDevServerManifest()
			if err != nil {
				return nil, cleanup, err
			}
			files = append(files, manifest)
			st.Apply = entries([]string{manifest})
		case stepInrun:
			st.Restart = r.inrunRestarts(st)
		}
	}
	if problems := jig.ValidateWith(d, r.opts.Functions); len(problems) > 0 {
		return nil, cleanup, fmt.Errorf("mapping %s to jig: %w", r.e2eFile, errorsJoin(problems))
	}
	return d, cleanup, nil
}

// inrunRestarts restarts the runtime and the gateway the inrun step waits
// for, when they already run: an upgrade alone leaves them on the old
// bundle.
func (r *Runner) inrunRestarts(st *jig.Step) jig.Restarts {
	var restart jig.Restarts
	for _, w := range st.Helm.Wait {
		installed := false
		switch w.Name {
		case inruncluster.InrunRuntime:
			installed = inruncluster.RuntimeInstalled()
		case inruncluster.InrunGateway:
			installed = inruncluster.GatewayInstalled()
		}
		if installed {
			restart = append(restart, jig.Restart{Kind: w.Kind, Name: w.Name, Namespace: w.Namespace})
		}
	}
	return restart
}

// rel names path relative to the test's directory, for output.
func (r *Runner) rel(path string) string {
	if p, err := filepath.Rel(r.e2eDir, path); err == nil {
		return p
	}
	return path
}

// inrunStep installs or upgrades Inrun with the run's chart, version, values
// and --set arguments: the console off, the gateway on when the Blueprint
// has one, the runtime off with --no-runtime, and a wait on each that runs.
// ToJig adds the restart when Inrun already runs.
func (r *Runner) inrunStep() (jig.Step, error) {
	values, err := setValues(r.helmArgs)
	if err != nil {
		return jig.Step{}, err
	}
	setValue(values, "console.enabled", false)
	gateway, err := resolveGatewayEnabled(r.blueprintFile)
	if err != nil {
		return jig.Step{}, err
	}
	if gateway {
		setValue(values, "gateway.enabled", true)
	}
	if r.noRuntime {
		setValue(values, "runtime.enabled", false)
	}
	h := jig.HelmInstall{
		Chart:           r.inrunChart,
		Release:         inruncluster.Inrun,
		Namespace:       inruncluster.InrunNamespace,
		Version:         r.inrunVersion,
		ValueFiles:      r.valueFiles,
		Values:          values,
		CreateNamespace: true,
	}
	if h.Chart == "" {
		h.Chart = inruncluster.InrunChart
	}
	if !r.noRuntime {
		h.Wait = append(h.Wait, jig.Wait{Kind: "Deployment", Name: inruncluster.InrunRuntime, Namespace: inruncluster.InrunNamespace, Ready: true})
	}
	if gateway {
		h.Wait = append(h.Wait, jig.Wait{Kind: "Deployment", Name: inruncluster.InrunGateway, Namespace: inruncluster.InrunNamespace, Ready: true})
	}
	// Kept for the imports after this one, which upgrade it with their own
	// bundle; the parent uninstalls it after the last.
	return jig.Step{Name: stepInrun, Helm: &h, Keep: true}, nil
}

// crdPaths are the CRDs to apply: the spec's, else the Blueprint's schemas,
// a declared transitional CRD in its schema's place. Absolute, or a URL.
func (r *Runner) crdPaths() ([]string, error) {
	if paths := r.e2e.Spec.AllCRDPaths(); len(paths) > 0 {
		out := make([]string, len(paths))
		for i, p := range paths {
			out[i] = r.abs(p)
		}
		return out, nil
	}
	if r.blueprintFile == "" {
		return nil, nil
	}
	var raw struct {
		Spec struct {
			CRDs map[string]struct {
				CRDFile string `yaml:"schema"`
				Migrate struct {
					Transitional struct {
						CRDFile string `yaml:"schema"`
					} `yaml:"transitional"`
				} `yaml:"migrate"`
			} `yaml:"kinds"`
		} `yaml:"spec"`
	}
	data, err := readLocal(r.blueprintFile)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	dir := filepath.Dir(r.blueprintFile)
	var out []string
	for _, entry := range raw.Spec.CRDs {
		file := entry.CRDFile
		if t := entry.Migrate.Transitional.CRDFile; t != "" {
			file = t
		}
		switch {
		case file == "":
		case filepath.IsAbs(file), strings.Contains(file, "://"):
			out = append(out, file)
		default:
			out = append(out, filepath.Join(dir, file))
		}
	}
	return out, nil
}

// setValues reads --set k=v pairs into values, nested at the key's dots as
// helm --set nests them.
func setValues(args []string) (map[string]interface{}, error) {
	values := map[string]interface{}{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		var kv string
		switch {
		case a == "--set" && i+1 < len(args):
			i++
			kv = args[i]
		case strings.HasPrefix(a, "--set="):
			kv = strings.TrimPrefix(a, "--set=")
		default:
			return nil, fmt.Errorf("helm argument %q: only --set k=v is supported", a)
		}
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("helm --set %q: want key=value", kv)
		}
		setValue(values, k, v)
	}
	return values, nil
}

// setValue sets the value at a dotted key, a.b.c, in nested maps.
func setValue(values map[string]interface{}, key string, v interface{}) {
	parts := strings.Split(key, ".")
	m := values
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]interface{})
		if !ok {
			next = map[string]interface{}{}
			m[p] = next
		}
		m = next
	}
	m[parts[len(parts)-1]] = v
}

func entries(paths []string) jig.ApplyEntries {
	out := make(jig.ApplyEntries, len(paths))
	for i, p := range paths {
		out[i] = jig.ApplyEntry{Path: p}
	}
	return out
}

// jigFunctions maps Inrun's functions to jig's.
func jigFunctions(r types.KELFunctionRegistry) jig.Functions {
	var f jig.Functions
	for _, d := range r.Definitions {
		f.Definitions = append(f.Definitions, jig.Function{
			Name:        d.Name,
			Description: d.Description,
			Expression:  d.Expression,
		})
	}
	return f
}

func errorsJoin(problems []error) error {
	msg := make([]string, len(problems))
	for i, p := range problems {
		msg[i] = "  - " + p.Error()
	}
	return fmt.Errorf("\n%s", strings.Join(msg, "\n"))
}

// admissionProbeTimeout is how long the admission probe step waits for the
// gateway to answer.
const admissionProbeTimeout = 120

// admissionProbeStep waits until the admission webhooks serve, as the dev
// server step waits for its Deployment. The gateway is Ready before it
// registers them, and the API server picks a configuration up a moment
// later, so a CR applied right after Inrun can pass unchecked under
// failurePolicy: Ignore. The step server-side dry-runs a probe
// (admissionProbe) until the gateway answers it. ok is false without a
// gateway or an admitted kind.
func (r *Runner) admissionProbeStep() (step jig.Step, ok bool, err error) {
	if len(r.admittedKinds) == 0 {
		return jig.Step{}, false, nil
	}
	gateway, err := resolveGatewayEnabled(r.blueprintFile)
	if err != nil || !gateway {
		return jig.Step{}, false, err
	}
	probe, err := r.admissionProbe()
	if err != nil || probe == nil {
		return jig.Step{}, false, err
	}
	manifest, err := yaml.Marshal(probe)
	if err != nil {
		return jig.Step{}, false, err
	}
	run := fmt.Sprintf(`probe=$(mktemp)
trap 'rm -f "$probe"' EXIT
cat >"$probe" <<'INRUN_PROBE'
%sINRUN_PROBE
deadline=$(( $(date +%%s) + %d ))
until out=$(kubectl apply --dry-run=server -f "$probe" 2>&1); printf '%%s' "$out" | grep -qF '%s'; do
  if [ "$(date +%%s)" -ge "$deadline" ]; then
    printf '%%s\n' "$out"
    echo "the admission webhooks did not answer within %ds" >&2
    exit 1
  fi
  sleep 2
done
`, manifest, admissionProbeTimeout, inrunmeta.AdmissionProbeMessage, admissionProbeTimeout)
	return jig.Step{Name: stepAdmission, Commands: jig.Commands{{Run: run}}}, true, nil
}

// admissionProbe is the probe admissionProbeStep sends, named
// inrun-admission-probe and annotated as a probe, in inrun-system when
// namespaced (its own namespace may not exist yet): the first document in
// the CR files with an admitted kind, with its spec. Without one, as when
// the CR is a placeholder, it is an admitted kind with an empty spec, which
// a mutating webhook answers before the CRD's schema is checked; a
// validating one only after, so a required field fails the step with the
// schema's error. A built-in kind's webhook sees only its scope, so its
// probe carries the scope's labels, in a namespace probeNamespace picks.
func (r *Runner) admissionProbe() (map[string]interface{}, error) {
	doc, err := r.admittedCR()
	if err != nil {
		return nil, err
	}
	if doc == nil {
		keys := make([]string, 0, len(r.admittedKinds))
		for k := range r.admittedKinds {
			keys = append(keys, k)
		}
		if len(keys) == 0 {
			return nil, nil
		}
		slices.Sort(keys)
		k := r.admittedKinds[keys[0]]
		doc = map[string]interface{}{"apiVersion": k.APIVersion, "kind": k.Kind}
		if k.Scope == nil {
			doc["spec"] = map[string]interface{}{}
		}
	}
	group := ""
	if g, _, ok := strings.Cut(doc["apiVersion"].(string), "/"); ok {
		group = g
	}
	kind := r.admittedKinds[group+"/"+doc["kind"].(string)]
	meta := map[string]interface{}{
		"name":        "inrun-admission-probe",
		"annotations": map[string]interface{}{inrunmeta.AnnotationAdmissionProbe: "true"},
	}
	switch {
	case kind.Scope != nil:
		if len(kind.Scope.Labels) > 0 {
			labels := map[string]interface{}{}
			for k, v := range kind.Scope.Labels {
				labels[k] = v
			}
			meta["labels"] = labels
		}
		if kind.Namespaced {
			meta["namespace"] = probeNamespace(kind.Scope, doc)
		}
	case kind.Namespaced:
		meta["namespace"] = inruncluster.InrunNamespace
	}
	probe := map[string]interface{}{"apiVersion": doc["apiVersion"], "kind": doc["kind"], "metadata": meta}
	if spec, ok := doc["spec"]; ok {
		probe["spec"] = spec
	}
	return probe, nil
}

// probeNamespace is where a built-in kind's probe goes: a namespace its
// webhook sees, which exists by the time the probe runs. The CR's namespace
// when the scope admits it, else the first allowed one, else default.
func probeNamespace(scope *blueprint.AdmissionScope, doc map[string]interface{}) string {
	inScope := func(ns string) bool {
		if ns == "" || ns == inruncluster.InrunNamespace || slices.Contains(scope.Restricted, ns) {
			return false
		}
		return len(scope.Allowed) == 0 || slices.Contains(scope.Allowed, ns)
	}
	meta, _ := doc["metadata"].(map[string]interface{})
	if ns, _ := meta["namespace"].(string); inScope(ns) {
		return ns
	}
	if len(scope.Allowed) > 0 {
		return scope.Allowed[0]
	}
	return "default"
}

// admittedCR is the first document in the CR files with an admitted kind;
// nil when there is none.
func (r *Runner) admittedCR() (map[string]interface{}, error) {
	for _, f := range r.crFiles {
		data, err := readLocal(f)
		if err != nil {
			return nil, err
		}
		dec := yaml.NewDecoder(bytes.NewReader(data))
		for {
			var doc map[string]interface{}
			if err := dec.Decode(&doc); err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return nil, fmt.Errorf("%s: %w", r.rel(f), err)
			}
			apiVersion, _ := doc["apiVersion"].(string)
			kind, _ := doc["kind"].(string)
			group := ""
			if g, _, ok := strings.Cut(apiVersion, "/"); ok {
				group = g
			}
			if _, ok := r.admittedKinds[group+"/"+kind]; ok {
				return doc, nil
			}
		}
	}
	return nil, nil
}
