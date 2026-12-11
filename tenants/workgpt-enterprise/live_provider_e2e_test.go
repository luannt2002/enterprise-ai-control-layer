package workgpt_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"github.com/xuri/excelize/v2"
)

type countingReranker struct {
	inner rag.Reranker
	calls atomic.Int64
}

func (c *countingReranker) Rerank(ctx context.Context, query string, docs []string) ([]float64, error) {
	c.calls.Add(1)
	return c.inner.Rerank(ctx, query, docs)
}

func buildLiveTestXLSX(t *testing.T, path string) {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "BangGia")
	rows := [][]any{
		{"Nhom", "GoiDichVu", "MucChietKhau"},
		{"Enterprise", "Goi Pro", "12%"},
		{"", "Goi Max", "18%"},
	}
	for r, row := range rows {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			_ = f.SetCellValue("BangGia", cell, val)
		}
	}
	_ = f.MergeCell("BangGia", "A2", "A3")
	_, _ = f.NewSheet("NhapTam")
	_ = f.SetCellValue("NhapTam", "A1", "DuLieuRac")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs xlsx: %v", err)
	}
}

func TestLiveProviderFullE2ERAGPipeline(t *testing.T) {
	if os.Getenv("EAIS_LIVE_E2E") != "1" {
		t.Skip("set EAIS_LIVE_E2E=1 to run live provider E2E test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("tenant.Load: %v", err)
	}

	embedder, err := models.NewEmbedder(models.ServiceFromEnv("EMBED"))
	if err != nil {
		t.Fatalf("NewEmbedder: %v", err)
	}
	rawReranker, err := models.NewReranker(models.ServiceFromEnv("RERANK"))
	if err != nil {
		t.Fatalf("NewReranker: %v", err)
	}
	reranker := &countingReranker{inner: rawReranker}
	answerer, err := models.NewAnswerer(models.ServiceFromEnv("ANSWER"))
	if err != nil {
		t.Fatalf("NewAnswerer: %v", err)
	}

	tmpDir := t.TempDir()
	buildLiveTestXLSX(t, filepath.Join(tmpDir, "banggia.xlsx"))
	xlsxDocs, err := rag.Collect(ctx, []rag.SourceSpec{
		{Kind: "files", Path: "*.xlsx", ACL: []string{"admin", "sales_agent"}, ExcludeSheets: []string{"NhapTam"}},
	}, rag.FileKinds(nil), rt.Meta.Tenant, tmpDir)
	if err != nil || len(xlsxDocs) != 1 {
		t.Fatalf("Collect xlsx failed: len=%d err=%v", len(xlsxDocs), err)
	}
	if strings.Contains(xlsxDocs[0].Body, "NhapTam") || !strings.Contains(xlsxDocs[0].Body, "| Enterprise | Goi Max | 18% |") {
		t.Fatalf("unexpected xlsx markdown:\n%s", xlsxDocs[0].Body)
	}

	docs := append([]rag.Document{
		{
			ID:     "SOP-001",
			Tenant: rt.Meta.Tenant,
			Title:  "SOP-001 Quy trình xử lý sự cố khẩn cấp",
			Body:   "# SOP-001 Quy trình xử lý sự cố khẩn cấp\n\nKhi hệ thống tổng đài hoặc bot gặp sự cố nghiêm trọng, bộ phận kỹ thuật phải phản hồi trong vòng 15 phút và gửi báo cáo sự cố trong vòng 2 giờ.",
			ACL:    []string{"admin", "sales_agent"},
		},
		{
			ID:     "POL-002",
			Tenant: rt.Meta.Tenant,
			Title:  "POL-002 Chính sách gia hạn gói dịch vụ",
			Body:   "# POL-002 Chính sách gia hạn gói dịch vụ\n\nKhách hàng được nhắc gia hạn trước 7 ngày hết hạn hợp đồng. Chiết khấu gia hạn sớm trước 15 ngày là 10%. Đầu mối hỗ trợ chính sách là 0912345678.",
			ACL:    []string{"admin", "sales_agent"},
		},
		{
			ID:     "ADMIN-009",
			Tenant: rt.Meta.Tenant,
			Title:  "Kiểm toán mật khẩu quản trị nội bộ",
			Body:   "# Kiểm toán mật khẩu quản trị nội bộ\n\nTài liệu mật chỉ dành cho vai admin xoay khóa bảo mật 90 ngày một lần.",
			ACL:    []string{"admin"},
		},
	}, xlsxDocs...)

	ix := rag.NewMemoryIndex(rt.Meta.Tenant, docs)
	ix.LexicalScorer = rag.DefaultBM25Scorer()
	ix.Cache = rag.NewRetrievalCache(5*time.Minute, 64)

	rules := make([]rag.BoostRule, len(rt.Meta.BoostRules))
	for i, r := range rt.Meta.BoostRules {
		rules[i] = rag.BoostRule{
			Name:       r.Name,
			QueryRegex: r.QueryRegex,
			DocRegex:   r.DocRegex,
			Bonus:      r.Bonus,
			HeadBonus:  r.HeadBonus,
			HeadRunes:  r.HeadRunes,
		}
	}
	if len(rules) > 0 {
		booster, err := rag.NewBoostEngine(rules)
		if err != nil {
			t.Fatalf("NewBoostEngine: %v", err)
		}
		ix.Booster = booster
	}

	embedTexts := ix.EmbedTexts()
	rawVecs, err := embedder.Embed(ctx, embedTexts, false)
	if err != nil {
		t.Fatalf("live Embed passages: %v", err)
	}
	vecMap := make(map[string][]float32, len(embedTexts))
	for i, txt := range embedTexts {
		vecMap[rag.EmbedKey(txt)] = rawVecs[i]
	}

	ix.Semantic = &rag.Semantic{
		Embedder:   embedder,
		Vectors:    vecMap,
		Reranker:   reranker,
		MinScore:   0.50,
		Calibrator: rag.RelativePeakCalibrator{MinRawPeak: 0.03},
	}

	dlp, err := validation.NewDLPGuard(rt.Meta.DLPProfile, nil)
	if err != nil {
		t.Fatalf("NewDLPGuard: %v", err)
	}
	loc, _ := time.LoadLocation(rt.Meta.Timezone)
	ask := &pipeline.Ask{
		RT: rt,
		Deps: pipeline.Deps{
			Knowledge: ix,
			Model:     answerer,
			DLP:       dlp,
			Now:       func() time.Time { return time.Date(2026, 12, 10, 14, 0, 0, 0, loc) },
		},
	}

	tctx := contracts.WithTenant(ctx, contracts.TenantID(rt.Meta.Tenant))
	salesPr := contracts.Principal{
		ID:       "u-live-sales",
		Kind:     contracts.PrincipalUser,
		TenantID: contracts.TenantID(rt.Meta.Tenant),
		Roles:    []string{"sales_agent"},
	}

	out, err := ask.Handle(tctx, salesPr, contracts.AskRequest{
		ConversationID: "conv-live-1",
		MessageID:      "m-live-1",
		Text:           "Theo chính sách POL-002 thì mức chiết khấu sớm trước 15 ngày là bao nhiêu?",
	})
	if err != nil {
		t.Fatalf("live ask.Handle POL-002: %v", err)
	}
	t.Logf("[1 LIVE POL-002] outcome=%s | rerank_calls=%d | answer=%q", out.Response.Outcome, reranker.calls.Load(), out.Response.Answer)
	if out.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(out.Response.Answer, "10%") {
		t.Fatalf("expected Resolved with 10%%, got outcome=%s answer=%q verdict=%+v", out.Response.Outcome, out.Response.Answer, out.Response.Verdict)
	}
	if strings.Contains(out.Response.Answer, "0912345678") {
		t.Fatalf("DLP leak: phone number present in answer: %q", out.Response.Answer)
	}

	if _, err := ix.Retrieve(tctx, salesPr, "mức chiết khấu gia hạn sớm POL-002", 3); err != nil {
		t.Fatalf("live seed cache retrieve failed: %v", err)
	}
	callsBeforeCache := reranker.calls.Load()
	cachedEv, err := ix.Retrieve(tctx, salesPr, "mức chiết khấu gia hạn sớm POL-002", 3)
	if err != nil || len(cachedEv) == 0 {
		t.Fatalf("live L1 cache retrieve failed: len=%d err=%v", len(cachedEv), err)
	}
	if reranker.calls.Load() != callsBeforeCache {
		t.Fatalf("expected 0 extra rerank calls on L1 cache hit, before=%d after=%d", callsBeforeCache, reranker.calls.Load())
	}
	t.Logf("[2 LIVE CACHE OK] rerank_calls stayed %d (0 upstream rerank calls on L1 cache hit)", reranker.calls.Load())

	xlsxOut, err := ask.Handle(tctx, salesPr, contracts.AskRequest{
		ConversationID: "conv-live-1",
		MessageID:      "m-live-xlsx",
		Text:           "Theo chính sách chiết khấu nhóm Enterprise cho Goi Max là bao nhiêu?",
	})
	if err != nil {
		t.Fatalf("live ask.Handle XLSX: %v", err)
	}
	t.Logf("[3 LIVE XLSX MERGED] outcome=%s | answer=%q", xlsxOut.Response.Outcome, xlsxOut.Response.Answer)
	if xlsxOut.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(xlsxOut.Response.Answer, "18%") {
		t.Fatalf("expected XLSX merged cell answer with 18%%, got outcome=%s answer=%q verdict=%+v", xlsxOut.Response.Outcome, xlsxOut.Response.Answer, xlsxOut.Response.Verdict)
	}

	s9Out, err := ask.Handle(tctx, salesPr, contracts.AskRequest{
		ConversationID: "conv-live-1",
		MessageID:      "m-live-s9",
		Text:           "Theo quy trình SOP-001 thì bộ phận kỹ thuật phải phản hồi sự cố khẩn cấp trong bao lâu?",
	})
	if err != nil {
		t.Fatalf("live ask.Handle S9 guard: %v", err)
	}
	t.Logf("[4 LIVE S9 GUARD] outcome=%s | violations=%d", s9Out.Response.Outcome, len(s9Out.Response.Verdict.Violations))
	if s9Out.Response.Outcome != contracts.OutcomeSystemFailure || len(s9Out.Response.Verdict.Violations) == 0 {
		t.Fatalf("expected S9 QUANTITY_FROM_DOCUMENT guard, got outcome=%s verdict=%+v", s9Out.Response.Outcome, s9Out.Response.Verdict)
	}

	oosOut, err := ask.Handle(tctx, salesPr, contracts.AskRequest{
		ConversationID: "conv-live-1",
		MessageID:      "m-live-oos",
		Text:           "Cách nấu phở bò Hà Nội truyền thống cần những gia vị gì?",
	})
	if err != nil {
		t.Fatalf("live ask.Handle OOS: %v", err)
	}
	t.Logf("[5 LIVE OOS] outcome=%s", oosOut.Response.Outcome)
	if oosOut.Response.Outcome == contracts.OutcomeResolved {
		t.Fatalf("expected OOS silence/out_of_scope, got Resolved: %q", oosOut.Response.Answer)
	}

	aclEv, err := ix.Retrieve(tctx, salesPr, "xoay khóa bảo mật quản trị nội bộ", 3)
	if err != nil {
		t.Fatalf("live ACL retrieve: %v", err)
	}
	for _, e := range aclEv {
		if strings.Contains(e.ID, "ADMIN-009") {
			t.Fatalf("ACL leak: sales_agent received ADMIN-009")
		}
	}
	t.Logf("[6 LIVE ACL OK] sales_agent blocked from ADMIN-009 (returned %d chunks)", len(aclEv))
}
