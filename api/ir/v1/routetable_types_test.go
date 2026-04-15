package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestRouteTableHasRequiredFields(t *testing.T) {
	rt := irv1.RouteTable{
		Spec: irv1.RouteTableSpec{
			IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"},
			Routes: []irv1.RouteEntry{
				{Prefix: "10.0.0.0/24", NextHop: "10.0.0.1", Priority: 10},
				{Prefix: "192.168.0.0/16", NextHop: "192.168.0.1"},
			},
		},
	}
	if len(rt.Spec.Routes) != 2 {
		t.Fatalf("Routes not preserved")
	}
	if rt.Spec.Routes[0].Prefix != "10.0.0.0/24" {
		t.Errorf("Prefix not preserved")
	}
	if rt.Spec.Routes[0].NextHop != "10.0.0.1" {
		t.Errorf("NextHop not preserved")
	}
	if rt.Spec.Routes[0].Priority != 10 {
		t.Errorf("Priority not preserved")
	}
}

func TestRouteTableIRSpecAccessor(t *testing.T) {
	rt := &irv1.RouteTable{Spec: irv1.RouteTableSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := rt.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if rt.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestRouteTableRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "RouteTable") {
		t.Errorf("RouteTable must be registered with SchemeBuilder via init()")
	}
}
