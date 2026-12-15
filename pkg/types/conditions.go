// pkg/types/conditions.go
package types

import "github.com/intentd/tools/condition"

// Condition is one test against the CR or runtime state. Field is a
// dot-notation path (spec.environment, metadata.name, metrics.queueDepth) and
// the comparison fields say what its value must be.
//
// On a template entry, under onCreate, onReconcile or onDelete, conditions
// decide whether that entry is written this pass:
//
//   - when: lists conditions that must all pass.
//
//   - or: lists conditions of which at least one must pass.
//
//   - With both set, both must hold; with neither, the entry always runs.
//
//     when:
//
//   - field: spec.environment
//     equals: production
//     or:
//
//   - field: spec.tier
//     equals: gold
//
//   - field: spec.replicas
//     greaterThan: "3"
//
// An entry whose conditions fail is skipped, which is not an error. If the
// entry is kept in sync (onReconcile, or reconcile: true) the object it wrote
// is also removed, as long as Inrun owns it and no other passing entry writes
// the same name. Jobs are the exception: they are never removed.
//
// Every other when: and or: in a Blueprint (autoscale, call: steps, hooks,
// admission, enrichment, emit, status, cron and e2e) uses this type and
// combines the two lists the same way.
type Condition struct {
	condition.Condition `yaml:",inline"`

	// Source is the HTTP fallback for cross-binary metric observation.
	// Only used when field is a cross.<crd>.metrics.* field and the CRD
	// is not registered in GlobalCrossMetricsRegistry (different binary).
	// The endpoint must be the remote operator's /blueprint/{crd} URL.
	//
	//   when:
	//     - field: cross.managed-database.metrics.queueDepth
	//       greaterThan: "500"
	//       source:
	//         host: "http://inrun-database-operator:8080"
	// 		   kind: managed-database
	//   when:
	//     - field: cross.managed-database.metrics.queueDepth
	//       greaterThan: "500"
	//       source:
	//         endpoint: "http://non-inrun-database-operator:8080/api/managed-database/metrics"
	Source *CrossSource `yaml:"source,omitempty" json:"source,omitempty"`
}

type Conditions []Condition

// Unwrap returns the conditions as the condition package evaluates them,
// without Inrun's Source; nil when there are none.
func (cs Conditions) Unwrap() condition.Conditions {
	if len(cs) == 0 {
		return nil
	}
	out := make(condition.Conditions, len(cs))
	for i, c := range cs {
		out[i] = c.Condition
	}
	return out
}
