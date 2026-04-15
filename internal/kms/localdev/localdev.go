// Package localdev provides a disk-backed ed25519 Signer for development.
// Keys are stored as PEM files in a directory; never use in production.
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
	"strings"
	"sync"

	"github.com/dpu-platform/platform/internal/kms"
)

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

// Open loads all key files from dir. If no keys exist, a bootstrap key is created.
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
	if len(s.keys) == 0 {
		if err := s.generateKey("dev-key-1"); err != nil {
			return nil, err
		}
		s.activeID = "dev-key-1"
	} else if s.activeID == "" {
		for id := range s.keys {
			s.activeID = id
			break
		}
	}
	return s, nil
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
