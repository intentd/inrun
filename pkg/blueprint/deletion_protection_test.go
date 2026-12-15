package blueprint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every declared kind is protected, a core built-in (empty group) included:
// a built-in with its scope, a custom kind with none. protectObjects: false
// leaves a kind out.
func TestKindGVRs_DeclaredKinds(t *testing.T) {
	bp, err := ParseBytes([]byte(`apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: protected
security:
  deletionProtection:
    enabled: true
spec:
  kinds:
    secret:
      apiTypes:
        kind: Secret
      labelSelector:
        acme.dev/app: "true"
      operatorBox:
        runtime:
          allowedNamespaces: [team-a]
    deployment:
      apiTypes:
        kind: Deployment
      operatorBox:
        runtime:
          deletionProtection:
            protectObjects: false
    app:
      apiTypes:
        group: demo.inrun.dev
        version: v1
        kind: App
        plural: apps
`), t.TempDir())
	require.NoError(t, err)

	byResource := map[string]GVREntry{}
	for _, gvr := range bp.kindGVRs() {
		byResource[gvr.Resource] = gvr
	}

	secrets, ok := byResource["secrets"]
	require.True(t, ok, "a core built-in kind is protected: %v", byResource)
	assert.Equal(t, "", secrets.Group)
	assert.Equal(t, "v1", secrets.Version)
	assert.Equal(t, []string{"DELETE"}, secrets.Operations)
	assert.False(t, secrets.Internal)
	require.NotNil(t, secrets.Scope)
	assert.Equal(t, map[string]string{"acme.dev/app": "true"}, secrets.Scope.Labels)
	assert.Equal(t, []string{"team-a"}, secrets.Scope.Allowed)

	apps, ok := byResource["apps"]
	require.True(t, ok)
	assert.Equal(t, "demo.inrun.dev", apps.Group)
	assert.Nil(t, apps.Scope, "a custom kind's objects are all the Blueprint's")

	_, ok = byResource["deployments"]
	assert.False(t, ok, "protectObjects: false leaves the kind out")
}

// Inrun's own kinds are marked Internal, so their webhook selects Inrun's
// objects only.
func TestInrunInternalGVRs_Internal(t *testing.T) {
	gvrs := inrunInternalGVRs()
	require.NotEmpty(t, gvrs)
	for _, gvr := range gvrs {
		assert.True(t, gvr.Internal, gvr.Key)
		assert.Nil(t, gvr.Scope, gvr.Key)
	}
}
