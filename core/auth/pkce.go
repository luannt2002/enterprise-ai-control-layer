package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrStateNotFound = errors.New("auth: oauth state not found or expired")
	ErrInvalidState  = errors.New("auth: oauth state and verifier are required")
)

func GeneratePKCEVerifier() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func PKCEChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func GenerateOAuthState() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

type PendingOAuthState struct {
	Verifier  string
	Redirect  string
	ExpiresAt time.Time
}

type PendingStateStore struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxEntries int
	now        func() time.Time
	entries    map[string]PendingOAuthState
	order      []string
}

func NewPendingStateStore(ttl time.Duration, maxEntries int) *PendingStateStore {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if maxEntries <= 0 {
		maxEntries = 1000
	}
	return &PendingStateStore{
		ttl:        ttl,
		maxEntries: maxEntries,
		now:        time.Now,
		entries:    make(map[string]PendingOAuthState),
	}
}

func (s *PendingStateStore) Put(state, verifier, redirect string) error {
	if strings.TrimSpace(state) == "" || strings.TrimSpace(verifier) == "" {
		return ErrInvalidState
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.evictExpiredLocked(now)
	if _, exists := s.entries[state]; exists {
		for i, k := range s.order {
			if k == state {
				s.order = append(s.order[:i], s.order[i+1:]...)
				break
			}
		}
	}
	for len(s.entries) >= s.maxEntries && len(s.order) > 0 {
		oldest := s.order[0]
		s.order = s.order[1:]
		delete(s.entries, oldest)
	}
	s.entries[state] = PendingOAuthState{
		Verifier:  verifier,
		Redirect:  redirect,
		ExpiresAt: now.Add(s.ttl),
	}
	s.order = append(s.order, state)
	return nil
}

func (s *PendingStateStore) Take(state string) (PendingOAuthState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	item, ok := s.entries[state]
	delete(s.entries, state)
	if !ok || !now.Before(item.ExpiresAt) {
		return PendingOAuthState{}, ErrStateNotFound
	}
	return item, nil
}

func (s *PendingStateStore) evictExpiredLocked(now time.Time) {
	kept := s.order[:0]
	for _, k := range s.order {
		item, ok := s.entries[k]
		if !ok || !now.Before(item.ExpiresAt) {
			delete(s.entries, k)
			continue
		}
		kept = append(kept, k)
	}
	s.order = kept
}
