package observe

import "github.com/intentd/inrun/pkg/blueprint/validate/internal/check"

// Shared helpers, under the names the checks use.
var (
	buildFuncMapForValidation = check.FuncMap
	failureMark               = check.FailureMark
	isExpression              = check.IsExpression
	isValidResolverName       = check.IsValidResolverName
)
