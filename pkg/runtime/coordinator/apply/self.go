package apply

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/intentd/inrun/domain"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/tools/kubeclient"
)

// Self sets what a Result asks of the object itself (its labels, annotations
// and Self fields) in one server-side apply under FieldManager. The full set
// is applied every time, so a key dropped from the Result is released and
// fields owned by anyone else are left alone.
//
// Nothing is sent when the Result sets none and the field manager owns
// nothing on the object yet, so objects whose reconciler never uses this cost
// no extra call.
func Self(ctx context.Context, kube kubeclient.Interface, obj domain.Object, r domain.Result) error {
	if len(r.Labels) == 0 && len(r.Annotations) == 0 && len(r.Self) == 0 && !managesObject(obj) {
		return nil
	}
	if err := inrunmeta.CheckReserved("labels", r.Labels); err != nil {
		return err
	}
	if err := inrunmeta.CheckReserved("annotations", r.Annotations); err != nil {
		return err
	}
	if err := domain.CheckSelf(r.Self); err != nil {
		return err
	}

	gvk := obj.GetObjectKind().GroupVersionKind()
	if gvk.Empty() {
		return fmt.Errorf("object %s/%s has no apiVersion/kind", obj.GetNamespace(), obj.GetName())
	}

	u := &unstructured.Unstructured{Object: runtime.DeepCopyJSON(r.Self)}
	if u.Object == nil {
		u.Object = map[string]interface{}{}
	}
	u.SetGroupVersionKind(gvk)
	u.SetName(obj.GetName())
	u.SetNamespace(obj.GetNamespace())
	if len(r.Labels) > 0 {
		u.SetLabels(r.Labels)
	}
	if len(r.Annotations) > 0 {
		u.SetAnnotations(r.Annotations)
	}

	res, err := kubeclient.ResourceFor(kube, u)
	if err != nil {
		return fmt.Errorf("resolve resource: %w", err)
	}
	// The reconciler's value wins over another manager's for the same field.
	if _, err := res.Apply(ctx, u.GetName(), u, metav1.ApplyOptions{
		FieldManager: FieldManager,
		Force:        true,
	}); err != nil {
		return fmt.Errorf("apply to the object itself: %w", err)
	}
	return nil
}

// managesObject reports whether FieldManager owns any field on the object
// itself, so a Result that drops all its keys still clears them.
func managesObject(obj domain.Object) bool {
	for _, mf := range obj.GetManagedFields() {
		if mf.Manager == FieldManager && mf.Operation == metav1.ManagedFieldsOperationApply && mf.Subresource == "" {
			return true
		}
	}
	return false
}
