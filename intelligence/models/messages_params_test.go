package models

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const okReply = `{"content":[{"type":"text","text":"{\"answer\": \"Lập biên bản trong vòng 24 giờ.\", \"evidence_ids\": [\"SOP#0\"]}"}],"usage":{"input_tokens":10,"output_tokens":5}}`

var paramsReq = Request{Question: "Biên bản lập trong bao lâu?", Evidence: []contracts.Evidence{{ID: "SOP#0", Text: "Lập biên bản trong vòng 24 giờ."}}}

func rawBodies(t *testing.T, reply func(body map[string]any) (int, string)) (*httptest.Server, *[]map[string]any) {
	t.Helper()
	var got []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Errorf("thân yêu cầu không phải JSON: %v", err)
		}
		got = append(got, m)
		status, body := reply(m)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func TestMessagesDefaultNoSendSampling(t *testing.T) {
	srv, got := rawBodies(t, func(map[string]any) (int, string) { return http.StatusOK, okReply })
	m := &Messages{Provider: ProtocolMessages, BaseURL: srv.URL, APIKey: "k", Model: "m", MaxTokens: 64}
	if _, err := m.Generate(context.Background(), paramsReq); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"temperature", "top_p", "top_k"} {
		if _, ok := (*got)[0][k]; ok {
			t.Errorf("thân yêu cầu có %q = %v; mặc định không được gửi tham số sampling", k, (*got)[0][k])
		}
	}
}

func TestMessagesProviderRejectTemperature(t *testing.T) {
	srv, _ := rawBodies(t, func(b map[string]any) (int, string) {
		if _, ok := b["temperature"]; ok {
			return http.StatusBadRequest, `{"type":"error","error":{"type":"invalid_request_error","message":"temperature is not supported for this model"}}`
		}
		return http.StatusOK, okReply
	})
	m := &Messages{Provider: ProtocolMessages, BaseURL: srv.URL, APIKey: "k", Model: "m", MaxTokens: 64}
	d, err := m.Generate(context.Background(), paramsReq)
	if err != nil || d.Text == "" {
		t.Fatalf("provider từ chối temperature: muốn trả lời được, được %+v (lỗi %v)", d, err)
	}
}

func TestMessagesSendParamAlreadyConfig(t *testing.T) {
	srv, got := rawBodies(t, func(map[string]any) (int, string) { return http.StatusOK, okReply })
	zero := 0.0
	m := &Messages{Provider: ProtocolMessages, BaseURL: srv.URL, APIKey: "k", Model: "m", MaxTokens: 64,
		Temperature: &zero, Thinking: "between_tools", Effort: "medium"}
	if _, err := m.Generate(context.Background(), paramsReq); err != nil {
		t.Fatal(err)
	}
	b := (*got)[0]
	if v, ok := b["temperature"]; !ok || v != 0.0 {
		t.Errorf("temperature = %v (có mặt: %v), muốn 0", v, ok)
	}
	if th, _ := b["thinking"].(map[string]any); th["type"] != "between_tools" || len(th) != 1 {
		t.Errorf("thinking = %v, muốn {\"type\": \"between_tools\"}", b["thinking"])
	}
	if oc, _ := b["output_config"].(map[string]any); oc["effort"] != "medium" || len(oc) != 1 {
		t.Errorf("output_config = %v, muốn {\"effort\": \"medium\"}", b["output_config"])
	}
	for _, k := range []string{"top_p", "top_k", "effort"} {
		if _, ok := b[k]; ok {
			t.Errorf("thân yêu cầu có khoá %q ở cấp đầu", k)
		}
	}
}

func TestMessagesThuLai(t *testing.T) {
	seq := []int{http.StatusTooManyRequests, http.StatusServiceUnavailable, http.StatusOK}
	n := 0
	srv, _ := rawBodies(t, func(map[string]any) (int, string) {
		s := seq[min(n, len(seq)-1)]
		n++
		if s != http.StatusOK {
			return s, `{"type":"error"}`
		}
		return s, okReply
	})
	var traces []MessagesTrace
	m := &Messages{Provider: ProtocolMessages, BaseURL: srv.URL, APIKey: "khoa-bi-mat", Model: "m", MaxTokens: 64,
		MaxRetries: 2, Backoff: time.Millisecond, Trace: func(tr MessagesTrace) { traces = append(traces, tr) }}
	d, err := m.Generate(context.Background(), paramsReq)
	if err != nil || d.Text == "" {
		t.Fatalf("429 → 503 → 200 với 2 lần thử lại: muốn trả lời được, được %+v (lỗi %v)", d, err)
	}
	if len(traces) != 3 || m.Calls() != 1 {
		t.Fatalf("muốn 3 lần gửi có vết, 1 lời gọi logic; được %d vết, Calls = %d", len(traces), m.Calls())
	}
	for i, tr := range traces {
		if tr.Attempt != i+1 || tr.Status != seq[i] || (tr.Err == "") != (seq[i] == http.StatusOK) || len(tr.Request) == 0 {
			t.Errorf("vết %d = {Attempt %d, Status %d, Err %q}, muốn lần %d, mã %d", i, tr.Attempt, tr.Status, tr.Err, i+1, seq[i])
		}
		if strings.Contains(string(tr.Request), "khoa-bi-mat") {
			t.Errorf("vết %d chứa khoá trong thân yêu cầu", i)
		}
	}

	seq, n, traces = []int{http.StatusBadRequest}, 0, nil
	if _, err := m.Generate(context.Background(), paramsReq); contracts.FaultOf(err) != contracts.FaultCode || len(traces) != 1 {
		t.Errorf("400: muốn lỗi cấu hình sau 1 lần gửi, được %v sau %d lần", err, len(traces))
	}

	seq, n, traces = []int{http.StatusServiceUnavailable}, 0, nil
	if _, err := m.Generate(context.Background(), paramsReq); contracts.FaultOf(err) != contracts.ThirdParty(ProtocolMessages, contracts.KindUnavailable) || len(traces) != 3 {
		t.Errorf("503 mãi: muốn lỗi Unavailable sau 3 lần gửi, được %v sau %d lần", err, len(traces))
	}
}

func TestNewKiemThamSo(t *testing.T) {
	base := Config{Provider: ProtocolMessages, Model: "m", APIKey: "k", BaseURL: "https://api.example.com"}
	for _, c := range []Config{
		{Temperature: "không"}, {Thinking: "enabled"}, {Effort: "rất cao"}, {MaxRetries: -1},
	} {
		c.Provider, c.Model, c.APIKey, c.BaseURL = base.Provider, base.Model, base.APIKey, base.BaseURL
		if _, err := New(c); contracts.FaultOf(err) != contracts.FaultCode {
			t.Errorf("%+v: muốn lỗi cấu hình, được %v", Config{Temperature: c.Temperature, Thinking: c.Thinking, Effort: c.Effort, MaxRetries: c.MaxRetries}, err)
		}
	}
	g, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "k", BaseURL: base.BaseURL, Temperature: "0.5", Thinking: "between_tools", Effort: "medium", MaxRetries: 3})
	m, ok := g.(*Messages)
	if err != nil || !ok || m.Temperature == nil || *m.Temperature != 0.5 || m.Thinking != "between_tools" || m.Effort != "medium" || m.MaxRetries != 3 {
		t.Fatalf("cấu hình hợp lệ: được %+v (lỗi %v)", g, err)
	}
	if g, _ := New(base); g.(*Messages).Temperature != nil {
		t.Error("không cấu hình temperature: muốn nil (không gửi)")
	}
	t.Setenv("EAIS_MODEL_PROVIDER", ProtocolMessages)
	t.Setenv("EAIS_MODEL_THINKING", "between_tools")
	t.Setenv("EAIS_MODEL_EFFORT", "medium")
	t.Setenv("EAIS_MODEL_TEMPERATURE", "")
	if c := ConfigFromEnv(); c.Thinking != "between_tools" || c.Effort != "medium" || c.Temperature != "" || c.MaxRetries != 2 {
		t.Errorf("ConfigFromEnv = %+v", Config{Thinking: c.Thinking, Effort: c.Effort, Temperature: c.Temperature, MaxRetries: c.MaxRetries})
	}
	t.Setenv("EAIS_MODEL_MAX_RETRIES", "x")
	if c := ConfigFromEnv(); c.MaxRetries >= 0 {
		t.Errorf("EAIS_MODEL_MAX_RETRIES sai: muốn giá trị âm để New chặn, được %d", c.MaxRetries)
	}
}

func TestBackoffDoublesWithCap(t *testing.T) {
	for _, c := range []struct {
		base    time.Duration
		attempt int
		want    time.Duration
	}{{time.Second, 1, time.Second}, {time.Second, 5, 16 * time.Second}, {time.Second, 6, maxBackoff}, {time.Second, 35, maxBackoff}, {time.Second, 200, maxBackoff}} {
		if got := backoffFor(c.base, c.attempt); got != c.want {
			t.Errorf("backoffFor(%v, %d) = %v, muốn %v", c.base, c.attempt, got, c.want)
		}
	}
	srv, _ := rawBodies(t, func(map[string]any) (int, string) { return http.StatusServiceUnavailable, `{}` })
	var waits []time.Duration
	m := &Messages{Provider: ProtocolMessages, BaseURL: srv.URL, APIKey: "k", Model: "m", MaxTokens: 64, MaxRetries: 3, Backoff: time.Millisecond,
		sleep: func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }}
	if _, err := m.Generate(context.Background(), paramsReq); err == nil {
		t.Fatal("503 mãi: muốn lỗi")
	}
	if len(waits) != 3 || waits[0] != time.Millisecond || waits[1] != 2*time.Millisecond || waits[2] != 4*time.Millisecond {
		t.Errorf("thời gian chờ = %v, muốn [1ms 2ms 4ms]", waits)
	}
	if _, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "k", BaseURL: "https://api.example.com", MaxRetries: MaxRetriesLimit + 1}); contracts.FaultOf(err) != contracts.FaultCode {
		t.Errorf("MaxRetries > %d: muốn lỗi cấu hình, được %v", MaxRetriesLimit, err)
	}
}

func TestBackoffStopsOnContextCancel(t *testing.T) {
	n, waits := 0, 0
	srv, _ := rawBodies(t, func(map[string]any) (int, string) { n++; return http.StatusServiceUnavailable, `{}` })
	ctx, cancel := context.WithCancel(context.Background())
	m := &Messages{Provider: ProtocolMessages, BaseURL: srv.URL, APIKey: "k", Model: "m", MaxTokens: 64, MaxRetries: 5, Backoff: time.Hour,
		sleep: func(c context.Context, _ time.Duration) error { waits++; cancel(); return c.Err() }}
	_, err := m.Generate(ctx, paramsReq)

	if !errors.Is(err, context.Canceled) || n != 1 || waits != 1 {
		t.Errorf("huỷ ctx khi chờ: lỗi %v (errors.Is Canceled = %v), %d lần gửi, %d lần chờ; muốn Canceled sau đúng 1 lần gửi, 1 lần chờ", err, errors.Is(err, context.Canceled), n, waits)
	}
}

func TestNewChiNhanHTTPSHoacLoopback(t *testing.T) {
	for url, ok := range map[string]bool{
		"https://api.example.com": true, "http://127.0.0.1:25480": true, "http://localhost:8080": true, "http://[::1]:9": true,
		"http://example.com": false, "http://10.0.0.5:8080": false, "ftp://127.0.0.1": false,

		"https://user:pw@api.example.com": false, "http://nguoidung:matkhau@127.0.0.1:25490": false, "https://user@api.example.com": false,

		"http://LOCALHOST:25490": true,
	} {
		_, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "k", BaseURL: url})
		if (err == nil) != ok {
			t.Errorf("BaseURL %s: lỗi %v; muốn nhận = %v", url, err, ok)
		}
	}
}

func TestErrorEndpointNoPrintPassword(t *testing.T) {
	_, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "k", BaseURL: "http://nguoidung:matkhau-bi-mat@127.0.0.1:25490"})
	if err == nil {
		t.Fatal("URL có thông tin xác thực phải bị từ chối")
	}
	if strings.Contains(err.Error(), "matkhau-bi-mat") || strings.Contains(err.Error(), "nguoidung") {
		t.Errorf("thông báo lỗi lộ thông tin xác thực: %v", err)
	}
}

func TestNoByConvertHuong(t *testing.T) {
	var keyAtTarget atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "" {
			keyAtTarget.Add(1)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"{}"}]}`))
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	g, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "khoa-gia", BaseURL: redirect.URL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Generate(context.Background(), paramsReq); err == nil {
		t.Error("máy chủ trả 307: muốn lỗi, không đi theo chuyển hướng")
	}
	if n := keyAtTarget.Load(); n != 0 {
		t.Errorf("khoá đã được gửi tới đích chuyển hướng %d lần", n)
	}
}

func TestMaxTokensHongIsError(t *testing.T) {
	for _, v := range []string{"abc", "-5", "0"} {
		t.Setenv("EAIS_MODEL_PROVIDER", ProtocolMessages)
		t.Setenv("EAIS_MODEL", "m")
		t.Setenv("EAIS_MODEL_API_KEY", "k")
		t.Setenv("EAIS_MODEL_BASE_URL", "https://api.example.com")
		t.Setenv("EAIS_MODEL_MAX_TOKENS", v)
		if _, err := New(ConfigFromEnv()); err == nil {
			t.Errorf("EAIS_MODEL_MAX_TOKENS=%q: muốn lỗi cấu hình", v)
		}
	}
}

func TestErrorEndpointOnlyPrintSchemeAndHost(t *testing.T) {
	for _, u := range []string{"http://gateway.example.com/v1?api_key=BIMAT123", "http://gateway.example.com/BIMAT123/", "http://gateway.example.com/v1#BIMAT123"} {
		_, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "k", BaseURL: u})
		if err == nil {
			t.Fatalf("%s: http tới máy không phải loopback phải bị từ chối", u)
		}
		if strings.Contains(err.Error(), "BIMAT123") || !strings.Contains(err.Error(), `"http://gateway.example.com"`) {
			t.Errorf("%s: thông báo lỗi %q; muốn chỉ có scheme://host", u, err)
		}
	}
}

func TestErrorTruyenLoadNoPrintSecretInURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	host := srv.URL
	srv.Close()
	g, err := New(Config{Provider: ProtocolMessages, Model: "m", APIKey: "khoa-gia", BaseURL: host + "/BIMATPATH/?api_key=BIMATQUERY#BIMATFRAG"})
	if err != nil {
		t.Fatal(err)
	}
	var traced []string
	g.(*Messages).Trace = func(tr MessagesTrace) { traced = append(traced, tr.Err) }
	_, err = g.Generate(context.Background(), paramsReq)
	if err == nil {
		t.Fatal("máy chủ đã đóng: muốn lỗi")
	}
	for _, s := range append(traced, err.Error()) {
		if strings.Contains(s, "BIMAT") {
			t.Errorf("lộ phần bí mật của URL: %q", s)
		}
	}
	if !strings.Contains(err.Error(), host) {
		t.Errorf("lỗi phải còn scheme://host để biết endpoint nào: %q", err)
	}
}

func TestConfigFromEnvTienToTuongThich(t *testing.T) {
	for _, k := range []string{"EAIS_MODEL_PROVIDER", "EAIS_MODEL", "EAIS_MODEL_API_KEY", "EACL_MODEL_PROVIDER", "EACL_MODEL", "EACL_MODEL_API_KEY"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	t.Setenv("EACL_MODEL_PROVIDER", ProtocolMessages)
	t.Setenv("EACL_MODEL", "m-cu")
	t.Setenv("EACL_MODEL_API_KEY", "k-cu")
	if c := ConfigFromEnv(); c.Provider != ProtocolMessages || c.Model != "m-cu" || c.APIKey != "k-cu" {
		t.Errorf("chỉ có EACL_MODEL_*: muốn đọc dự phòng, được provider %q model %q, khoá rỗng = %v", c.Provider, c.Model, c.APIKey == "")
	}
	t.Setenv("EAIS_MODEL", "m-moi")
	t.Setenv("EAIS_MODEL_API_KEY", "")
	if c := ConfigFromEnv(); c.Model != "m-moi" || c.APIKey != "" {
		t.Errorf("EAIS_MODEL_* đã đặt phải thắng (kể cả đặt rỗng): model %q, khoá rỗng = %v", c.Model, c.APIKey == "")
	}
}
