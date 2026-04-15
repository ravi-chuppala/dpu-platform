package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

func TestIPsecTunnelHasRequiredFields(t *testing.T) {
	tun := irv1.IPsecTunnel{
		Spec: irv1.IPsecTunnelSpec{
			IRObjectSpec:   irv1.IRObjectSpec{TenantID: "t1"},
			LocalEndpoint:  "10.0.0.1",
			RemoteEndpoint: "10.0.0.2",
			Inbound: irv1.IPsecSA{
				Cipher: "aes-gcm-256",
				KeyRef: "kms://in",
				SPI:    1001,
			},
			Outbound: irv1.IPsecSA{
				Cipher: "aes-gcm-256",
				KeyRef: "kms://out",
				SPI:    2002,
			},
		},
	}
	if tun.Spec.LocalEndpoint != "10.0.0.1" {
		t.Errorf("LocalEndpoint not preserved")
	}
	if tun.Spec.RemoteEndpoint != "10.0.0.2" {
		t.Errorf("RemoteEndpoint not preserved")
	}
	if tun.Spec.Inbound.Cipher != "aes-gcm-256" || tun.Spec.Inbound.KeyRef != "kms://in" || tun.Spec.Inbound.SPI != 1001 {
		t.Errorf("Inbound IPsecSA not preserved: %+v", tun.Spec.Inbound)
	}
	if tun.Spec.Outbound.Cipher != "aes-gcm-256" || tun.Spec.Outbound.KeyRef != "kms://out" || tun.Spec.Outbound.SPI != 2002 {
		t.Errorf("Outbound IPsecSA not preserved: %+v", tun.Spec.Outbound)
	}
}

func TestIPsecTunnelIRSpecAccessor(t *testing.T) {
	tun := &irv1.IPsecTunnel{Spec: irv1.IPsecTunnelSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t1"}}}
	spec := tun.IRSpec()
	if spec == nil {
		t.Fatalf("IRSpec returned nil")
	}
	spec.TenantID = "t2"
	if tun.Spec.TenantID != "t2" {
		t.Errorf("IRSpec must return a pointer, got value copy")
	}
}

func TestIPsecTunnelRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "IPsecTunnel") {
		t.Errorf("IPsecTunnel must be registered with SchemeBuilder via init()")
	}
}
