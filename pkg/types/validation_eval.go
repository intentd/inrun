// pkg/types/validation_eval.go — ValidationRule evaluation, shared by the
// reconciler (every reconcile) and the admission webhook (admission time).
//
// This used to be two independently hand-maintained copies of the same
// switch statement, one in pkg/runtime/reconciler, one in
// pkg/gateway/webhook. That's how in — defined for when:/or:
// conditions — went unimplemented in validation.rules in both places at
// once, silently, without either side noticing: a rule using it always
// passed. One implementation means one place to fix, and no way for the two
// enforcement paths to drift out of sync with each other again.
package types

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/intentd/tools/condition"
	"github.com/intentd/tools/structured"

	"github.com/intentd/tools/logger"
)

// ExpressionResolver resolves expressions against CR data and functions:
// Resolve to text (messages), Value to a typed value (a CEL expression's
// result; a template's text). Satisfied by *pkg/template.Resolver, which this
// package can't import directly — that package already imports pkg/types, so
// a reverse import would cycle.
type ExpressionResolver interface {
	Resolve(value string) (string, error)
	Value(expr string) (any, error)
}

// RuleViolation is the outcome of one failed ValidationRule.
type RuleViolation struct {
	Field   string // the rule's original field expression (template or dot-path)
	Rule    string // effective operator name, e.g. "exists", "in", "gt"
	Value   string // the actual field value that failed
	Message string
	Action  ValidationAction
}

// ResolveScalarField returns the value at a dot-notation path (see
// structured.SplitField) as a string, and whether it exists. Validation and
// mutation rules use it at reconcile and admission time.
func ResolveScalarField(data map[string]interface{}, path string) (string, bool) {
	parts := structured.SplitField(path)
	current := data

	for i, part := range parts {
		val, ok := current[part]
		if !ok {
			return "", false
		}
		if i == len(parts)-1 {
			return ScalarToString(val), true
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return "", false
		}
		current = next
	}
	return "", false
}

// ScalarToString converts a decoded Kubernetes JSON scalar (string, bool,
// float64 for numbers, or a pre-converted int64) into its string form.
func ScalarToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case bool:
		return strconv.FormatBool(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// RuleTypeLabel returns a short string identifying a ValidationRule's
// effective comparison for use as a low-cardinality metric label: the name
// the blueprint author wrote (e.g. "min", "max").
func RuleTypeLabel(r ValidationRule) string {
	cmp, _ := r.Resolve()
	return cmp.Name
}

// EvaluateValidationRule evaluates one ValidationRule against CR data and
// returns the violation if it fails, nil if it passes. The field's value and
// the rule's are compared as their types (condition.Apply).
//
// A rule needs its field: a missing one fails every comparison but exists,
// notExists, notEquals, empty, notEmpty and typeOf, which decide on absence
// themselves. A rule that can't be evaluated — a regex that isn't one, a
// bound that isn't a number — is skipped with a warning, and unique passes
// without a condition.UniquenessChecker in the data.
//
// resolver may be nil — the reconciler runs without one when no resolver
// context is available; expressions in field/value/message are then left
// unresolved and matched against the raw value instead. Callers passing a
// possibly-nil concrete resolver type must nil-check before converting to
// this interface, since a typed nil wrapped in an interface is not itself
// nil.
func EvaluateValidationRule(data map[string]interface{}, resolver ExpressionResolver, rule ValidationRule) *RuleViolation {
	cmp, expected := rule.Resolve()
	op := cmp.Op

	// Resolve expressions in comparison values and messages. Functions are
	// called by name directly: {{ inBusinessHours }}, {{ allowedRegistry }}.
	if s, ok := expected.(string); ok && resolver != nil && structured.IsExpression(s) {
		if v, err := resolver.Value(s); err == nil {
			expected = v
		}
	}
	message := rule.Message
	if resolver != nil && structured.IsExpression(message) {
		if resolved, err := resolver.Resolve(message); err == nil {
			message = resolved
		}
	}

	// displayField is shown in violation messages and is what UI clients
	// (the Console IDP form) match back to the field they rendered.
	// rule.Link overrides it when set — see ValidationRule.Link. Otherwise
	// it's the original expression.
	displayField := rule.Field
	if rule.Link != "" {
		displayField = rule.Link
	}

	actual, found := ruleValue(data, resolver, rule.Field)

	fail := func() *RuleViolation {
		return &RuleViolation{
			Field:   displayField,
			Rule:    string(op),
			Value:   condition.Text(actual),
			Message: message,
			Action:  rule.Action,
		}
	}
	skip := func(why string) *RuleViolation {
		logger.Warn().Str("field", rule.Field).Str("rule", cmp.Name).Str("val", condition.Text(expected)).
			Msgf("validation: %s — rule skipped", why)
		return nil
	}

	switch op {
	case condition.OpRegex:
		if _, err := regexp.Compile(condition.Text(expected)); err != nil {
			return skip("regex is not a valid pattern")
		}
	case condition.OpGt, condition.OpLt, condition.OpGte, condition.OpLte:
		if _, ok := condition.Number(expected); !ok {
			return skip(cmp.Name + " requires a number")
		}
	case condition.OpBetween, condition.OpNotBetween:
		r, _ := expected.([]any)
		if len(r) != 2 {
			return skip(cmp.Name + " requires [min, max]")
		}
		for _, b := range r {
			if _, ok := condition.Number(b); !ok {
				return skip(cmp.Name + " requires [min, max] numbers")
			}
		}
	case condition.OpUnique:
		if _, hasChecker := data[condition.UniquenessCheckerKey].(condition.UniquenessChecker); !hasChecker {
			// No checker injected (e2e, simulate without a seeded fixture,
			// or a CRD the webhook couldn't resolve) — always passes, same
			// as EvaluateOneCond.
			return nil
		}
	}

	if !found && needsField(op) {
		return fail()
	}
	if !condition.Apply(op, actual, expected, data, rule.Field) {
		return fail()
	}
	return nil // rule passed
}

// ruleValue is the value a rule's field names, typed, and whether it is
// there: an expression's result, else the value at the path in data, else
// the path in the resolver's data (a resolver-injected field such as
// request.schedule, without {{ }}).
func ruleValue(data map[string]interface{}, resolver ExpressionResolver, field string) (any, bool) {
	if structured.IsExpression(field) {
		if resolver == nil {
			return nil, false
		}
		v, err := resolver.Value(field)
		if err != nil {
			return nil, false
		}
		return v, condition.Text(v) != ""
	}
	if v := condition.NavigateRawPath(data, field); v != nil {
		return v, true
	}
	if resolver != nil {
		if v, err := resolver.Value("{{ ." + field + " }}"); err == nil && condition.Text(v) != "" {
			return v, true
		}
	}
	return nil, false
}

// needsField reports whether a rule with op fails when its field is missing.
func needsField(op condition.Operator) bool {
	switch op {
	case condition.OpExists, condition.OpNotExists, condition.OpNotEquals, condition.OpEmpty, condition.OpNotEmpty, condition.OpTypeOf:
		return false
	}
	return true
}

// ConvertToType converts a string value to the requested type.
// Supported valueType: "int", "integer", "bool", "boolean", "float", "number", "string" (default).
// Returns the typed value (int64, bool, float64, or string) suitable for JSON patch.
func ConvertToType(val string, valueType string) (interface{}, error) {
	switch valueType {
	case "int", "integer":
		i, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("cannot convert %q to int: %w", val, err)
		}
		return i, nil
	case "bool", "boolean":
		b, err := strconv.ParseBool(val)
		if err != nil {
			return nil, fmt.Errorf("cannot convert %q to bool: %w", val, err)
		}
		return b, nil
	case "float", "number":
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return nil, fmt.Errorf("cannot convert %q to float: %w", val, err)
		}
		return f, nil
	default: // "string" or empty
		return val, nil
	}
}
