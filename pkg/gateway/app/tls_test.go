package app

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/intentd/inrun/pkg/gateway/certmanager"
	"github.com/intentd/tools/kubeclient/kubefake"
)

// Two replicas starting together both get the certificate, and it is one
// certificate: the second finds the Secret the first created.
func TestEnsureCertificateExclusively_ReplicasShareOneSecret(t *testing.T) {
	cs := kubefake.NewClientset()
	spec := certmanager.CertificateSpec{
		ServiceName: "inrun-gateway",
		Namespace:   "inrun-system",
		SecretName:  certmanager.DefaultTLSSecretName,
		ValidFor:    "1y",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	bundles := make([]*certmanager.TLSBundle, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i, id := range []string{"gateway-a", "gateway-b"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bundles[i], errs[i] = ensureCertificateExclusively(ctx, cs, spec.Namespace, id, certmanager.New(cs), spec)
		}()
	}
	wg.Wait()

	for i := range errs {
		require.NoError(t, errs[i])
		require.NotNil(t, bundles[i])
	}
	assert.Equal(t, bundles[0].CertPEM, bundles[1].CertPEM)

	secrets, err := cs.CoreV1().Secrets(spec.Namespace).List(ctx, metav1.ListOptions{})
	require.NoError(t, err)
	assert.Len(t, secrets.Items, 1)
}
