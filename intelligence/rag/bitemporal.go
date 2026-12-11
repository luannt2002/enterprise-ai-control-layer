package rag

import (
	"slices"
	"sync"
	"time"
)

type TemporalFact struct {
	ID         string
	TenantID   string
	Subject    string
	Predicate  string
	Value      string
	ValidFrom  time.Time
	ValidTo    time.Time
	RecordedAt time.Time
}

func (f TemporalFact) ValidAt(asOf time.Time) bool {
	if !f.ValidFrom.IsZero() && asOf.Before(f.ValidFrom) {
		return false
	}
	if !f.ValidTo.IsZero() && !asOf.Before(f.ValidTo) {
		return false
	}
	return true
}

type TemporalFactStore struct {
	mu    sync.RWMutex
	facts map[string][]TemporalFact
}

func NewTemporalFactStore() *TemporalFactStore {
	return &TemporalFactStore{facts: make(map[string][]TemporalFact)}
}

func (s *TemporalFactStore) Supersede(fact TemporalFact) {
	if fact.RecordedAt.IsZero() {
		fact.RecordedAt = time.Now().UTC()
	}
	key := fact.TenantID + "|" + fact.Subject + "|" + fact.Predicate
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.facts[key]
	for i := range list {
		if list[i].ValidTo.IsZero() && !fact.ValidFrom.IsZero() && list[i].ValidFrom.Before(fact.ValidFrom) {
			list[i].ValidTo = fact.ValidFrom
		}
	}
	s.facts[key] = append(list, fact)
}

func (s *TemporalFactStore) QueryAt(tenantID, subject, predicate string, asOf time.Time) []TemporalFact {
	key := tenantID + "|" + subject + "|" + predicate
	s.mu.RLock()
	list := s.facts[key]
	var out []TemporalFact
	for _, f := range list {
		if f.ValidAt(asOf) {
			out = append(out, f)
		}
	}
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b TemporalFact) int {
		if a.RecordedAt.After(b.RecordedAt) {
			return -1
		}
		if a.RecordedAt.Before(b.RecordedAt) {
			return 1
		}
		return 0
	})
	return out
}
