package protection

import (
	"fmt"
	"net/http"

	"github.com/intentd/inrun/pkg/gateway/webhook/admission"
	"github.com/intentd/inrun/pkg/gateway/webhook/registration"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/inrun/pkg/util/inrunmetrics"
	"github.com/intentd/tools/kube"
	"github.com/intentd/tools/logger"
)

// Deletion serves /deletion-protection: it blocks DELETE on the protected
// CRDs, on Inrun's own resources (deployment, service, ingress, webhook
// configurations) and on the labelled objects of the declared kinds. With
// failurePolicy Fail, DELETE is also blocked while the gateway is unreachable.
// To decommission, set security.deletionProtection.enabled: false, redeploy,
// then delete.
func (h *Handler) Deletion(w http.ResponseWriter, r *http.Request) {
	rv := admission.Decode(w, r, deletionProtection)
	if rv == nil {
		return
	}

	req := rv.Request

	if req.Operation != "DELETE" {
		admission.Allow(w, rv)
		return
	}

	// Self-protection: block deletion of the deletion-protection webhook itself.
	if req.Kind.Kind == "ValidatingWebhookConfiguration" &&
		req.Name == registration.DeletionProtectionConfigName {

		logger.Info().
			Str("webhook", req.Name).
			Str("uid", req.UID).
			Msgf("%s: blocking deletion of the deletion-protection webhook", deletionProtection)

		inrunmetrics.RecordDeletionProtectionBlocked(registration.DeletionProtectionConfigName)
		h.infraStats.RecordBlocked() // infra event — not attributable to a specific CRD

		admission.Deny(w, rv, fmt.Sprintf(
			"\n\n[Inrun Security] The deletion-protection webhook \"%s\" is itself protected.\n\n"+
				"To disable deletion protection entirely:\n"+
				"- Set security.deletionProtection.enabled: false in the Blueprint\n"+
				"- Redeploy Inrun Gateway, then delete the webhook.\n\n",
			registration.DeletionProtectionConfigName,
		))
		return
	}

	isCRD := req.Resource.Group == "apiextensions.k8s.io" &&
		req.Resource.Resource == "customresourcedefinitions"

	if isCRD {
		// req.Name is the full CRD name ("plural.group", e.g. "websites.demo.io").
		// Look up the per-CRD stats instance via the reverse-lookup table.
		crdStats := h.deletionStats.For(h.crdGVRKeys[req.Name])
		if h.isProtectedCRD(req.Name) {
			logger.Info().
				Str("crd", req.Name).
				Str("uid", req.UID).
				Msgf("%s: blocking CRD deletion", deletionProtection)

			inrunmetrics.RecordDeletionProtectionBlocked(req.Name)
			crdStats.RecordBlocked()

			admission.Deny(w, rv, fmt.Sprintf(
				"\n\n[Inrun Security] CRD %q is protected from deletion.\n\n"+
					"To delete it:\n"+
					"- Set security.deletionProtection.enabled: false in the Blueprint\n"+
					"- Redeploy Inrun Gateway, then delete the CRD.\n\n",
				req.Name,
			))
			return
		}
		crdStats.RecordAllowed()
		admission.Allow(w, rv)
		return
	}

	// Any other object reaching this handler carries the deletion-protection
	// label and is one of Inrun's own, an object of a declared kind, or a
	// declared kind's custom child: the webhooks' selectors decide that, so it
	// is always refused.
	kind := req.Kind.Kind
	var header string
	if req.Namespace == "" || kind == "Namespace" {
		header = fmt.Sprintf("The %s %q is protected from deletion.", kind, req.Name)
	} else {
		header = fmt.Sprintf("The %s %q in namespace %q is protected from deletion.", kind, req.Name, req.Namespace)
	}

	labels := extractLabels(req.OldObject)
	if inrunmeta.IsInrunResource(labels) {
		logger.Info().
			Str("resource", req.Resource.Resource).
			Str("name", req.Name).
			Str("namespace", req.Namespace).
			Str("uid", req.UID).
			Msgf("%s: blocking Inrun resource deletion", deletionProtection)

		inrunmetrics.RecordDeletionProtectionBlocked("inrun-" + req.Resource.Resource)
		h.infraStats.RecordBlocked()

		admission.Deny(w, rv, "\n\n[Inrun Security] "+header+"\n\n"+
			"It is part of Inrun. To remove protection:\n"+
			"- Set security.deletionProtection.enabled: false in the Blueprint.\n"+
			"- Redeploy Inrun Gateway.\n"+
			"- Retry the deletion.")
		return
	}

	// An object of a declared kind, or of a custom kind a declared kind's
	// custom: children create (counted with Inrun's, having no kind of its own).
	resource := req.Resource.Resource
	if req.Resource.Group != "" {
		resource += "." + req.Resource.Group
	}
	logger.Info().
		Str("resource", resource).
		Str("name", req.Name).
		Str("namespace", req.Namespace).
		Str("uid", req.UID).
		Msgf("%s: blocking deletion", deletionProtection)
	inrunmetrics.RecordDeletionProtectionBlocked(resource)

	key := kube.GVRKey(req.Resource.Group, req.Resource.Version, req.Resource.Resource)
	if stats := h.deletionStats.Get(key); stats != nil {
		stats.RecordBlocked()
	} else {
		h.infraStats.RecordBlocked()
	}

	unprotect := fmt.Sprintf("To delete it:\n- Remove the %s label, then retry.", inrunmeta.DeletionProtectionLabel)
	if h.strictMode && labels[inrunmeta.StrictModeExemptKey] != inrunmeta.StrictModeExemptValue {
		unprotect = fmt.Sprintf("To delete it:\n"+
			"- Strict mode refuses removing the %s label: set\n"+
			"  security.deletionProtection.strictMode: false and redeploy Inrun Gateway.\n"+
			"- Remove the label, then retry.", inrunmeta.DeletionProtectionLabel)
	}
	admission.Deny(w, rv, "\n\n[Inrun Security] "+header+"\n\n"+unprotect)
}

func (h *Handler) isProtectedCRD(crdName string) bool {
	if h.protectedCRDs == nil {
		return false
	}
	_, ok := h.protectedCRDs[crdName]
	return ok
}
