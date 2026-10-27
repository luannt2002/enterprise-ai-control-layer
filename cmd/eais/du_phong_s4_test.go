package main

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

// exampleApp dựng app với pack của examples/01-knowledge-base trên kho st: nạp tài liệu dưới docsDir cho tenant của rt rồi dựng luồng hỏi
// qua setAsk — đúng chỗ newApp / ingest dựng nó. Không qua newApp để nạp thẳng từ docsDir (không dựng <data>/<tenant>/); đường newApp → ingest
// của pack chỉ tài liệu có test riêng (TestPackChiTaiLieu).
func exampleApp(t *testing.T, st store, rt *tenant.Runtime, docsDir string) *app {
	t.Helper()
	docs, err := rag.LoadMarkdown(docsDir, rt.Meta.Tenant)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Load(contracts.WithTenant(context.Background(), contracts.TenantID(rt.Meta.Tenant)), nil, nil, docs); err != nil {
		t.Fatal(err)
	}
	now, _ := time.Parse(time.RFC3339, clockForTest) // ngày hỏi 20/10/2026: bản 2 của quy trình nghỉ phép đang hiệu lực
	a := &app{rt: rt, st: st, clock: func() time.Time { return now }, model: &meteredModel{inner: &models.Extractive{}, name: "extractive"},
		log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	a.setAsk("v-test")
	return a
}

func loadExamplePack(t *testing.T, tenantID string) *tenant.Runtime {
	t.Helper()
	rt, err := tenant.Load(repoPath("examples/01-knowledge-base/pack"))
	if err != nil {
		t.Fatal(err)
	}
	rt.Meta.Tenant = tenantID
	return rt
}

// D-RAG-03: dự phòng S4 bật theo pack, nối vào luồng hỏi ở setAsk. Pack ví dụ BẬT: câu không có từ khoá nào của ý định nhưng kho có tài
// liệu trả lời thì tới route tri thức (ý định do dự phòng chọn); cùng câu với pack tắt thì ngoài phạm vi như cũ. Câu ngoài kho vẫn ngoài
// phạm vi khi bật. Pack tham chiếu tenants/construction giữ tắt. Các chốt của dự phòng (câu số liệu, quyền, nhiều ý định) đã có test ở
// core/pipeline và tenants/construction — đây chỉ canh ĐƯỜNG NỐI.
func TestDuPhongS4TheoPack(t *testing.T) {
	const tn = "so-tay-mau"
	// không chữ nào là từ khoá của ý định (intents.yaml); "Đơn nghỉ phép năm gửi trước mấy ngày?" thì luật đã khớp "nghỉ phép", không qua dự phòng
	const hoi = "Nghỉ ốm đột xuất thì báo cho ai?"
	pr := contracts.Principal{ID: "u-nv", TenantID: tn, Kind: contracts.PrincipalUser, Roles: []string{"nhan-vien"}}
	ask := func(a *app, q string) (contracts.AskResponse, contracts.RoutePlan) {
		t.Helper()
		out, err := a.askFor(a.dataVersionNow()).Handle(context.Background(), pr, contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: q})
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		return out.Response, out.Plan
	}
	bat := loadExamplePack(t, tn)
	if bat.KnowledgeFallback != "hoi_so_tay" {
		t.Fatalf("pack ví dụ phải BẬT dự phòng S4 (knowledge_fallback: hoi_so_tay), được %q", bat.KnowledgeFallback)
	}
	tat := *bat
	tat.KnowledgeFallback = ""

	r, plan := ask(exampleApp(t, newMemStore(), bat, repoPath("examples/01-knowledge-base/docs")), hoi)
	if r.Outcome != contracts.OutcomeResolved || plan.Route != contracts.RouteRAG || plan.Intent.Rule != "intent:fallback" ||
		!strings.Contains(r.Answer, "báo trưởng nhóm trong buổi sáng") || len(r.Citations) == 0 || r.Citations[0].Source.DocumentID != "QT-NGHI-PHEP" {
		t.Errorf("bật: muốn RAG do dự phòng chọn, trích QT-NGHI-PHEP; được %s %s rule=%q → %q %+v", r.Outcome, plan.Route, plan.Intent.Rule, r.Answer, r.Citations)
	}
	if r, _ := ask(exampleApp(t, newMemStore(), &tat, repoPath("examples/01-knowledge-base/docs")), hoi); r.Outcome != contracts.OutcomeOutOfScope {
		t.Errorf("tắt: cùng câu phải OUT_OF_SCOPE như trước khi bật, được %s → %q", r.Outcome, r.Answer)
	}
	if r, _ := ask(exampleApp(t, newMemStore(), bat, repoPath("examples/01-knowledge-base/docs")), "Căng tin mở cửa vào cuối tuần không?"); r.Outcome != contracts.OutcomeOutOfScope {
		t.Errorf("bật, câu ngoài kho: muốn OUT_OF_SCOPE, được %s → %q", r.Outcome, r.Answer)
	}
	ct, err := tenant.Load(repoPath("tenants/construction/pack"))
	if err != nil {
		t.Fatal(err)
	}
	if ct.KnowledgeFallback != "" {
		t.Errorf("pack tham chiếu construction phải giữ TẮT dự phòng S4, được %q", ct.KnowledgeFallback)
	}
}
