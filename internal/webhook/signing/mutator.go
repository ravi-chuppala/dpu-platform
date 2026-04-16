// Package signing implements the IR admission mutating webhook that stamps
// a detached ed25519 signature onto every IR object's spec. The canonical
// form (see internal/sign) is computed over the full parent spec with the
// envelope-level signature field removed, ensuring the webhook's output is
// deterministic and verifiable by downstream agents.
package signing

import (
	"context"
	"encoding/json"
	"fmt"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms"
	"github.com/dpu-platform/platform/internal/sign"
)

// specSetter is implemented by every IR kind. It exposes a pointer to the
// embedded IRObjectSpec so the mutator can read/write the Signature field.
type specSetter interface {
	IRSpec() *irv1.IRObjectSpec
}

// Mutator signs IR objects by canonicalizing their full spec and writing an
// ed25519 signature into spec.signature.
type Mutator struct {
	signer kms.Signer
}

// NewMutator returns a Mutator that signs with the given KMS.
func NewMutator(s kms.Signer) *Mutator {
	return &Mutator{signer: s}
}

// Mutate canonicalizes obj's full parent spec, signs it with the active KMS
// key, and writes the resulting Signature onto spec.Signature. Any existing
// signature is discarded before signing so rotations and re-admission both
// produce fresh material.
func (m *Mutator) Mutate(ctx context.Context, obj interface{}) error {
	accessor, ok := obj.(specSetter)
	if !ok {
		return fmt.Errorf("signing: object %T does not implement IRSpec()", obj)
	}

	// Clear any stale signature before canonicalizing. writeCanonical's
	// envelope-level filter drops it anyway, but clearing avoids depending
	// on that behavior and keeps the returned object tidy if we return early.
	accessor.IRSpec().Signature = nil

	parent, err := specOf(obj)
	if err != nil {
		return err
	}

	// Marshal the full parent spec (carries kind-specific fields like
	// VNIC.MACAddress) and unmarshal into a generic map so Canonical can
	// walk it uniformly.
	raw, err := json.Marshal(parent)
	if err != nil {
		return fmt.Errorf("signing: marshal spec: %w", err)
	}
	var specMap map[string]interface{}
	if err := json.Unmarshal(raw, &specMap); err != nil {
		return fmt.Errorf("signing: unmarshal spec: %w", err)
	}

	sig, err := sign.SignSpec(ctx, m.signer, specMap)
	if err != nil {
		return fmt.Errorf("signing: sign spec: %w", err)
	}

	accessor.IRSpec().Signature = sig
	return nil
}

// specOf returns the parent .Spec value for each known IR kind. Adding a
// new kind requires extending this switch (and the list in Task 20 of the
// IR CRD foundation plan).
func specOf(obj interface{}) (interface{}, error) {
	switch o := obj.(type) {
	case *irv1.VNIC:
		return o.Spec, nil
	case *irv1.L2Domain:
		return o.Spec, nil
	case *irv1.L3Router:
		return o.Spec, nil
	case *irv1.RouteTable:
		return o.Spec, nil
	case *irv1.Encapsulation:
		return o.Spec, nil
	case *irv1.FirewallPolicy:
		return o.Spec, nil
	case *irv1.FirewallBinding:
		return o.Spec, nil
	case *irv1.IPsecTunnel:
		return o.Spec, nil
	case *irv1.MACsecLink:
		return o.Spec, nil
	default:
		return nil, fmt.Errorf("signing: unsupported IR kind %T", obj)
	}
}
