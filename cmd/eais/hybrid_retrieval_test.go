package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

type mayNhungGia struct {
	srv        *httptest.Server
	nhung, xep atomic.Int32
	hong       atomic.Bool
}

func newMayNhungGia(t *testing.T) *mayNhungGia {
	t.Helper()
	m := &mayNhungGia{}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Input      []string `json:"input"`
			Dimensions int      `json:"dimensions"`
			Documents  []string `json:"documents"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		switch r.URL.Path {
		case "/embeddings":
			m.nhung.Add(1)
			if m.hong.Load() {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			data := make([]map[string]any, len(in.Input))
			for i, s := range in.Input {
				v := make([]float32, in.Dimensions)
				for j, c := range []rune(s) {
					v[j%in.Dimensions] += float32(c%7) + 1
				}
				data[i] = map[string]any{"index": i, "embedding": v}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		case "/rerank":
			m.xep.Add(1)
			res := make([]map[string]any, len(in.Documents))
			for i := range in.Documents {
				res[i] = map[string]any{"index": i, "relevance_score": 1 / float64(i+1)}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"results": res})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func datBienLai(t *testing.T, base string, xep bool) {
	t.Helper()
	for k, v := range map[string]string{"PROVIDER": models.ProtocolEmbeddings, "BASE_URL": base, "MODEL": "nhung-gia", "API_KEY": "k", "DIM": "8",
		"MAX_RETRIES": "0", "BATCH": "", "QUERY_TASK": "", "PASSAGE_TASK": ""} {
		t.Setenv("EAIS_EMBED_"+k, v)
	}
	t.Setenv("EAIS_RERANK_PROVIDER", "")
	if xep {
		for k, v := range map[string]string{"PROVIDER": models.ProtocolRerank, "BASE_URL": base, "MODEL": "xep-gia", "API_KEY": "k", "MAX_RETRIES": "0"} {
			t.Setenv("EAIS_RERANK_"+k, v)
		}
	}
	t.Setenv("EAIS_RAG_MIN_SCORE", "")
	t.Setenv("EAIS_RAG_POOL", "")
}

func laiEnv(t *testing.T, st store, bat bool) (*env, error) {
	t.Helper()
	tn := uniqTenant("lai")
	packDir, dataRoot := tenantFixtures(t, tn)
	if bat {
		p := filepath.Join(packDir, "pack.yaml")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, append(b, "hybrid_retrieval: true\n"...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	logs := &syncBuffer{}
	log := slog.New(slog.NewTextHandler(logs, nil))
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest, Answer: true}, st, log)
	if err != nil {
		return nil, err
	}
	pr := func(id, role, scope string) contracts.Principal {
		p := contracts.Principal{ID: id, TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{role}}
		if scope != "" {
			p.Attributes = map[string]string{"entity_scope": scope}
		}
		return p
	}
	srv := newServer(a, map[string]contracts.Principal{tokEng: pr("u-eng-a", "site_engineer", "PRJ-A")}, log)
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)
	return &env{t: t, st: st, app: a, srv: srv, ts: ts, logs: logs, packDir: packDir, dataRoot: dataRoot}, nil
}

func TestRetrievalAgainOnByPack(t *testing.T) {
	st, _ := openPG(t)
	m := newMayNhungGia(t)
	datBienLai(t, m.srv.URL, true)
	e, err := laiEnv(t, st, true)
	if err != nil {
		t.Fatalf("newApp: %v", err)
	}
	rep, err := e.app.ingest(context.Background())
	if err != nil {
		t.Fatalf("nạp: %v", err)
	}
	if n := m.nhung.Load(); n == 0 || !strings.HasPrefix(rep.Vectors, "nhung-gia/8: ") || strings.HasPrefix(rep.Vectors, "nhung-gia/8: 0 vector mới") {
		t.Fatalf("nạp xong phải nhúng: %d yêu cầu, Vectors=%q", n, rep.Vectors)
	}
	truoc := m.nhung.Load()
	if rep, err = e.app.ingest(context.Background()); err != nil || rep.Vectors != "nhung-gia/8: 0 vector mới, 0 xoá" || m.nhung.Load() != truoc {
		t.Fatalf("nạp lại cùng dữ liệu: muốn 0 vector mới, 0 yêu cầu nhúng; được %v %q, %d yêu cầu", err, rep.Vectors, m.nhung.Load()-truoc)
	}
	r := e.ask(tokEng, qRAG)
	if r.status != http.StatusOK {
		t.Fatalf("hỏi: HTTP %d %s", r.status, r.body)
	}
	resp := decodeAs[contracts.AskResponse](t, r)
	vet, _ := json.Marshal(e.getTrace(tokEng, resp.TraceID).Record)
	if resp.Outcome != contracts.OutcomeResolved || len(resp.Citations) == 0 || m.xep.Load() == 0 || !strings.Contains(string(vet), "đường truy xuất: lai, xếp lại") {
		t.Errorf("muốn RESOLVED có trích dẫn, có lời gọi xếp lại, vết ghi đường lai; được %s, %d trích dẫn, %d lời gọi xếp lại, vết %s",
			resp.Outcome, len(resp.Citations), m.xep.Load(), vet)
	}
}

func TestRetrievalAgainEmbedErrorThenIngestBaoError(t *testing.T) {
	st, _ := openPG(t)
	m := newMayNhungGia(t)
	datBienLai(t, m.srv.URL, false)
	e, err := laiEnv(t, st, true)
	if err != nil {
		t.Fatalf("newApp: %v", err)
	}
	m.hong.Store(true)
	if _, err := e.app.ingest(context.Background()); err == nil || !strings.Contains(err.Error(), "nhúng kho tri thức") {
		t.Errorf("nhúng lỗi: muốn ingest lỗi nhắc nhúng kho tri thức, được %v", err)
	}
}

func TestRetrievalAgainEmbedLucKhoiLine(t *testing.T) {
	st, _ := openPG(t)
	m := newMayNhungGia(t)
	datBienLai(t, m.srv.URL, false)
	t.Setenv("EAIS_EMBED_PROVIDER", "")
	e, err := laiEnv(t, st, true)
	if err != nil {
		t.Fatalf("newApp (chưa bật): %v", err)
	}
	if rep, err := e.app.ingest(context.Background()); err != nil || rep.Vectors != "" || m.nhung.Load() != 0 {
		t.Fatalf("nạp khi chưa bật: muốn không nhúng; được %v %q, %d yêu cầu", err, rep.Vectors, m.nhung.Load())
	}
	datBienLai(t, m.srv.URL, false)
	var stdout, stderr syncBuffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() {
		done <- serveDev(ctx, config{Pack: e.packDir, Data: e.dataRoot, Now: clockForTest}, "127.0.0.1:0", e.srv.principals,
			slog.New(slog.NewTextHandler(&syncBuffer{}, nil)), &stdout, &stderr)
	}()
	defer func() { cancel(); <-done }()
	var base string
	for range 200 {
		if mm := regexp.MustCompile(`đang nghe (http://127\.0\.0\.1:\d+)`).FindStringSubmatch(stdout.String()); mm != nil {
			base = mm[1]
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if base == "" {
		t.Fatalf("serve không báo địa chỉ nghe. stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if m.nhung.Load() == 0 {
		t.Fatal("serve báo địa chỉ nghe mà chưa nhúng kho")
	}
	srv := &env{t: t, ts: &httptest.Server{URL: base}}
	r := srv.ask(tokEng, qRAG)
	if r.status != http.StatusOK {
		t.Fatalf("hỏi: HTTP %d %s", r.status, r.body)
	}
	resp := decodeAs[contracts.AskResponse](t, r)
	vet, _ := json.Marshal(srv.getTrace(tokEng, resp.TraceID).Record)
	if resp.Outcome != contracts.OutcomeResolved || !strings.Contains(string(vet), "đường truy xuất: lai, cosine") {
		t.Errorf("lượt hỏi đầu sau khi khởi động: muốn RESOLVED đi đường lai; được %s, vết %s", resp.Outcome, vet)
	}
}

func TestRetrievalAgainServeEmbedErrorNoNghe(t *testing.T) {
	st, _ := openPG(t)
	m := newMayNhungGia(t)
	datBienLai(t, m.srv.URL, false)
	t.Setenv("EAIS_EMBED_PROVIDER", "")
	e, err := laiEnv(t, st, true)
	if err != nil {
		t.Fatalf("newApp (chưa bật): %v", err)
	}
	if _, err := e.app.ingest(context.Background()); err != nil {
		t.Fatalf("nạp: %v", err)
	}
	datBienLai(t, m.srv.URL, false)
	m.hong.Store(true)
	var stdout, stderr syncBuffer
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rc := serveDev(ctx, config{Pack: e.packDir, Data: e.dataRoot, Now: clockForTest}, "127.0.0.1:0", e.srv.principals,
		slog.New(slog.NewTextHandler(&syncBuffer{}, nil)), &stdout, &stderr)
	if rc != 1 || strings.Contains(stdout.String(), "đang nghe") || !strings.Contains(stderr.String(), "nhúng kho tri thức") {
		t.Errorf("nhúng lỗi lúc khởi động: muốn mã 1, không nghe, lỗi nhắc nhúng; được %d, stdout=%q stderr=%q", rc, stdout.String(), stderr.String())
	}
}

func TestRetrievalAgainOffWhenMissingSingleSide(t *testing.T) {
	m := newMayNhungGia(t)
	for _, c := range []struct {
		ten            string
		pack, bien, pg bool
	}{{"pack bật, biến trống", true, false, false}, {"biến đặt, pack không bật (PG)", false, true, true}} {
		datBienLai(t, m.srv.URL, true)
		if !c.bien {
			t.Setenv("EAIS_EMBED_PROVIDER", "")
		}
		var st store = newMemStore()
		if c.pg {
			st, _ = openPG(t)
		}
		e, err := laiEnv(t, st, c.pack)
		if err != nil {
			t.Fatalf("%s: newApp: %v", c.ten, err)
		}
		rep, err := e.app.ingest(context.Background())
		if err != nil {
			t.Fatalf("%s: nạp: %v", c.ten, err)
		}
		if r := e.ask(tokEng, qRAG); r.status != http.StatusOK {
			t.Fatalf("%s: hỏi: HTTP %d %s", c.ten, r.status, r.body)
		}
		if rep.Vectors != "" || m.nhung.Load() != 0 || m.xep.Load() != 0 || !strings.Contains(e.logs.String(), "truy hồi lai TẮT") {
			t.Errorf("%s: muốn chỉ từ khoá, 0 yêu cầu ra ngoài, log TẮT; được Vectors=%q, %d nhúng, %d xếp lại, log %s", c.ten, rep.Vectors,
				m.nhung.Load(), m.xep.Load(), e.logs.String())
		}
	}
}

func TestRetrievalAgainConfigHong(t *testing.T) {
	m := newMayNhungGia(t)
	datBienLai(t, m.srv.URL, true)
	if _, err := laiEnv(t, newMemStore(), true); err == nil || !strings.Contains(err.Error(), "cần kho PG") {
		t.Errorf("kho bộ nhớ: muốn lỗi cần kho PG, được %v", err)
	}
	st, _ := openPG(t)
	for _, c := range [][2]string{{"EAIS_EMBED_DIM", ""}, {"EAIS_RERANK_MODEL", ""}, {"EAIS_RAG_MIN_SCORE", "-1"}, {"EAIS_RAG_MIN_SCORE", "NaN"},
		{"EAIS_RAG_MIN_SCORE", "Inf"}, {"EAIS_RAG_POOL", "0"}} {
		bien, sai := c[0], c[1]
		datBienLai(t, m.srv.URL, true)
		t.Setenv(bien, sai)
		if _, err := laiEnv(t, st, true); err == nil || !strings.Contains(err.Error(), bien) {
			t.Errorf("%s=%q: muốn lỗi nhắc %s, được %v", bien, sai, bien, err)
		}
	}
	if m.nhung.Load() != 0 || m.xep.Load() != 0 {
		t.Errorf("cấu hình hỏng mà đã gửi %d yêu cầu nhúng, %d xếp lại", m.nhung.Load(), m.xep.Load())
	}
}
