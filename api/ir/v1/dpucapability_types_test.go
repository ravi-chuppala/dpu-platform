package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDPUCapabilityPreservesFields(t *testing.T) {
	c := irv1.DPUCapability{
		ObjectMeta: metav1.ObjectMeta{Name: "dpu-1"},
		Spec: irv1.DPUCapabilitySpec{
			Vendor:   "bluefield",
			Model:    "BF3",
			Features: []string{"tenant-isolation", "vxlan"},
			Scale:    map[string]int64{"vnics": 8, "flows": 10000},
			Host:     "host-a",
			Shard:    "us-east-1-shard-0",
			Attestation: irv1.AttestationInfo{
				SPIFFEID: "spiffe://example.org/dpu/dpu-1",
			},
		},
	}
	if c.Spec.Vendor != "bluefield" {
		t.Errorf("Vendor not preserved: got %q", c.Spec.Vendor)
	}
	if c.Spec.Model != "BF3" {
		t.Errorf("Model not preserved: got %q", c.Spec.Model)
	}
	if len(c.Spec.Features) != 2 || c.Spec.Features[0] != "tenant-isolation" || c.Spec.Features[1] != "vxlan" {
		t.Errorf("Features not preserved: got %v", c.Spec.Features)
	}
	if c.Spec.Scale["vnics"] != 8 || c.Spec.Scale["flows"] != 10000 {
		t.Errorf("Scale not preserved: got %v", c.Spec.Scale)
	}
	if c.Spec.Host != "host-a" {
		t.Errorf("Host not preserved: got %q", c.Spec.Host)
	}
	if c.Spec.Shard != "us-east-1-shard-0" {
		t.Errorf("Shard not preserved: got %q", c.Spec.Shard)
	}
	if c.Spec.Attestation.SPIFFEID != "spiffe://example.org/dpu/dpu-1" {
		t.Errorf("Attestation.SPIFFEID not preserved: got %q", c.Spec.Attestation.SPIFFEID)
	}
}

func TestDPUCapabilityRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "DPUCapability") {
		t.Errorf("DPUCapability must be registered with SchemeBuilder via init()")
	}
}
