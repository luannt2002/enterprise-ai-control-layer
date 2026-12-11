package safenet

import (
	"context"
	"time"
)

type WindowCounterStore interface {
	IncrementWindow(ctx context.Context, key string, window time.Duration, limit int) (allowed bool, retryAfter time.Duration, err error)
}

type MemoryWindowStore struct {
	counter *FixedWindowCounter
}

func NewMemoryWindowStore(window time.Duration, sweepAt int) *MemoryWindowStore {
	return &MemoryWindowStore{counter: NewFixedWindowCounter(window, sweepAt)}
}

func (m *MemoryWindowStore) IncrementWindow(_ context.Context, key string, _ time.Duration, limit int) (bool, time.Duration, error) {
	ok, _, retry, _ := m.counter.Hit(key, limit)
	return ok, retry, nil
}

type DistributedTwoTierLimiter struct {
	store     WindowCounterStore
	window    time.Duration
	globalCap int
	perKeyCap int
}

func NewDistributedTwoTierLimiter(store WindowCounterStore, window time.Duration, globalIPCap, perKeyIPCap int) *DistributedTwoTierLimiter {
	if window <= 0 {
		window = time.Minute
	}
	if store == nil {
		store = NewMemoryWindowStore(window, 5000)
	}
	return &DistributedTwoTierLimiter{
		store:     store,
		window:    window,
		globalCap: globalIPCap,
		perKeyCap: perKeyIPCap,
	}
}

func (l *DistributedTwoTierLimiter) Allow(ctx context.Context, ip, key string) (bool, time.Duration, error) {
	ok, retry, err := l.store.IncrementWindow(ctx, "*|"+ip, l.window, l.globalCap)
	if err != nil || !ok {
		return ok, retry, err
	}
	return l.store.IncrementWindow(ctx, key+"|"+ip, l.window, l.perKeyCap)
}
