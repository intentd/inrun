package blueprint

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Reconciled leaves out a kind with operatorBox.reconcile.enabled: false,
// which gets no reconcile defaults and no finalizers.
func TestReconciled_LeavesOutKindsReconcileIsOffFor(t *testing.T) {
	bp, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: mixed
spec:
  kinds:
    secret:
      apiTypes:
        kind: Secret
      operatorBox:
        reconcile:
          enabled: false
    configmap:
      apiTypes:
        kind: ConfigMap
`), t.TempDir())
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{"secret", "configmap"}, slices.Collect(maps.Keys(bp.Enabled())))
	assert.Equal(t, []string{"configmap"}, slices.Collect(maps.Keys(bp.Reconciled())))

	secret := bp.Enabled()["secret"]
	assert.Nil(t, secret.OperatorBox.Runtime, "no finalizers for a kind that isn't reconciled")
	assert.Zero(t, secret.OperatorBox.Reconcile.Workers, "no reconcile defaults")
}

// A standalone gateway runs no runtime: every kind is turned off.
func TestReconciled_StandaloneTurnsEveryKindOff(t *testing.T) {
	bp, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: gateway-only
gateway:
  enabled: true
  standalone: true
spec:
  kinds:
    secret:
      apiTypes:
        kind: Secret
    deployment:
      apiTypes:
        kind: Deployment
`), t.TempDir())
	require.NoError(t, err)

	assert.Empty(t, bp.Reconciled())
	for name, crd := range bp.Enabled() {
		assert.False(t, crd.IsReconciled(), name)
	}
}

// A standalone gateway refuses a kind that asks for reconcile.
func TestReconciled_StandaloneRefusesReconcileOn(t *testing.T) {
	_, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: gateway-only
gateway:
  enabled: true
  standalone: true
spec:
  kinds:
    secret:
      apiTypes:
        kind: Secret
      operatorBox:
        reconcile:
          enabled: true
`), t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), `kind "secret": operatorBox.reconcile.enabled: true needs a runtime, and gateway.standalone: true runs none`)
}
