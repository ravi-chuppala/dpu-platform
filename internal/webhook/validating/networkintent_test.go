package validating

import (
	"context"
	"strings"
	"testing"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
)

func newTestValidator() *NetworkIntentValidator {
	catalog := FakeSKULookup{
		"network-std":     {},
		"network-premium": {},
	}
	return NewNetworkIntentValidator(catalog)
}

func TestNetworkIntentValidator_RejectsEmptySKU(t *testing.T) {
	v := newTestValidator()
	ni := &tenantv1.NetworkIntent{
		Spec: tenantv1.NetworkIntentSpec{SKU: "", Region: "us-east-1"},
	}
	err := v.Validate(context.Background(), ni)
	if err == nil {
		t.Fatalf("expected error for empty SKU, got nil")
	}
	if !strings.Contains(err.Error(), "sku") && !strings.Contains(err.Error(), "SKU") {
		t.Fatalf("expected error to mention SKU, got %q", err.Error())
	}
}

func TestNetworkIntentValidator_RejectsEmptyRegion(t *testing.T) {
	v := newTestValidator()
	ni := &tenantv1.NetworkIntent{
		Spec: tenantv1.NetworkIntentSpec{SKU: "network-std", Region: ""},
	}
	err := v.Validate(context.Background(), ni)
	if err == nil {
		t.Fatalf("expected error for empty Region, got nil")
	}
	if !strings.Contains(err.Error(), "region") && !strings.Contains(err.Error(), "Region") {
		t.Fatalf("expected error to mention Region, got %q", err.Error())
	}
}

func TestNetworkIntentValidator_RejectsUnknownSKU(t *testing.T) {
	v := newTestValidator()
	ni := &tenantv1.NetworkIntent{
		Spec: tenantv1.NetworkIntentSpec{SKU: "network-unobtainium", Region: "us-east-1"},
	}
	err := v.Validate(context.Background(), ni)
	if err == nil {
		t.Fatalf("expected error for unknown SKU, got nil")
	}
	if !strings.Contains(err.Error(), "network-unobtainium") {
		t.Fatalf("expected error to mention offending SKU, got %q", err.Error())
	}
}

func TestNetworkIntentValidator_AcceptsValid(t *testing.T) {
	v := newTestValidator()
	ni := &tenantv1.NetworkIntent{
		Spec: tenantv1.NetworkIntentSpec{SKU: "network-premium", Region: "us-east-1"},
	}
	if err := v.Validate(context.Background(), ni); err != nil {
		t.Fatalf("expected valid NetworkIntent to pass, got %v", err)
	}
}
