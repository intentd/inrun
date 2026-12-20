package reconcile

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/intentd/inrun/pkg/types"
)

// A kind with operatorBox.reconcile.enabled: false has no informer, queue or
// worker in the runtime. These are the fields such a kind may still declare:
// what the gateway (admission, serve, deletion protection), migrate and the
// dev-mode apply read. Every other field needs reconcile and is refused.
var (
	// blueprintName, blueprintNamespace, blueprintDescription and
	// blueprintVersion are stamped by the loader on every kind.
	notReconciledKindFields = []string{
		"apiTypes", "schema", "objects", "enabled", "description", "mode",
		"namespace", "namespaced", "labelSelector", "admission", "serve", "migrate",
		"operatorBox",
		"blueprintName", "blueprintNamespace", "blueprintDescription", "blueprintVersion",
	}
	notReconciledBoxFields       = []string{"reconcile", "runtime"}
	notReconciledReconcileFields = []string{"enabled"}
	notReconciledRuntimeFields   = []string{"deletionProtection", "restrictedNamespaces", "allowedNamespaces"}
)

// validateReconcileDisabled checks the kinds whose operatorBox.reconcile.enabled
// is false: they declare nothing that needs reconcile, and no reconciled kind
// reads them through observe.cross or waits for them through dependsOn. On a
// reconciled kind, a serve target can't turn reconcile off for itself.
func (c *checker) validateReconcileDisabled() error {
	kinds := c.Blueprint.Enabled()
	names := slices.Sorted(maps.Keys(kinds))

	off := make(map[string]bool)
	for _, name := range names {
		crd := kinds[name]
		if !crd.IsReconciled() {
			off[name] = true
			if err := checkNotReconciledKind(name, &crd, c.Blueprint.NotReconciledReason()); err != nil {
				return err
			}
			continue
		}
		for _, target := range sortedTargets(&crd) {
			box := crd.Serve.Target.Entries[target].OperatorBox
			if box != nil && box.Reconcile != nil && box.Reconcile.Enabled != nil {
				return fmt.Errorf("%s kind %q: serve.target.%s.operatorBox.reconcile.enabled: reconcile is turned on or off per kind, in the kind's own operatorBox",
					failureMark(), name, target)
			}
		}
	}
	if len(off) == 0 {
		return nil
	}

	for _, name := range names {
		crd := kinds[name]
		if off[name] {
			continue
		}
		for _, dep := range slices.Sorted(maps.Keys(crd.DependsOn)) {
			if off[dep] {
				return fmt.Errorf("%s kind %q: dependsOn: %q isn't reconciled (operatorBox.reconcile.enabled: false), so it never starts or reaches a condition",
					failureMark(), name, dep)
			}
		}
		if err := c.checkCrossToNotReconciled(name, "operatorBox", crd.OperatorBox, off); err != nil {
			return err
		}
		for _, target := range sortedTargets(&crd) {
			path := "serve.target." + target + ".operatorBox"
			if err := c.checkCrossToNotReconciled(name, path, crd.Serve.Target.Entries[target].OperatorBox, off); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkNotReconciledKind refuses each field of crd that needs reconcile;
// reason says why reconcile is off.
func checkNotReconciledKind(name string, crd *types.CRDEntry, reason string) error {
	refuse := func(field string) error {
		return fmt.Errorf("%s kind %q: %s needs reconcile, which is off (%s)",
			failureMark(), name, field, reason)
	}

	if field := undeclaredOutside(crd, notReconciledKindFields); field != "" {
		return refuse(field)
	}
	if box := crd.OperatorBox; box != nil {
		if field := undeclaredOutside(box, notReconciledBoxFields); field != "" {
			return refuse("operatorBox." + field)
		}
		if field := undeclaredOutside(box.Reconcile, notReconciledReconcileFields); field != "" {
			return refuse("operatorBox.reconcile." + field)
		}
		if field := undeclaredOutside(box.Runtime, notReconciledRuntimeFields); field != "" {
			return refuse("operatorBox.runtime." + field)
		}
	}
	for _, target := range sortedTargets(crd) {
		if box := crd.Serve.Target.Entries[target].OperatorBox; isDeclared(reflect.ValueOf(box)) {
			return refuse("serve.target." + target + ".operatorBox")
		}
	}

	// Admission rules and external calls run at reconcile too unless
	// fires.reconcile is false; asking for it with true needs reconcile.
	var fires []string
	if v := crd.EffectiveValidation(); v != nil {
		for i, r := range v.Rules {
			fires = appendFiresAtReconcile(fires, r.Fires, fmt.Sprintf("admission.validation.rules[%d]", i))
		}
		for i, e := range v.External {
			fires = appendFiresAtReconcile(fires, e.Fires, fmt.Sprintf("admission.validation.external[%d]", i))
		}
	}
	if m := crd.EffectiveMutation(); m != nil {
		for i, r := range m.Rules {
			fires = appendFiresAtReconcile(fires, r.Fires, fmt.Sprintf("admission.mutation.rules[%d]", i))
		}
		for i, e := range m.External {
			fires = appendFiresAtReconcile(fires, e.Fires, fmt.Sprintf("admission.mutation.external[%d]", i))
		}
	}
	if len(fires) > 0 {
		return refuse(fires[0] + ".fires.reconcile: true")
	}
	return nil
}

// checkCrossToNotReconciled refuses an observe.cross in box, on kind name,
// that reads a kind of this Blueprint that isn't reconciled: with no informer
// for it, there is nothing to read. Cross reads with a source go to another
// runtime and aren't checked here. A label-based cross matches a kind's
// labels, which a kind that isn't reconciled can't declare, so only a cross
// naming the kind can reach one.
func (c *checker) checkCrossToNotReconciled(name, path string, box *types.OperatorBoxConfig, off map[string]bool) error {
	for i, cross := range box.EffectiveCross() {
		if cross.HasSource() || !cross.IsCRDBased() || !off[cross.CRD] {
			continue
		}
		return fmt.Errorf("%s kind %q: %s.observe.cross[%d] reads %q, which isn't reconciled (operatorBox.reconcile.enabled: false), so the runtime has no informer to read it from",
			failureMark(), name, path, i, cross.CRD)
	}
	return nil
}

// appendFiresAtReconcile appends path to paths when f sets reconcile: true.
func appendFiresAtReconcile(paths []string, f *types.FiresConfig, path string) []string {
	if f != nil && f.Reconcile != nil && *f.Reconcile {
		return append(paths, path)
	}
	return paths
}

// sortedTargets returns the names of crd's serve targets, sorted.
func sortedTargets(crd *types.CRDEntry) []string {
	if crd.Serve == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(crd.Serve.Target.Entries))
}

// undeclaredOutside returns the YAML name of the first field of the struct v
// points to that is declared and not in allowed, or "" when there is none or v
// is nil. Fields without a YAML name, or tagged "-", aren't read from YAML
// and are skipped.
func undeclaredOutside(v any, allowed []string) string {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return ""
	}
	rv = rv.Elem()
	rt := rv.Type()
	for i := range rt.NumField() {
		field := rt.Field(i)
		if !field.IsExported() {
			continue
		}
		yamlName, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if yamlName == "" || yamlName == "-" || slices.Contains(allowed, yamlName) {
			continue
		}
		if isDeclared(rv.Field(i)) {
			return yamlName
		}
	}
	return ""
}

// isDeclared reports whether v holds something a Blueprint declared: a set
// pointer to a scalar (so enabled: false counts), a pointer or struct with a
// declared field, a non-empty map or slice, or a non-zero scalar.
func isDeclared(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return false
		}
		if v.Elem().Kind() == reflect.Struct {
			return isDeclared(v.Elem())
		}
		return true
	case reflect.Map, reflect.Slice:
		return v.Len() > 0
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() && isDeclared(v.Field(i)) {
				return true
			}
		}
		return false
	default:
		return !v.IsZero()
	}
}
