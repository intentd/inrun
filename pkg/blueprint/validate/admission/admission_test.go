package admission

import (
	"strings"
	"testing"

	"k8s.io/utils/ptr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/types"
	"github.com/intentd/tools/condition"
)

// blueprintWithServe is a checker over one CRD with serve set.
func blueprintWithServe(serve *types.ServeConfig) *checker {
	return newBlueprintExec(map[string]types.CRDEntry{
		"myresource": {Serve: serve},
	})
}

func blueprintWithValidationRule(crdName string, rules ...types.ValidationRule) *checker {
	return newBlueprintExec(map[string]types.CRDEntry{
		crdName: {
			Name:      crdName,
			Admission: &types.AdmissionConfig{Validation: &types.ValidationConfig{Rules: rules}},
		},
	})
}

func blueprintWithMutationRule(crdName string, rules ...types.MutationRule) *checker {
	return newBlueprintExec(map[string]types.CRDEntry{
		crdName: {
			Name:      crdName,
			Admission: &types.AdmissionConfig{Mutation: &types.MutationConfig{Rules: rules}},
		},
	})
}

func TestValidateAdmissionComparisons_NoCRDs(t *testing.T) {
	e := newBlueprintExec(map[string]types.CRDEntry{})
	assert.NoError(t, e.validateAdmissionComparisons())
}

func TestValidateAdmissionComparisons_OneComparison(t *testing.T) {
	e := blueprintWithValidationRule("app", types.ValidationRule{
		Field: "spec.replicas", Message: "too many replicas",
		When: types.Conditions{{Condition: condition.Condition{Field: "spec.tier", Compare: condition.Compare{TypeOf: "string"}}}}, Compare: condition.Compare{Max: "10"},
	})
	assert.NoError(t, e.validateAdmissionComparisons())
}

func TestValidateAdmissionComparisons_TwoOnARule(t *testing.T) {
	e := blueprintWithValidationRule("app", types.ValidationRule{
		Field: "spec.replicas", Message: "out of range", Compare: condition.Compare{Min: "1", Max: "10"},
	})
	err := e.validateAdmissionComparisons()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "declares min and max")
	assert.Contains(t, err.Error(), "spec.replicas")
}

func TestValidateAdmissionComparisons_TwoOnACondition(t *testing.T) {
	e := blueprintWithValidationRule("app", types.ValidationRule{
		Field: "spec.replicas", Message: "msg",
		Or: types.Conditions{{Condition: condition.Condition{Field: "spec.tier", Compare: condition.Compare{Equals: "gold", Exists: ptr.To(true)}}}}, Compare: condition.Compare{Prefix: "x"},
	})
	err := e.validateAdmissionComparisons()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "declares exists and equals")
}

func TestValidateAdmissionComparisons_MutationWhen(t *testing.T) {
	e := blueprintWithMutationRule("app", types.MutationRule{
		Field:   "spec.tier",
		Default: "standard",
		When:    types.Conditions{{Condition: condition.Condition{Field: "spec.env", Compare: condition.Compare{TypeOf: "list"}}}},
	})
	err := e.validateAdmissionComparisons()
	require.Error(t, err)
	assert.Contains(t, err.Error(), `typeOf "list" is not a type`)
}

func TestValidateValidationRules_NoComparisonListsThem(t *testing.T) {
	e := blueprintWithValidationRule("app", types.ValidationRule{Field: "spec.image", Message: "m"})
	err := e.validateValidationRules()
	require.Error(t, err)
	for _, name := range condition.ComparisonNames() {
		assert.Contains(t, err.Error(), name)
	}
}

func blueprintWithServeValidationRule(crdName string, srv *types.ServeConfig, rules ...types.ValidationRule) *checker {
	return newBlueprintExec(map[string]types.CRDEntry{
		crdName: {
			Name:      crdName,
			Serve:     srv,
			Admission: &types.AdmissionConfig{Validation: &types.ValidationConfig{Rules: rules}},
		},
	})
}

func TestValidateValidationRuleLinks_NoLink(t *testing.T) {
	e := blueprintWithValidationRule("app", types.ValidationRule{
		Field: "spec.image", Message: "must be from myorg", Compare: condition.Compare{Prefix: "myorg/"},
	})
	assert.NoError(t, e.validateValidationRuleLinks())
}

func TestValidateValidationRuleLinks_MatchesAdditionalLabelField(t *testing.T) {
	serve := &types.ServeConfig{
		Enabled: true,
		Labels:  map[string]types.ServeFieldConfig{"team": {Label: "Team"}},
	}
	e := blueprintWithServeValidationRule("app", serve, types.ValidationRule{
		Field: `{{ isDNS1123Subdomain team }}`, Link: "team", Message: "must be a valid subdomain", Compare: condition.Compare{Equals: "true"},
	})
	assert.NoError(t, e.validateValidationRuleLinks())
}

func TestValidateValidationRuleLinks_MatchesAdditionalAnnotationField(t *testing.T) {
	serve := &types.ServeConfig{
		Enabled:     true,
		Annotations: map[string]types.ServeFieldConfig{"platform.myorg.io/jira-ticket": {Label: "Jira Ticket"}},
	}
	e := blueprintWithServeValidationRule("app", serve, types.ValidationRule{
		Field: `{{ getAnnotation . "platform.myorg.io/jira-ticket" }}`, Link: "platform.myorg.io/jira-ticket", Message: "must be set",
	})
	assert.NoError(t, e.validateValidationRuleLinks())
}

func TestValidateValidationRuleLinks_SpecFieldWithWrappingExpression(t *testing.T) {
	// link: pointing at a spec field is valid when Field wraps it in
	// something other than the plain "spec.<name>" path — e.g. a format
	// check built on a KEL function.
	serve := &types.ServeConfig{
		Enabled: true, Fields: map[string]types.ServeFieldConfig{
			"repoURL": {Label: "Repository URL"},
		}}
	e := blueprintWithServeValidationRule("app", serve, types.ValidationRule{
		Field: `{{ isValidGitRepository .spec.repoURL }}`, Link: "repoURL", Message: "must be a valid git repository", Compare: condition.Compare{Equals: "true"},
	})
	assert.NoError(t, e.validateValidationRuleLinks())
}

func TestValidateValidationRuleLinks_RedundantSpecFieldLink(t *testing.T) {
	serve := &types.ServeConfig{
		Enabled: true,
		Fields: map[string]types.ServeFieldConfig{
			"team": {Label: "Team"},
		}}
	e := blueprintWithServeValidationRule("app", serve, types.ValidationRule{
		Field: "spec.team", Link: "team", Message: "team is required", Compare: condition.Compare{Exists: ptr.To(true)},
	})
	err := e.validateValidationRuleLinks()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "redundant")
	assert.Contains(t, err.Error(), "team")
}

// A link that names no serve key is a display name: the violation reports it.
func TestValidateValidationRuleLinks_DisplayNameWithServe(t *testing.T) {
	serve := &types.ServeConfig{
		Enabled: true,
		Labels:  map[string]types.ServeFieldConfig{"team": {Label: "Team"}},
	}
	e := blueprintWithServeValidationRule("app", serve, types.ValidationRule{
		Field: `{{ imagesOutsideRegistry . "registry.example.com/" }}`, Link: "spec.template.spec.containers", Message: "must be ours", Compare: condition.Compare{Equals: "[]"},
	})
	assert.NoError(t, e.validateValidationRuleLinks())
}

// A Blueprint that only gates a kind has no serve block; its rules can still
// say what they are about.
func TestValidateValidationRuleLinks_NoServeConfig(t *testing.T) {
	e := blueprintWithServeValidationRule("app", nil, types.ValidationRule{
		Field: `{{ unpinnedImages . }}`, Link: "spec.template.spec.containers", Message: "must be pinned", Compare: condition.Compare{Equals: "[]"},
	})
	assert.NoError(t, e.validateValidationRuleLinks())
}

// Mutation Rules
func TestValidateMutationRules_FieldDefault(t *testing.T) {
	e := blueprintWithMutationRule("app", types.MutationRule{
		Field:   "metadata.name",
		Default: "my-app",
	})
	err := e.validateMutationRules()
	assert.NoError(t, err)
}

func TestValidateMutationRules_FieldOverride(t *testing.T) {
	e := blueprintWithMutationRule("app", types.MutationRule{
		Field:    "metadata.name",
		Override: "my-app",
	})
	err := e.validateMutationRules()
	assert.NoError(t, err)
}

func TestValidateMutationRules_FieldEmpty(t *testing.T) {
	e := blueprintWithMutationRule("app", types.MutationRule{
		Default:   3,
		ValueType: "int",
	})
	err := e.validateMutationRules()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "field is required")
}

func TestValidateMutationRules_DefaultAndOverride(t *testing.T) {
	e := blueprintWithMutationRule("app", types.MutationRule{
		Field:     "spec.deploy.replicas",
		Default:   3,
		Override:  6,
		ValueType: "int",
	})

	err := e.validateMutationRules()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	crd := e.Blueprint.EnabledCRDs()["app"]
	if !crd.Warnings.HasWarnings() {
		t.Fatal("expected warning for default and override definition")
	}

	assert.NoError(t, err)

	containsWarn := crd.Warnings.Contains("mutation.rules[0] has both default and override defined")
	if !containsWarn {
		t.Fatalf("expected true: got %v - %q", containsWarn, strings.Join(crd.Warnings, ", "))
	}
}

// With Serve Synthesis
func TestValidateMutationRules_ServeFieldEmpty(t *testing.T) {
	e := blueprintWithMutationRule("app", types.MutationRule{
		Default:   3,
		ValueType: "int",
	})
	err := e.validateMutationRules()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "field is required")
}

func TestValidateMutationRules_ServeFieldOverride(t *testing.T) {
	e := blueprintWithServe(&types.ServeConfig{
		Enabled: true,
		Fields: map[string]types.ServeFieldConfig{
			"image": {
				Label:    "Image",
				Override: "my-app/v1",
			},
		},
	})
	err := e.validateMutationRules()
	assert.NoError(t, err)
}

func TestValidateMutationRules_ServeFieldDefault(t *testing.T) {
	e := blueprintWithServe(&types.ServeConfig{
		Enabled: true,
		Fields: map[string]types.ServeFieldConfig{
			"image": {
				Label:   "Image",
				Default: "my-app/v1",
			},
		},
	})

	err := e.validateMutationRules()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "'default' is not allowed for serve.fields.image")
}

func TestValidateMutationRules_ServeLabelDefaultAndOverride(t *testing.T) {
	e := blueprintWithServe(&types.ServeConfig{
		Enabled: true,
		Labels: map[string]types.ServeFieldConfig{
			"image": {
				Label:    "Image",
				Default:  "my-app/v1",
				Override: "my-app/v2",
			},
		},
	})

	err := e.validateMutationRules()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	crd := e.Blueprint.EnabledCRDs()["myresource"]
	if !crd.Warnings.HasWarnings() {
		t.Fatal("expected warning for default and override definition")
	}

	assert.NoError(t, err)

	containsWarn := crd.Warnings.Contains("serve.labels.image has both default and override defined")
	if !containsWarn {
		t.Fatalf("expected true: got %v - %q", containsWarn, strings.Join(crd.Warnings, ", "))
	}
}

func TestValidateMutationRules_ServeAnnotationDefaultAndOverride(t *testing.T) {
	e := blueprintWithServe(&types.ServeConfig{
		Enabled: true,
		Annotations: map[string]types.ServeFieldConfig{
			"image": {
				Label:    "Image",
				Default:  "my-app/v1",
				Override: "my-app/v2",
			},
		},
	})

	err := e.validateMutationRules()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	crd := e.Blueprint.EnabledCRDs()["myresource"]
	if !crd.Warnings.HasWarnings() {
		t.Fatal("expected warning for default and override definition")
	}

	assert.NoError(t, err)

	containsWarn := crd.Warnings.Contains("serve.annotations.image has both default and override defined")
	if !containsWarn {
		t.Fatalf("expected true: got %v - %q", containsWarn, strings.Join(crd.Warnings, ", "))
	}
}

// A rule that can never read what it means fails validate, not every object.
func TestValidateRuleFields_Validation(t *testing.T) {
	cases := map[string]struct {
		rule types.ValidationRule
		says string
	}{
		"template, unknown function": {types.ValidationRule{Field: `{{ unpinnedImagez . }}`}, `function "unpinnedImagez" not defined`},
		"CEL, unknown function":      {types.ValidationRule{Field: `${ unpinnedImagez(object) }`}, `undeclared reference to 'unpinnedImagez'`},
		"metadata path typo":         {types.ValidationRule{Field: "metadata.labelz.team"}, `no field "labelz"`},
		"message, unknown function":  {types.ValidationRule{Field: "spec.image", Message: `{{ nope . }}`}, `function "nope" not defined`},
		"condition field":            {types.ValidationRule{Field: "spec.image", When: types.Conditions{{Condition: condition.Condition{Field: `{{ nope . }}`}}}}, `function "nope" not defined`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tc.rule.Compare = condition.Compare{Equals: "x"}
			err := blueprintWithServeValidationRule("app", nil, tc.rule).validateRuleFields()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.says)
		})
	}

	for _, field := range []string{"spec.image", "metadata.labels.team", `{{ unpinnedImages . }}`, `${ unpinnedImages(object) }`, "inputs.region"} {
		rule := types.ValidationRule{Field: field, Compare: condition.Compare{Equals: "x"}}
		assert.NoError(t, blueprintWithServeValidationRule("app", nil, rule).validateRuleFields(), field)
	}
}

func TestValidateRuleFields_Mutation(t *testing.T) {
	mutate := func(rule types.MutationRule) *checker {
		return newBlueprintExec(map[string]types.CRDEntry{"app": {
			Name:      "app",
			Admission: &types.AdmissionConfig{Mutation: &types.MutationConfig{Rules: []types.MutationRule{rule}}},
		}})
	}
	for name, tc := range map[string]struct {
		rule types.MutationRule
		says string
	}{
		"metadata path typo":         {types.MutationRule{Field: "metadata.labelz.team", Default: "web"}, `no field "labelz"`},
		"override, unknown function": {types.MutationRule{Field: "spec.image", Override: `{{ nope . }}`}, `function "nope" not defined`},
		"default, unknown function":  {types.MutationRule{Field: "spec.image", Default: `${ nope(object) }`}, `undeclared reference to 'nope'`},
	} {
		t.Run(name, func(t *testing.T) {
			err := mutate(tc.rule).validateRuleFields()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.says)
		})
	}
	assert.NoError(t, mutate(types.MutationRule{Field: "metadata.labels.team", Default: 3}).validateRuleFields())
	assert.NoError(t, mutate(types.MutationRule{Field: "spec.image", Override: `myorg/{{ .metadata.name }}:latest`}).validateRuleFields())
}
