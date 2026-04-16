// Package localdev provides a disk-backed ed25519 Signer for development.
// Keys are stored as PEM files in a directory; never use in production.
//
// Active-key identity is persisted in a file named "active" in the same
// directory. Without that file, a restart with multiple keys on disk would
// pick "active" via Go's randomized map iteration — silently reverting to
// a retired key is a rotation-semantics bug (/cso Finding #3, 2026-04-15).
package localdev

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/dpu-platform/platform/internal/kms"
)

// activeFilename is the plain-text marker inside the KMS directory that
// records which key ID is currently signing-eligible.
const activeFilename = "active"

type keyPair struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

type Signer struct {
	mu       sync.RWMutex
	dir      string
	keys     map[string]keyPair
	activeID string
}

// Open loads all key files from dir. If no keys exist, a bootstrap key is
// created and persisted as the active key. If keys exist but no "active"
// marker is present, the lexicographically-smallest key ID becomes active
// and the marker is written. If the "active" marker points to a key that
// doesn't exist on disk, Open returns an error rather than silently
// picking a different key.
func Open(dir string) (*Signer, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("localdev: mkdir: %w", err)
	}
	s := &Signer{dir: dir, keys: map[string]keyPair{}}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("localdev: read dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".pem") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".pem")
		if err := s.loadKey(id); err != nil {
			return nil, err
		}
	}

	// No keys → bootstrap one and persist it as active.
	if len(s.keys) == 0 {
		if err := s.generateKey("dev-key-1"); err != nil {
			return nil, err
		}
		if err := s.writeActive("dev-key-1"); err != nil {
			return nil, err
		}
		s.activeID = "dev-key-1"
		return s, nil
	}

	// Keys exist: read the active marker if present.
	active, err := s.readActive()
	if err != nil {
		return nil, err
	}
	if active != "" {
		if _, ok := s.keys[active]; !ok {
			return nil, fmt.Errorf("localdev: active=%q but no matching key file in %s", active, dir)
		}
		s.activeID = active
		return s, nil
	}

	// No marker + existing keys: pick deterministically (lex-smallest) and
	// persist the choice so reopens are stable.
	ids := make([]string, 0, len(s.keys))
	for id := range s.keys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	s.activeID = ids[0]
	if err := s.writeActive(s.activeID); err != nil {
		return nil, err
	}
	return s, nil
}

// SetActive changes the active signing key ID and persists the choice.
// Returns kms.ErrKeyNotFound if the id is not loaded.
func (s *Signer) SetActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return kms.ErrKeyNotFound
	}
	if err := s.writeActive(id); err != nil {
		return err
	}
	s.activeID = id
	return nil
}

func (s *Signer) loadKey(id string) error {
	path := filepath.Join(s.dir, id+".pem")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("localdev: read %s: %w", path, err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("localdev: %s: not a PEM block", path)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("localdev: %s: parse: %w", path, err)
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return fmt.Errorf("localdev: %s: not ed25519", path)
	}
	s.keys[id] = keyPair{pub: priv.Public().(ed25519.PublicKey), priv: priv}
	return nil
}

func (s *Signer) generateKey(id string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return err
	}
	block := &pem.Block{Type: "PRIVATE KEY", Bytes: der}
	path := filepath.Join(s.dir, id+".pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		return err
	}
	s.keys[id] = keyPair{pub: pub, priv: priv}
	return nil
}

// readActive returns the persisted active key ID, or "" if the marker file
// is absent. Whitespace is trimmed. Errors other than "not exist" are
// surfaced so callers see filesystem problems instead of silent fallback.
func (s *Signer) readActive() (string, error) {
	path := filepath.Join(s.dir, activeFilename)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("localdev: read active marker: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

// writeActive persists the given key ID as the active-key marker on disk.
// File mode matches private-key files (0o600) out of caution — while the
// marker is not secret, colocating permissions simplifies the security
// story for the KMS directory as a whole.
func (s *Signer) writeActive(id string) error {
	path := filepath.Join(s.dir, activeFilename)
	return os.WriteFile(path, []byte(id+"\n"), 0o600)
}

func (s *Signer) Sign(_ context.Context, keyID string, data []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kp, ok := s.keys[keyID]
	if !ok {
		return nil, kms.ErrKeyNotFound
	}
	return ed25519.Sign(kp.priv, data), nil
}

func (s *Signer) ActiveKeyID(_ context.Context) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activeID == "" {
		return "", kms.ErrNoActiveKey
	}
	return s.activeID, nil
}

func (s *Signer) ActiveKeyIDs(_ context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.keys))
	for id := range s.keys {
		ids = append(ids, id)
	}
	sort.Strings(ids) // deterministic order — helps tests and debugging
	return ids, nil
}

func (s *Signer) PublicKey(_ context.Context, keyID string) (ed25519.PublicKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kp, ok := s.keys[keyID]
	if !ok {
		return nil, kms.ErrKeyNotFound
	}
	return kp.pub, nil
}
