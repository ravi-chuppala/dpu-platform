// Package validating implements admission validators for IR and tenant kinds.
package validating

import (
	"context"
	"fmt"
	"slices"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

// IRObjectValidator validates the common IRObjectSpec envelope on all IR kinds.
type IRObjectValidator struct{}

// NewIRObjectValidator constructs an IRObjectValidator.
func NewIRObjectValidator() *IRObjectValidator { return &IRObjectValidator{} }

// irSpecAccessor is implemented by every IR kind so the validator can reach
// the common envelope without type-switching on every kind.
type irSpecAccessor interface {
	IRSpec() *irv1.IRObjectSpec
}

// Validate enforces the envelope invariants every IR kind must satisfy:
// non-empty TenantID, at least one required feature, and the R2 §3
// tenant-isolation capability.
func (v *IRObjectValidator) Validate(_ context.Context, obj interface{}) error {
	acc, ok := obj.(irSpecAccessor)
	if !ok {
		return fmt.Errorf("validate: %T does not expose IRSpec()", obj)
	}
	spec := acc.IRSpec()
	if spec == nil {
		return fmt.Errorf("validate: IRSpec() returned nil")
	}
	if spec.TenantID == "" {
		return fmt.Errorf("validate: tenantID must be non-empty")
	}
	if len(spec.Requirements.Features) == 0 {
		return fmt.Errorf("validate: requirements.features must be non-empty")
	}
	if !slices.Contains(spec.Requirements.Features, "tenant-isolation") {
		return fmt.Errorf("validate: requirements.features must include 'tenant-isolation'")
	}
	return nil
}
