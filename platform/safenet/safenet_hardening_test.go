package safenet

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestSafeNetHardeningInitialRequestValidationAndRateLimitCap(t *testing.T) {
	client := NewClient(Options{RequireHTTPS: true, Timeout: time.Second})
	if _, err := client.Get("http://example.com/resource"); !errors.Is(err, ErrInvalidScheme) {
		t.Fatalf("RequireHTTPS must reject initial http:// request with ErrInvalidScheme, got %v", err)
	}
	if _, err := client.Get("https://user:pass@example.com/resource"); !errors.Is(err, ErrUserinfo) {
		t.Fatalf("NewClient must reject initial URL with userinfo, got %v", err)
	}

	counter := NewFixedWindowCounter(time.Minute, 2)
	for i := 0; i < 8; i++ {
		allowed, _, _, _ := counter.Hit(fmt.Sprintf("k-%d", i), 5)
		if !allowed {
			t.Fatalf("key %d should be allowed below maxKeys cap", i)
		}
	}
	allowed, _, _, _ := counter.Hit("overflow-key", 5)
	if allowed {
		t.Fatal("FixedWindowCounter must reject new keys once maxKeys cap is reached")
	}

	limiter := NewTwoTierLimiter(time.Minute, 100, 10)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = limiter.Allow("10.0.0.1", "login")
		}()
	}
	wg.Wait()
}
