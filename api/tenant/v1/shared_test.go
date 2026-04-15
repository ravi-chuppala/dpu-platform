package v1_test

import (
	"testing"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// hasKind returns true if the given Kind is registered in the tenant/v1 scheme.
// Used by per-kind tests to assert that SchemeBuilder.Register(...) happened
// in the kind's init() function.
func hasKind(t *testing.T, kind string) bool {
	t.Helper()
	s := runtime.NewScheme()
	if err := tenantv1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	for gvk := range s.AllKnownTypes() {
		if gvk.Kind == kind && gvk.Group == "tenant.dpu.platform" && gvk.Version == "v1" {
			return true
		}
	}
	return false
}
