package models

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/safenet"
)

type caller struct {
	Provider string

	MaxRetries int

	Backoff time.Duration
	Client  *http.Client
	sleep   func(ctx context.Context, d time.Duration) error
}

const (
	maxProviderWait = 75 * time.Second
	maxResponse     = 32 << 20
)

var (
	retryDelayRe      = regexp.MustCompile(`"retryDelay"\s*:\s*"(\d+(?:\.\d+)?)s"`)
	sharedPlainClient = newHTTPClient(60*time.Second, false)
	sharedSafeClient  = newHTTPClient(60*time.Second, true)
)

func newHTTPClient(timeout time.Duration, ssrfGuard bool) *http.Client {
	if ssrfGuard {
		return safenet.NewClient(safenet.Options{Timeout: timeout, MaxRedirects: 0})
	}
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func defaultEgressClient(timeout time.Duration) *http.Client {
	guard := os.Getenv("EAIS_EGRESS_SSRF_GUARD") == "1"
	if timeout == 60*time.Second {
		if guard {
			return sharedSafeClient
		}
		return sharedPlainClient
	}
	return newHTTPClient(timeout, guard)
}

func (c *caller) post(ctx context.Context, url string, header http.Header, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return contracts.Label(contracts.FaultCode, err)
	}
	client := c.Client
	if client == nil {
		client = defaultEgressClient(60 * time.Second)
	}
	for attempt := 1; ; attempt++ {
		raw, hint, retry, err := c.once(ctx, client, url, header, body)
		if err == nil {
			if err := json.Unmarshal(raw, out); err != nil {
				return contracts.Label(contracts.ThirdParty(c.Provider, contracts.KindBadResponse), err)
			}
			return nil
		}
		if !retry || attempt > c.MaxRetries {
			return err
		}
		base := c.Backoff
		if base <= 0 {
			base = time.Second
		}
		sleep := c.sleep
		if sleep == nil {
			sleep = sleepCtx
		}
		if serr := sleep(ctx, max(backoffFor(base, attempt), min(hint, maxProviderWait))); serr != nil {
			return contracts.Label(contracts.ThirdParty(c.Provider, contracts.KindTimeout), fmt.Errorf("%w (lỗi lần gửi cuối: %v)", serr, err))
		}
	}
}

func (c *caller) once(ctx context.Context, client *http.Client, url string, header http.Header, body []byte) (raw []byte, hint time.Duration, retry bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		redactURL(err)
		return nil, 0, false, contracts.Label(contracts.FaultCode, err)
	}
	req.Header = header.Clone()
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		redactURL(err)
		kind := contracts.KindUnreachable
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Client.Timeout") {
			kind = contracts.KindTimeout
		}
		return nil, 0, true, contracts.Label(contracts.ThirdParty(c.Provider, kind), err)
	}
	defer resp.Body.Close()
	raw, err = io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return nil, 0, true, contracts.Label(contracts.ThirdParty(c.Provider, contracts.KindUnreachable), err)
	}
	if s, err := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64); err == nil && s > 0 {
		hint = time.Duration(s * float64(time.Second))
	} else if m := retryDelayRe.FindSubmatch(raw); m != nil {
		s, _ := strconv.ParseFloat(string(m[1]), 64)
		hint = time.Duration(s * float64(time.Second))
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, hint, true, contracts.Errorf(contracts.ThirdParty(c.Provider, contracts.KindRateLimit), c.Provider+": hết hạn mức (429)")
	case resp.StatusCode >= 500:
		return nil, hint, true, contracts.Errorf(contracts.ThirdParty(c.Provider, contracts.KindUnavailable), fmt.Sprintf("%s: lỗi máy chủ %d", c.Provider, resp.StatusCode))
	case resp.StatusCode != http.StatusOK:
		return nil, 0, false, rejected(c.Provider, resp.StatusCode, fmt.Sprintf("%s: yêu cầu bị từ chối %d", c.Provider, resp.StatusCode))
	}
	return raw, 0, false, nil
}

func rejected(provider string, status int, msg string) error {
	switch status {
	case http.StatusPaymentRequired, http.StatusForbidden:
		return contracts.Errorf(contracts.ThirdParty(provider, fmt.Sprintf("http_%d", status)), msg)
	}
	return contracts.Errorf(contracts.FaultCode, msg)
}
