package reconcile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/types"
)

// selfKind returns a Deployment kind whose reconcile is edit.
func selfKind(edit func(*types.ReconcileConfig)) map[string]types.CRDEntry {
	r := &types.ReconcileConfig{}
	edit(r)
	return map[string]types.CRDEntry{"web": {
		APITypes:    types.APITypes{Group: "apps", Version: "v1", Kind: "Deployment", Plural: "deployments"},
		OperatorBox: &types.OperatorBoxConfig{Reconcile: r},
	}}
}

func replicas(v any) map[string]any {
	return map[string]any{"spec": map[string]any{"replicas": v}}
}

func TestValidateSelf_Allowed(t *testing.T) {
	e := newBlueprintExec(selfKind(func(r *types.ReconcileConfig) {
		r.OnReconcile = &types.HookTemplates{Self: replicas("{{ if weekend }}0{{ else }}2{{ end }}")}
	}))
	assert.NoError(t, e.validateSelf())
}

func TestValidateSelf_Refused(t *testing.T) {
	cases := map[string]struct {
		edit func(*types.ReconcileConfig)
		want string
	}{
		"onCreate": {
			func(r *types.ReconcileConfig) { r.OnCreate = &types.HookTemplates{Self: replicas(0)} },
			"onCreate.self",
		},
		"onDelete group": {
			func(r *types.ReconcileConfig) {
				r.OnDelete = &types.HookTemplates{Ordered: true, Groups: []types.HookTemplates{{Self: replicas(0)}}}
			},
			"onDelete.self",
		},
		"metadata": {
			func(r *types.ReconcileConfig) {
				r.OnReconcile = &types.HookTemplates{Self: map[string]any{"metadata": map[string]any{}}}
			},
			`"metadata" is not allowed`,
		},
		"status": {
			func(r *types.ReconcileConfig) {
				r.OnReconcile = &types.HookTemplates{Self: map[string]any{"status": map[string]any{}}}
			},
			`"status" is not allowed`,
		},
		"bad template": {
			func(r *types.ReconcileConfig) { r.OnReconcile = &types.HookTemplates{Self: replicas("{{ if }}")} },
			"self.spec.replicas",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := newBlueprintExec(selfKind(tc.edit)).validateSelf()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}
