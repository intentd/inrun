package maintain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/template"
	"github.com/intentd/inrun/pkg/types"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/tools/kubeclient/kubefake"
	"github.com/intentd/tools/kubeclient/kubefake/object"
)

// labelled runs applyLabels on obj for crd, with deletion protection on, and
// returns the labels it left.
func labelled(t *testing.T, crd types.CRDEntry, obj *unstructured.Unstructured) map[string]string {
	t.Helper()
	bp := blueprint.NewBlueprintForTest(map[string]types.CRDEntry{crd.Name: crd})
	bp.Security.DeletionProtection = &types.DeletionProtectionConfig{Enabled: ptr.To(true)}
	in := Input{CRD: crd, Blueprint: bp, Kube: kubefake.New(runtime.NewScheme(), obj)}
	require.NoError(t, applyLabels(context.Background(), in, obj, template.NewResolverFromMap(obj.Object)))
	return obj.GetLabels()
}

func TestApplyLabels_CustomKindIsProtected(t *testing.T) {
	crd := types.CRDEntry{Name: "app", APITypes: types.APITypes{Group: "example.io", Version: "v1", Kind: "App"},
		OperatorBox: &types.OperatorBoxConfig{}}
	got := labelled(t, crd, object.New("example.io/v1", "App", "a", object.InNamespace("team")))
	assert.Equal(t, inrunmeta.DeletionProtectionValue, got[inrunmeta.DeletionProtectionLabel])
}

// A built-in object's protection is its owner's label: not added, not removed.
func TestApplyLabels_BuiltInProtectionIsTheOwners(t *testing.T) {
	crd := types.CRDEntry{Name: "deployment", IsBuiltIn: true,
		APITypes: types.APITypes{Group: "apps", Version: "v1", Kind: "Deployment"}}

	unlabelled := object.New("apps/v1", "Deployment", "a", object.InNamespace("team"))
	got := labelled(t, crd, unlabelled)
	assert.NotContains(t, got, inrunmeta.DeletionProtectionLabel)
	assert.NotContains(t, got, inrunmeta.StrictModeExemptKey)

	protected := object.New("apps/v1", "Deployment", "b", object.InNamespace("team"),
		object.WithLabels(map[string]string{inrunmeta.DeletionProtectionLabel: inrunmeta.DeletionProtectionValue}))
	crd.OperatorBox = &types.OperatorBoxConfig{Runtime: &types.RuntimeConfig{
		DeletionProtection: &types.DeletionProtectionOverride{ProtectCRs: ptr.To(false)},
	}}
	got = labelled(t, crd, protected)
	assert.Equal(t, inrunmeta.DeletionProtectionValue, got[inrunmeta.DeletionProtectionLabel])
}
