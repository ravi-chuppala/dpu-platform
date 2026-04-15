// Package memory provides an in-memory ed25519 Signer for tests and local dev.
package memory

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"sync"

	"github.com/dpu-platform/platform/internal/kms"
)

type keyPair struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

type Signer struct {
	mu       sync.RWMutex
	keys     map[string]keyPair
	activeID string
}

// New creates a Signer pre-populated with one freshly-generated active key.
func New() (*Signer, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("memory kms: generate key: %w", err)
	}
	const id = "dev-key-1"
	return &Signer{
		keys:     map[string]keyPair{id: {pub: pub, priv: priv}},
		activeID: id,
	}, nil
}

// AddKey generates and registers an additional key under the given ID.
func (s *Signer) AddKey(id string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[id] = keyPair{pub: pub, priv: priv}
	return nil
}

// SetActive changes the active signing key ID. The previous key remains trusted.
func (s *Signer) SetActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return kms.ErrKeyNotFound
	}
	s.activeID = id
	return nil
}

// RemoveKey retires a key from the trusted set. Refuses to remove the active key.
func (s *Signer) RemoveKey(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return kms.ErrKeyNotFound
	}
	if id == s.activeID {
		return fmt.Errorf("memory kms: cannot remove active key %q", id)
	}
	delete(s.keys, id)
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
