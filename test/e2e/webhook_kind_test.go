//go:build e2e
// +build e2e

package e2e_test

import (
	"context"
	"os/exec"
	"testing"
	"time"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestCreateVNICMissingTenantIsolationIsRejected(t *testing.T) {
	if err := exec.Command("hack/kind-setup.sh").Run(); err != nil {
		t.Skipf("kind cluster unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = irv1.AddToScheme(sch)
	_ = tenantv1.AddToScheme(sch)

	cfg, err := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	if err != nil {
		t.Fatalf("kubeconfig: %v", err)
	}
	c, err := client.New(cfg, client.Options{Scheme: sch})
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	bad := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "bad-vnic"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan"}}, // no tenant-isolation
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	err = c.Create(ctx, bad)
	if err == nil {
		t.Fatalf("expected admission to reject VNIC without tenant-isolation")
	}
}

func TestCreateValidVNICGetsSignature(t *testing.T) {
	if err := exec.Command("hack/kind-setup.sh").Run(); err != nil {
		t.Skipf("kind cluster unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = irv1.AddToScheme(sch)

	cfg, err := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	if err != nil {
		t.Fatalf("kubeconfig: %v", err)
	}
	c, err := client.New(cfg, client.Options{Scheme: sch})
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	good := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "good-vnic"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan", "tenant-isolation"}},
			},
			MACAddress:  "02:00:00:00:00:02",
			AttachPoint: "sf1",
		},
	}
	if err := c.Create(ctx, good); err != nil {
		t.Fatalf("Create: %v", err)
	}
	// Re-fetch to see the mutated spec.
	got := &irv1.VNIC{}
	if err := c.Get(ctx, client.ObjectKey{Name: "good-vnic"}, got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Spec.Signature == nil {
		t.Fatalf("expected signature set by mutating webhook")
	}
}
