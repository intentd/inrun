package security

import "fmt"

// validateDeletionProtection checks per‑kind deletion protection overrides.
//
// Fails when protectCRD is set on a built-in kind: a built-in has no CRD, and
// its schema can't be deleted.
//
// Warns when:
//   - protectCRD = false but protectObjects = true for a custom resource (non‑built‑in).
//     This combination is not useful because if the CRD type definition is not protected,
//     it can be deleted, which would remove all instances anyway – making instance
//     protection meaningless.
//
// These warnings are non‑fatal – the Blueprint remains valid, but the runtime behaviour
// will ignore protectObjects in such cases (effectively treating it as false).
func (c *checker) validateDeletionProtection() error {
	for name, crd := range c.Blueprint.EnabledCRDs() {
		if !crd.HasDeletionProtectionOverride() {
			continue
		}
		if crd.IsBuiltInType() {
			if crd.HasProtectCRD() {
				return fmt.Errorf("kind %q: deletionProtection.protectCRD applies to custom kinds only; %s is built in and has no CRD", name, crd.APITypes.Kind)
			}
			continue
		}

		protectCRD := crd.ShouldProtectCRD()
		protectCRs := crd.ShouldProtectCRs()

		// protectCRD=false + protectObjects=true is not a useful combination
		if !protectCRD && protectCRs {
			warning := "protectObjects=true is ineffective once the CRD is deleted.\n" +
				"Consider setting protectCRD=true if you intend to protect instances permanently."

			crd.Warnings.AddWarning(warning)
			c.Blueprint.EnabledCRDs()[name] = crd

		}
	}
	return nil
}
