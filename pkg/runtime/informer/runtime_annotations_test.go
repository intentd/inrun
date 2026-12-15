package informer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/tools/kubeclient/kubefake/object"
)

func deployment(edit func(*unstructured.Unstructured)) *unstructured.Unstructured {
	u := object.New("apps/v1", "Deployment", "api", object.InNamespace("shop"))
	u.SetGeneration(4)
	u.SetResourceVersion("10")
	u.SetAnnotations(map[string]string{"example.io/owner": "team"})
	_ = unstructured.SetNestedField(u.Object, int64(2), "spec", "replicas")
	if edit != nil {
		edit(u)
	}
	return u
}

func TestOnlyRuntimeAnnotations(t *testing.T) {
	old := deployment(nil)
	cases := map[string]struct {
		edit func(*unstructured.Unstructured)
		want bool
	}{
		"health and metrics written, generation bumped": {func(u *unstructured.Unstructured) {
			u.SetGeneration(5)
			u.SetResourceVersion("11")
			ann := u.GetAnnotations()
			ann[inrunmeta.AnnotationHealth] = `{"healthy":true}`
			ann[inrunmeta.AnnotationCrossMetrics] = `{"queueDepth":3}`
			u.SetAnnotations(ann)
		}, true},
		"status only": {func(u *unstructured.Unstructured) {
			_ = unstructured.SetNestedField(u.Object, int64(2), "status", "readyReplicas")
		}, true},
		"spec changed": {func(u *unstructured.Unstructured) {
			u.SetGeneration(5)
			_ = unstructured.SetNestedField(u.Object, int64(0), "spec", "replicas")
		}, false},
		"another annotation changed": {func(u *unstructured.Unstructured) {
			u.SetGeneration(5)
			u.SetAnnotations(map[string]string{"example.io/owner": "other"})
		}, false},
		"a label changed": {func(u *unstructured.Unstructured) {
			u.SetLabels(map[string]string{"tier": "gold"})
		}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, onlyRuntimeAnnotations(old, deployment(tc.edit)))
		})
	}
}
