package protection

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intentd/inrun/pkg/gateway/webhook/admission"
	"github.com/intentd/inrun/pkg/health"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	"github.com/intentd/tools/kube"
)

var secretsKey = kube.GVRKey("", "v1", "secrets")

// deletionHandler is a Handler protecting Secrets as a declared kind.
func deletionHandler(strict bool) *Handler {
	h := &Handler{
		deletionStats: health.NewStatsMap(health.NewDeletionProtectionStats),
		infraStats:    health.NewDeletionProtectionStats(),
		strictMode:    strict,
	}
	h.deletionStats.For(secretsKey)
	return h
}

// deleteObject sends a DELETE for an object with labels and returns the
// response.
func deleteObject(t *testing.T, h *Handler, group, version, resource, kind, namespace string, labels map[string]string) *admission.Response {
	t.Helper()
	old, err := json.Marshal(map[string]any{"metadata": map[string]any{"name": "x", "namespace": namespace, "labels": labels}})
	require.NoError(t, err)
	req := &admission.Request{
		UID:       "u1",
		Operation: "DELETE",
		Name:      "x",
		Namespace: namespace,
		OldObject: old,
	}
	req.Kind.Kind = kind
	req.Resource.Group, req.Resource.Version, req.Resource.Resource = group, version, resource
	body, err := json.Marshal(admission.Review{APIVersion: "admission.k8s.io/v1", Kind: "AdmissionReview", Request: req})
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	h.Deletion(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
	var out admission.Review
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.NotNil(t, out.Response)
	require.NotNil(t, out.Response.Status)
	return out.Response
}

func protectedLabels(extra map[string]string) map[string]string {
	labels := map[string]string{inrunmeta.DeletionProtectionLabel: inrunmeta.DeletionProtectionValue}
	maps.Copy(labels, extra)
	return labels
}

// A declared kind's object is refused with the way out (remove the label),
// and counted against its kind.
func TestDeletion_DeclaredKind(t *testing.T) {
	h := deletionHandler(false)
	resp := deleteObject(t, h, "", "v1", "secrets", "Secret", "team-a", protectedLabels(nil))

	assert.False(t, resp.Allowed)
	assert.Contains(t, resp.Status.Message, `The Secret "x" in namespace "team-a" is protected from deletion.`)
	assert.Contains(t, resp.Status.Message, "Remove the inrun.dev/deletion-protection label, then retry.")
	assert.NotContains(t, resp.Status.Message, "Strict mode")
	assert.Equal(t, int64(1), h.deletionStats.Get(secretsKey).GetStats().Blocked)
	assert.Equal(t, int64(0), h.infraStats.GetStats().Blocked)
}

// With strict mode on, removing the label is refused too, unless the object
// is exempt; the message says which.
func TestDeletion_StrictMode(t *testing.T) {
	strict := deleteObject(t, deletionHandler(true), "", "v1", "secrets", "Secret", "team-a", protectedLabels(nil))
	assert.Contains(t, strict.Status.Message, "Strict mode refuses removing the inrun.dev/deletion-protection label")

	exempt := deleteObject(t, deletionHandler(true), "", "v1", "secrets", "Secret", "team-a",
		protectedLabels(map[string]string{inrunmeta.StrictModeExemptKey: inrunmeta.StrictModeExemptValue}))
	assert.NotContains(t, exempt.Status.Message, "Strict mode")
	assert.Contains(t, exempt.Status.Message, "Remove the inrun.dev/deletion-protection label, then retry.")
}

// Inrun's own objects keep their message and count as Inrun's.
func TestDeletion_InrunOwn(t *testing.T) {
	h := deletionHandler(false)
	resp := deleteObject(t, h, "apps", "v1", "deployments", "Deployment", "inrun-system", inrunmeta.InrunBaseLabels())

	assert.False(t, resp.Allowed)
	assert.Contains(t, resp.Status.Message, "It is part of Inrun.")
	assert.Equal(t, int64(1), h.infraStats.GetStats().Blocked)
	assert.Equal(t, int64(0), h.deletionStats.Get(secretsKey).GetStats().Blocked)
}

// A protected object of no declared kind (a declared kind's custom child)
// is refused with the label's way out, counted as Inrun's.
func TestDeletion_CustomChild(t *testing.T) {
	h := deletionHandler(false)
	resp := deleteObject(t, h, "demo.inrun.dev", "v1", "widgets", "Widget", "team-a", protectedLabels(nil))

	assert.False(t, resp.Allowed)
	assert.Contains(t, resp.Status.Message, "Remove the inrun.dev/deletion-protection label, then retry.")
	assert.Equal(t, int64(1), h.infraStats.GetStats().Blocked)
}
