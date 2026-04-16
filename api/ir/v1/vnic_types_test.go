package v1_test

import (
	"encoding/json"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestVNICEmbedsIRObjectSpec(t *testing.T) {
	v := irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "v1"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
			VLAN:        100,
			MTU:         1500,
		},
	}
	if v.Spec.TenantID != "t1" {
		t.Errorf("tenantID not reachable through embedded IRObjectSpec")
	}
	if v.Spec.MACAddress != "02:00:00:00:00:01" {
		t.Errorf("MACAddress not preserved")
	}
}

func TestVNICIRSpecAccessor(t *testing.T) {
	v := &irv1.VNIC{Spec: irv1.VNICSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := v.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if v.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer into the embedded spec, got value copy")
	}
}

func TestVNICMarshalsFlatSpec(t *testing.T) {
	// The IRObjectSpec is inlined, so tenantID etc. appear at the top level
	// of spec JSON alongside VNIC-specific fields.
	v := irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "v1"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	raw, err := json.Marshal(v.Spec)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var spec map[string]interface{}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// Inlined envelope + native fields present at same level.
	for _, key := range []string{"tenantID", "requirements", "macAddress", "attachPoint"} {
		if _, ok := spec[key]; !ok {
			t.Errorf("VNIC spec missing top-level key %q; spec=%v", key, spec)
		}
	}
}

func TestVNICRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "VNIC") {
		t.Errorf("VNIC must be registered with SchemeBuilder via init()")
	}
}
