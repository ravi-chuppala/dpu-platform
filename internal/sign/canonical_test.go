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
	want := `{"kind":"IR","nested":{"value":42}}`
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

func TestCanonical_NestedArrays(t *testing.T) {
	input := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{
				"z":         1,
				"a":         2,
				"signature": "skip",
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
	want := `{"items":[{"a":2,"z":1},{"name":"x"},"plain",42]}`
	if string(out) != want {
		t.Fatalf("got %s want %s", out, want)
	}
}
