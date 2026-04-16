package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestL3RouterHasRequiredFields(t *testing.T) {
	r := irv1.L3Router{
		Spec: irv1.L3RouterSpec{
			IRObjectSpec:    irv1.IRObjectSpec{TenantID: "t1"},
			VRF:             "vrf-red",
			MemberL2Domains: []string{"d1", "d2"},
			RouteTable:      "rt-main",
		},
	}
	if r.Spec.VRF != "vrf-red" {
		t.Errorf("VRF not preserved")
	}
	if len(r.Spec.MemberL2Domains) != 2 {
		t.Errorf("MemberL2Domains not preserved")
	}
	if r.Spec.RouteTable != "rt-main" {
		t.Errorf("RouteTable not preserved")
	}
}

func TestL3RouterIRSpecAccessor(t *testing.T) {
	r := &irv1.L3Router{Spec: irv1.L3RouterSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := r.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if r.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestL3RouterRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "L3Router") {
		t.Errorf("L3Router must be registered with SchemeBuilder via init()")
	}
}
