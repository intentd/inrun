package template

import (
	"github.com/intentd/tools/condition"
	"github.com/intentd/tools/structured"
)

// RenderString evaluates a single template expression against the resolver's
// current data map. Returns (result, true) on success; ("", false) on error.
// Used by the when: Evaluator so note functions are available in
// when: field expressions.
func (r *Resolver) RenderString(tmpl string) (string, bool) {
	return r.core().Render(tmpl)
}

// Evaluator returns a Evaluator bound to this resolver.
// Pass the returned func to types.EvaluateConditions at call sites where template
// expressions in when: fields should be evaluated against live CR data.
func (r *Resolver) Evaluator() condition.Evaluator {
	return r.core().Evaluator()
}

// Value resolves expr to a typed value: a CEL expression's result (a number,
// bool, list or map as CEL gives it), a template's text.
func (r *Resolver) Value(expr string) (any, error) {
	if structured.IsCEL(expr) {
		return r.core().Eval(structured.CELExpression(expr))
	}
	return r.Resolve(expr)
}
