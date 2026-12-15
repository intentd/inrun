package validate

import (
	"fmt"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/blueprint/validate/internal/check"
	"github.com/intentd/inrun/pkg/types"
)

// checkEnums refuses a field holding a value outside its fixed set, the same
// sets the schema pins (types.CheckEnums), anywhere in the Blueprint: its
// blocks, and the lifecycle and policy kept beside them.
func checkEnums(bp *blueprint.Blueprint) error {
	roots := []struct {
		path string
		v    any
	}{
		{"", bp},
		{"lifecycle", bp.Lifecycle()},
		{"policy", bp.Policy()},
	}
	for _, r := range roots {
		if err := types.CheckEnums(r.v, r.path); err != nil {
			return fmt.Errorf("%s %w", check.FailureMark(), err)
		}
	}
	return nil
}
