package security

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/utils/ptr"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/blueprint/validate/internal/check"
	"github.com/intentd/inrun/pkg/types"
)

func protectionExec(entry types.CRDEntry) *checker {
	bp := blueprint.NewBlueprintForTest(map[string]types.CRDEntry{"app": entry})
	return &checker{check.New(bp, nil)}
}

func withProtection(entry types.CRDEntry, dp *types.DeletionProtectionOverride) types.CRDEntry {
	entry.OperatorBox = &types.OperatorBoxConfig{Runtime: &types.RuntimeConfig{DeletionProtection: dp}}
	return entry
}

func TestValidateDeletionProtectionProtectCRD(t *testing.T) {
	builtIn := types.CRDEntry{IsBuiltIn: true, APITypes: types.APITypes{Group: "apps", Version: "v1", Kind: "Deployment", Plural: "deployments"}}
	custom := types.CRDEntry{APITypes: types.APITypes{Group: "demo.inrun.dev", Version: "v1", Kind: "App", Plural: "apps"}}

	err := protectionExec(withProtection(builtIn, &types.DeletionProtectionOverride{ProtectCRD: ptr.To(true)})).validateDeletionProtection()
	assert.ErrorContains(t, err, `kind "app": deletionProtection.protectCRD applies to custom kinds only`)

	assert.NoError(t, protectionExec(withProtection(builtIn, &types.DeletionProtectionOverride{ProtectCRs: ptr.To(true)})).validateDeletionProtection())
	assert.NoError(t, protectionExec(withProtection(custom, &types.DeletionProtectionOverride{ProtectCRD: ptr.To(true)})).validateDeletionProtection())
}
