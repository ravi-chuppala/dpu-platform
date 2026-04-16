package validating

import (
	"context"
	"strings"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func newCap(vendor string, features []string) *irv1.DPUCapability {
	return &irv1.DPUCapability{
		Spec: irv1.DPUCapabilitySpec{
			Vendor:   vendor,
			Model:    "m1",
			Features: features,
			Host:     "host-1",
			Shard:    "shard-a",
			Attestation: irv1.AttestationInfo{
				SPIFFEID: "spiffe://example/dpu/1",
			},
		},
	}
}

func TestDPUCapabilityValidator_UnknownVendor(t *testing.T) {
	v := &DPUCapabilityValidator{}
	obj := newCap("acme", []string{"tenant-isolation"})
	err := v.Validate(context.Background(), obj)
	if err == nil {
		t.Fatalf("expected error for unknown vendor, got nil")
	}
	if !strings.Contains(err.Error(), "vendor") {
		t.Fatalf("expected vendor error, got %v", err)
	}
}

func TestDPUCapabilityValidator_MissingTenantIsolation(t *testing.T) {
	v := &DPUCapabilityValidator{}
	obj := newCap("bluefield", []string{"offload"})
	err := v.Validate(context.Background(), obj)
	if err == nil {
		t.Fatalf("expected error for missing tenant-isolation, got nil")
	}
	if !strings.Contains(err.Error(), "tenant-isolation") {
		t.Fatalf("expected tenant-isolation error, got %v", err)
	}
}

func TestDPUCapabilityValidator_MissingSPIFFEID(t *testing.T) {
	v := &DPUCapabilityValidator{}
	obj := newCap("bluefield", []string{"tenant-isolation"})
	obj.Spec.Attestation.SPIFFEID = ""
	err := v.Validate(context.Background(), obj)
	if err == nil {
		t.Fatalf("expected error for missing SPIFFE ID, got nil")
	}
	if !strings.Contains(err.Error(), "SPIFFE") {
		t.Fatalf("expected SPIFFE error, got %v", err)
	}
}

func TestDPUCapabilityValidator_AcceptsValid(t *testing.T) {
	v := &DPUCapabilityValidator{}
	obj := newCap("intel-ipu", []string{"tenant-isolation", "offload"})
	if err := v.Validate(context.Background(), obj); err != nil {
		t.Fatalf("expected valid DPUCapability to pass, got %v", err)
	}
}
