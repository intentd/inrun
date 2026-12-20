package reconcile

import (
	"testing"

	"github.com/intentd/tools/structured"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"github.com/intentd/inrun/pkg/types"
)

// notReconciled returns a kind with operatorBox.reconcile.enabled: false,
// changed by edit.
func notReconciled(edit func(*types.CRDEntry)) types.CRDEntry {
	crd := types.CRDEntry{
		APITypes: types.APITypes{Group: "apps", Version: "v1", Kind: "Deployment", Plural: "deployments"},
		OperatorBox: &types.OperatorBoxConfig{
			Reconcile: &types.ReconcileConfig{Enabled: ptr.To(false)},
		},
	}
	if edit != nil {
		edit(&crd)
	}
	return crd
}

func TestValidateReconcileDisabled_Allowed(t *testing.T) {
	crd := notReconciled(func(c *types.CRDEntry) {
		c.Description = "protected only"
		c.Namespace = "team"
		c.LabelSelector = types.Labels{"app": "web"}
		c.OperatorBox.Runtime = &types.RuntimeConfig{
			DeletionProtection:   &types.DeletionProtectionOverride{ProtectCRs: ptr.To(true)},
			RestrictedNamespaces: types.RestrictedNamespaces{"kube-system"},
		}
		c.Admission = &types.AdmissionConfig{Validation: &types.ValidationConfig{
			External: types.ExternalCallSpecs{{Name: "sign", Fires: &types.FiresConfig{Reconcile: ptr.To(false)}}},
		}}
	})
	e := newBlueprintExec(map[string]types.CRDEntry{"web": crd})
	assert.NoError(t, e.validateReconcileDisabled())
}

func TestValidateReconcileDisabled_RefusedOnKind(t *testing.T) {
	cases := map[string]struct {
		edit  func(*types.CRDEntry)
		field string
	}{
		"reconcile field": {
			func(c *types.CRDEntry) { c.OperatorBox.Reconcile.Workers = 2 },
			"operatorBox.reconcile.workers",
		},
		"observe": {
			func(c *types.CRDEntry) {
				c.OperatorBox.Observe = &types.Observe{Cross: []types.CrossCRDDeclaration{{CRD: "db"}}}
			},
			"operatorBox.observe",
		},
		"preReconcile": {
			func(c *types.CRDEntry) {
				c.OperatorBox.PreReconcile = &types.PreReconcileConfig{Sentinels: []string{"x"}}
			},
			"operatorBox.preReconcile",
		},
		"runtime finalizers": {
			func(c *types.CRDEntry) {
				c.OperatorBox.Runtime = &types.RuntimeConfig{Finalizers: &types.FinalizerConfig{Names: []string{"x"}}}
			},
			"operatorBox.runtime.finalizers",
		},
		"runtime ignoreStatusPatch": {
			func(c *types.CRDEntry) { c.OperatorBox.Runtime = &types.RuntimeConfig{IgnoreStatusPatch: true} },
			"operatorBox.runtime.ignoreStatusPatch",
		},
		"enrichAll": {
			func(c *types.CRDEntry) { c.EnrichAll = true },
			"enrichAll",
		},
		"dependsOn": {
			func(c *types.CRDEntry) { c.DependsOn = structured.DependsOnMap{"db": {}} },
			"dependsOn",
		},
		"crossAccess false": {
			func(c *types.CRDEntry) { c.CrossAccess = ptr.To(false) },
			"crossAccess",
		},
		"labels": {
			func(c *types.CRDEntry) { c.Labels = types.Labels{"a": "b"} },
			"labels",
		},
		"endpoints": {
			func(c *types.CRDEntry) { c.Endpoints.Health = ptr.To(false) },
			"endpoints",
		},
		"serve target operatorBox": {
			func(c *types.CRDEntry) {
				c.Serve = &types.ServeConfig{Target: types.ServeTargetValue{Entries: map[string]*types.ServeTargetConfig{
					"web": {OperatorBox: &types.OperatorBoxConfig{Reconcile: &types.ReconcileConfig{Workers: 1}}},
				}}}
			},
			"serve.target.web.operatorBox",
		},
		"rule fires at reconcile": {
			func(c *types.CRDEntry) {
				c.Admission = &types.AdmissionConfig{Validation: &types.ValidationConfig{
					Rules: types.ValidationRules{{Fires: &types.FiresConfig{Reconcile: ptr.To(true)}}},
				}}
			},
			"admission.validation.rules[0].fires.reconcile: true",
		},
		"external fires at reconcile": {
			func(c *types.CRDEntry) {
				c.Admission = &types.AdmissionConfig{Mutation: &types.MutationConfig{
					External: types.ExternalCallSpecs{{Name: "tag", Fires: &types.FiresConfig{Reconcile: ptr.To(true)}}},
				}}
			},
			"admission.mutation.external[0].fires.reconcile: true",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newBlueprintExec(map[string]types.CRDEntry{"web": notReconciled(tc.edit)})
			err := e.validateReconcileDisabled()
			require.Error(t, err)
			assert.Contains(t, err.Error(), `kind "web": `+tc.field+" needs reconcile")
		})
	}
}

func TestValidateReconcileDisabled_RefusedReferences(t *testing.T) {
	reconciled := func(edit func(*types.CRDEntry)) types.CRDEntry {
		crd := types.CRDEntry{APITypes: types.APITypes{Group: "example.com", Version: "v1", Kind: "App", Plural: "apps"}}
		edit(&crd)
		return crd
	}
	cases := map[string]struct {
		app  types.CRDEntry
		want string
	}{
		"dependsOn": {
			reconciled(func(c *types.CRDEntry) { c.DependsOn = structured.DependsOnMap{"web": {}} }),
			`kind "app": dependsOn: "web" isn't reconciled`,
		},
		"cross by kind": {
			reconciled(func(c *types.CRDEntry) {
				c.OperatorBox = &types.OperatorBoxConfig{Observe: &types.Observe{Cross: []types.CrossCRDDeclaration{{CRD: "web"}}}}
			}),
			`kind "app": operatorBox.observe.cross[0] reads "web", which isn't reconciled`,
		},
		"serve target turns reconcile off": {
			reconciled(func(c *types.CRDEntry) {
				c.Serve = &types.ServeConfig{Target: types.ServeTargetValue{Entries: map[string]*types.ServeTargetConfig{
					"app": {OperatorBox: &types.OperatorBoxConfig{Reconcile: &types.ReconcileConfig{Enabled: ptr.To(false)}}},
				}}}
			}),
			`kind "app": serve.target.app.operatorBox.reconcile.enabled`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newBlueprintExec(map[string]types.CRDEntry{"web": notReconciled(nil), "app": tc.app})
			err := e.validateReconcileDisabled()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestValidateReconcileDisabled_CrossWithSourceNotChecked(t *testing.T) {
	app := types.CRDEntry{
		APITypes: types.APITypes{Group: "example.com", Version: "v1", Kind: "App", Plural: "apps"},
		OperatorBox: &types.OperatorBoxConfig{Observe: &types.Observe{Cross: []types.CrossCRDDeclaration{
			{CRD: "web", Source: &types.CrossSource{}},
		}}},
	}
	e := newBlueprintExec(map[string]types.CRDEntry{"web": notReconciled(nil), "app": app})
	assert.NoError(t, e.validateReconcileDisabled())
}
