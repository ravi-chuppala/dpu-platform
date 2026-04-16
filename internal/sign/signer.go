package sign

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms"
)

// ErrInvalidSignature is returned when signature verification fails for any
// reason (unknown key, malformed value, or cryptographic mismatch). Callers
// can use errors.Is to check for it.
var ErrInvalidSignature = errors.New("sign: signature verification failed")

// SignSpec canonicalizes spec and signs it with the KMS's current active key.
// The returned Signature carries the active keyID and the base64-encoded
// ed25519 signature bytes.
func SignSpec(ctx context.Context, s kms.Signer, spec interface{}) (*irv1.Signature, error) {
	keyID, err := s.ActiveKeyID(ctx)
	if err != nil {
		return nil, fmt.Errorf("sign: active key: %w", err)
	}
	canon, err := Canonical(spec)
	if err != nil {
		return nil, fmt.Errorf("sign: canonical: %w", err)
	}
	raw, err := s.Sign(ctx, keyID, canon)
	if err != nil {
		return nil, fmt.Errorf("sign: kms sign: %w", err)
	}
	return &irv1.Signature{
		KeyID: keyID,
		Value: base64.StdEncoding.EncodeToString(raw),
	}, nil
}

// VerifySpec recanonicalizes spec and verifies the signature against the key
// named in sig.KeyID. Returns ErrInvalidSignature if sig is nil, the key is
// unknown, the value is not valid base64, or the signature does not verify.
func VerifySpec(ctx context.Context, s kms.Signer, spec interface{}, sig *irv1.Signature) error {
	if sig == nil {
		return fmt.Errorf("%w: nil signature", ErrInvalidSignature)
	}
	pub, err := s.PublicKey(ctx, sig.KeyID)
	if err != nil {
		return fmt.Errorf("%w: lookup key %s: %v", ErrInvalidSignature, sig.KeyID, err)
	}
	raw, err := base64.StdEncoding.DecodeString(sig.Value)
	if err != nil {
		return fmt.Errorf("%w: decode: %v", ErrInvalidSignature, err)
	}
	canon, err := Canonical(spec)
	if err != nil {
		return fmt.Errorf("sign: canonical: %w", err)
	}
	if !ed25519.Verify(pub, canon, raw) {
		return ErrInvalidSignature
	}
	return nil
}
