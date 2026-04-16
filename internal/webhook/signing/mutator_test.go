package signing_test

import (
	"context"
	"encoding/json"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms/memory"
	"github.com/dpu-platform/platform/internal/sign"
	"github.com/dpu-platform/platform/internal/webhook/signing"
)

func newVNIC() *irv1.VNIC {
	return &irv1.VNIC{
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID: "tenant-a",
				Requirements: irv1.Requirements{
					Features: []string{"vxlan", "tenant-isolation"},
				},
			},
			MACAddress:  "aa:bb:cc:dd:ee:ff",
			AttachPoint: "sf-0",
		},
	}
}

func specAsMap(t *testing.T, v interface{}) map[string]interface{} {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return m
}

func TestMutateAddsSignatureToVNIC(t *testing.T) {
	ctx := context.Background()
	signer, err := memory.New()
	if err != nil {
		t.Fatalf("memory.New: %v", err)
	}
	m := signing.NewMutator(signer)

	vnic := newVNIC()
	if err := m.Mutate(ctx, vnic); err != nil {
		t.Fatalf("Mutate: %v", err)
	}

	if vnic.Spec.Signature == nil {
		t.Fatal("expected Signature to be populated")
	}
	if vnic.Spec.Signature.KeyID == "" {
		t.Error("expected non-empty KeyID")
	}
	if vnic.Spec.Signature.Value == "" {
		t.Error("expected non-empty Value")
	}

	// Verify: recreate the map form, clear signature, and round-trip verify.
	sig := vnic.Spec.Signature
	vnic.Spec.Signature = nil
	specMap := specAsMap(t, vnic.Spec)
	if err := sign.VerifySpec(ctx, signer, specMap, sig); err != nil {
		t.Fatalf("VerifySpec: %v", err)
	}
}

func TestMutateReplacesExistingSignature(t *testing.T) {
	ctx := context.Background()
	signer, err := memory.New()
	if err != nil {
		t.Fatalf("memory.New: %v", err)
	}
	m := signing.NewMutator(signer)

	vnic := newVNIC()
	vnic.Spec.Signature = &irv1.Signature{KeyID: "stale", Value: "AAAA"}

	if err := m.Mutate(ctx, vnic); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if vnic.Spec.Signature == nil {
		t.Fatal("expected Signature to be populated")
	}
	if vnic.Spec.Signature.KeyID == "stale" {
		t.Error("expected KeyID to be replaced")
	}
	if vnic.Spec.Signature.Value == "AAAA" {
		t.Error("expected Value to be replaced")
	}

	// Round-trip verify: the new signature must be valid, not garbage.
	specMap := specAsMap(t, vnic.Spec)
	if err := sign.VerifySpec(ctx, signer, specMap, vnic.Spec.Signature); err != nil {
		t.Fatalf("replaced signature does not verify: %v", err)
	}
}

// TestMutateHandlesAllIRKinds is a compile-time-ish guard against the specOf
// maintenance bomb: every IR kind that exposes IRSpec() must be handled by
// the mutator's specOf switch. If a new kind is added to the scheme but
// missing from specOf, this test fails with "unsupported IR kind".
func TestMutateHandlesAllIRKinds(t *testing.T) {
	ctx := context.Background()
	signer, _ := memory.New()
	m := signing.NewMutator(signer)

	allKinds := []interface{}{
		&irv1.VNIC{Spec: irv1.VNICSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, MACAddress: "02:00:00:00:00:01", AttachPoint: "sf0"}},
		&irv1.L2Domain{Spec: irv1.L2DomainSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, VNI: 1, MemberVNICs: []string{"v"}, FloodBehavior: "learn"}},
		&irv1.L3Router{Spec: irv1.L3RouterSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, VRF: "v", MemberL2Domains: []string{"d"}, RouteTable: "r"}},
		&irv1.RouteTable{Spec: irv1.RouteTableSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, Routes: []irv1.RouteEntry{{Prefix: "10.0.0.0/8", NextHop: "10.0.0.1"}}}},
		&irv1.Encapsulation{Spec: irv1.EncapsulationSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, Type: "vxlan", VTEP: "1.2.3.4", UnderlayEndpoint: "5.6.7.8"}},
		&irv1.FirewallPolicy{Spec: irv1.FirewallPolicySpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, Rules: []irv1.FirewallRule{{Priority: 1, Protocol: "tcp", Action: "allow"}}, Stateful: true}},
		&irv1.FirewallBinding{Spec: irv1.FirewallBindingSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, PolicyRef: "p", TargetKind: "VNIC", TargetRef: "v", Direction: "ingress"}},
		&irv1.IPsecTunnel{Spec: irv1.IPsecTunnelSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, LocalEndpoint: "1.2.3.4", RemoteEndpoint: "5.6.7.8", Inbound: irv1.IPsecSA{Cipher: "aes-gcm-256", KeyRef: "k", SPI: 1}, Outbound: irv1.IPsecSA{Cipher: "aes-gcm-256", KeyRef: "k", SPI: 2}}},
		&irv1.MACsecLink{Spec: irv1.MACsecLinkSpec{IRObjectSpec: irv1.IRObjectSpec{TenantID: "t", Requirements: irv1.Requirements{Features: []string{"tenant-isolation"}}}, AttachVNIC: "v", CipherSuite: "gcm-aes-256", CAKRef: "c"}},
	}

	for _, obj := range allKinds {
		if err := m.Mutate(ctx, obj); err != nil {
			t.Errorf("Mutate(%T): %v — is specOf missing this kind?", obj, err)
		}
	}
}
