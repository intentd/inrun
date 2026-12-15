package validate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/config"
	"github.com/intentd/inrun/pkg/types"
)

func TestApplyDefaults_ModeFromLocation(t *testing.T) {
	bp := blueprint.NewBlueprintForTest(map[string]types.CRDEntry{
		"typed":   {APITypes: types.APITypes{Kind: "Typed", Location: "github.com/test/apis/v1"}},
		"dynamic": {APITypes: types.APITypes{Kind: "Dynamic"}},
	})
	require.NoError(t, applyDefaults(bp))
	assert.Equal(t, types.CRDModeTyped, bp.EnabledCRDs()["typed"].Mode)
	assert.Equal(t, types.CRDModeDynamic, bp.EnabledCRDs()["dynamic"].Mode)
}

func TestApplyDefaults_DropAlwaysOnAtThreshold(t *testing.T) {
	no := false
	bp := blueprint.NewBlueprintForTest(map[string]types.CRDEntry{
		"app": {OperatorBox: &types.OperatorBoxConfig{Reconcile: &types.ReconcileConfig{Queue: types.Queue{
			MaxDepth: 100,
			Cfg: &types.QueueBehaviour{
				OnThreshold: &types.QueueBehaviourSetting{Drop: &no, Value: 5},
			},
		}}}},
	})
	require.NoError(t, applyDefaults(bp))
	entry := bp.EnabledCRDs()["app"]
	assert.True(t, *entry.QueueConfig().Behaviour().OnThreshold.Drop)
}

// A kind that isn't reconciled gets its mode and none of the runtime's
// defaults: a Namespace has no observedGeneration, but nothing reconciles it.
func TestApplyDefaults_NotReconciledGetsNoRuntimeDefaults(t *testing.T) {
	off := false
	bp := blueprint.NewBlueprintForTest(map[string]types.CRDEntry{
		"namespace": {
			APITypes:    types.APITypes{Kind: "Namespace"},
			OperatorBox: &types.OperatorBoxConfig{Reconcile: &types.ReconcileConfig{Enabled: &off}},
		},
		"reconciled": {APITypes: types.APITypes{Kind: "Namespace"}},
	})
	require.NoError(t, applyDefaults(bp))

	ns := bp.EnabledCRDs()["namespace"]
	assert.Equal(t, types.CRDModeDynamic, ns.Mode)
	assert.Nil(t, ns.OperatorBox.Runtime)

	reconciled := bp.EnabledCRDs()["reconciled"]
	require.NotNil(t, reconciled.OperatorBox.Runtime)
	assert.True(t, reconciled.OperatorBox.Runtime.IgnoreObservedGeneration)
}

// A bundle's Blueprint is serialized after validate filled in defaults, and
// validated again where it runs: a standalone gateway's built-in kinds must
// still pass.
func TestApplyDefaults_SerializedStandaloneValidatesAgain(t *testing.T) {
	src := []byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: gateway-only
gateway:
  enabled: true
  standalone: true
security:
  deletionProtection:
    enabled: true
spec:
  kinds:
    namespace:
      apiTypes:
        kind: Namespace
    deployment:
      apiTypes:
        kind: Deployment
      operatorBox:
        runtime:
          allowedNamespaces: [team-a]
`)
	bp, err := blueprint.ParseBytes(src, t.TempDir())
	require.NoError(t, err)
	require.NoError(t, Execute(bp, config.NewDefaultConfig()))

	expanded, err := bp.SerializeExpanded()
	require.NoError(t, err)

	again, err := blueprint.ParseBytes(expanded, t.TempDir())
	require.NoError(t, err)
	require.NoError(t, Execute(again, config.NewDefaultConfig()))
}

// A built-in kind's status is its controller's: Inrun writes none to it,
// whether or not the kind has a status subresource. A custom kind keeps its.
func TestApplyDefaults_BuiltInStatusIsNotPatched(t *testing.T) {
	bp := blueprint.NewBlueprintForTest(map[string]types.CRDEntry{
		"deployment": {APITypes: types.APITypes{Group: "apps", Version: "v1", Kind: "Deployment"}, IsBuiltIn: true},
		"app":        {APITypes: types.APITypes{Group: "example.io", Version: "v1", Kind: "App"}},
	})
	require.NoError(t, applyDefaults(bp))

	deploy := bp.EnabledCRDs()["deployment"]
	require.NotNil(t, deploy.OperatorBox)
	assert.True(t, deploy.SkipStatusSubresource())
	app := bp.EnabledCRDs()["app"]
	assert.False(t, app.SkipStatusSubresource())
}
