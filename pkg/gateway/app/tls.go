// The webhook server's TLS certificate: the one configured in
// security.webhooks, or a self-signed one Inrun generates and keeps in the
// inrun-tls Secret.

package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"k8s.io/client-go/kubernetes"

	"github.com/intentd/inrun/pkg/blueprint"
	"github.com/intentd/inrun/pkg/config"
	"github.com/intentd/inrun/pkg/gateway/certmanager"
	"github.com/intentd/inrun/pkg/types"
	"github.com/intentd/inrun/pkg/util/inrunmeta"
	kubeutil "github.com/intentd/tools/kube"
	"github.com/intentd/tools/kubeclient"
	"github.com/intentd/tools/logger"
)

// webhookTLS is the certificate the webhook server serves. mgr and bundle are
// set only when Inrun generated it; a configured certificate leaves them nil,
// and its owner configures the CRDs' spec.conversion.
type webhookTLS struct {
	certFile, keyFile string
	mgr               certmanager.Manager
	bundle            *certmanager.TLSBundle
}

// ensureTLS returns the configured certificate when security.webhooks sets
// both TLS_CERT and TLS_KEY. Otherwise it generates a self-signed one for the
// gateway Service, stores it in the inrun-tls Secret and writes it to files
// for the HTTPS server.
func ensureTLS(ctx context.Context, cfg *config.Config, bp *blueprint.Blueprint, kube *kubeclient.Kubeclient) (*webhookTLS, error) {
	webhooks := cfg.Security().Webhooks
	if webhooks.TLSCert != "" && webhooks.TLSKey != "" {
		logger.Info().Str("cert", webhooks.TLSCert).Msg("security: using provided TLS certificates")
		return &webhookTLS{certFile: webhooks.TLSCert, keyFile: webhooks.TLSKey}, nil
	}

	logger.Info().Msg("security: generating TLS certificates")
	mgr := certmanager.New(kube.Clientset())
	bundle, err := ensureCertificateExclusively(ctx, kube.Clientset(), cfg.Cluster().Namespace(), kubeutil.LeaseIdentity(), mgr, certmanager.CertificateSpec{
		ServiceName: bp.GatewayServiceName(),
		Namespace:   cfg.Cluster().Namespace(),
		SecretName:  certmanager.DefaultTLSSecretName,
		ValidFor:    bp.CertValidForStr(),
		BaseLabels:  inrunmeta.InrunResourceLabels(),
	})
	if err != nil {
		return nil, fmt.Errorf("ensuring TLS secret: %w", err)
	}

	certFile, err := writeTemp("inrun-tls-cert-*.pem", bundle.CertPEM)
	if err != nil {
		return nil, fmt.Errorf("writing TLS certificate: %w", err)
	}
	keyFile, err := writeTemp("inrun-tls-key-*.pem", bundle.KeyPEM)
	if err != nil {
		return nil, fmt.Errorf("writing TLS key: %w", err)
	}

	logger.Info().
		Str("cert", certFile).
		Str("secret", certmanager.DefaultTLSSecretName).
		Msg("security: TLS certificates generated and stored")
	return &webhookTLS{certFile: certFile, keyFile: keyFile, mgr: mgr, bundle: bundle}, nil
}

// ensureCertificateExclusively runs mgr.EnsureCertificate while holding the
// gateway's TLS Lease, so replicas starting together take turns: the first
// creates the Secret, the others find it and use the same certificate. id
// names this replica on the Lease (its pod name).
func ensureCertificateExclusively(ctx context.Context, cs kubernetes.Interface, namespace, id string, mgr certmanager.Manager, spec certmanager.CertificateSpec) (*certmanager.TLSBundle, error) {
	var bundle *certmanager.TLSBundle
	err := kubeutil.RunExclusively(ctx, cs, kubeutil.LeaseOptions{
		Name:          types.GatewayTLSLeaseName,
		Namespace:     namespace,
		Identity:      id,
		LeaseDuration: 30 * time.Second, // a replica that dies holding it hands over within this
		RenewDeadline: 20 * time.Second,
		RetryPeriod:   2 * time.Second,
	}, func(ctx context.Context) error {
		var err error
		bundle, err = mgr.EnsureCertificate(ctx, spec)
		return err
	})
	return bundle, err
}

// writeTemp writes data to a new temporary file and returns its path.
func writeTemp(pattern string, data []byte) (string, error) {
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return "", err
	}
	return f.Name(), f.Close()
}
