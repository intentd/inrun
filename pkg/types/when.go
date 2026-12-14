// pkg/types/when.go
//
// EvaluateConditions — when: (all must pass) and or: (one must pass), run by
// github.com/intentd/tools/condition.
//
//	# Combined: (spec.enabled=true) AND (phase=Failed OR phase=Succeeded)
//	when:
//	  - field: spec.enabled
//	    equals: "true"
//	or:
//	  - field: status.phase
//	    equals: "Failed"
//	  - field: status.phase
//	    equals: "Succeeded"
package types

import (
	"github.com/intentd/tools/condition"
)

// EvaluateConditions evaluates when: (allOf, AND) and or: (OR) conditions.
// data is resolver.Data() — full CR map including children, external, cross.
// eval is optional — pass nil to disable template evaluation
//
// Both blocks must pass when both are declared.
// Empty blocks always pass.
func EvaluateConditions(data map[string]interface{}, allOf Conditions, or Conditions, eval condition.Evaluator) bool {
	return condition.Evaluate(data, allOf.Unwrap(), or.Unwrap(), eval)
}
