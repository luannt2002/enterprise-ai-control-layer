package models

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var (
	quotaOutageRe = regexp.MustCompile(`(?i)quota|rate.?limit|usage.?limit|spending.?limit|insufficient|credit|balance|exceeded`)
	timeoutErrRe  = regexp.MustCompile(`(?i)timeout|timed.?out|deadline.?exceeded|context.?canceled|aborted`)
	transientRe   = regexp.MustCompile(`(?i)econnreset|econnrefused|eof|connection.?reset|temporarily.?unavailable|overloaded|bad.?gateway|service.?unavailable`)
)

func IsProviderOutage(status int, errMsg string) bool {
	if status == 401 || status == 402 || status == 403 || status == 408 || status == 429 || status >= 500 {
		return true
	}
	if status == 400 && quotaOutageRe.MatchString(errMsg) {
		return true
	}
	return status == 0 && (timeoutErrRe.MatchString(errMsg) || transientRe.MatchString(errMsg))
}

func IsQuickRetryable(status int, errMsg string) bool {
	if timeoutErrRe.MatchString(errMsg) || quotaOutageRe.MatchString(errMsg) {
		return false
	}
	if status == 429 || status >= 500 {
		return true
	}
	return status == 0 && transientRe.MatchString(errMsg)
}

type ProviderCircuitBreaker struct {
	mu       sync.RWMutex
	cooldown time.Duration
	now      func() time.Time
	downTil  map[string]time.Time
}

func NewProviderCircuitBreaker(cooldown time.Duration) *ProviderCircuitBreaker {
	if cooldown <= 0 {
		cooldown = 60 * time.Second
	}
	return &ProviderCircuitBreaker{
		cooldown: cooldown,
		now:      time.Now,
		downTil:  make(map[string]time.Time),
	}
}

func (cb *ProviderCircuitBreaker) IsOpen(provider string) bool {
	cb.mu.RLock()
	until, ok := cb.downTil[provider]
	cb.mu.RUnlock()
	if !ok {
		return false
	}
	return cb.now().Before(until)
}

func (cb *ProviderCircuitBreaker) Trip(provider string) {
	cb.mu.Lock()
	cb.downTil[provider] = cb.now().Add(cb.cooldown)
	cb.mu.Unlock()
}

func (cb *ProviderCircuitBreaker) Reset(provider string) {
	cb.mu.Lock()
	delete(cb.downTil, provider)
	cb.mu.Unlock()
}

type ProviderBackend struct {
	Provider string
	Gateway  Gateway
}

type FailoverGateway struct {
	Backends   []ProviderBackend
	Breaker    *ProviderCircuitBreaker
	BYOKStrict bool
}

func (f *FailoverGateway) Name() string {
	if len(f.Backends) == 0 {
		return ""
	}
	return f.Backends[0].Provider
}

func (f *FailoverGateway) Generate(ctx context.Context, req Request) (contracts.Draft, error) {
	if len(f.Backends) == 0 {
		return contracts.Draft{}, contracts.Errorf(contracts.FaultCode, "failover gateway has no configured backends")
	}
	if f.BYOKStrict {
		return f.Backends[0].Gateway.Generate(ctx, req)
	}
	order := f.orderedBackends()
	var lastErr error
	for _, b := range order {
		draft, err := b.Gateway.Generate(ctx, req)
		if err == nil {
			if f.Breaker != nil {
				f.Breaker.Reset(b.Provider)
			}
			return draft, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return contracts.Draft{}, err
		}
		if !isGatewayOutage(err) {
			return contracts.Draft{}, err
		}
		if f.Breaker != nil {
			f.Breaker.Trip(b.Provider)
		}
	}
	return contracts.Draft{}, lastErr
}

func (f *FailoverGateway) orderedBackends() []ProviderBackend {
	if f.Breaker == nil || len(f.Backends) <= 1 {
		return f.Backends
	}
	healthy := make([]ProviderBackend, 0, len(f.Backends))
	cooling := make([]ProviderBackend, 0, len(f.Backends))
	for _, b := range f.Backends {
		if f.Breaker.IsOpen(b.Provider) {
			cooling = append(cooling, b)
		} else {
			healthy = append(healthy, b)
		}
	}
	return append(healthy, cooling...)
}

func isGatewayOutage(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	label := contracts.FaultOf(err)
	if strings.HasPrefix(label, "infra:") {
		return true
	}
	if strings.HasPrefix(label, "third_party:") && !strings.HasSuffix(label, ":"+contracts.KindBadResponse) {
		return true
	}
	msg := err.Error()
	return IsProviderOutage(0, msg) || quotaOutageRe.MatchString(msg) || strings.Contains(msg, "HTTP 5") || strings.Contains(msg, "HTTP 429")
}
