package apply

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/intentd/inrun/domain"
	"github.com/intentd/tools/kubeclient/kubefake"
	"github.com/intentd/tools/kubeclient/kubefake/object"
)

func TestManagesObject(t *testing.T) {
	u := ownerObj("a", "default")
	assert.False(t, managesObject(u))

	// Status writes under the same manager do not count.
	u.SetManagedFields([]metav1.ManagedFieldsEntry{
		{Manager: FieldManager, Operation: metav1.ManagedFieldsOperationApply, Subresource: "status"},
		{Manager: "kubectl", Operation: metav1.ManagedFieldsOperationApply},
	})
	assert.False(t, managesObject(u))

	u.SetManagedFields(append(u.GetManagedFields(),
		metav1.ManagedFieldsEntry{Manager: FieldManager, Operation: metav1.ManagedFieldsOperationApply}))
	assert.True(t, managesObject(u))
}

func TestSelf_NothingToDo(t *testing.T) {
	// No keys and nothing previously applied: no API call, so a nil client is fine.
	require.NoError(t, Self(context.Background(), nil, ownerObj("a", "default"), domain.Result{}))
}

func TestSelf_RejectsReserved(t *testing.T) {
	err := Self(context.Background(), nil, ownerObj("a", "default"),
		domain.Result{Annotations: map[string]string{"inrun.dev/cleanup-due": "now"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reserved")
}

func TestSelf_RejectsReservedFields(t *testing.T) {
	for _, key := range []string{"apiVersion", "kind", "metadata", "status"} {
		t.Run(key, func(t *testing.T) {
			err := Self(context.Background(), nil, ownerObj("a", "default"),
				domain.Result{Self: map[string]interface{}{key: map[string]interface{}{}}})
			require.Error(t, err)
			assert.Contains(t, err.Error(), "not allowed")
		})
	}
}

func TestSelf_SetsFieldsOnTheObject(t *testing.T) {
	deploy := object.New("apps/v1", "Deployment", "api", object.InNamespace("svc"))
	require.NoError(t, unstructured.SetNestedField(deploy.Object, int64(3), "spec", "replicas"))
	kube := kubefake.New(runtime.NewScheme(), deploy)

	err := Self(context.Background(), kube, deploy, domain.Result{
		Self:        map[string]interface{}{"spec": map[string]interface{}{"replicas": int64(0)}},
		Annotations: map[string]string{"example.io/asleep": "true"},
	})
	require.NoError(t, err)

	got, err := kube.DynamicClient().Resource(schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}).
		Namespace("svc").Get(context.Background(), "api", metav1.GetOptions{})
	require.NoError(t, err)
	replicas, _, _ := unstructured.NestedInt64(got.Object, "spec", "replicas")
	assert.Equal(t, int64(0), replicas)
	assert.Equal(t, "true", got.GetAnnotations()["example.io/asleep"])
}
