package reconcile

import (
	"fmt"
	"maps"
	"slices"
	texttemplate "text/template"

	"github.com/intentd/inrun/domain"
	"github.com/intentd/inrun/pkg/types"
)

// validateSelf checks each entry's self block: it is allowed in onReconcile
// alone, sets no reserved top-level key, and its templates parse.
func (c *checker) validateSelf() error {
	funcMap := buildFuncMapForValidation(c.Blueprint.Functions)
	for _, name := range slices.Sorted(maps.Keys(c.Blueprint.EnabledCRDs())) {
		crd := c.Blueprint.EnabledCRDs()[name]
		box := crd.Box()
		if t := box.EffectiveOnCreate(); t != nil && len(t.Self) > 0 {
			return fmt.Errorf("%s CRD %q: onCreate.self: self is allowed in onReconcile only", failureMark(), name)
		}
		if t := box.EffectiveOnDelete(); t != nil && hasSelf(t) {
			return fmt.Errorf("%s CRD %q: onDelete.self: self is allowed in onReconcile only", failureMark(), name)
		}
		t := box.EffectiveOnReconcile()
		if t == nil || len(t.Self) == 0 {
			continue
		}
		if err := domain.CheckSelf(t.Self); err != nil {
			return fmt.Errorf("%s CRD %q: onReconcile.%w", failureMark(), name, err)
		}
		if err := selfTemplates(name, "self", t.Self, funcMap); err != nil {
			return err
		}
	}
	return nil
}

// hasSelf reports whether t or any of its ordered-delete groups sets self.
func hasSelf(t *types.HookTemplates) bool {
	if len(t.Self) > 0 {
		return true
	}
	for i := range t.Groups {
		if hasSelf(&t.Groups[i]) {
			return true
		}
	}
	return false
}

// selfTemplates parses every string under v as a template.
func selfTemplates(crdName, path string, v any, funcMap texttemplate.FuncMap) error {
	switch vv := v.(type) {
	case string:
		return validateTemplate("onReconcile", crdName, path, "value", vv, funcMap)
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(vv)) {
			if err := selfTemplates(crdName, path+"."+k, vv[k], funcMap); err != nil {
				return err
			}
		}
	case []any:
		for i, e := range vv {
			if err := selfTemplates(crdName, fmt.Sprintf("%s[%d]", path, i), e, funcMap); err != nil {
				return err
			}
		}
	}
	return nil
}
