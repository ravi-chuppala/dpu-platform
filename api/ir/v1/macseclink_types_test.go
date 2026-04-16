package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestMACsecLinkHasRequiredFields(t *testing.T) {
	link := irv1.MACsecLink{
		Spec: irv1.MACsecLinkSpec{
			IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"},
			AttachVNIC:   "vnic-a",
			CipherSuite:  "gcm-aes-256",
			CAKRef:       "kms://cak",
		},
	}
	if link.Spec.AttachVNIC != "vnic-a" {
		t.Errorf("AttachVNIC not preserved")
	}
	if link.Spec.CipherSuite != "gcm-aes-256" {
		t.Errorf("CipherSuite not preserved")
	}
	if link.Spec.CAKRef != "kms://cak" {
		t.Errorf("CAKRef not preserved")
	}
}

func TestMACsecLinkIRSpecAccessor(t *testing.T) {
	link := &irv1.MACsecLink{Spec: irv1.MACsecLinkSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := link.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if link.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestMACsecLinkRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "MACsecLink") {
		t.Errorf("MACsecLink must be registered with SchemeBuilder via init()")
	}
}
