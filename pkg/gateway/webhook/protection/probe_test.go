package protection

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/gateway/webhook/admission"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
)

// Every protection webhook answers an admission probe, as the admission
// webhooks do, before it looks at its rules.
func TestProbe_AnsweredByEveryProtectionWebhook(t *testing.T) {
	obj, err := json.Marshal(map[string]interface{}{
		"metadata": map[string]interface{}{
			"name":        "inrun-admission-probe",
			"annotations": map[string]string{inrunmeta.AnnotationAdmissionProbe: "true"},
		},
	})
	require.NoError(t, err)
	dryRun := true
	h := &Handler{}
	for name, tc := range map[string]struct {
		handler   http.HandlerFunc
		operation string
	}{
		"namespace":   {h.Namespace, "CREATE"},
		"deletion":    {h.Deletion, "DELETE"},
		"strict mode": {h.StrictMode, "UPDATE"},
	} {
		req := &admission.Request{UID: "u1", Operation: tc.operation, DryRun: &dryRun, Object: obj}
		if tc.operation == "DELETE" {
			req.Object, req.OldObject = nil, obj
		}
		body, err := json.Marshal(admission.Review{APIVersion: "admission.k8s.io/v1", Kind: "AdmissionReview", Request: req})
		require.NoError(t, err)
		rec := httptest.NewRecorder()
		tc.handler(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
		var out admission.Review
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out), name)
		require.NotNil(t, out.Response, name)
		assert.False(t, out.Response.Allowed, name)
		require.NotNil(t, out.Response.Status, name)
		assert.Equal(t, inrunmeta.AdmissionProbeMessage, out.Response.Status.Message, name)
	}
}
