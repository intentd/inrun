package validate

import (
	"strings"
	"testing"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/config"
	"github.com/stretchr/testify/require"
)

// A value outside its field's set fails validate, named by its path.
func TestExecute_EnumValues(t *testing.T) {
	const head = "apiVersion: inrun.dev/v1\nkind: Blueprint\nmetadata:\n  name: enums\n  version: 0.1.0\n"
	const widget = "spec:\n  kinds:\n    widget:\n      schema: ../crd.yaml\n"
	for name, tc := range map[string]struct{ doc, want string }{
		"watch on": {head + widget + `      operatorBox:
        observe:
          watch:
            - apiVersion: apps/v1
              kind: Deployment
              on: [modified]
`, `"modified" isn't one of: create, update, delete`},
		"emit type": {head + widget + `      operatorBox:
        emit:
          events:
            Bad: {type: Critical, reason: Oops, message: wrong}
`, `"Critical" isn't one of`},
		"events on": {head + widget + `      operatorBox:
        observe:
          events:
            Scaled: {reason: Scaled, on: [modified]}
`, `"modified" isn't one of: create, update, delete`},
		"cross protocol": {head + widget + `      operatorBox:
        observe:
          cross:
            - kind: widget
              as: peer
              selector: {name: other}
              source: {endpoint: "http://peer:8080", protocol: ftp}
`, `"ftp" isn't one of`},
		"remote protocol": {head + widget + `      operatorBox:
        reconcile:
          remote: {endpoint: "http://reconciler:8080", protocol: soap}
`, `"soap" isn't one of: http, grpc`},
		"emit type missing": {head + widget + `      operatorBox:
        emit:
          events:
            Bad: {reason: Oops, message: wrong}
`, "type must not be empty"},
		"crd mode":           {head + strings.Replace(widget, "schema:", "mode: hybrid\n      schema:", 1), `"hybrid" isn't one of: typed, dynamic`},
		"lifecycle maturity": {head + "lifecycle:\n  maturity: gamma\n" + widget, `lifecycle.maturity: "gamma" isn't one of`},
		"admission action": {head + `gateway:
  enabled: true
  standalone: true
spec:
  kinds:
    deployment:
      apiTypes:
        kind: Deployment
      admission:
        validation:
          rules:
            - field: spec.replicas
              max: 3
              message: too many
              action: block
`, `admission.validation.rules[0].action: "block" isn't one of: deny, warn`},
		"failure policy": {head + `gateway:
  enabled: true
  standalone: true
security:
  deletionProtection:
    enabled: true
    failurePolicy: Open
spec:
  kinds:
    namespace:
      apiTypes:
        kind: Namespace
`, `failurePolicy: "Open" isn't one of: Fail, Ignore`},
	} {
		t.Run(name, func(t *testing.T) {
			bp, err := blueprint.ParseBytes([]byte(tc.doc), "../testdata/validate/valid")
			require.NoError(t, err)
			err = Execute(bp, config.NewDefaultConfig())
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.want)
		})
	}
}
