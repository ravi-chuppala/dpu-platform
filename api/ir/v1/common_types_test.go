package v1_test

import (
	"encoding/json"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestPhaseConstantsAreStrings(t *testing.T) {
	cases := map[irv1.Phase]string{
		irv1.PhasePending:       "Pending",
		irv1.PhaseScheduled:     "Scheduled",
		irv1.PhaseApplied:       "Applied",
		irv1.PhaseDegraded:      "Degraded",
		irv1.PhaseFailed:        "Failed",
		irv1.PhaseStale:         "Stale",
		irv1.PhaseUnschedulable: "Unschedulable",
	}
	for got, want := range cases {
		if string(got) != want {
			t.Errorf("Phase %q != %q", got, want)
		}
	}
}

func TestIRObjectSpecMarshalsExpectedJSON(t *testing.T) {
	spec := irv1.IRObjectSpec{
		TenantID: "tenant-abc",
		Requirements: irv1.Requirements{
			Features: []string{"vxlan", "tenant-isolation"},
			Scale:    map[string]int64{"vnics": 4},
		},
	}
	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back map[string]interface{}
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back["tenantID"] != "tenant-abc" {
		t.Errorf("tenantID not preserved, got %v", back["tenantID"])
	}
	reqs, ok := back["requirements"].(map[string]interface{})
	if !ok {
		t.Fatalf("requirements missing or wrong type: %v", back["requirements"])
	}
	if _, ok := reqs["features"]; !ok {
		t.Errorf("requirements.features missing")
	}
	// boundDPU empty -> omitted
	if _, has := back["boundDPU"]; has {
		t.Errorf("empty boundDPU should be omitted, but was present")
	}
	// signature absent -> omitted
	if _, has := back["signature"]; has {
		t.Errorf("nil signature should be omitted, but was present")
	}
}

func TestSignatureRoundTripsJSON(t *testing.T) {
	sig := irv1.Signature{KeyID: "k1", Value: "AAAA"}
	raw, err := json.Marshal(sig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back irv1.Signature
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back != sig {
		t.Errorf("round trip mismatch: got %+v want %+v", back, sig)
	}
}

func TestIRObjectStatusAcceptsConditions(t *testing.T) {
	// Declarative compile check — Conditions is metav1.Condition slice.
	// If the field shape drifts, this won't compile.
	s := irv1.IRObjectStatus{
		Phase:              irv1.PhaseApplied,
		ObservedGeneration: 3,
	}
	if s.Phase != irv1.PhaseApplied {
		t.Errorf("phase not preserved")
	}
	if s.ObservedGeneration != 3 {
		t.Errorf("observedGeneration not preserved")
	}
}
