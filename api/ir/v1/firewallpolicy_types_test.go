package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestFirewallPolicyHasRequiredFields(t *testing.T) {
	p := irv1.FirewallPolicy{
		Spec: irv1.FirewallPolicySpec{
			IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"},
			Rules: []irv1.FirewallRule{
				{Priority: 1, Protocol: "tcp", SourceCIDR: "10.0.0.0/8", DestinationCIDR: "10.1.0.0/16", SourcePort: "1024", DestinationPort: "443", Action: "allow"},
				{Priority: 2, Protocol: "any", Action: "deny"},
			},
			Stateful: true,
		},
	}
	if len(p.Spec.Rules) != 2 {
		t.Errorf("Rules not preserved")
	}
	if p.Spec.Rules[0].Priority != 1 || p.Spec.Rules[0].Protocol != "tcp" || p.Spec.Rules[0].Action != "allow" {
		t.Errorf("Rule[0] fields not preserved: %+v", p.Spec.Rules[0])
	}
	if p.Spec.Rules[0].SourceCIDR != "10.0.0.0/8" || p.Spec.Rules[0].DestinationCIDR != "10.1.0.0/16" {
		t.Errorf("Rule[0] CIDR fields not preserved")
	}
	if p.Spec.Rules[0].SourcePort != "1024" || p.Spec.Rules[0].DestinationPort != "443" {
		t.Errorf("Rule[0] port fields not preserved")
	}
	if !p.Spec.Stateful {
		t.Errorf("Stateful not preserved")
	}
}

func TestFirewallPolicyIRSpecAccessor(t *testing.T) {
	p := &irv1.FirewallPolicy{Spec: irv1.FirewallPolicySpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := p.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if p.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestFirewallPolicyRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "FirewallPolicy") {
		t.Errorf("FirewallPolicy must be registered with SchemeBuilder via init()")
	}
}
