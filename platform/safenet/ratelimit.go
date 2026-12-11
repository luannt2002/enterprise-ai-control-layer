package safenet

import (
	"sync"
	"time"
)

type fixedBucket struct {
	count int
	reset time.Time
}

type FixedWindowCounter struct {
	mu        sync.Mutex
	window    time.Duration
	sweepAt   int
	maxKeys   int
	lastSweep time.Time
	now       func() time.Time
	buckets   map[string]fixedBucket
}

func NewFixedWindowCounter(window time.Duration, sweepAt int) *FixedWindowCounter {
	if window <= 0 {
		window = time.Minute
	}
	if sweepAt <= 0 {
		sweepAt = 5000
	}
	return &FixedWindowCounter{
		window:  window,
		sweepAt: sweepAt,
		maxKeys: sweepAt * 4,
		now:     time.Now,
		buckets: make(map[string]fixedBucket),
	}
}

func (c *FixedWindowCounter) Hit(key string, limit int) (allowed bool, count int, retryAfter time.Duration, prevSuppressed int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if len(c.buckets) >= c.sweepAt && (c.lastSweep.IsZero() || now.Sub(c.lastSweep) >= c.window/2) {
		c.lastSweep = now
		for k, b := range c.buckets {
			if !now.Before(b.reset) {
				delete(c.buckets, k)
			}
		}
	}
	b, ok := c.buckets[key]
	if !ok || !now.Before(b.reset) {
		if !ok && c.maxKeys > 0 && len(c.buckets) >= c.maxKeys {
			return false, limit + 1, c.window, 0
		}
		if ok && b.count > limit && limit > 0 {
			prevSuppressed = b.count - limit
		}
		b = fixedBucket{count: 1, reset: now.Add(c.window)}
		c.buckets[key] = b
		return limit <= 0 || 1 <= limit, 1, 0, prevSuppressed
	}
	b.count++
	c.buckets[key] = b
	if limit > 0 && b.count > limit {
		return false, b.count, b.reset.Sub(now), 0
	}
	return true, b.count, 0, 0
}

type TwoTierLimiter struct {
	counter   *FixedWindowCounter
	globalCap int
	perKeyCap int
}

func NewTwoTierLimiter(window time.Duration, globalIPCap, perKeyIPCap int) *TwoTierLimiter {
	return &TwoTierLimiter{
		counter:   NewFixedWindowCounter(window, 5000),
		globalCap: globalIPCap,
		perKeyCap: perKeyIPCap,
	}
}

func (l *TwoTierLimiter) Allow(ip, key string) (bool, time.Duration) {
	ok, _, retry, _ := l.counter.Hit("*|"+ip, l.globalCap)
	if !ok {
		return false, retry
	}
	ok, _, retry, _ = l.counter.Hit(key+"|"+ip, l.perKeyCap)
	return ok, retry
}
