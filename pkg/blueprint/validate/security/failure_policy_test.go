package security

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/blueprint/validate/internal/check"
	"github.com/intentd/inrun/pkg/types"
)

func policyExec(sec types.BlueprintSecurity) *checker {
	bp := blueprint.NewBlueprintForTest(nil)
	bp.Security = sec
	return &checker{check.New(bp, nil)}
}

func TestValidateFailurePolicies(t *testing.T) {
	for _, ok := range []string{"", "Fail", "Ignore"} {
		sec := types.BlueprintSecurity{
			Webhooks:            &types.WebhooksConfig{FailurePolicy: ok},
			DeletionProtection:  &types.DeletionProtectionConfig{FailurePolicy: ok},
			NamespaceProtection: &types.NamespaceProtectionConfig{FailurePolicy: ok},
		}
		assert.NoError(t, policyExec(sec).validateFailurePolicies(), "failurePolicy=%q", ok)
	}

	cases := map[string]types.BlueprintSecurity{
		"security.webhooks.failurePolicy":            {Webhooks: &types.WebhooksConfig{FailurePolicy: "fail"}},
		"security.deletionProtection.failurePolicy":  {DeletionProtection: &types.DeletionProtectionConfig{FailurePolicy: "Failed"}},
		"security.namespaceProtection.failurePolicy": {NamespaceProtection: &types.NamespaceProtectionConfig{FailurePolicy: "ignore"}},
	}
	for field, sec := range cases {
		err := policyExec(sec).validateFailurePolicies()
		assert.ErrorContains(t, err, field+": ")
		assert.ErrorContains(t, err, "use Fail or Ignore")
	}
}
