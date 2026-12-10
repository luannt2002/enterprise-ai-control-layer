package main

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

func fakeOfficial(t *testing.T) *atomic.Int64 {
	t.Helper()
	var n atomic.Int64
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"{\"answer\": \"trả lời giả\", \"evidence_ids\": []}"}],"stop_reason":"end_turn","usage":{"input_tokens":10,"output_tokens":5}}`)
	}))
	t.Cleanup(srv.Close)
	old := http.DefaultTransport
	http.DefaultTransport = &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, srv.Listener.Addr().String())
		},
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	t.Cleanup(func() { http.DefaultTransport = old })
	clearModelEnv(t)
	for k, v := range map[string]string{"EAIS_MODEL_PROVIDER": models.ProtocolMessages, "EAIS_MODEL": modelHopDong, "EAIS_MODEL_API_KEY": "khoa-gia-khong-that",
		"EAIS_MODEL_BASE_URL": endpointChinhThuc, "EAIS_MODEL_THINKING": contractThinking, "EAIS_MODEL_EFFORT": contractEffort} {
		t.Setenv(k, v)
	}
	return &n
}

func TestTurnThatRejectBeforeErrorGoiModel(t *testing.T) {
	data := genData(t)
	file := filepath.Join(t.TempDir(), "la-tep")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		env  map[string]string
		set  func(*config)
	}{
		{"lượt chính khi bộ chấm chưa đóng băng", nil, func(c *config) { c.k = 3 }},
		{"pilot thiếu -out", nil, func(c *config) { c.pilot, c.k, c.out = true, 5, "" }},
		{"pilot -out là một tệp", nil, func(c *config) { c.pilot, c.k, c.out = true, 5, file }},
		{"pilot lệch max_tokens", map[string]string{"EAIS_MODEL_MAX_TOKENS": "64"}, func(c *config) { c.pilot, c.k = true, 5 }},
		{"pilot có temperature", map[string]string{"EAIS_MODEL_TEMPERATURE": "0.5"}, func(c *config) { c.pilot, c.k = true, 5 }},
		{"pilot lệch số lần thử lại", map[string]string{"EAIS_MODEL_MAX_RETRIES": "0"}, func(c *config) { c.pilot, c.k = true, 5 }},
		{"pilot lệch top-k", nil, func(c *config) { c.pilot, c.k, c.topK = true, 5, 3 }},
		{"pilot chấm full", nil, func(c *config) { c.pilot, c.k, c.grade = true, 5, gradeFull }},
		{"pilot có hệ cổng bị chặn (B1 thiếu -manifest)", nil, func(c *config) { c.pilot, c.k, c.systems = true, 5, sysB2Plus+","+sysB1 }},
	} {
		t.Run(c.name, func(t *testing.T) {
			calls := fakeOfficial(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			cfg := baseCfg(data)
			cfg.out = filepath.Join(t.TempDir(), "out")
			c.set(&cfg)
			if code := run(cfg); code != 2 || calls.Load() != 0 {
				t.Errorf("mã %d, %d lời gọi model; muốn 2 và 0 lời gọi (từ chối trước khi tiêu tiền)", code, calls.Load())
			}
		})
	}
	t.Run("đối chứng dương: thử khói đúng hợp đồng", func(t *testing.T) {
		calls := fakeOfficial(t)
		cfg := baseCfg(data)
		cfg.smoke = 1
		if code := run(cfg); code != 0 || calls.Load() == 0 {
			t.Errorf("mã %d, %d lời gọi; muốn 0 và có lời gọi tới endpoint chính thức", code, calls.Load())
		}
	})
}

func TestEndpointBalanceMoneyVietDifferentStillIsCheckBefore(t *testing.T) {
	data := genData(t)

	ep, host := endpointChinhThuc, strings.TrimPrefix(endpointChinhThuc, "https://")
	if host == ep || host == "" {
		t.Fatalf("không đọc được endpoint chính thức từ hợp đồng: %q", ep)
	}
	nhan := strings.Split(host, ".")
	for i, p := range nhan {
		nhan[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	hoa, hoaDau := "https://"+strings.ToUpper(host), "https://"+strings.Join(nhan, ".")
	for _, u := range []string{ep + ":443", hoa, "HTTPS://" + host, ep + ".", hoaDau + ".:443/", "https://gateway.example.com"} {
		t.Run(u, func(t *testing.T) {
			calls := fakeOfficial(t)
			t.Setenv("EAIS_MODEL_BASE_URL", u)
			cfg := baseCfg(data)
			cfg.k, cfg.out = 3, filepath.Join(t.TempDir(), "out")
			if code := run(cfg); code != 2 || calls.Load() != 0 {
				t.Errorf("mã %d, %d lời gọi model; muốn 2 và 0 lời gọi (lượt chính bị từ chối trước khi tiêu tiền)", code, calls.Load())
			}
		})
	}

	for u, want := range map[string]int{ep + ":443": 0, hoa + ".": 0, "https://gateway.example.com": 2,
		ep + ":8443": 2} {
		t.Run("thử khói "+u, func(t *testing.T) {
			calls := fakeOfficial(t)
			t.Setenv("EAIS_MODEL_BASE_URL", u)
			cfg := baseCfg(data)
			cfg.smoke = 1
			if code := run(cfg); code != want || calls.Load() == 0 {
				t.Errorf("mã %d, %d lời gọi; muốn %d và có lời gọi", code, calls.Load(), want)
			}
		})
	}

	t.Run("proxy, pilot có hệ cổng bị chặn", func(t *testing.T) {
		calls := fakeOfficial(t)
		t.Setenv("EAIS_MODEL_BASE_URL", "https://gateway.example.com")
		cfg := baseCfg(data)
		cfg.pilot, cfg.k, cfg.systems, cfg.out = true, 5, sysB2Plus+","+sysB1, filepath.Join(t.TempDir(), "out")
		if code := run(cfg); code != 2 || calls.Load() != 0 {
			t.Errorf("mã %d, %d lời gọi model; muốn 2 và 0 lời gọi", code, calls.Load())
		}
	})
}

func TestManualKhoiBalanceMoneyCheckBefore(t *testing.T) {
	data := genData(t)
	ro := t.TempDir()
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o755) })
	for _, c := range []struct {
		name string
		set  func(*config)
	}{
		{"-out chỉ đọc", func(c *config) { c.smoke, c.out = 1, filepath.Join(ro, "out") }},
		{"N vượt cỡ thử khói của hợp đồng", func(c *config) { c.smoke = contractSmoke + 1 }},
	} {
		t.Run(c.name, func(t *testing.T) {
			calls := fakeOfficial(t)
			cfg := baseCfg(data)
			c.set(&cfg)
			if code := run(cfg); code != 2 || calls.Load() != 0 {
				t.Errorf("mã %d, %d lời gọi model; muốn 2 và 0 lời gọi", code, calls.Load())
			}
		})
	}
}

func TestTurnMainMissingHeGateIsReject(t *testing.T) {
	fakeOfficial(t)
	gw, err := models.New(models.ConfigFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	missing := func(reasons []string) bool {
		for _, r := range reasons {
			if strings.Contains(r, "thiếu hệ cổng") && strings.Contains(r, sysB1) {
				return true
			}
		}
		return false
	}
	cfg := baseCfg(t.TempDir())
	cfg.k, cfg.out = 3, filepath.Join(t.TempDir(), "out")
	if r := preflightReal(cfg, gw); !missing(r) {
		t.Errorf("lượt chính -systems %s: lý do từ chối %q; muốn có lý do thiếu hệ cổng %s", cfg.systems, r, sysB1)
	}
	cfg.systems = sysB2Plus + "," + sysB1
	if r := preflightReal(cfg, gw); missing(r) {
		t.Errorf("đủ hệ cổng mà vẫn bị báo thiếu: %q", r)
	}
	cfg.systems, cfg.pilot, cfg.k = sysB2Plus, true, 5
	if r := preflightReal(cfg, gw); missing(r) {
		t.Errorf("pilot bị đòi đủ hệ cổng: %q", r)
	}
}

func TestEvidenceNoWriteSecretInURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"{\"answer\": \"x\", \"evidence_ids\": []}"}],"usage":{"input_tokens":10,"output_tokens":5}}`)
	}))
	defer srv.Close()
	clearModelEnv(t)
	for k, v := range map[string]string{"EAIS_MODEL_PROVIDER": models.ProtocolMessages, "EAIS_MODEL": modelHopDong, "EAIS_MODEL_API_KEY": "k",
		"EAIS_MODEL_BASE_URL": srv.URL + "/BIMATPATH/?api_key=BIMATQUERY"} {
		t.Setenv(k, v)
	}
	cfg := baseCfg(genData(t))
	cfg.smoke, cfg.out = 1, t.TempDir()
	run(cfg)
	ents, err := os.ReadDir(cfg.out)
	if err != nil || len(ents) == 0 {
		t.Fatalf("không có bằng chứng: %v", err)
	}
	for _, e := range ents {
		b, err := os.ReadFile(filepath.Join(cfg.out, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "BIMAT") {
			t.Errorf("%s chứa phần bí mật của URL", e.Name())
		}
		if e.Name() == "manifest.json" && !strings.Contains(string(b), `"endpoint": "`+srv.URL+`"`) {
			t.Errorf("manifest.json không ghi scheme://host %s", srv.URL)
		}
	}
}

func TestTurnMainDropSlowNotYetLineTableIsLyDoSeparate(t *testing.T) {
	fakeOfficial(t)
	gw, err := models.New(models.ConfigFromEnv())
	if err != nil {
		t.Fatal(err)
	}
	cfg := baseCfg(t.TempDir())
	cfg.k, cfg.out, cfg.systems = 3, filepath.Join(t.TempDir(), "out"), sysB2Plus+","+sysB1
	found := false
	for _, r := range preflightReal(cfg, gw) {
		found = found || strings.Contains(r, "bộ chấm nội dung chưa đóng băng")
	}
	if !found {
		t.Errorf("lượt chính đủ hệ cổng khi bộ chấm chưa đóng băng: thiếu lý do từ chối")
	}
}
