package main

import (
	"context"
	"encoding/json"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"github.com/dpu-platform/platform/internal/kms/localdev"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// makeAdmissionRequest builds an admission.Request from an object and GVK kind.
func makeAdmissionRequest(t *testing.T, obj interface{}, kind string, group string) admission.Request {
	t.Helper()
	raw, err := json.Marshal(obj)
	if err != nil {
		t.Fatalf("marshal object: %v", err)
	}
	return admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			UID: "test-uid",
			Kind: metav1.GroupVersionKind{
				Group:   group,
				Version: "v1",
				Kind:    kind,
			},
			Object: runtime.RawExtension{Raw: raw},
		},
	}
}

func TestVNICValidatorRejectsMissingTenantIsolation(t *testing.T) {
	vnic := &irv1.VNIC{
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID: "tenant-1",
				Requirements: irv1.Requirements{
					Features: []string{"vxlan"}, // missing tenant-isolation
				},
			},
			MACAddress:  "00:11:22:33:44:55",
			AttachPoint: "sf0",
		},
	}
	req := makeAdmissionRequest(t, vnic, "VNIC", "ir.dpu.platform")

	h := &vnicValidator{}
	resp := h.Handle(context.Background(), req)
	if resp.Allowed {
		t.Fatalf("expected request to be denied, got allowed")
	}
	if resp.Result == nil {
		t.Fatalf("expected Result to be set")
	}
	if resp.Result.Code != 403 {
		t.Errorf("expected HTTP 403, got %d", resp.Result.Code)
	}
}

func TestSigningHandlerAddsSignaturePatch(t *testing.T) {
	dir := t.TempDir()
	signer, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("open localdev signer: %v", err)
	}
	mut := signing.NewMutator(signer)

	vnic := &irv1.VNIC{
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID: "tenant-1",
				Requirements: irv1.Requirements{
					Features: []string{"vxlan", "tenant-isolation"},
				},
			},
			MACAddress:  "00:11:22:33:44:55",
			AttachPoint: "sf0",
		},
	}
	req := makeAdmissionRequest(t, vnic, "VNIC", "ir.dpu.platform")

	h := &signingHandler{mut: mut}
	resp := h.Handle(context.Background(), req)
	if !resp.Allowed {
		t.Fatalf("expected request to be allowed, got denied: %v", resp.Result)
	}
	if len(resp.Patches) == 0 {
		t.Fatalf("expected patches to be present (signature should be added)")
	}
}

func TestNetworkIntentValidatorRejectsUnknownSKU(t *testing.T) {
	catalog := validating.FakeSKULookup{
		"network-std": {},
	}

	ni := &tenantv1.NetworkIntent{
		Spec: tenantv1.NetworkIntentSpec{
			SKU:    "nonexistent-sku",
			Region: "us-east-1",
		},
	}
	req := makeAdmissionRequest(t, ni, "NetworkIntent", "tenant.dpu.platform")

	h := &networkIntentValidator{catalog: catalog}
	resp := h.Handle(context.Background(), req)
	if resp.Allowed {
		t.Fatalf("expected request to be denied for unknown SKU, got allowed")
	}
	if resp.Result == nil {
		t.Fatalf("expected Result to be set")
	}
	if resp.Result.Code != 403 {
		t.Errorf("expected HTTP 403, got %d", resp.Result.Code)
	}
}

func TestDPUCapabilityValidatorRejectsMissingTenantIsolation(t *testing.T) {
	cap := &irv1.DPUCapability{
		Spec: irv1.DPUCapabilitySpec{
			Vendor:   "bluefield",
			Model:    "bf3",
			Features: []string{"vxlan"}, // missing tenant-isolation
			Host:     "host-1",
			Shard:    "shard-1",
			Attestation: irv1.AttestationInfo{
				SPIFFEID: "spiffe://example.org/dpu/bf3-1",
			},
		},
	}
	req := makeAdmissionRequest(t, cap, "DPUCapability", "ir.dpu.platform")

	h := &dpuCapabilityValidator{}
	resp := h.Handle(context.Background(), req)
	if resp.Allowed {
		t.Fatalf("expected request to be denied for missing tenant-isolation, got allowed")
	}
	if resp.Result == nil {
		t.Fatalf("expected Result to be set")
	}
	if resp.Result.Code != 403 {
		t.Errorf("expected HTTP 403, got %d", resp.Result.Code)
	}
}
