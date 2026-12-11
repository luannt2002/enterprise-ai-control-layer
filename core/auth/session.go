package auth

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type Session struct {
	ID        string
	Principal contracts.Principal
	IssuedAt  time.Time
	ExpiresAt time.Time
	Revoked   bool
}

func (s Session) IsActive(now time.Time) bool {
	return !s.Revoked && now.Before(s.ExpiresAt)
}

type SessionStore interface {
	Save(ctx context.Context, sess Session) error
	Get(ctx context.Context, sessionID string) (Session, error)
	Revoke(ctx context.Context, sessionID string) error
}

type MemorySessionStore struct {
	mu       sync.RWMutex
	sessions map[string]Session
	now      func() time.Time
}

func NewMemorySessionStore(now func() time.Time) *MemorySessionStore {
	if now == nil {
		now = time.Now
	}
	return &MemorySessionStore{sessions: make(map[string]Session), now: now}
}

func (s *MemorySessionStore) Save(_ context.Context, sess Session) error {
	if sess.ID == "" {
		return fmt.Errorf("session store: thiếu session_id")
	}
	if sess.ExpiresAt.IsZero() {
		return fmt.Errorf("session store: thiếu thời điểm hết hạn")
	}
	if err := sess.Principal.Validate(); err != nil {
		return err
	}
	now := s.now()
	sess.Principal = sess.Principal.Clone()
	s.mu.Lock()
	if len(s.sessions) >= 1024 {
		for id, existing := range s.sessions {
			if !existing.IsActive(now) {
				delete(s.sessions, id)
			}
		}
	}
	s.sessions[sess.ID] = sess
	s.mu.Unlock()
	return nil
}

func (s *MemorySessionStore) PurgeExpired() int {
	now := s.now()
	removed := 0
	s.mu.Lock()
	for id, sess := range s.sessions {
		if !sess.IsActive(now) {
			delete(s.sessions, id)
			removed++
		}
	}
	s.mu.Unlock()
	return removed
}

func (s *MemorySessionStore) Get(_ context.Context, sessionID string) (Session, error) {
	if sessionID == "" {
		return Session{}, fmt.Errorf("%w: thiếu session_id", ErrUnauthenticated)
	}
	s.mu.RLock()
	sess, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return Session{}, fmt.Errorf("%w: phiên không tồn tại", ErrUnauthenticated)
	}
	if sess.Revoked {
		return Session{}, fmt.Errorf("%w: phiên đã bị thu hồi", ErrUnauthenticated)
	}
	if !sess.IsActive(s.now()) {
		return Session{}, fmt.Errorf("%w: phiên đã hết hạn", ErrUnauthenticated)
	}
	sess.Principal = sess.Principal.Clone()
	return sess, nil
}

func (s *MemorySessionStore) Revoke(_ context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	s.mu.Lock()
	if sess, ok := s.sessions[sessionID]; ok {
		sess.Revoked = true
		s.sessions[sessionID] = sess
	}
	s.mu.Unlock()
	return nil
}
