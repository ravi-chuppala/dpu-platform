package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestEncapsulationHasRequiredFields(t *testing.T) {
	e := irv1.Encapsulation{
		Spec: irv1.EncapsulationSpec{
			IRObjectSpec:     irv1.IRObjectSpec{TenantID: "t1"},
			Type:             "vxlan",
			VTEP:             "10.0.0.1",
			UnderlayEndpoint: "10.0.0.2",
		},
	}
	if e.Spec.Type != "vxlan" {
		t.Errorf("Type not preserved")
	}
	if e.Spec.VTEP != "10.0.0.1" {
		t.Errorf("VTEP not preserved")
	}
	if e.Spec.UnderlayEndpoint != "10.0.0.2" {
		t.Errorf("UnderlayEndpoint not preserved")
	}
}

func TestEncapsulationIRSpecAccessor(t *testing.T) {
	e := &irv1.Encapsulation{Spec: irv1.EncapsulationSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := e.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if e.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestEncapsulationRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "Encapsulation") {
		t.Errorf("Encapsulation must be registered with SchemeBuilder via init()")
	}
}
