package security

// validateDeletionProtection checks per‑CRD deletion protection overrides
// for logical consistency and prints user‑friendly warnings.
//
// Warns when:
//   - protectSchema = false but protectObjects = true for a custom resource (non‑built‑in).
//     This combination is not useful because if the CRD type definition is not protected,
//     it can be deleted, which would remove all instances anyway – making instance
//     protection meaningless.
//
// The check is skipped for built‑in resource types (e.g., ConfigMap, Deployment, Namespace)
// because they are not CRDs and do not have a `customresourcedefinitions` object to protect.
//
// These warnings are non‑fatal – the Blueprint remains valid, but the runtime behaviour
// will ignore protectObjects in such cases (effectively treating it as false).
func (c *checker) validateDeletionProtection() error {
	for name, crd := range c.Blueprint.EnabledCRDs() {
		if !crd.HasDeletionProtectionOverride() {
			continue
		}
		// Skip built‑ins – they have no CRD to protect
		if crd.IsBuiltInType() {
			continue
		}

		protectCRD := crd.ShouldProtectCRD()
		protectCRs := crd.ShouldProtectCRs()

		// protectSchema=false + protectObjects=true is not a useful combination
		if !protectCRD && protectCRs {
			warning := "protectObjects=true is ineffective once the CRD is deleted.\n" +
				"Consider setting protectSchema=true if you intend to protect instances permanently."

			crd.Warnings.AddWarning(warning)
			c.Blueprint.EnabledCRDs()[name] = crd

		}
	}
	return nil
}
