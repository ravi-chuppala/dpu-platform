package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestFirewallBindingHasRequiredFields(t *testing.T) {
	b := irv1.FirewallBinding{
		Spec: irv1.FirewallBindingSpec{
			IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"},
			PolicyRef:    "policy-a",
			TargetKind:   "VNIC",
			TargetRef:    "vnic-1",
			Direction:    "ingress",
		},
	}
	if b.Spec.PolicyRef != "policy-a" {
		t.Errorf("PolicyRef not preserved")
	}
	if b.Spec.TargetKind != "VNIC" {
		t.Errorf("TargetKind not preserved")
	}
	if b.Spec.TargetRef != "vnic-1" {
		t.Errorf("TargetRef not preserved")
	}
	if b.Spec.Direction != "ingress" {
		t.Errorf("Direction not preserved")
	}
}

func TestFirewallBindingIRSpecAccessor(t *testing.T) {
	b := &irv1.FirewallBinding{Spec: irv1.FirewallBindingSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := b.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if b.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestFirewallBindingRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "FirewallBinding") {
		t.Errorf("FirewallBinding must be registered with SchemeBuilder via init()")
	}
}
