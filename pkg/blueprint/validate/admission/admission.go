package admission

import (
	"fmt"
	"strings"
	texttemplate "text/template"

	"github.com/intentd/tools/condition"
	"github.com/intentd/tools/kube"
	"github.com/intentd/tools/resolver"

	"github.com/intentd/inrun/pkg/types"
)

// validateAdmissionRules checks all admission rules present in the blueprint
// for correctness
func (c *checker) validateAdmissionRules() error {
	if err := c.validateMutationRules(); err != nil {
		return err
	}
	if err := c.validateValidationRules(); err != nil {
		return err
	}
	if err := c.validateValidationRuleLinks(); err != nil {
		return err
	}
	if err := c.validateRuleFields(); err != nil {
		return err
	}
	if err := c.validateAdmissionComparisons(); err != nil {
		return err
	}

	return nil
}

// validateAdmissionComparisons checks every validation.rules and
// mutation.rules entry, and their own when:/or: conditions: each compares one
// way, and a typeOf names a type.
func (c *checker) validateAdmissionComparisons() error {
	for _, crd := range c.Blueprint.EnabledCRDs() {
		if crd.HasValidationRules() {
			for i, rule := range crd.EffectiveValidation().Rules {
				where := fmt.Sprintf("validation.rules[%d] (%s)", i, rule.Field)
				if err := rule.Check(); err != nil {
					return comparisonError(crd.Name, where, err)
				}
				if err := checkConditions(crd.Name, where, rule.When, rule.Or); err != nil {
					return err
				}
			}
		}
		if crd.HasMutationRules() {
			for i, rule := range crd.EffectiveMutation().Rules {
				where := fmt.Sprintf("mutation.rules[%d] (%s)", i, rule.Field)
				if err := checkConditions(crd.Name, where, rule.When, rule.Or); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func checkConditions(crdName, where string, when, or types.Conditions) error {
	for _, cond := range append(append(types.Conditions{}, when...), or...) {
		if err := cond.Check(); err != nil {
			return comparisonError(crdName, fmt.Sprintf("%s condition on %s", where, cond.Field), err)
		}
	}
	return nil
}

func comparisonError(crdName, where string, err error) error {
	return fmt.Errorf("%s CRD %q: %s %v", failureMark(), crdName, where, err)
}

// validateValidationRuleLinks rejects a validation.rules entry's link: that
// names a serve.fields key whose Field is already the plain "spec.<name>"
// form: link: only earns its keep when Field isn't a clean display name on
// its own. Any other link is a display name. See ValidationRule.Link.
func (c *checker) validateValidationRuleLinks() error {
	for _, crd := range c.Blueprint.EnabledCRDs() {
		if !crd.HasValidationRules() {
			continue
		}
		for _, rule := range crd.EffectiveValidation().Rules {
			if rule.Link == "" {
				continue
			}
			if err := checkLink(rule, crd); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkLink(rule types.ValidationRule, crd types.CRDEntry) error {
	if !crd.ServeEnabled() {
		return nil
	}
	if _, ok := crd.Serve.Fields[rule.Link]; ok && rule.Field == "spec."+rule.Link {
		return errRedundantLink(rule.Link, crd.Name)
	}
	return nil
}

// validateMutationRules alks all declared and synthesized mutation rules
// and ensures that:
//
//   - rules.field is not empty
//   - Either default or override is declared - not both
//   - Adds warning if both are declared
func (c *checker) validateMutationRules() error {
	for name, crd := range c.Blueprint.EnabledCRDs() {
		// validate serve configuration
		if crd.ServeEnabled() {
			if err := c.validateServeMutationSynth(name); err != nil {
				return err
			}
		}

		if !crd.HasMutationRules() {
			continue
		}
		if crd.HasMutationRules() {
			for i, rule := range crd.EffectiveMutation().Rules {
				if rule.Field == "" {
					return fmt.Errorf("%s CRD: %s - mutation.rules[%d].field is required", failureMark(), crd.Name, i)
				}
				if !rule.IsValidChangeType() {
					return fmt.Errorf("%s CRD: %s - mutation.rules[%d] requires one of `default` or `override` to be defined", failureMark(), crd.Name, i)
				}
				if rule.HasDefaultAndOverride() {
					message := fmt.Sprintf("CRD: %s - mutation.rules[%d] has both default and override defined. default will be ignored.", crd.Name, i)
					crd.Warnings.AddWarning(message)
				}
			}
		}

		c.Blueprint.EnabledCRDs()[name] = crd
	}
	return nil
}

func (c *checker) validateServeMutationSynth(crdName string) error {
	for name, crd := range c.Blueprint.EnabledCRDs() {
		// serve.fields
		for name, cfg := range crd.ServeFields() {
			if cfg.HasDefault() {
				return fmt.Errorf("%s CRD: %s - 'default' is not allowed for serve.fields.%s since this is available from the CRD schema. You may use 'override' instead.",
					failureMark(), crdName, name)
			}
		}

		// serve.labels
		for name, cfg := range crd.ServeLabels() {
			if cfg.HasDefaultAndOverride() {
				message := fmt.Sprintf("CRD: %s - serve.labels.%s has both default and override defined. default will be ignored.", crdName, name)
				crd.Warnings.AddWarning(message)
			}
		}

		// serve.annotations
		for name, cfg := range crd.ServeAnnotations() {
			if cfg.HasDefaultAndOverride() {
				message := fmt.Sprintf("CRD: %s - serve.annotations.%s has both default and override defined. default will be ignored.", crdName, name)
				crd.Warnings.AddWarning(message)
			}
		}

		c.Blueprint.EnabledCRDs()[name] = crd
	}
	return nil
}

func (c *checker) validateValidationRules() error {
	for _, crd := range c.Blueprint.EnabledCRDs() {
		if !crd.HasValidationRules() {
			continue
		}

		for i, rule := range crd.EffectiveValidation().Rules {
			if rule.Field == "" {
				return fmt.Errorf("%s CRD: %s - validation.rules[%d].field is required", failureMark(), crd.Name, i)
			}
			if rule.IsEmptyAssertions() {
				return fmt.Errorf("%s CRD: %s - validation.rules[%d] declares no comparison: use one of %s",
					failureMark(), crd.Name, i, strings.Join(condition.ComparisonNames(), ", "))
			}
		}
	}
	return nil
}

// validateRuleFields checks what each validation and mutation rule reads or
// writes before any object is admitted: an expression (a field, a message, a
// default or override, a when: or or: field) is checked for unknown
// functions and bad syntax, and a plain path that starts at a field of the
// kind is checked against the kind's fields. A rule that can never read what
// it means would otherwise fail on every object.
func (c *checker) validateRuleFields() error {
	funcMap := buildFuncMap(c.Blueprint.Functions)
	for _, crd := range c.Blueprint.EnabledCRDs() {
		check := func(where, field string, exprs map[string]string, when, or types.Conditions) error {
			if err := checkRuleField(&crd, where+".field", field, funcMap); err != nil {
				return fmt.Errorf("%s CRD %q: %v", failureMark(), crd.Name, err)
			}
			for name, expr := range exprs {
				if err := checkExpression(where+"."+name, expr, funcMap); err != nil {
					return fmt.Errorf("%s CRD %q: %v", failureMark(), crd.Name, err)
				}
			}
			for j, cond := range append(append(types.Conditions{}, when...), or...) {
				at := fmt.Sprintf("%s condition[%d].field", where, j)
				if err := checkRuleField(&crd, at, cond.Field, funcMap); err != nil {
					return fmt.Errorf("%s CRD %q: %v", failureMark(), crd.Name, err)
				}
			}
			return nil
		}
		if crd.HasValidationRules() {
			for i, rule := range crd.EffectiveValidation().Rules {
				where := fmt.Sprintf("validation.rules[%d]", i)
				if err := check(where, rule.Field, map[string]string{"message": rule.Message}, rule.When, rule.Or); err != nil {
					return err
				}
			}
		}
		if crd.HasMutationRules() {
			for i, rule := range crd.EffectiveMutation().Rules {
				where := fmt.Sprintf("mutation.rules[%d]", i)
				values := map[string]string{}
				if s, ok := rule.Default.(string); ok {
					values["default"] = s
				}
				if s, ok := rule.Override.(string); ok {
					values["override"] = s
				}
				if err := check(where, rule.Field, values, rule.When, rule.Or); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func checkRuleField(crd *types.CRDEntry, where, field string, funcMap texttemplate.FuncMap) error {
	if isExpression(field) {
		return checkExpression(where, field, funcMap)
	}
	if err := kube.CheckObjectPath(crd.GVK(), crd.ResolvedCRDFile, field); err != nil {
		return fmt.Errorf("%s: %v", where, err)
	}
	return nil
}

func checkExpression(where, expr string, funcMap texttemplate.FuncMap) error {
	if !isExpression(expr) {
		return nil
	}
	if err := resolver.Check(expr, funcMap, nil); err != nil {
		return fmt.Errorf("%s %q: %v", where, expr, err)
	}
	return nil
}

func errRedundantLink(link, crd string) error {
	return fmt.Errorf(`
──────────────────────────────────────────────
%s link %q is redundant
   CRD: %s

This rule's field is already "spec.%s" — already a clean display name on
its own. link: only matters when field is a template expression that isn't
itself a valid display name (e.g. wraps getLabel/getAnnotation, or a functions:
function). Consider removing link: here.
──────────────────────────────────────────────`, failureMark(), link, crd, link)
}
