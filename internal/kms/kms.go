// Package kms defines the signing abstraction used by the IR Signer admission webhook.
// The interface is deliberately small so cloud KMS (AWS, GCP, Vault, etc.) can be
// dropped in without touching callers.
package kms

import (
	"context"
	"crypto/ed25519"
	"errors"
)

var (
	ErrKeyNotFound  = errors.New("kms: key not found")
	ErrKeyNotActive = errors.New("kms: key is not active")
	ErrNoActiveKey  = errors.New("kms: no active key")
)

// Signer signs IR payloads and exposes public-key material for verification.
type Signer interface {
	// Sign signs data with the named key. Returns ErrKeyNotFound if the key
	// does not exist, ErrKeyNotActive if the key is no longer signing-eligible.
	Sign(ctx context.Context, keyID string, data []byte) ([]byte, error)

	// ActiveKeyID returns the current signing key ID.
	ActiveKeyID(ctx context.Context) (string, error)

	// ActiveKeyIDs returns all currently trusted key IDs (N-of-M during rotation).
	// Agents verify signatures against this set.
	ActiveKeyIDs(ctx context.Context) ([]string, error)

	// PublicKey returns the public key for a given key ID.
	PublicKey(ctx context.Context, keyID string) (ed25519.PublicKey, error)
}
