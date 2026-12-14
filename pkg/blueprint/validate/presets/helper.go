package presets

import "github.com/intentd/inrun/pkg/blueprint/validate/internal/check"

// Shared helpers, under the names the checks use.
var (
	failureMark      = check.FailureMark
	isExpression     = check.IsExpression
	funcMap          = check.FuncMap
	validateTemplate = check.Template
)
