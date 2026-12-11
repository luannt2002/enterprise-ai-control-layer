package safenet

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

type IPAllowlist struct {
	mu          sync.RWMutex
	prefixes    []netip.Prefix
	hosts       []string
	resolved    map[string][]netip.Addr
	resolveFn   func(ctx context.Context, host string) ([]netip.Addr, error)
	failClosed  bool
}

func NewIPAllowlist(entries []string, failClosed bool) *IPAllowlist {
	a := &IPAllowlist{
		resolved:   make(map[string][]netip.Addr),
		resolveFn:  defaultLookupIP,
		failClosed: failClosed,
	}
	for _, raw := range entries {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if p, err := netip.ParsePrefix(entry); err == nil {
			a.prefixes = append(a.prefixes, p)
			continue
		}
		if addr, err := netip.ParseAddr(entry); err == nil {
			unmapped := addr.WithZone("").Unmap()
			a.prefixes = append(a.prefixes, netip.PrefixFrom(unmapped, unmapped.BitLen()))
			continue
		}
		a.hosts = append(a.hosts, strings.ToLower(strings.TrimSuffix(entry, ".")))
	}
	return a
}

func (a *IPAllowlist) Refresh(ctx context.Context) {
	for _, host := range a.hosts {
		addrs, err := a.resolveFn(ctx, host)
		if err != nil || len(addrs) == 0 {
			continue
		}
		norm := make([]netip.Addr, 0, len(addrs))
		for _, addr := range addrs {
			if addr.IsValid() {
				norm = append(norm, addr.WithZone("").Unmap())
			}
		}
		if len(norm) > 0 {
			a.mu.Lock()
			a.resolved[host] = norm
			a.mu.Unlock()
		}
	}
}

func (a *IPAllowlist) Allow(rawIP string) bool {
	if len(a.prefixes) == 0 && len(a.hosts) == 0 {
		return !a.failClosed
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(rawIP))
	if err != nil {
		return false
	}
	addr = addr.WithZone("").Unmap()
	for _, p := range a.prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, addrs := range a.resolved {
		for _, hAddr := range addrs {
			if hAddr == addr {
				return true
			}
		}
	}
	return false
}

func defaultLookupIP(ctx context.Context, host string) ([]netip.Addr, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupNetIP(lookupCtx, "ip", host)
	if err != nil {
		return nil, err
	}
	return ips, nil
}
