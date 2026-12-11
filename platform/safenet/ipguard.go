package safenet

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

var (
	ErrBlockedHost   = errors.New("safenet: host is blocked")
	ErrBlockedAddr   = errors.New("safenet: private or reserved address is blocked")
	ErrInvalidScheme = errors.New("safenet: scheme is not allowed")
	ErrUserinfo      = errors.New("safenet: url userinfo is not allowed")
	ErrRedirectLimit = errors.New("safenet: redirect limit exceeded")
)

var blockedPrefixes = mustParsePrefixes(
	"0.0.0.0/8",
	"10.0.0.0/8",
	"100.64.0.0/10",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"172.16.0.0/12",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"192.168.0.0/16",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"224.0.0.0/4",
	"240.0.0.0/4",
	"::/128",
	"::1/128",
	"64:ff9b::/96",
	"64:ff9b:1::/48",
	"100::/64",
	"2001::/32",
	"2001:db8::/32",
	"2002::/16",
	"fc00::/7",
	"fe80::/10",
	"ff00::/8",
)

var blockedHostExact = map[string]struct{}{
	"localhost":             {},
	"localhost.localdomain": {},
	"metadata":              {},
}

func mustParsePrefixes(cidrs ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, c := range cidrs {
		out = append(out, netip.MustParsePrefix(c))
	}
	return out
}

func IsPrivateAddr(addr netip.Addr) bool {
	if !addr.IsValid() {
		return true
	}
	addr = addr.WithZone("").Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func IsBlockedHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" {
		return true
	}
	if _, ok := blockedHostExact[h]; ok {
		return true
	}
	if strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return true
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		return IsPrivateAddr(addr)
	}
	return false
}

func ValidatePublicURL(rawURL string, requireHTTPS bool) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("safenet: invalid url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if requireHTTPS {
		if scheme != "https" {
			return nil, fmt.Errorf("%w: %s", ErrInvalidScheme, u.Scheme)
		}
	} else if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("%w: %s", ErrInvalidScheme, u.Scheme)
	}
	if u.User != nil {
		return nil, ErrUserinfo
	}
	if IsBlockedHost(u.Hostname()) {
		return nil, fmt.Errorf("%w: %s", ErrBlockedHost, u.Hostname())
	}
	return u, nil
}
