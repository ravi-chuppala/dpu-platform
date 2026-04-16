package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestIRGroupVersionIsCorrect(t *testing.T) {
	if got, want := irv1.GroupVersion.Group, "ir.dpu.platform"; got != want {
		t.Errorf("GroupVersion.Group = %q, want %q", got, want)
	}
	if got, want := irv1.GroupVersion.Version, "v1"; got != want {
		t.Errorf("GroupVersion.Version = %q, want %q", got, want)
	}
}

func TestIRAddToSchemeSucceeds(t *testing.T) {
	s := runtime.NewScheme()
	if err := irv1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	// Scheme is present even before any kinds are registered — Task 3 adds kinds.
	if s == nil {
		t.Fatalf("scheme is nil after AddToScheme")
	}
}
