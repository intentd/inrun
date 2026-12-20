package types

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/intentd/tools/schemagen"
	"github.com/invopop/jsonschema"
)

// fieldEnum is a field, by its YAML name, whose values are a fixed set.
type fieldEnum struct {
	field  string
	values []string
}

// enums are the Blueprint's fixed sets, per struct: the schema pins each
// (every type here extends its schema with pinEnums) and validate checks each
// (CheckEnums), from the same constants. A field left empty takes its default
// and isn't checked.
var enums = map[reflect.Type][]fieldEnum{
	reflect.TypeFor[ValidationRule](): {
		{"action", values(ValidationActionDeny, ValidationActionWarn)},
	},
	// What validate accepts; grpc, nats and mqtt are reserved.
	reflect.TypeFor[ExternalCallSpec](): {
		{"protocol", values(ProtocolHTTP, ProtocolPrometheus, ProtocolRedis, ProtocolPostgres, ProtocolMongo, ProtocolKafka)},
	},
	reflect.TypeFor[CrossSource](): {
		{"protocol", CrossCRDDeclaration{}.ValidONCOProtocols()},
	},
	reflect.TypeFor[EmitEventEntry](): {
		{"type", ValidEmitEventTypes()},
		{"on", ValidEmitTriggers()},
	},
	reflect.TypeFor[WatchEntry](): {
		{"on", ValidObserveEvents()},
	},
	reflect.TypeFor[EventEntry](): {
		{"on", ValidObserveEvents()},
	},
	reflect.TypeFor[CRDEntry](): {
		{"mode", values(CRDModeTyped, CRDModeDynamic)},
	},
	reflect.TypeFor[Queue](): {
		{"type", values(DelayedQueueType, RateLimitedQueueType)},
	},
	reflect.TypeFor[GateConditions](): {
		{"failPolicy", ValidFailPolicies()},
	},
	reflect.TypeFor[RemoteReconcilerDeclaration](): {
		{"protocol", ValidRemoteReconcileProtocols()},
	},
	reflect.TypeFor[BlueprintLifecycle](): {
		{"maturity", values(MaturityAlpha, MaturityBeta, MaturityStable, MaturityDeprecated)},
	},
	// A policy's floor: deprecated is not a maturity to require.
	reflect.TypeFor[BlueprintLifecyclePolicy](): {
		{"minMaturity", values(MaturityAlpha, MaturityBeta, MaturityStable)},
	},
	reflect.TypeFor[FileSourceAuth](): {
		{"type", []string{"bearer", "github", "basic"}},
	},
	// The API server's failure policies, the only values a webhook takes.
	reflect.TypeFor[WebhooksConfig]():            {{"failurePolicy", failurePolicies}},
	reflect.TypeFor[DeletionProtectionConfig]():  {{"failurePolicy", failurePolicies}},
	reflect.TypeFor[NamespaceProtectionConfig](): {{"failurePolicy", failurePolicies}},
}

var failurePolicies = []string{"Fail", "Ignore"}

func (ValidationRule) JSONSchemaExtend(s *jsonschema.Schema)   { pinEnums[ValidationRule](s) }
func (ExternalCallSpec) JSONSchemaExtend(s *jsonschema.Schema) { pinEnums[ExternalCallSpec](s) }
func (CrossSource) JSONSchemaExtend(s *jsonschema.Schema)      { pinEnums[CrossSource](s) }
func (EmitEventEntry) JSONSchemaExtend(s *jsonschema.Schema)   { pinEnums[EmitEventEntry](s) }
func (WatchEntry) JSONSchemaExtend(s *jsonschema.Schema)       { pinEnums[WatchEntry](s) }
func (EventEntry) JSONSchemaExtend(s *jsonschema.Schema)       { pinEnums[EventEntry](s) }
func (CRDEntry) JSONSchemaExtend(s *jsonschema.Schema)         { pinEnums[CRDEntry](s) }
func (Queue) JSONSchemaExtend(s *jsonschema.Schema)            { pinEnums[Queue](s) }
func (GateConditions) JSONSchemaExtend(s *jsonschema.Schema)   { pinEnums[GateConditions](s) }
func (RemoteReconcilerDeclaration) JSONSchemaExtend(s *jsonschema.Schema) {
	pinEnums[RemoteReconcilerDeclaration](s)
}
func (BlueprintLifecycle) JSONSchemaExtend(s *jsonschema.Schema) { pinEnums[BlueprintLifecycle](s) }
func (BlueprintLifecyclePolicy) JSONSchemaExtend(s *jsonschema.Schema) {
	pinEnums[BlueprintLifecyclePolicy](s)
}
func (FileSourceAuth) JSONSchemaExtend(s *jsonschema.Schema) { pinEnums[FileSourceAuth](s) }
func (WebhooksConfig) JSONSchemaExtend(s *jsonschema.Schema) { pinEnums[WebhooksConfig](s) }
func (DeletionProtectionConfig) JSONSchemaExtend(s *jsonschema.Schema) {
	pinEnums[DeletionProtectionConfig](s)
}
func (NamespaceProtectionConfig) JSONSchemaExtend(s *jsonschema.Schema) {
	pinEnums[NamespaceProtectionConfig](s)
}

// pinEnums pins T's fixed sets in its reflected schema.
func pinEnums[T any](s *jsonschema.Schema) {
	for _, e := range enums[reflect.TypeFor[T]()] {
		pinned := make([]any, len(e.values))
		for i, v := range e.values {
			pinned[i] = v
		}
		schemagen.EnumProperty(s, e.field, pinned...)
	}
}

// CheckEnums walks v, a decoded Blueprint block at path (its YAML path; ""
// for the root), and returns the first field holding a value outside its
// fixed set, named by its YAML path, such as
// spec.kinds.app.admission.validation.rules[0].action.
func CheckEnums(v any, path string) error {
	return checkEnums(reflect.ValueOf(v), path)
}

func checkEnums(v reflect.Value, path string) error {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return checkEnums(v.Elem(), path)
	case reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
		for _, k := range keys {
			if err := checkEnums(v.MapIndex(k), join(path, fmt.Sprint(k))); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return nil
		}
		for i := range v.Len() {
			if err := checkEnums(v.Index(i), fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for _, e := range enums[v.Type()] {
			if err := checkEnum(v, e, path); err != nil {
				return err
			}
		}
		for i := range v.NumField() {
			f := v.Type().Field(i)
			name, inline, ok := yamlName(f)
			if !ok {
				continue
			}
			at := path
			if !inline {
				at = join(path, name)
			}
			if err := checkEnums(v.Field(i), at); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkEnum checks field e of struct v: a string, or a list of strings.
func checkEnum(v reflect.Value, e fieldEnum, path string) error {
	f, ok := fieldByYAML(v, e.field)
	if !ok {
		panic(fmt.Sprintf("types: enum for %s: no field %q", v.Type(), e.field))
	}
	at := join(path, e.field)
	check := func(s, at string) error {
		if s == "" || slices.Contains(e.values, s) {
			return nil
		}
		return fmt.Errorf("%s: %q isn't one of: %s", at, s, strings.Join(e.values, ", "))
	}
	switch f.Kind() {
	case reflect.String:
		return check(f.String(), at)
	case reflect.Slice:
		for i := range f.Len() {
			if err := check(f.Index(i).String(), fmt.Sprintf("%s[%d]", at, i)); err != nil {
				return err
			}
		}
		return nil
	}
	panic(fmt.Sprintf("types: enum for %s.%s: a %s is neither a string nor a list of them", v.Type(), e.field, f.Kind()))
}

// fieldByYAML finds the field of struct v named name in YAML, inline
// structs included.
func fieldByYAML(v reflect.Value, name string) (reflect.Value, bool) {
	for i := range v.NumField() {
		got, inline, ok := yamlName(v.Type().Field(i))
		if !ok {
			continue
		}
		if inline {
			if f, ok := fieldByYAML(reflect.Indirect(v.Field(i)), name); ok {
				return f, true
			}
			continue
		}
		if got == name {
			return v.Field(i), true
		}
	}
	return reflect.Value{}, false
}

// yamlName is f's YAML name, whether it is inlined, and whether YAML reads it
// at all (exported, not tagged "-", a struct when inlined).
func yamlName(f reflect.StructField) (name string, inline, ok bool) {
	if !f.IsExported() {
		return "", false, false
	}
	tag := f.Tag.Get("yaml")
	name, opts, _ := strings.Cut(tag, ",")
	if name == "-" {
		return "", false, false
	}
	if strings.Contains(","+opts+",", ",inline,") || (f.Anonymous && name == "") {
		t := f.Type
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		return "", true, t.Kind() == reflect.Struct
	}
	if name == "" {
		name = strings.ToLower(f.Name)
	}
	return name, false, true
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// values turns a set of constants into strings.
func values[T ~string](vs ...T) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}
