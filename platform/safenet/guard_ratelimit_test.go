package safenet

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"
)

func TestIPAllowlistCIDRAndDDNSStaleCache(t *testing.T) {
	al := NewIPAllowlist([]string{"10.20.0.0/16", "203.0.113.5", "office.example.test"}, true)
	called := 0
	al.resolveFn = func(_ context.Context, host string) ([]netip.Addr, error) {
		called++
		if called == 1 {
			return []netip.Addr{netip.MustParseAddr("198.51.100.7")}, nil
		}
		return nil, errors.New("dns temporary failure")
	}
	al.Refresh(context.Background())
	if !al.Allow("10.20.5.9") || !al.Allow("203.0.113.5") || !al.Allow("198.51.100.7") {
		t.Fatal("expected CIDR, static IP, and DDNS IP to be allowed")
	}
	if al.Allow("8.8.8.8") {
		t.Fatal("unexpected allow for unlisted IP")
	}
	al.Refresh(context.Background())
	if !al.Allow("198.51.100.7") {
		t.Fatal("expected stale DDNS cache to persist across DNS error")
	}
	emptyClosed := NewIPAllowlist(nil, true)
	if emptyClosed.Allow("1.1.1.1") {
		t.Fatal("empty failClosed allowlist must deny")
	}
}

func TestTwoTierLimiterBlocksRandomKeyScan(t *testing.T) {
	lim := NewTwoTierLimiter(time.Minute, 3, 10)
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	lim.counter.now = func() time.Time { return now }

	for i, k := range []string{"k1", "k2", "k3"} {
		if ok, _ := lim.Allow("1.2.3.4", k); !ok {
			t.Fatalf("expected hit %d to be allowed", i+1)
		}
	}
	if ok, retry := lim.Allow("1.2.3.4", "k4"); ok || retry <= 0 {
		t.Fatalf("expected global IP cap to block 4th key scan, ok=%v retry=%v", ok, retry)
	}
	now = now.Add(61 * time.Second)
	if ok, _ := lim.Allow("1.2.3.4", "k4"); !ok {
		t.Fatal("expected window reset to allow request")
	}

	dist := NewDistributedTwoTierLimiter(nil, time.Minute, 2, 5)
	if ok, _, err := dist.Allow(context.Background(), "9.9.9.9", "a"); err != nil || !ok {
		t.Fatalf("expected distributed allow 1: ok=%v err=%v", ok, err)
	}
	if ok, _, err := dist.Allow(context.Background(), "9.9.9.9", "b"); err != nil || !ok {
		t.Fatalf("expected distributed allow 2: ok=%v err=%v", ok, err)
	}
	if ok, _, err := dist.Allow(context.Background(), "9.9.9.9", "c"); err != nil || ok {
		t.Fatalf("expected distributed global IP block on 3rd key: ok=%v err=%v", ok, err)
	}
}
