// Command admission-webhook runs the validating and signing admission webhooks
// for the DPU platform.
package main

import (
	"flag"
	"os"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"github.com/dpu-platform/platform/internal/kms/localdev"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(irv1.AddToScheme(scheme))
	utilruntime.Must(tenantv1.AddToScheme(scheme))
}

func main() {
	var (
		kmsDir      string
		certDir     string
		port        int
		metricsAddr string
	)
	flag.StringVar(&kmsDir, "kms-dir", "", "Directory containing localdev KMS key files")
	flag.StringVar(&certDir, "cert-dir", "", "Directory containing TLS certificate and key")
	flag.IntVar(&port, "port", 9443, "Webhook server listen port")
	flag.StringVar(&metricsAddr, "metrics-addr", ":8080", "Metrics server bind address")
	flag.Parse()

	log := ctrl.Log.WithName("admission-webhook")

	if kmsDir == "" {
		log.Error(nil, "--kms-dir is required")
		os.Exit(1)
	}

	// Open the localdev KMS signer.
	signer, err := localdev.Open(kmsDir)
	if err != nil {
		log.Error(err, "unable to open localdev KMS")
		os.Exit(1)
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Metrics: metricsserver.Options{
			BindAddress: metricsAddr,
		},
		WebhookServer: webhook.NewServer(webhook.Options{
			Port:    port,
			CertDir: certDir,
		}),
	})
	if err != nil {
		log.Error(err, "unable to create manager")
		os.Exit(1)
	}

	// Build handlers.
	catalog := validating.NewK8sSKULookup(mgr.GetClient())
	mut := signing.NewMutator(signer)

	// Register webhook endpoints.
	srv := mgr.GetWebhookServer()
	srv.Register("/validate-ir-vnic", &admission.Webhook{Handler: &vnicValidator{}})
	srv.Register("/validate-ir-dpucapability", &admission.Webhook{Handler: &dpuCapabilityValidator{}})
	srv.Register("/validate-tenant-networkintent", &admission.Webhook{Handler: &networkIntentValidator{catalog: catalog}})
	srv.Register("/mutate-ir-sign", &admission.Webhook{Handler: &signingHandler{mut: mut}})

	log.Info("starting admission webhook server")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		log.Error(err, "manager exited with error")
		os.Exit(1)
	}
}
