package v1_test

import (
	"testing"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestTenantGroupVersionIsCorrect(t *testing.T) {
	if got, want := tenantv1.GroupVersion.Group, "tenant.dpu.platform"; got != want {
		t.Errorf("GroupVersion.Group = %q, want %q", got, want)
	}
	if got, want := tenantv1.GroupVersion.Version, "v1"; got != want {
		t.Errorf("GroupVersion.Version = %q, want %q", got, want)
	}
}

func TestTenantAddToSchemeSucceeds(t *testing.T) {
	s := runtime.NewScheme()
	if err := tenantv1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	if s == nil {
		t.Fatalf("scheme is nil after AddToScheme")
	}
}
