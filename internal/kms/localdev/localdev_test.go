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

// Regression: /cso Finding #3 — when multiple keys exist on disk and no
// persisted active marker, Open picked via Go's randomized map iteration.
// Restart could silently revert to a retired key, extending the compromise
// window for any key the operator thought they'd rotated away from.
// Active-key identity must be persisted to disk and survive reopen.
func TestActiveKeyPersistsAcrossReopenWithMultipleKeys(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	// First open: creates dev-key-1, writes the active marker.
	s1, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	firstActive, err := s1.ActiveKeyID(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyID on first: %v", err)
	}

	// Plant a second key in the same directory so the active-selection
	// branch in Open has something to pick between.
	dir2 := t.TempDir()
	s2, err := localdev.Open(dir2)
	if err != nil {
		t.Fatalf("second Open (for second key): %v", err)
	}
	secondID, _ := s2.ActiveKeyID(ctx)
	data, err := os.ReadFile(filepath.Join(dir2, secondID+".pem"))
	if err != nil {
		t.Fatalf("read second key: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dev-key-2.pem"), data, 0o600); err != nil {
		t.Fatalf("plant second key: %v", err)
	}

	// Reopen 20 times: without the active marker, Go map iteration would
	// flip the active ID about half the time. With the marker, every
	// reopen must return firstActive.
	for i := 0; i < 20; i++ {
		s, err := localdev.Open(dir)
		if err != nil {
			t.Fatalf("reopen %d: %v", i, err)
		}
		got, err := s.ActiveKeyID(ctx)
		if err != nil {
			t.Fatalf("ActiveKeyID iter %d: %v", i, err)
		}
		if got != firstActive {
			t.Fatalf("active key flipped on reopen %d: got %q want %q", i, got, firstActive)
		}
	}
}

// SetActive must also persist so subsequent reopens pick up the new choice.
func TestSetActivePersistsAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	if _, err := localdev.Open(dir); err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Plant a second key.
	dir2 := t.TempDir()
	s2, err := localdev.Open(dir2)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	secondID, _ := s2.ActiveKeyID(ctx)
	data, err := os.ReadFile(filepath.Join(dir2, secondID+".pem"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dev-key-2.pem"), data, 0o600); err != nil {
		t.Fatalf("plant: %v", err)
	}

	// Reload with both keys, set active to dev-key-2, reopen, assert.
	s3, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("reopen with 2 keys: %v", err)
	}
	if err := s3.SetActive("dev-key-2"); err != nil {
		t.Fatalf("SetActive: %v", err)
	}

	s4, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("reopen after SetActive: %v", err)
	}
	got, _ := s4.ActiveKeyID(ctx)
	if got != "dev-key-2" {
		t.Fatalf("active did not persist: got %q want dev-key-2", got)
	}
}
