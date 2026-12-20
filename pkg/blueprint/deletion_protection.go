// pkg/blueprint/deletion_protection.go
//
// Deletion protection — webhook rules and protected CRD name resolution.
//
// What is protected:
//
//	CRDs (DeletionProtectedCRDNames): the definitions of the custom kinds this
//	Blueprint declares. The webhook sees every CRD; the handler narrows to this
//	Blueprint's (isProtectedCRD).
//
//	Declared kinds (kindGVRs): objects of every kind in spec.kinds, built-in
//	or custom, that carry the deletion-protection label. A built-in kind's
//	webhook is narrowed to the kind's scope (allowed and restricted namespaces,
//	labelSelector), like its admission webhooks.
//
//	Inrun itself (inrunInternalGVRs): Inrun's own control-plane objects,
//	selected by Inrun's own labels.
//
// When to register the webhook:
//
//	Requires a reachable Kubernetes Service. With inrun the operator runs
//	locally — there is no Service. failurePolicy: Fail would block ALL CRD
//	deletions when unreachable. Only register when running inside the cluster.
package blueprint

import (
	"fmt"

	"github.com/intentd/tools/kube"

	"github.com/intentd/inrun/pkg/children"
	"github.com/intentd/inrun/pkg/types"
)

// DeletionProtectionGVRs returns the kinds the deletion-protection webhooks
// intercept on DELETE: the declared kinds (kindGVRs) and Inrun's own
// control-plane kinds (inrunInternalGVRs, marked Internal).
//
// When running outside the cluster (e.g. `inrun`), the webhook cannot be
// reached, so no rules are returned.
func (c *Blueprint) DeletionProtectionGVRs() []GVREntry {
	if !c.IsDeletionProtectionEnabled() {
		return nil
	}
	if !kube.IsRunningInPod() {
		return nil
	}

	return append(c.kindGVRs(), inrunInternalGVRs()...)
}

// inrunInternalGVRs builds the GVREntry list for Inrun's own control-plane
// resources by iterating over the children built-in registry and filtering on
// the InrunInternal flag.
func inrunInternalGVRs() []GVREntry {
	var out []GVREntry
	for _, b := range children.AllBuiltInKindDefs() {
		if !b.InrunInternal {
			continue
		}
		out = append(out, GVREntry{
			Key:        fmt.Sprintf("%s/%s/%s", b.Group, b.Version, b.Plural),
			Group:      b.Group,
			Version:    b.Version,
			Resource:   b.Plural,
			Operations: []string{"DELETE"},
			Internal:   true,
		})
	}
	return out
}

// kindGVRs returns the kinds whose objects are protected: every enabled kind
// in spec.kinds, built-in or custom, unless it sets protectObjects: false, and
// the custom kinds its custom: children create.
//
// A built-in kind carries its scope (allowed and restricted namespaces,
// labelSelector), so its webhook sees only the objects the Blueprint declares.
// Custom kinds carry none: all their objects are the Blueprint's. Either way,
// only objects with the deletion-protection label are protected.
//
// The CRD definitions themselves are protected separately, by name
// (DeletionProtectedCRDNames, which respects protectCRD).
func (c *Blueprint) kindGVRs() []GVREntry {
	seen := make(map[string]bool)
	var gvrList []GVREntry

	// Owner CRDs managed by this Blueprint.
	for _, crd := range c.enabledCRDs {
		if !crd.ShouldProtectCRs() {
			continue
		}
		// A built-in core kind (Secret, Namespace, Service) has the empty group.
		if crd.APITypes.Plural == "" {
			continue
		}
		gvr := crd.GVR()
		key := gvr.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		gvrList = append(gvrList, GVREntry{
			Key:        key,
			Group:      gvr.Group,
			Version:    gvr.Version,
			Resource:   gvr.Resource,
			Operations: []string{"DELETE"},
			Scope:      admissionScope(crd),
		})
	}

	// Custom children declared in onCreate/onReconcile custom blocks.
	// Respects the parent CRD's ShouldProtectCRs() — if the parent opts out,
	// its children are not registered either.
	for _, crd := range c.enabledCRDs {
		if !crd.ShouldProtectCRs() {
			continue
		}
		gvrList = append(gvrList, customChildGVRs(crd, seen)...)
	}

	return gvrList
}

// customChildGVRs derives GVREntries from the custom: blocks of one CRD's
// onCreate and onReconcile, skipping any already in seen.
func customChildGVRs(crd types.CRDEntry, seen map[string]bool) []GVREntry {
	var entries []types.CustomResourceTemplateSource
	if crd.Box().EffectiveOnCreate() != nil {
		entries = append(entries, crd.Box().EffectiveOnCreate().CustomResource...)
	}
	if crd.Box().EffectiveOnReconcile() != nil {
		entries = append(entries, crd.Box().EffectiveOnReconcile().CustomResource...)
	}

	var out []GVREntry
	for _, entry := range entries {
		if entry.APIVersion == "" || entry.Kind == "" {
			continue
		}
		gvr, err := kube.GVRFromFields(entry.APIVersion, entry.Kind, "")
		if err != nil {
			continue
		}
		key := gvr.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, GVREntry{
			Key:        key,
			Group:      gvr.Group,
			Version:    gvr.Version,
			Resource:   gvr.Resource,
			Operations: []string{"DELETE"},
		})
	}
	return out
}

// DeletionProtectedCRDNames returns the set of CRD full names (plural.group)
// managed by this Blueprint that should be protected at the **CRD type level**.
// e.g. {"cronjobs.demo.inrun.dev": {}}
//
// Used by the /deletion-protection handler for name‑based filtering when a DELETE
// request arrives on the CRD endpoint. A CRD not in this set is allowed through
// even though the webhook intercepted it.
//
// Per‑CRD control: a CRD name is included only if:
//   - Global deletion protection is enabled
//   - The CRD is not a built‑in (only custom CRDs can be protected at type level)
//   - CRDEntry.ShouldProtectCRD() returns true
//
// This allows administrators to opt out of CRD type protection for specific CRDs
// via the Blueprint's per‑CRD `deletionProtection.protectCRD: false` override.
//
// When running outside the cluster (e.g. `inrun`), the webhook cannot be
// reached, so no protection is guaranteed.
func (c *Blueprint) DeletionProtectedCRDNames() map[string]struct{} {
	if !c.IsDeletionProtectionEnabled() {
		return nil
	}
	if !kube.IsRunningInPod() {
		return nil
	}
	names := make(map[string]struct{}, c.Len())

	// Owner CRDs managed by this Blueprint.
	for _, crd := range c.enabledCRDs {
		if crd.IsBuiltIn {
			continue
		}
		if !crd.ShouldProtectCRD() {
			continue
		}
		if crd.APITypes.Plural != "" && crd.APITypes.Group != "" {
			names[crd.APITypes.Plural+"."+crd.APITypes.Group] = struct{}{}
		}
	}

	// Custom children declared in onCreate/onReconcile custom blocks.
	// Protecting CR instances without protecting the CRD type is incomplete —
	// deleting the CRD cascades all instances regardless of instance-level protection.
	// Respects the parent CRD's ShouldProtectCRD() — if the parent opts out,
	// its children's CRD types are not protected either.
	for _, crd := range c.enabledCRDs {
		if !crd.ShouldProtectCRD() {
			continue
		}
		var entries []types.CustomResourceTemplateSource
		if crd.Box().EffectiveOnCreate() != nil {
			entries = append(entries, crd.Box().EffectiveOnCreate().CustomResource...)
		}
		if crd.Box().EffectiveOnReconcile() != nil {
			entries = append(entries, crd.Box().EffectiveOnReconcile().CustomResource...)
		}
		for _, entry := range entries {
			if entry.APIVersion == "" || entry.Kind == "" {
				continue
			}
			gvr, err := kube.GVRFromFields(entry.APIVersion, entry.Kind, "")
			if err != nil || gvr.Group == "" {
				continue
			}
			names[gvr.Resource+"."+gvr.Group] = struct{}{}
		}
	}

	return names
}
