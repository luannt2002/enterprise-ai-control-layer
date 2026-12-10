package workgpt_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type stubKnowledgeModel struct {
	reply string
}

func (m stubKnowledgeModel) Generate(_ context.Context, _ models.Request) (contracts.Draft, error) {
	return contracts.Draft{Model: "stub-e2e", Text: m.reply, Verbatim: true}, nil
}

type stubReranker struct {
	scores []float64
}

func (r stubReranker) Name() string { return "stub-rerank" }
func (r stubReranker) Rerank(_ context.Context, _ string, docs []string) ([]float64, error) {
	out := make([]float64, len(docs))
	for i := range docs {
		if i < len(r.scores) {
			out[i] = r.scores[i]
		}
	}
	return out, nil
}

type stubEmbedder struct{}

func (stubEmbedder) Name() string { return "stub-embed" }
func (stubEmbedder) Embed(_ context.Context, texts []string, _ bool) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = []float32{1, 0}
	}
	return out, nil
}

func TestWorkGPTEnterprisePackRAGFeaturesE2E(t *testing.T) {
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("tenant.Load: %v", err)
	}
	if rt.Meta.LexicalScoring != meta.LexicalBM25 {
		t.Fatalf("expected lexical_scoring=bm25, got %q", rt.Meta.LexicalScoring)
	}
	if rt.Meta.MaxContextTokens != 4000 || rt.Meta.RetrievalCacheTTLSeconds != 300 || rt.Meta.DLPProfile != meta.DLPProfileVNStandard {
		t.Fatalf("unexpected RAG meta config: %+v", rt.Meta)
	}
	if len(rt.Meta.BoostRules) == 0 {
		t.Fatalf("expected boost_rules configured in pack.yaml")
	}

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
	booster, err := rag.NewBoostEngine(rules)
	if err != nil {
		t.Fatalf("NewBoostEngine: %v", err)
	}
	dlp, err := validation.NewDLPGuard(rt.Meta.DLPProfile, nil)
	if err != nil {
		t.Fatalf("NewDLPGuard: %v", err)
	}
	cache := rag.NewRetrievalCache(time.Duration(rt.Meta.RetrievalCacheTTLSeconds)*time.Second, 64)

	docs := []rag.Document{
		{
			ID:     "DOC-SOP-001",
			Tenant: rt.Meta.Tenant,
			Title:  "SOP-001 Escalation",
			Body:   "# SOP-001 Escalation\n\nQuy trình xử lý sự cố khẩn cấp SOP-001 yêu cầu phản hồi trong 15 phút.",
			ACL:    []string{"admin", "sales_agent"},
		},
		{
			ID:     "DOC-ADMIN-ONLY",
			Tenant: rt.Meta.Tenant,
			Title:  "Internal Admin Audit",
			Body:   "# Internal Admin Audit\n\nQuy trình kiểm toán nội bộ dành riêng cho quản trị viên.",
			ACL:    []string{"admin"},
		},
	}

	ix := rag.NewMemoryIndex(rt.Meta.Tenant, docs)
	ix.LexicalScorer = rag.DefaultBM25Scorer()
	ix.Booster = booster
	ix.Cache = cache

	ctx := contracts.WithTenant(context.Background(), contracts.TenantID(rt.Meta.Tenant))
	salesPr := contracts.Principal{ID: "u-sales", Kind: contracts.PrincipalUser, TenantID: contracts.TenantID(rt.Meta.Tenant), Roles: []string{"sales_agent"}}
	adminPr := contracts.Principal{ID: "u-admin", Kind: contracts.PrincipalUser, TenantID: contracts.TenantID(rt.Meta.Tenant), Roles: []string{"admin"}}

	ev1, err := ix.Retrieve(ctx, salesPr, "quy trình SOP-001", 3)
	if err != nil || len(ev1) == 0 || !strings.Contains(ev1[0].ID, "DOC-SOP-001") {
		t.Fatalf("expected DOC-SOP-001 first via BM25+Boost, got ev=%+v err=%v", ev1, err)
	}
	ev2, err := ix.Retrieve(ctx, salesPr, "quy trình SOP-001", 3)
	if err != nil || len(ev2) != len(ev1) {
		t.Fatalf("cache hit failed: ev=%+v err=%v", ev2, err)
	}
	adminEv, err := ix.Retrieve(ctx, adminPr, "kiểm toán nội bộ", 3)
	if err != nil || len(adminEv) == 0 {
		t.Fatalf("expected admin to see DOC-ADMIN-ONLY, got ev=%+v err=%v", adminEv, err)
	}
	salesHidden, err := ix.Retrieve(ctx, salesPr, "kiểm toán nội bộ", 3)
	if err != nil {
		t.Fatalf("sales retrieve err: %v", err)
	}
	for _, e := range salesHidden {
		if strings.Contains(e.ID, "DOC-ADMIN-ONLY") {
			t.Fatalf("ACL leak: sales received admin-only document via cache or index")
		}
	}

	calIx := rag.NewMemoryIndex(rt.Meta.Tenant, docs)
	vecs := map[string][]float32{}
	for _, txt := range calIx.EmbedTexts() {
		vecs[rag.EmbedKey(txt)] = []float32{1, 0}
	}
	calIx.Semantic = &rag.Semantic{
		Embedder:   stubEmbedder{},
		Vectors:    vecs,
		Reranker:   stubReranker{scores: []float64{0.01, 0.005}},
		MinScore:   0.50,
		Calibrator: rag.RelativePeakCalibrator{MinRawPeak: 0.05},
	}
	oosEv, err := calIx.Retrieve(ctx, salesPr, "cách nấu phở bò", 3)
	if err != nil {
		t.Fatalf("calibrated OOS retrieve err: %v", err)
	}
	if len(oosEv) != 0 {
		t.Fatalf("expected fail-closed OOS silence (0 evidence), got %+v", oosEv)
	}

	loc, _ := time.LoadLocation(rt.Meta.Timezone)
	ask := &pipeline.Ask{
		RT: rt,
		Deps: pipeline.Deps{
			Knowledge: ix,
			Model:     stubKnowledgeModel{reply: "Theo SOP-001, liên hệ CCCD 079200012345 hoặc SĐT 0912345678 trong 15 phút."},
			DLP:       dlp,
			Now:       func() time.Time { return time.Date(2026, 12, 10, 10, 0, 0, 0, loc) },
		},
	}
	out, err := ask.Handle(ctx, salesPr, contracts.AskRequest{
		ConversationID: "conv-rag-e2e",
		MessageID:      "msg-1",
		Text:           "quy trình SOP-001 là gì",
	})
	if err != nil {
		t.Fatalf("ask.Handle: %v", err)
	}
	if strings.Contains(out.Response.Answer, "079200012345") || strings.Contains(out.Response.Answer, "0912345678") {
		t.Fatalf("DLP failed to scrub PII from response: %q", out.Response.Answer)
	}
}
