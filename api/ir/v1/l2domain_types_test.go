package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestL2DomainHasRequiredFields(t *testing.T) {
	d := irv1.L2Domain{
		Spec: irv1.L2DomainSpec{
			IRObjectSpec:  irv1.IRObjectSpec{TenantID: "t1"},
			VNI:           5000,
			MemberVNICs:   []string{"v1", "v2"},
			FloodBehavior: "learn",
		},
	}
	if d.Spec.VNI != 5000 {
		t.Errorf("VNI not preserved")
	}
	if len(d.Spec.MemberVNICs) != 2 {
		t.Errorf("MemberVNICs not preserved")
	}
	if d.Spec.FloodBehavior != "learn" {
		t.Errorf("FloodBehavior not preserved")
	}
}

func TestL2DomainIRSpecAccessor(t *testing.T) {
	d := &irv1.L2Domain{Spec: irv1.L2DomainSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := d.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if d.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestL2DomainRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "L2Domain") {
		t.Errorf("L2Domain must be registered with SchemeBuilder via init()")
	}
}
