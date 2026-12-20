package domain

import (
	"fmt"
	"time"
)

// Result is returned by Reconcile: what the reconciler wants the runtime to do
// next. The runtime performs every write; the reconciler only declares.
// Zero value means: no special scheduling — the runtime's resync and queue handle it.
type Result struct {
	// Requeue schedules an exact re-enqueue of this object. Takes precedence
	// over RequeueAfter when both are set. Honored only on successful reconcile;
	// the error path uses retry backoff.
	Requeue *Requeue

	// RequeueAfter is shorthand for Requeue{After: d}. Ignored if zero.
	RequeueAfter time.Duration

	// Cleanup asks the runtime to delete this object. nil means no cleanup;
	// &Cleanup{} means now. The first request starts the clock: later requests
	// do not move the due time. Returning nil withdraws a pending request.
	// Independent of Requeue: whichever is due first acts.
	Cleanup *Cleanup

	// Status is an optional set of fields to merge into the CR's status after
	// reconcile. Keys are applied after blueprint emit.status fields — these win
	// on conflict. Ignored when nil or empty.
	Status map[string]interface{}

	// Resources are Kubernetes objects to apply with server-side apply, in full
	// form (apiVersion, kind, metadata, …) or intent form ({"type", "fields"}).
	// Each must be declared in the CRD's managedResources. Objects in the CR's
	// namespace get the CR as owner. With reconcile.prune enabled, a resource
	// dropped from a later Result is deleted.
	Resources []map[string]interface{}

	// Labels and Annotations are set on the CR itself with server-side apply.
	// They are reasserted on every reconcile; a key dropped from a later Result
	// is removed, and keys set by anyone else are never touched. Keys under
	// inrun.dev/ are reserved for the runtime and rejected.
	Labels      map[string]string
	Annotations map[string]string

	// Self sets fields on the object itself, as a partial object
	// ({"spec": {"replicas": 0}}), applied with Labels and Annotations in one
	// server-side apply. Like them, the full set is applied every time: a
	// field dropped from a later Result is released, and removed when no
	// other manager sets it. apiVersion, kind, metadata and status are not
	// allowed: labels and annotations have their own fields, and status
	// comes from Status.
	Self map[string]interface{}
}

// selfReserved are the top-level keys Result.Self may not set: the object's
// identity, its metadata (labels and annotations have their own Result
// fields) and its status (Result.Status).
var selfReserved = []string{"apiVersion", "kind", "metadata", "status"}

// CheckSelf rejects a Self that sets a reserved top-level key.
func CheckSelf(self map[string]interface{}) error {
	for _, k := range selfReserved {
		if _, ok := self[k]; ok {
			return fmt.Errorf("self: %q is not allowed (labels and annotations have their own fields, status comes from status)", k)
		}
	}
	return nil
}

// Requeue asks the runtime to reconcile the object again after a delay.
type Requeue struct {
	// After is the delay before the next reconcile.
	After time.Duration
	// Reason is shown in logs; optional.
	Reason string
}

// Cleanup asks the runtime to delete the object after a delay.
type Cleanup struct {
	// After is the grace period before deletion; zero means now.
	After time.Duration
	// Reason is recorded in the deletion event and logs; optional.
	Reason string
}

// EffectiveRequeue returns the requested requeue delay and its reason.
// Requeue wins over RequeueAfter; a zero delay means no requeue was requested.
func (r Result) EffectiveRequeue() (time.Duration, string) {
	if r.Requeue != nil {
		return r.Requeue.After, r.Requeue.Reason
	}
	return r.RequeueAfter, ""
}
