package memory_test

import (
	"context"
	"crypto/ed25519"
	"errors"
	"testing"

	"github.com/dpu-platform/platform/internal/kms"
	"github.com/dpu-platform/platform/internal/kms/memory"
)

func TestSignAndVerifyWithActiveKey(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	keyID, err := s.ActiveKeyID(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyID: %v", err)
	}
	if keyID == "" {
		t.Fatalf("expected non-empty active key ID")
	}

	data := []byte("hello-ir")
	sig, err := s.Sign(ctx, keyID, data)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	pub, err := s.PublicKey(ctx, keyID)
	if err != nil {
		t.Fatalf("PublicKey: %v", err)
	}
	if !ed25519.Verify(pub, data, sig) {
		t.Fatalf("signature did not verify")
	}
}

func TestSignUnknownKeyReturnsErrKeyNotFound(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	_, err = s.Sign(ctx, "no-such-key", []byte("x"))
	if !errors.Is(err, kms.ErrKeyNotFound) {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestActiveKeyIDsIncludesAllTrusted(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	if err := s.AddKey("dev-key-2"); err != nil {
		t.Fatalf("AddKey: %v", err)
	}
	ids, err := s.ActiveKeyIDs(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyIDs: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 keys, got %v", ids)
	}
}

// R2 §8 N-of-M rotation: signature made with old active key must still verify
// while the old key remains in the trusted set.
func TestSignatureVerifiesAfterActiveKeyRotation(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	oldID, _ := s.ActiveKeyID(ctx)
	data := []byte("ir-payload")
	sig, err := s.Sign(ctx, oldID, data)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	if err := s.AddKey("dev-key-2"); err != nil {
		t.Fatalf("AddKey: %v", err)
	}
	if err := s.SetActive("dev-key-2"); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	newID, _ := s.ActiveKeyID(ctx)
	if newID == oldID {
		t.Fatalf("active key did not rotate")
	}

	// Old signature MUST still verify via the still-trusted old public key.
	pub, err := s.PublicKey(ctx, oldID)
	if err != nil {
		t.Fatalf("PublicKey old: %v", err)
	}
	if !ed25519.Verify(pub, data, sig) {
		t.Fatalf("post-rotation: old signature no longer verifies against old pubkey")
	}
}

// R2 §8: once a key is removed from the trust bundle, its signatures stop verifying.
func TestSignatureRejectedAfterKeyRemoval(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	if err := s.AddKey("dev-key-2"); err != nil {
		t.Fatalf("AddKey: %v", err)
	}
	_ = s.SetActive("dev-key-2")

	if err := s.RemoveKey("dev-key-1"); err != nil {
		t.Fatalf("RemoveKey: %v", err)
	}
	if _, err := s.PublicKey(ctx, "dev-key-1"); !errors.Is(err, kms.ErrKeyNotFound) {
		t.Fatalf("expected removed key to be unknown, got %v", err)
	}
}
