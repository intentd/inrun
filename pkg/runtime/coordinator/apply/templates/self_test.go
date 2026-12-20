package templates

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/template"
	"github.com/intentd/inrun/pkg/types"
)

func selfBox(t *types.HookTemplates) types.OperatorBoxConfig {
	return types.OperatorBoxConfig{Reconcile: &types.ReconcileConfig{OnReconcile: t}}
}

func TestSelf_ResolvesToNativeTypes(t *testing.T) {
	resolver := template.NewResolverFromMap(map[string]any{
		"metadata": map[string]any{"annotations": map[string]any{"example.io/replicas": "3"}},
	})
	got, err := Self(resolver, selfBox(&types.HookTemplates{Self: map[string]any{
		"spec": map[string]any{
			"replicas": `{{ index .metadata.annotations "example.io/replicas" }}`,
			"paused":   "{{ false }}",
		},
	}}))
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"spec": map[string]any{"replicas": float64(3), "paused": false}}, got)
}

func TestSelf_None(t *testing.T) {
	resolver := template.NewResolverFromMap(map[string]any{})
	got, err := Self(resolver, selfBox(nil))
	require.NoError(t, err)
	assert.Nil(t, got)

	got, err = Self(resolver, selfBox(&types.HookTemplates{}))
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestSelf_GatedByTheBlock(t *testing.T) {
	resolver := template.NewResolverFromMap(map[string]any{})
	got, err := Self(resolver, selfBox(&types.HookTemplates{
		Self: map[string]any{"spec": map[string]any{"replicas": 0}},
		When: types.Conditions{{Field: "{{ false }}", Equals: "true"}},
	}))
	require.NoError(t, err)
	assert.Nil(t, got)
}
