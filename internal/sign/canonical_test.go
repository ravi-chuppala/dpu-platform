package sign

import (
	"testing"
)

func TestCanonical_StableAcrossMapOrder(t *testing.T) {
	a := map[string]interface{}{
		"zeta":  1,
		"alpha": "hello",
		"mid":   true,
	}
	b := map[string]interface{}{
		"mid":   true,
		"alpha": "hello",
		"zeta":  1,
	}
	ba, err := Canonical(a)
	if err != nil {
		t.Fatalf("Canonical(a) error: %v", err)
	}
	bb, err := Canonical(b)
	if err != nil {
		t.Fatalf("Canonical(b) error: %v", err)
	}
	if string(ba) != string(bb) {
		t.Fatalf("not stable across map order:\n  a=%s\n  b=%s", ba, bb)
	}
	want := `{"alpha":"hello","mid":true,"zeta":1}`
	if string(ba) != want {
		t.Fatalf("unexpected output: got %s want %s", ba, want)
	}
}

func TestCanonical_OmitsSignatureField(t *testing.T) {
	// Only the top-level "signature" is dropped (envelope field written by
	// the IR Signer). Nested "signature" keys are preserved — they belong to
	// the domain object itself, must participate in the signed bytes.
	input := map[string]interface{}{
		"kind":      "IR",
		"signature": "abc123",
		"nested": map[string]interface{}{
			"signature": "deadbeef",
			"value":     42,
		},
	}
	out, err := Canonical(input)
	if err != nil {
		t.Fatalf("Canonical error: %v", err)
	}
	want := `{"kind":"IR","nested":{"signature":"deadbeef","value":42}}`
	if string(out) != want {
		t.Fatalf("got %s want %s", out, want)
	}
}

func TestCanonical_OmitsEmptyBoundDPU(t *testing.T) {
	empty := map[string]interface{}{
		"kind":     "IR",
		"boundDPU": "",
	}
	set := map[string]interface{}{
		"kind":     "IR",
		"boundDPU": "dpu-1",
	}
	oe, err := Canonical(empty)
	if err != nil {
		t.Fatalf("Canonical(empty) error: %v", err)
	}
	wantEmpty := `{"kind":"IR"}`
	if string(oe) != wantEmpty {
		t.Fatalf("empty: got %s want %s", oe, wantEmpty)
	}
	os, err := Canonical(set)
	if err != nil {
		t.Fatalf("Canonical(set) error: %v", err)
	}
	wantSet := `{"boundDPU":"dpu-1","kind":"IR"}`
	if string(os) != wantSet {
		t.Fatalf("set: got %s want %s", os, wantSet)
	}
}

// Regression: /cso Finding #1 — prior impl dropped "signature" and empty
// "boundDPU" at unlimited recursion depth. That was a signature forgery
// time-bomb for any future IR kind with a nested "signature" field: the
// key was silently stripped before signing AND before verification, so the
// value wasn't covered by the signature and an attacker could mutate it
// undetected. Canonicalization must only drop these envelope-level fields
// at depth 0 (the top-level spec).
func TestCanonical_PreservesNestedSignatureAndBoundDPU(t *testing.T) {
	input := map[string]interface{}{
		"tenantID":  "t1",
		"signature": "envelope-sig-to-drop",
		"boundDPU":  "", // empty — drop at top level
		"certChain": []interface{}{
			map[string]interface{}{
				"pem":       "...",
				"signature": "KEEP-this-is-a-cert-signature",
				"boundDPU":  "", // empty but inside array item — keep
			},
		},
	}
	out, err := Canonical(input)
	if err != nil {
		t.Fatalf("Canonical error: %v", err)
	}
	// Nested "signature" and "boundDPU" must survive; top-level pair drops.
	if !contains(string(out), `"signature":"KEEP-this-is-a-cert-signature"`) {
		t.Errorf("nested signature was stripped (forgery time-bomb): got %s", out)
	}
	if !contains(string(out), `"boundDPU":""`) {
		t.Errorf("nested empty boundDPU was stripped: got %s", out)
	}
	// And top-level drops are still enforced.
	if contains(string(out), `"envelope-sig-to-drop"`) {
		t.Errorf("top-level signature was NOT dropped: got %s", out)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestCanonical_NestedArrays(t *testing.T) {
	// Nested maps inside arrays are walked key-sorted, but the
	// envelope-specific drops (signature, empty boundDPU) apply only at the
	// top level. Values inside array elements are part of the domain data
	// and must participate in signing.
	input := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{
				"z":         1,
				"a":         2,
				"signature": "keep-inside-item",
			},
			map[string]interface{}{
				"boundDPU": "",
				"name":     "x",
			},
			"plain",
			42,
		},
		"signature": "top-skip",
	}
	out, err := Canonical(input)
	if err != nil {
		t.Fatalf("Canonical error: %v", err)
	}
	want := `{"items":[{"a":2,"signature":"keep-inside-item","z":1},{"boundDPU":"","name":"x"},"plain",42]}`
	if string(out) != want {
		t.Fatalf("got %s want %s", out, want)
	}
}
