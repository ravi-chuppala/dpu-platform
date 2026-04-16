package validating_test

import (
	"context"
	"strings"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func newVNIC(tenantID string, features []string) *irv1.VNIC {
	return &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "test-vnic"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     tenantID,
				Requirements: irv1.Requirements{Features: features},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
}

func TestValidateRejectsEmptyTenantID(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), newVNIC("", []string{"vxlan"}))
	if err == nil || !strings.Contains(err.Error(), "tenantID") {
		t.Fatalf("expected tenantID error, got %v", err)
	}
}

func TestValidateRejectsTenantIsolationMissing(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), newVNIC("t1", []string{"vxlan"}))
	if err == nil || !strings.Contains(err.Error(), "tenant-isolation") {
		t.Fatalf("expected tenant-isolation requirement error, got %v", err)
	}
}

func TestValidateAcceptsValidIRObject(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), newVNIC("t1", []string{"vxlan", "tenant-isolation"}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRejectsEmptyFeatures(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), newVNIC("t1", nil))
	if err == nil || !strings.Contains(err.Error(), "features must be non-empty") {
		t.Fatalf("expected empty-features error, got %v", err)
	}
}

func TestValidateRejectsNonAccessorObject(t *testing.T) {
	v := validating.NewIRObjectValidator()
	// A struct with no IRSpec() method must be rejected loudly, not panic.
	err := v.Validate(context.Background(), &struct{ Name string }{Name: "x"})
	if err == nil || !strings.Contains(err.Error(), "does not expose IRSpec()") {
		t.Fatalf("expected accessor error, got %v", err)
	}
}

// fakeIRWithNilSpec exercises the defensive nil-guard in Validate. An IR kind
// whose IRSpec() returns nil must produce a clear error rather than panicking
// inside the admission webhook.
type fakeIRWithNilSpec struct{}

func (fakeIRWithNilSpec) IRSpec() *irv1.IRObjectSpec { return nil }

func TestValidateRejectsNilIRSpec(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), fakeIRWithNilSpec{})
	if err == nil || !strings.Contains(err.Error(), "IRSpec() returned nil") {
		t.Fatalf("expected nil-spec error, got %v", err)
	}
}
