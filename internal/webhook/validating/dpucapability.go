package validating

import (
	"context"
	"fmt"
	"slices"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

// DPUCapabilityValidator enforces R2 §3 invariants on DPUCapability objects:
// known vendor, tenant-isolation capability, non-empty host, and an
// attestation SPIFFE ID.
type DPUCapabilityValidator struct{}

// NewDPUCapabilityValidator constructs a DPUCapabilityValidator.
func NewDPUCapabilityValidator() *DPUCapabilityValidator { return &DPUCapabilityValidator{} }

var knownDPUVendors = []string{"bluefield", "intel-ipu", "xsight"}

// Validate enforces the DPUCapability admission invariants.
func (v *DPUCapabilityValidator) Validate(_ context.Context, obj interface{}) error {
	cap, ok := obj.(*irv1.DPUCapability)
	if !ok {
		return fmt.Errorf("validate: expected *irv1.DPUCapability, got %T", obj)
	}
	if !slices.Contains(knownDPUVendors, cap.Spec.Vendor) {
		return fmt.Errorf("validate: unknown vendor %q (must be one of %v)", cap.Spec.Vendor, knownDPUVendors)
	}
	if !slices.Contains(cap.Spec.Features, "tenant-isolation") {
		return fmt.Errorf("validate: spec.features must include 'tenant-isolation'")
	}
	if cap.Spec.Attestation.SPIFFEID == "" {
		return fmt.Errorf("validate: spec.attestation.spiffeID must be non-empty (SPIFFE ID required)")
	}
	if cap.Spec.Host == "" {
		return fmt.Errorf("validate: spec.host must be non-empty")
	}
	return nil
}
