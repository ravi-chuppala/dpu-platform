package validating

import (
	"context"
	"fmt"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
)

// NetworkIntentValidator admits NetworkIntent objects by enforcing the
// required-field invariants plus an existence check against the SKU catalog.
// Parameter-schema validation against the SKU's JSON schema is handled in a
// later task; this validator only confirms the referenced SKU is registered.
type NetworkIntentValidator struct {
	catalog SKULookup
}

// NewNetworkIntentValidator constructs a NetworkIntentValidator backed by the
// given SKULookup (typically a lister-backed catalog in production, a
// FakeSKULookup in tests).
func NewNetworkIntentValidator(catalog SKULookup) *NetworkIntentValidator {
	return &NetworkIntentValidator{catalog: catalog}
}

// Validate rejects NetworkIntent objects with empty SKU/Region or a SKU that
// is not registered in the catalog. Per R2 eng-review Finding #3, a lookup
// error is treated as a rejection (we fail closed rather than admit a
// NetworkIntent whose SKU we cannot confirm).
func (v *NetworkIntentValidator) Validate(ctx context.Context, obj interface{}) error {
	ni, ok := obj.(*tenantv1.NetworkIntent)
	if !ok {
		return fmt.Errorf("validate: expected *tenant.v1.NetworkIntent, got %T", obj)
	}
	if ni.Spec.SKU == "" {
		return fmt.Errorf("validate: spec.sku must be non-empty")
	}
	if ni.Spec.Region == "" {
		return fmt.Errorf("validate: spec.region must be non-empty")
	}
	exists, err := v.catalog.Exists(ctx, ni.Spec.SKU)
	if err != nil {
		return fmt.Errorf("validate: SKU %q lookup failed: %w", ni.Spec.SKU, err)
	}
	if !exists {
		return fmt.Errorf("validate: SKU %q is not registered in the catalog", ni.Spec.SKU)
	}
	return nil
}
