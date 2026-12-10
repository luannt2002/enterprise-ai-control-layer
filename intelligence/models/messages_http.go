package models

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func backoffFor(base time.Duration, attempt int) time.Duration {
	d := base
	for i := 1; i < attempt; i++ {
		if d >= maxBackoff/2 {
			return maxBackoff
		}
		d *= 2
	}
	return min(d, maxBackoff)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (m *Messages) send(ctx context.Context, client *http.Client, body []byte, attempt int) (raw []byte, retry bool, err error) {
	start, status := time.Now(), 0
	defer func() {
		if m.Trace != nil {
			tr := MessagesTrace{Attempt: attempt, Status: status, Latency: time.Since(start), Request: body, Response: raw}
			if err != nil {
				tr.Err = err.Error()
			}
			m.Trace(tr)
		}
	}()
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(m.BaseURL, "/")+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		redactURL(err)
		return nil, false, contracts.Label(contracts.FaultCode, err)
	}
	for k, vs := range m.Headers {
		for _, v := range vs {
			hreq.Header.Add(k, v)
		}
	}
	hreq.Header.Set("content-type", "application/json")
	hreq.Header.Set("x-api-key", m.APIKey)
	resp, err := client.Do(hreq)
	if err != nil {
		redactURL(err)
		kind := contracts.KindUnreachable
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Client.Timeout") {
			kind = contracts.KindTimeout
		}
		return nil, true, contracts.Label(contracts.ThirdParty(m.Provider, kind), err)
	}
	defer resp.Body.Close()
	status = resp.StatusCode
	raw, err = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return raw, true, contracts.Label(contracts.ThirdParty(m.Provider, contracts.KindUnreachable), err)
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return raw, true, contracts.Errorf(contracts.ThirdParty(m.Provider, contracts.KindRateLimit), "model: hết hạn mức (429)")
	case resp.StatusCode >= 500:
		return raw, true, contracts.Errorf(contracts.ThirdParty(m.Provider, contracts.KindUnavailable), fmt.Sprintf("model: lỗi máy chủ %d", resp.StatusCode))
	case resp.StatusCode != http.StatusOK:

		return raw, false, rejected(m.Provider, resp.StatusCode, fmt.Sprintf("model: yêu cầu bị từ chối %d", resp.StatusCode))
	}
	return raw, false, nil
}

func redactURL(err error) {
	var ue *url.Error
	if errors.As(err, &ue) {
		ue.URL = EndpointForLog(ue.URL)
	}
}

func jsonObject(s string) string {
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return s
	}
	return s[i : j+1]
}

func (m *Messages) Calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

func (m *Messages) Reset() {
	m.mu.Lock()
	m.calls = 0
	m.mu.Unlock()
}

type Config struct {
	Provider    string
	BaseURL     string
	APIKey      string
	Model       string
	MaxTokens   int
	Temperature string
	Thinking    string
	Effort      string
	MaxRetries  int
	Headers     string

	GatewayProvider string
}

var (
	ThinkingTypes = []string{"disabled", "adaptive", "between_tools"}
	EffortLevels  = []string{"low", "medium", "high", "xhigh", "max"}
)

func secureEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return u.Host != ""
	case "http":
		return LoopbackEndpoint(raw)
	}
	return false
}

func LoopbackEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := u.Hostname()
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func EndpointForLog(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "(không đọc được URL)"
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
}

func ConfigFromEnv() Config {
	c := Config{
		Provider: modelEnv("PROVIDER"), Model: modelEnv(""),
		BaseURL: modelEnv("BASE_URL"), APIKey: modelEnv("API_KEY"),
		Temperature: modelEnv("TEMPERATURE"), Thinking: modelEnv("THINKING"),
		Effort: modelEnv("EFFORT"), MaxRetries: 2, Headers: modelEnv("HEADERS"),
		GatewayProvider: strings.TrimSpace(modelEnv("GATEWAY_PROVIDER")),
	}
	if v := modelEnv("MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			c.MaxTokens = n
		} else {
			c.MaxTokens = -1
		}
	}
	if v := modelEnv("MAX_RETRIES"); v != "" {
		var err error
		if c.MaxRetries, err = strconv.Atoi(v); err != nil {
			c.MaxRetries = -1
		}
	}
	return c
}

const legacyModelEnvPrefix = "EACL_MODEL"

func modelEnv(name string) string {
	if name != "" {
		name = "_" + name
	}
	if v, ok := os.LookupEnv("EAIS_MODEL" + name); ok {
		return v
	}
	return os.Getenv(legacyModelEnvPrefix + name)
}

func New(c Config) (Gateway, error) {
	switch c.Provider {
	case "", "extractive":
		return &Extractive{}, nil
	case ProtocolMessages:

		if c.Model == "" || c.APIKey == "" || c.BaseURL == "" {
			return nil, contracts.Errorf(contracts.FaultCode, "provider "+ProtocolMessages+" cần EAIS_MODEL, EAIS_MODEL_API_KEY và EAIS_MODEL_BASE_URL")
		}
		headers, err := parseHeaders(c.Headers)
		if err != nil {
			return nil, err
		}
		m := &Messages{Provider: c.Provider, BaseURL: c.BaseURL, APIKey: c.APIKey, Model: c.Model, MaxTokens: c.MaxTokens,
			Thinking: c.Thinking, Effort: c.Effort, MaxRetries: c.MaxRetries, Headers: headers}
		if !secureEndpoint(m.BaseURL) {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_BASE_URL %q: khoá chỉ được gửi qua https, hoặc http tới loopback (máy chủ giả khi chạy khô), không kèm thông tin xác thực trong URL", EndpointForLog(m.BaseURL)))
		}
		if c.MaxTokens < 0 {
			return nil, contracts.Errorf(contracts.FaultCode, "EAIS_MODEL_MAX_TOKENS phải là số nguyên dương")
		}
		if m.MaxTokens == 0 {
			m.MaxTokens = 1024
		}
		if c.Temperature != "" {
			t, err := strconv.ParseFloat(c.Temperature, 64)
			if err != nil {
				return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_TEMPERATURE %q không phải số", c.Temperature))
			}
			m.Temperature = &t
		}
		if c.Thinking != "" && !slices.Contains(ThinkingTypes, c.Thinking) {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_THINKING %q không thuộc %v", c.Thinking, ThinkingTypes))
		}
		if c.Effort != "" && !slices.Contains(EffortLevels, c.Effort) {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_EFFORT %q không thuộc %v", c.Effort, EffortLevels))
		}
		if c.MaxRetries < 0 || c.MaxRetries > MaxRetriesLimit {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_MAX_RETRIES phải là số trong [0, %d]", MaxRetriesLimit))
		}
		return m, nil
	case ProtocolChat:

		if c.Model == "" || c.APIKey == "" || c.BaseURL == "" {
			return nil, contracts.Errorf(contracts.FaultCode, "provider "+ProtocolChat+" cần EAIS_MODEL, EAIS_MODEL_API_KEY và EAIS_MODEL_BASE_URL")
		}
		if c.Thinking != "" || c.Effort != "" || c.Headers != "" {
			return nil, contracts.Errorf(contracts.FaultCode, "EAIS_MODEL_THINKING / EAIS_MODEL_EFFORT / EAIS_MODEL_HEADERS chỉ dùng cho giao thức Messages")
		}
		if !secureEndpoint(c.BaseURL) {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_BASE_URL %q: khoá chỉ được gửi qua https, hoặc http tới loopback, không kèm thông tin xác thực trong URL", EndpointForLog(c.BaseURL)))
		}
		if c.MaxTokens < 0 {
			return nil, contracts.Errorf(contracts.FaultCode, "EAIS_MODEL_MAX_TOKENS phải là số nguyên dương")
		}
		if c.MaxRetries < 0 || c.MaxRetries > MaxRetriesLimit {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_MAX_RETRIES phải là số trong [0, %d]", MaxRetriesLimit))
		}
		m := &Chat{caller: caller{Provider: c.Provider, MaxRetries: c.MaxRetries}, BaseURL: c.BaseURL, APIKey: c.APIKey, Model: c.Model, MaxTokens: c.MaxTokens,
			GatewayProvider: c.GatewayProvider}
		if m.MaxTokens == 0 {
			m.MaxTokens = 1024
		}
		if c.Temperature != "" {
			t, err := strconv.ParseFloat(c.Temperature, 64)
			if err != nil {
				return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_TEMPERATURE %q không phải số", c.Temperature))
			}
			m.Temperature = &t
		}
		return m, nil
	}
	return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("provider model %q chưa được hỗ trợ", c.Provider))
}

var headerName = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

func parseHeaders(raw string) (http.Header, error) {
	var h http.Header
	for i, part := range strings.Split(raw, ";") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		name, value, ok := strings.Cut(part, "=")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !ok || !headerName.MatchString(name) || strings.ContainsFunc(value, unicode.IsControl) ||
			strings.EqualFold(name, "content-type") || strings.EqualFold(name, "x-api-key") {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_MODEL_HEADERS mục thứ %d: phải là tên=giá trị (tên chỉ chữ, số, -; không phải content-type / x-api-key; giá trị không xuống dòng)", i+1))
		}
		if h == nil {
			h = http.Header{}
		}
		h.Add(name, value)
	}
	return h, nil
}
