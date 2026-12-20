// pkg/blueprint/admission_registry.go
package blueprint

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/intentd/inrun/pkg/types"
	"github.com/intentd/tools/kube"
)

// ── AdmissionRegistry interface ───────────────────────────────────────────
//
// The AdmissionRegistry holds the validation and mutation rules for every
// CRD declared in the Blueprint that has such rules. It is built at startup
// from the loaded Blueprint and consulted by the /validate and /mutate
// handlers on every admission request.
//
// Keyed by GVR string (not Kind) to handle the case where the same Kind
// exists in multiple API groups. Format: "group/version/resource"
// For core group: "version/resource" e.g. "v1/pods"

// AdmissionRegistry is the interface used by the health server's admission handlers.
type AdmissionRegistry interface {
	// GetValidationRules returns the validation config for a GVR key.
	// Returns nil when no rules are registered for that resource.
	GetValidationRules(gvrKey string) *types.ValidationConfig

	// GetMutationRules returns the mutation config for a GVR key.
	// Returns nil when no rules are registered for that resource.
	GetMutationRules(gvrKey string) *types.MutationConfig

	// RegisterValidationRules stores validation rules for a GVR key.
	RegisterValidationRules(gvrKey string, cfg *types.ValidationConfig)

	// RegisterMutationRules stores mutation rules for a GVR key.
	RegisterMutationRules(gvrKey string, cfg *types.MutationConfig)

	// ValidationGVRs returns all GVR keys that have validation rules.
	// Used at startup to build the ValidatingWebhookConfiguration rules.
	ValidationGVRs() []GVREntry

	// MutationGVRs returns all GVR keys that have mutation rules.
	// Used at startup to build the MutatingWebhookConfiguration rules.
	MutationGVRs() []GVREntry
}

// GVREntry holds the parsed GVR components for webhook configuration.
// Built from the key during registry population.
type GVREntry struct {
	// Key — the full GVR key string: "group/version/resource" or "version/resource"
	Key string

	// Group — API group. Empty for core group resources.
	Group string

	// Version — API version.
	Version string

	// Resource — plural resource name.
	Resource string

	// Operations — which operations this GVR should be webhoooked for.
	// Comes from AdmissionWebhookConfig.Operations or the default ["CREATE", "UPDATE"]
	Operations []string

	// Scope narrows a built-in kind's webhook to the objects the Blueprint
	// declares; nil for custom kinds, whose objects are all the Blueprint's.
	Scope *AdmissionScope

	// Internal marks one of Inrun's own control-plane kinds in the
	// deletion-protection list: its webhook selects Inrun's own objects only.
	Internal bool
}

// AdmissionScope is the part of a built-in kind the Blueprint owns: objects
// with its labelSelector's labels, in its allowed namespaces and outside its
// restricted ones. The API server sends only those to the gateway; every other
// object of the kind is left alone.
type AdmissionScope struct {
	Labels     map[string]string
	Allowed    []string
	Restricted []string
}

// admissionScope returns entry's scope when it is a built-in kind.
func admissionScope(entry types.CRDEntry) *AdmissionScope {
	if !entry.IsBuiltIn {
		return nil
	}
	return &AdmissionScope{
		Labels:     map[string]string(entry.LabelSelector),
		Allowed:    []string(entry.AllAllowedNamespaces()),
		Restricted: []string(entry.AllRestrictedNamespaces()),
	}
}

// AdmissionScope is the scope of entry's webhooks, as the gateway registers
// them: nil for a custom kind, whose webhooks see every object of it.
func (c *Blueprint) AdmissionScope(entry *types.CRDEntry) *AdmissionScope {
	return admissionScope(*entry)
}

// Admits reports whether a webhook registered with s sees an object with
// labels in namespace (empty for a cluster-scoped object), and why not when
// it doesn't. It decides as the registered selectors do: every label of s,
// and a namespace that is not inrunNamespace, not restricted, and allowed
// when s allows any. A nil s admits every object.
func (s *AdmissionScope) Admits(labels map[string]string, namespace, inrunNamespace string) (bool, string) {
	if s == nil {
		return true, ""
	}
	for _, k := range slices.Sorted(maps.Keys(s.Labels)) {
		if v, ok := labels[k]; !ok || v != s.Labels[k] {
			return false, fmt.Sprintf("not labelled %s=%s", k, s.Labels[k])
		}
	}
	if namespace == "" {
		return true, ""
	}
	switch {
	case namespace == inrunNamespace:
		return false, fmt.Sprintf("in Inrun's namespace %s", namespace)
	case slices.Contains(s.Restricted, namespace):
		return false, fmt.Sprintf("in restricted namespace %s", namespace)
	case len(s.Allowed) > 0 && !slices.Contains(s.Allowed, namespace):
		return false, fmt.Sprintf("namespace %s is not allowed", namespace)
	}
	return true, ""
}

// InMemoryAdmissionRegistry is the concrete implementation used at runtime.
// Safe for concurrent use — the /validate and /mutate handlers read from it
// concurrently; the Blueprint load writes to it once at startup.
type InMemoryAdmissionRegistry struct {
	mu         sync.RWMutex
	validation map[string]*types.ValidationConfig
	mutation   map[string]*types.MutationConfig
	valGVRs    []GVREntry
	mutGVRs    []GVREntry
}

// NewInMemoryAdmissionRegistry returns an initialised registry.
func NewInMemoryAdmissionRegistry() *InMemoryAdmissionRegistry {
	return &InMemoryAdmissionRegistry{
		validation: make(map[string]*types.ValidationConfig),
		mutation:   make(map[string]*types.MutationConfig),
	}
}

func (c *Blueprint) AdmissionRegistry() AdmissionRegistry {
	return c.admissionRegistry
}

func (r *InMemoryAdmissionRegistry) GetValidationRules(gvrKey string) *types.ValidationConfig {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.validation[gvrKey]
}

func (r *InMemoryAdmissionRegistry) GetMutationRules(gvrKey string) *types.MutationConfig {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.mutation[gvrKey]
}

func (r *InMemoryAdmissionRegistry) RegisterValidationRules(gvrKey string, cfg *types.ValidationConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.validation[gvrKey] = cfg
}

func (r *InMemoryAdmissionRegistry) RegisterMutationRules(gvrKey string, cfg *types.MutationConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mutation[gvrKey] = cfg
}

func (r *InMemoryAdmissionRegistry) ValidationGVRs() []GVREntry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]GVREntry, len(r.valGVRs))
	copy(result, r.valGVRs)
	return result
}

func (r *InMemoryAdmissionRegistry) MutationGVRs() []GVREntry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]GVREntry, len(r.mutGVRs))
	copy(result, r.mutGVRs)
	return result
}

// addValidationGVR records a GVREntry for webhook configuration generation.
func (r *InMemoryAdmissionRegistry) addValidationGVR(entry GVREntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.valGVRs = append(r.valGVRs, entry)
}

// addMutationGVR records a GVREntry for webhook configuration generation.
func (r *InMemoryAdmissionRegistry) addMutationGVR(entry GVREntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mutGVRs = append(r.mutGVRs, entry)
}

// AddValidationGVR registers both validation rules and the GVR entry so that
// ValidationGVRs() returns the entry. Used in tests and tooling.
func (r *InMemoryAdmissionRegistry) AddValidationGVR(entry GVREntry, cfg *types.ValidationConfig) {
	r.RegisterValidationRules(entry.Key, cfg)
	r.addValidationGVR(entry)
}

// AddMutationGVR registers both mutation rules and the GVR entry so that
// MutationGVRs() returns the entry. Used in tests and tooling.
func (r *InMemoryAdmissionRegistry) AddMutationGVR(entry GVREntry, cfg *types.MutationConfig) {
	r.RegisterMutationRules(entry.Key, cfg)
	r.addMutationGVR(entry)
}

// ── Registration from Blueprint entries ─────────────────────────────────────

// registerAdmissionRulesFromEntry populates the admission registry from one
// CRD entry. Called during BuildRuntimeBlueprint after all CRD entries
// are loaded and enriched.
//
// Only CRDs with validation or mutation rules declared are registered.
// CRDs with neither are not added to the registry — they will not appear
// in the webhook configurations and no admission calls will be made for them.
func (reg *InMemoryAdmissionRegistry) registerAdmissionRulesFromEntry(entry types.CRDEntry) {
	if entry.APITypes.Plural == "" {
		// Not fully enriched — cannot build a GVR key
		return
	}

	gvrKey := kube.GVRKey(entry.APITypes.Group, entry.APITypes.Version, entry.APITypes.Plural)
	webhooks := entry.EffectiveWebhooks()
	ops := webhooks.EffectiveOperations()

	// Register validation rules if declared and webhook is enabled
	if entry.HasValidationRules() && webhooks.WebhookValidationEnabled() {

		reg.RegisterValidationRules(gvrKey, entry.EffectiveValidation())
		reg.addValidationGVR(GVREntry{
			Key:        gvrKey,
			Group:      entry.APITypes.Group,
			Version:    entry.APITypes.Version,
			Resource:   entry.APITypes.Plural,
			Operations: ops,
			Scope:      admissionScope(entry),
		})
	}

	// Register mutation rules if declared and webhook is enabled
	if entry.HasMutationRules() && webhooks.WebhookMutationEnabled() {

		reg.RegisterMutationRules(gvrKey, entry.EffectiveMutation())
		reg.addMutationGVR(GVREntry{
			Key:        gvrKey,
			Group:      entry.APITypes.Group,
			Version:    entry.APITypes.Version,
			Resource:   entry.APITypes.Plural,
			Operations: ops,
			Scope:      admissionScope(entry),
		})
	}
}

// AdmittedKind is a kind the gateway registers an admission webhook for.
// Scope is set for a built-in kind, whose webhook sees only the objects in
// it.
type AdmittedKind struct {
	APIVersion string
	Kind       string
	Namespaced bool
	Scope      *AdmissionScope
}

// AdmittedKinds are the kinds a create passes through a gateway webhook for,
// keyed "group/Kind": validating or mutating when admission is on, and those
// with namespace rules when namespace protection is.
func (c *Blueprint) AdmittedKinds() map[string]AdmittedKind {
	gvrs := map[string]bool{}
	if c.IsAdmissionEnabled() && c.admissionRegistry != nil {
		for _, g := range append(c.admissionRegistry.ValidationGVRs(), c.admissionRegistry.MutationGVRs()...) {
			gvrs[g.Key] = true
		}
	}
	protected := c.NamespaceProtectionRuleMap()
	kinds := map[string]AdmittedKind{}
	for _, entry := range c.enabledCRDs {
		t := entry.APITypes
		_, guarded := protected[t.Plural+"."+t.Group]
		if !gvrs[kube.GVRKey(t.Group, t.Version, t.Plural)] && !guarded {
			continue
		}
		apiVersion := t.Version
		if t.Group != "" {
			apiVersion = t.Group + "/" + t.Version
		}
		kinds[t.Group+"/"+t.Kind] = AdmittedKind{
			APIVersion: apiVersion,
			Kind:       t.Kind,
			Namespaced: entry.IsNamespaced(),
			Scope:      admissionScope(entry),
		}
	}
	return kinds
}
