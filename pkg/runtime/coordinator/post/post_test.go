package post

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/intentd/inrun/pkg/types"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/tools/kubeclient/kubefake"
	"github.com/intentd/tools/kubeclient/kubefake/object"
)

func TestSameHealth_IgnoresPerPassFields(t *testing.T) {
	a := `{"healthy":true,"state":"healthy","lastReconcile":"2026-10-12T10:00:00Z","uptime":"5s","totalReconciles":3}`
	b := `{"healthy":true,"state":"healthy","lastReconcile":"2026-10-12T10:00:07Z","uptime":"12s","totalReconciles":4}`
	assert.True(t, sameHealth(a, b), "only per-pass fields moved: no patch")
	c := `{"healthy":false,"state":"degraded","lastReconcile":"2026-10-12T10:00:07Z"}`
	assert.False(t, sameHealth(a, c), "health changed: patch")
	assert.False(t, sameHealth("", a), "first write")
}

func TestKeepTransitionTimes(t *testing.T) {
	obj := object.Empty(object.WithField([]any{
		map[string]any{"type": "Ready", "status": "True", "reason": "ReconcileSucceeded", "message": "", "lastTransitionTime": "2026-10-01T00:00:00Z"},
		map[string]any{"type": "ValidationFailed", "status": "True", "reason": "DenyRuleViolation", "message": "bad", "lastTransitionTime": "2026-10-01T00:00:00Z"},
	}, "status", "conditions"))
	conditions := []interface{}{
		map[string]interface{}{"type": "Ready", "status": "True", "reason": "ReconcileSucceeded", "message": "", "lastTransitionTime": "2026-10-12T10:00:00Z"},
		map[string]interface{}{"type": "ValidationFailed", "status": "False", "reason": "ValidationPassed", "message": "", "lastTransitionTime": "2026-10-12T10:00:00Z"},
		map[string]interface{}{"type": "ValidationWarning", "status": "False", "reason": "NoWarnings", "message": "", "lastTransitionTime": "2026-10-12T10:00:00Z"},
	}
	keepTransitionTimes(obj, conditions)

	at := func(i int) string { return conditions[i].(map[string]interface{})["lastTransitionTime"].(string) }
	assert.Equal(t, "2026-10-01T00:00:00Z", at(0), "unchanged condition keeps its time")
	assert.Equal(t, "2026-10-12T10:00:00Z", at(1), "a status flip moves it")
	assert.Equal(t, "2026-10-12T10:00:00Z", at(2), "a new condition starts now")
}

// The runtime's metrics and health go on a custom kind's objects, never on a
// built-in object someone else made.
func TestInjectRuntimeAnnotations_CustomKindsOnly(t *testing.T) {
	metrics := map[string]interface{}{"queueDepth": 3}
	health := map[string]interface{}{"healthy": true}
	run := func(crd types.CRDEntry, apiVersion, kind string) map[string]string {
		obj := object.New(apiVersion, kind, "a", object.InNamespace("team"))
		kube := kubefake.New(runtime.NewScheme(), obj)
		injectRuntimeAnnotations(context.Background(), obj, Input{CRD: crd, Kube: kube, MetricsMap: metrics, HealthMap: health})
		return obj.GetAnnotations()
	}

	custom := run(types.CRDEntry{APITypes: types.APITypes{Group: "example.io", Version: "v1", Kind: "App"}}, "example.io/v1", "App")
	require.Contains(t, custom, inrunmeta.AnnotationCrossMetrics)

	builtIn := run(types.CRDEntry{IsBuiltIn: true, APITypes: types.APITypes{Group: "apps", Version: "v1", Kind: "Deployment"}}, "apps/v1", "Deployment")
	assert.NotContains(t, builtIn, inrunmeta.AnnotationCrossMetrics)
	assert.NotContains(t, builtIn, inrunmeta.AnnotationHealth)
}
