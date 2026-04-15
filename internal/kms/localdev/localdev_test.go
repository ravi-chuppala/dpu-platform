package localdev_test

import (
	"context"
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"

	"github.com/dpu-platform/platform/internal/kms/localdev"
)

func TestDiskSignerPersistsKeyAcrossLoad(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	s1, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("Open first time: %v", err)
	}
	keyID, err := s1.ActiveKeyID(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyID: %v", err)
	}
	pub1, err := s1.PublicKey(ctx, keyID)
	if err != nil {
		t.Fatalf("PublicKey: %v", err)
	}

	s2, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("Open second time: %v", err)
	}
	pub2, err := s2.PublicKey(ctx, keyID)
	if err != nil {
		t.Fatalf("PublicKey second: %v", err)
	}
	if !ed25519Equal(pub1, pub2) {
		t.Fatalf("pubkey changed across Open: %x vs %x", pub1, pub2)
	}

	// Verify file exists on disk.
	if _, err := os.Stat(filepath.Join(dir, "dev-key-1.pem")); err != nil {
		t.Fatalf("expected key file on disk: %v", err)
	}
}

func ed25519Equal(a, b ed25519.PublicKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
