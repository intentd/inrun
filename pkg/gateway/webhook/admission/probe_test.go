package admission

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/util/inrunmeta"
)

func probeReview(t *testing.T, dryRun bool, annotations map[string]string) *Review {
	t.Helper()
	obj, err := json.Marshal(map[string]interface{}{
		"metadata": map[string]interface{}{"name": "inrun-admission-probe", "annotations": annotations},
	})
	require.NoError(t, err)
	return &Review{
		APIVersion: "admission.k8s.io/v1",
		Kind:       "AdmissionReview",
		Request:    &Request{UID: "u1", Operation: "CREATE", Object: obj, DryRun: &dryRun},
	}
}

func serve(t *testing.T, handler http.HandlerFunc, rv *Review) *Response {
	t.Helper()
	body, err := json.Marshal(rv)
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
	var out Review
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.NotNil(t, out.Response)
	return out.Response
}

// Both webhooks answer a probe, whichever of them the Blueprint registers,
// before they look for rules.
func TestProbe_AnsweredByBothWebhooks(t *testing.T) {
	probe := map[string]string{inrunmeta.AnnotationAdmissionProbe: "true"}
	h := &Handler{}
	for name, handler := range map[string]http.HandlerFunc{"validate": h.Validate, "mutate": h.Mutate} {
		resp := serve(t, handler, probeReview(t, true, probe))
		assert.False(t, resp.Allowed, name)
		require.NotNil(t, resp.Status, name)
		assert.Equal(t, inrunmeta.AdmissionProbeMessage, resp.Status.Message, name)
		assert.Equal(t, "u1", resp.UID, name)
	}
}

// Only a dry run with the annotation is a probe: a real write with it, or a
// dry run without it, goes through the rules.
func TestProbe_OnlyADryRunWithTheAnnotation(t *testing.T) {
	probe := map[string]string{inrunmeta.AnnotationAdmissionProbe: "true"}
	for name, rv := range map[string]*Review{
		"not a dry run": probeReview(t, false, probe),
		"no annotation": probeReview(t, true, nil),
		"another one":   probeReview(t, true, map[string]string{"example.com/x": "true"}),
	} {
		rec := httptest.NewRecorder()
		assert.False(t, answerProbe(rec, rv), name)
		assert.Zero(t, rec.Body.Len(), name)
	}
}

// A DELETE carries the object as the old one: a probe of it is answered too.
func TestProbe_DeleteAnsweredFromTheOldObject(t *testing.T) {
	rv := probeReview(t, true, map[string]string{inrunmeta.AnnotationAdmissionProbe: "true"})
	rv.Request.Operation = "DELETE"
	rv.Request.OldObject, rv.Request.Object = rv.Request.Object, nil
	rec := httptest.NewRecorder()
	assert.True(t, answerProbe(rec, rv))
}
