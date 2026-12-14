package reconcile

import "github.com/intentd/inrun/pkg/blueprint/validate/internal/check"

// Shared helpers, under the names the checks use.
var (
	buildFuncMapForValidation       = check.FuncMap
	failureMark                     = check.FailureMark
	isExpression                    = check.IsExpression
	isValidK8sName                  = check.IsValidK8sName
	isValidLabelKey                 = check.IsValidLabelKey
	isValidLabelValue               = check.IsValidLabelValue
	parseTimeDuration               = check.ParseTimeDuration
	validatePathFormat              = check.PathFormat
	validateSecretRefWithCRDWarning = check.SecretRefWithCRDWarning
	validateTemplate                = check.Template
	templateSample                  = check.TemplateSample
)
