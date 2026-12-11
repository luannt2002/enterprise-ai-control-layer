package safenet

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

type Options struct {
	Timeout         time.Duration
	DialTimeout     time.Duration
	RequireHTTPS    bool
	MaxRedirects    int
	AllowLoopback   bool
	StripAuthOnHost bool
}

func (o Options) normalized() Options {
	if o.Timeout <= 0 {
		o.Timeout = 30 * time.Second
	}
	if o.DialTimeout <= 0 {
		o.DialTimeout = 10 * time.Second
	}
	return o
}

func NewTransport(opts Options) *http.Transport {
	cfg := opts.normalized()
	dialer := &net.Dialer{
		Timeout:   cfg.DialTimeout,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			return checkDialAddress(address, cfg.AllowLoopback)
		},
	}
	return &http.Transport{
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          64,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

type validatingRoundTripper struct {
	base         http.RoundTripper
	requireHTTPS bool
}

func (t *validatingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, ErrBlockedAddr
	}
	scheme := strings.ToLower(req.URL.Scheme)
	if t.requireHTTPS && scheme != "https" {
		return nil, ErrInvalidScheme
	}
	if scheme != "http" && scheme != "https" {
		return nil, ErrInvalidScheme
	}
	if req.URL.User != nil {
		return nil, ErrUserinfo
	}
	return t.base.RoundTrip(req)
}

func NewClient(opts Options) *http.Client {
	cfg := opts.normalized()
	return &http.Client{
		Timeout: cfg.Timeout,
		Transport: &validatingRoundTripper{
			base:         NewTransport(cfg),
			requireHTTPS: cfg.RequireHTTPS,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if cfg.MaxRedirects <= 0 || len(via) > cfg.MaxRedirects {
				return ErrRedirectLimit
			}
			if _, err := ValidatePublicURL(req.URL.String(), cfg.RequireHTTPS); err != nil {
				return err
			}
			if cfg.StripAuthOnHost && len(via) > 0 {
				prevHost := strings.ToLower(via[len(via)-1].URL.Hostname())
				nextHost := strings.ToLower(req.URL.Hostname())
				if prevHost != nextHost {
					req.Header.Del("Authorization")
					req.Header.Del("Cookie")
				}
			}
			return nil
		},
	}
}

func checkDialAddress(address string, allowLoopback bool) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrBlockedAddr, address)
	}
	addr := ap.Addr().WithZone("").Unmap()
	if allowLoopback && addr.IsLoopback() {
		return nil
	}
	if IsPrivateAddr(addr) {
		return fmt.Errorf("%w: %s", ErrBlockedAddr, addr.String())
	}
	return nil
}
