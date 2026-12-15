package types

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every fixed set names a field its struct has, as a string or a list of
// strings, and lists some values.
func TestEnums_FieldsExist(t *testing.T) {
	for typ, fields := range enums {
		v := reflect.New(typ).Elem()
		for _, e := range fields {
			f, ok := fieldByYAML(v, e.field)
			require.True(t, ok, "%s has no field %q", typ, e.field)
			kind := f.Kind()
			if kind == reflect.Slice {
				kind = f.Type().Elem().Kind()
			}
			assert.Equal(t, reflect.String, kind, "%s.%s", typ, e.field)
			assert.NotEmpty(t, e.values, "%s.%s", typ, e.field)
		}
	}
}

func TestCheckEnums_PathOfTheValueOutsideItsSet(t *testing.T) {
	spec := BlueprintSpec{CRDs: map[string]CRDEntry{
		"app": {Admission: &AdmissionConfig{Validation: &ValidationConfig{Rules: ValidationRules{
			{Action: ValidationActionDeny},
			{Action: "denied"},
		}}}},
	}}
	err := CheckEnums(spec, "spec")
	require.Error(t, err)
	assert.Equal(t, `spec.kinds.app.admission.validation.rules[1].action: "denied" isn't one of: deny, warn`, err.Error())
}

func TestCheckEnums_ListItems(t *testing.T) {
	entry := EmitEventEntry{Type: EmitEventTypeNormal, On: []EmitTrigger{EmitTriggerSuccess, "sometimes"}}
	err := CheckEnums(entry, "events[0]")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `events[0].on[1]: "sometimes" isn't one of: always, success, failure`)
}

func TestCheckEnums_EmptyTakesTheDefault(t *testing.T) {
	q := Queue{}
	assert.NoError(t, CheckEnums(&q, "queue"))
	q.QType = "rate-limited"
	assert.EqualError(t, CheckEnums(&q, "queue"), `queue.type: "rate-limited" isn't one of: delayed, ratelimited`)
}

func TestCheckEnums_InlineField(t *testing.T) {
	call := ExternalCallSpec{Name: "x", Protocol: "grpc"}
	assert.EqualError(t, CheckEnums(call, "external[0]"),
		`external[0].protocol: "grpc" isn't one of: http, prometheus, redis, postgres, mongo, kafka`)
}
