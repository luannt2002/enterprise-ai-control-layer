package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

// mayVietLaiGia là máy chủ giao thức chat giả: luôn đề xuất câu viết lại cauMoi, đếm số yêu cầu nhận được.
func mayVietLaiGia(t *testing.T, cauMoi string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		b, _ := json.Marshal(map[string][]string{"cau_hoi": {cauMoi}})
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": string(b)}}}})
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

// D-RAG-06: lớp viết lại câu hỏi nối vào app CHỈ khi EAIS_REWRITE_PROVIDER được đặt; đặt sai thì newApp lỗi (không lặng lẽ chạy không viết lại).
func TestVietLaiBatTheoMoiTruong(t *testing.T) {
	srv, _ := mayVietLaiGia(t, "x")
	t.Setenv("EAIS_REWRITE_PROVIDER", "")
	if e := newEnv(t, newMemStore()); e.app.rewriter != nil || e.app.history != nil || e.app.ask.Load().Deps.Rewriter != nil {
		t.Fatal("EAIS_REWRITE_PROVIDER trống: lớp viết lại phải tắt")
	}
	t.Setenv("EAIS_REWRITE_PROVIDER", "chat_completions")
	t.Setenv("EAIS_REWRITE_BASE_URL", srv.URL)
	t.Setenv("EAIS_REWRITE_MODEL", "m")
	t.Setenv("EAIS_REWRITE_API_KEY", "k")
	// pack chưa bật đường tri thức (construction, D-AI-02): biến đặt mà vẫn KHÔNG gọi model
	if e := newEnv(t, newMemStore()); e.app.ask.Load().Deps.Rewriter != nil {
		t.Fatal("pack không bật knowledge_fallback: lớp viết lại phải tắt dù EAIS_REWRITE_* đặt")
	}
	batTriThuc := func(packDir string) {
		p := filepath.Join(packDir, "intents.yaml")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, append([]byte("knowledge_fallback: sop_question\n"), b...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	packDir, dataRoot := tenantFixtures(t, uniqTenant("vl"))
	batTriThuc(packDir)
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if a.ask.Load().Deps.Rewriter == nil || a.ask.Load().Deps.History == nil {
		t.Fatal("pack bật knowledge_fallback + EAIS_REWRITE_* đủ: luồng hỏi phải có lớp viết lại + lịch sử")
	}
	t.Setenv("EAIS_REWRITE_PROVIDER", "giao-thuc-la")
	if _, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.DiscardHandler)); err == nil || !strings.Contains(err.Error(), "EAIS_REWRITE") {
		t.Fatalf("giao thức lạ phải làm newApp lỗi, được %v", err)
	}
}

// Câu không có từ khoá ý định và dự phòng S4 không bắt được: lớp viết lại đề xuất câu có từ khoá → trả lời từ tài liệu; lời gọi viết lại tính vào
// usage của lượt (meteredRewriter); câu trả lời vẫn là chữ trích của tài liệu.
func TestVietLaiQuaApp(t *testing.T) {
	const tn = "so-tay-vl"
	srv, n := mayVietLaiGia(t, "Theo quy trình nghỉ phép, nhân viên phải gửi đơn trước mấy ngày?")
	r, err := models.NewRewriter(models.ServiceConfig{Provider: models.ProtocolChat, BaseURL: srv.URL, Model: "m", APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	a := exampleApp(t, newMemStore(), loadExamplePack(t, tn), repoPath("examples/01-knowledge-base/docs"))
	a.rewriter, a.history = meteredRewriter{inner: r}, pipeline.NewMemoryHistory(rewriteTurns)
	a.setAsk("v-test")
	acc := &usageAcc{}
	ctx := context.WithValue(context.Background(), usageKey{}, acc)
	pr := contracts.Principal{ID: "u-nv", TenantID: tn, Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}}
	out, err := a.askFor(a.dataVersionNow()).Handle(ctx, pr, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: "Muốn nghỉ 3 ngày thì phải báo trước mấy hôm?"})
	if err != nil {
		t.Fatal(err)
	}
	if r := out.Response; r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "5 ngày làm việc") || len(r.Citations) == 0 {
		t.Fatalf("muốn RESOLVED từ QT-NGHI-PHEP bản 2, được %s %q", r.Outcome, r.Answer)
	}
	// usage của lượt = 1 lời gọi viết lại + 1 lời gọi S8 (model trích tất định, meteredModel cũng đếm)
	if n.Load() != 1 || acc.record("t", "x").Calls != 2 {
		t.Errorf("muốn đúng 1 lời gọi viết lại, tính vào usage của lượt cùng lời gọi S8: máy giả %d, usage %d (muốn 2)", n.Load(), acc.record("t", "x").Calls)
	}
}
