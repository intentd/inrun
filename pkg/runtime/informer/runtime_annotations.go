package informer

import (
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/intentd/inrun/domain"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
)

// runtimeAnnotations are the annotations the runtime writes after each
// reconcile: a change to them alone is Inrun's own write, not a reason to
// reconcile again.
var runtimeAnnotations = []string{inrunmeta.AnnotationHealth, inrunmeta.AnnotationCrossMetrics}

// onlyRuntimeAnnotations reports whether newObj differs from oldObj only in
// the runtime's annotations, besides the fields every write moves
// (resourceVersion, generation, managedFields) and status. Some kinds bump
// generation on an annotation change (a Deployment does), so the generation
// check alone lets the runtime's own write through.
func onlyRuntimeAnnotations(oldObj, newObj interface{}) bool {
	o, ok := domain.ToUnstructured(oldObj)
	if !ok {
		return false
	}
	n, ok := domain.ToUnstructured(newObj)
	if !ok {
		return false
	}
	return equality.Semantic.DeepEqual(withoutRuntimeWrites(o), withoutRuntimeWrites(n))
}

// withoutRuntimeWrites copies u without the fields onlyRuntimeAnnotations
// ignores.
func withoutRuntimeWrites(u *unstructured.Unstructured) map[string]interface{} {
	c := u.DeepCopy()
	unstructured.RemoveNestedField(c.Object, "status")
	unstructured.RemoveNestedField(c.Object, "metadata", "resourceVersion")
	unstructured.RemoveNestedField(c.Object, "metadata", "generation")
	unstructured.RemoveNestedField(c.Object, "metadata", "managedFields")
	if ann := c.GetAnnotations(); len(ann) > 0 {
		for _, k := range runtimeAnnotations {
			delete(ann, k)
		}
		if len(ann) == 0 {
			ann = nil
		}
		c.SetAnnotations(ann)
	}
	return c.Object
}
