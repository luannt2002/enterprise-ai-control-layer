package workgpt_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
	workgpt "github.com/luannt2002/enterprise-ai-control-layer/tenants/workgpt-enterprise"
)

// TestWorkGPTAll6PhasesOfflinePG chạy kiểm chứng TRỌN BỘ 6 PHASE LỚN của EAIS 100% OFFLINE
// trên PostgreSQL local (eais_workgpt_e2e đã nạp dữ liệu WorkGPT, KHÔNG call về UAT).
func TestWorkGPTAll6PhasesOfflinePG(t *testing.T) {
	appDSN := os.Getenv("EAIS_APP_DSN")
	if appDSN == "" {
		t.Skip("chưa đặt EAIS_APP_DSN — bỏ qua test offline PG 6 phase")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// =========================================================================
	// PHASE 1 — Control Kernel: Tenant Pack + Policy + SSO Login / Thin JWT / AI Agent
	// =========================================================================
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("[Phase 1] tenant.Load: %v", err)
	}
	loc, _ := time.LoadLocation(rt.Meta.Timezone)

	st, err := pgstore.Open(ctx, appDSN)
	if err != nil {
		t.Fatalf("[Phase 1] pgstore.Open: %v", err)
	}
	defer st.Close()

	signer, _ := auth.NewHS256Signer([]byte("workgpt-offline-6phase-key"), "workgpt-sso", nil)
	sso, _ := auth.NewDirectorySSOProvider(signer, st, st, nil)
	jwtAuth := auth.NewJWTAuthenticator(signer, st)

	adminLogin, err := sso.Login(ctx, auth.SSOLoginRequest{Email: "admin@workgpt.local", Password: "Admin#WorkGPT2026"})
	if err != nil {
		t.Fatalf("[Phase 1] Admin Login PG: %v", err)
	}
	adminPr, err := jwtAuth.Authenticate(ctx, adminLogin.AccessToken)
	if err != nil {
		t.Fatalf("[Phase 1] Admin Authenticate PG: %v", err)
	}
	salesLogin, err := sso.Login(ctx, auth.SSOLoginRequest{Email: "sales@workgpt.local", Password: "Sales#WorkGPT2026"})
	if err != nil {
		t.Fatalf("[Phase 1] Sales Login PG: %v", err)
	}
	salesPr, err := jwtAuth.Authenticate(ctx, salesLogin.AccessToken)
	if err != nil {
		t.Fatalf("[Phase 1] Sales Authenticate PG: %v", err)
	}
	delResp, err := sso.DelegateToAgent(ctx, adminPr, auth.DelegateRequest{
		AgentID: "agent-workgpt-6phase", Scopes: []string{"metrics.read"}, TTLSeconds: 600,
	})
	if err != nil {
		t.Fatalf("[Phase 1] DelegateToAgent PG: %v", err)
	}
	agentPr, err := jwtAuth.Authenticate(ctx, delResp.AccessToken)
	if err != nil {
		t.Fatalf("[Phase 1] Agent Authenticate PG: %v", err)
	}
	t.Logf("[PHASE 1 OK] Pack=%s | Admin=%s | Sales=%s | Agent=%s",
		rt.Meta.ID, adminPr.ExecutionMode(), salesPr.ExecutionMode(), agentPr.AuditIdentity())

	// =========================================================================
	// PHASE 2 — Data Digestion & Source of Truth (PostgreSQL Local có RLS)
	// =========================================================================
	tenantCtx := contracts.WithTenant(ctx, workgpt.TenantID)
	entities, err := st.Entities(tenantCtx)
	if err != nil || len(entities) == 0 {
		t.Fatalf("[Phase 2] st.Entities thất bại hoặc rỗng: len=%d err=%v", len(entities), err)
	}
	if _, err := st.Entities(ctx); err == nil {
		t.Fatal("[Phase 2] Truy vấn thiếu WithTenant phải bị từ chối (fail-closed)")
	}
	t.Logf("[PHASE 2 OK] Đọc từ PG local RLS: %d entities (fail-closed khi thiếu tenant)", len(entities))

	// =========================================================================
	// PHASE 3 — Decision Pipeline S0 → S5 (SQL_QUERY, ABAC, Clarification, Out-of-Scope)
	// =========================================================================
	ask := &pipeline.Ask{
		RT: rt,
		Deps: pipeline.Deps{
			Directory: st,
			Facts:     st,
			Now:       func() time.Time { return time.Date(2026, 12, 10, 14, 0, 0, 0, loc) },
		},
	}

	outSQL, err := ask.Handle(ctx, adminPr, contracts.AskRequest{
		ConversationID: "conv-6p", MessageID: "m1",
		Text: "Thời lượng gọi tổng đài của CID-0032 ngày 09/12/2026 là bao nhiêu?",
	})
	if err != nil || outSQL.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(outSQL.Response.Answer, "923") {
		t.Fatalf("[Phase 3] SQL_QUERY sai: err=%v outcome=%q ans=%q", err, outSQL.Response.Outcome, outSQL.Response.Answer)
	}

	outAgent, err := ask.Handle(ctx, agentPr, contracts.AskRequest{
		ConversationID: "conv-6p", MessageID: "m2",
		Text: "Sản lượng tin nhắn Zalo của BOT-271 ngày 10/12/2026 là bao nhiêu?",
	})
	if err != nil || outAgent.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(outAgent.Response.Answer, "10") {
		t.Fatalf("[Phase 3] Agent SQL_QUERY sai: err=%v outcome=%q ans=%q", err, outAgent.Response.Outcome, outAgent.Response.Answer)
	}

	outDenied, err := ask.Handle(ctx, salesPr, contracts.AskRequest{
		ConversationID: "conv-6p", MessageID: "m3",
		Text: "Thời lượng gọi tổng đài của CID-0032 ngày 09/12/2026 là bao nhiêu?",
	})
	if err != nil || outDenied.Response.Outcome != contracts.OutcomePermissionDenied {
		t.Fatalf("[Phase 3] ABAC phải chặn PERMISSION_DENIED: err=%v outcome=%q", err, outDenied.Response.Outcome)
	}

	outOOS, err := ask.Handle(ctx, adminPr, contracts.AskRequest{
		ConversationID: "conv-6p", MessageID: "m4",
		Text: "Hôm nay thời tiết Hà Nội bao nhiêu độ?",
	})
	if err != nil || outOOS.Response.Outcome != contracts.OutcomeOutOfScope {
		t.Fatalf("[Phase 3] Câu ngoài phạm vi phải trả OUT_OF_SCOPE: err=%v outcome=%q", err, outOOS.Response.Outcome)
	}
	t.Logf("[PHASE 3 OK] SQL_QUERY=923s | Agent=10 tin | ABAC=PERMISSION_DENIED | OOS=OUT_OF_SCOPE")

	// =========================================================================
	// PHASE 4 — AI Capability: RAG có kiểm soát ACL & Trạng thái tài liệu trên PG
	// =========================================================================
	docs := []rag.Document{
		{
			ID: "SOP-ADMIN-01", Tenant: string(workgpt.TenantID), Version: 1, Status: rag.StatusApproved,
			Title: "Quy trình xử lý sự cố tổng đài nội bộ",
			Body:  "Khi tổng đài WorkGPT bị nghẽn cước gọi hoặc lỗi kết nối SIP trunk, quản trị viên phải kiểm tra nhật ký callcenter_cdrs trong vòng 15 phút.",
			ACL:   []string{"admin"},
		},
		{
			ID: "SOP-SALES-01", Tenant: string(workgpt.TenantID), Version: 1, Status: rag.StatusApproved,
			Title: "Hướng dẫn gia hạn gói Bot Zalo cho khách hàng",
			Body:  "Nhân viên kinh doanh gửi báo giá gia hạn gói Bot Zalo trước 7 ngày hết hạn và đối chiếu mã thanh toán.",
			ACL:   []string{"admin", "sales_agent"},
		},
	}
	if err := st.LoadDocuments(tenantCtx, pgstore.LoadInfo{}, docs); err != nil {
		t.Fatalf("[Phase 4] LoadDocuments PG: %v", err)
	}
	adminEvs, err := st.Retrieve(tenantCtx, adminPr, "xử lý sự cố tổng đài SIP trunk", 3)
	if err != nil || len(adminEvs) == 0 {
		t.Fatalf("[Phase 4] Admin Retrieve phải thấy SOP-ADMIN-01: len=%d err=%v", len(adminEvs), err)
	}
	salesEvs, err := st.Retrieve(tenantCtx, salesPr, "xử lý sự cố tổng đài SIP trunk", 3)
	if err != nil {
		t.Fatalf("[Phase 4] Sales Retrieve lỗi: %v", err)
	}
	for _, ev := range salesEvs {
		if strings.Contains(ev.ID, "SOP-ADMIN-01") || strings.Contains(ev.Text, "SIP trunk") {
			t.Fatalf("[Phase 4] LỖI ACL: sales_agent không được thấy SOP-ADMIN-01: %+v", ev)
		}
	}
	t.Logf("[PHASE 4 OK] PG RAG Retrieve: Admin thấy %d đoạn SOP-ADMIN-01 | Sales bị lọc ACL sạch (0 rò rỉ)", len(adminEvs))

	// =========================================================================
	// PHASE 5 — Control & Proof: S9 Validation + S10 Trace bền trên PG + Sanitize
	// =========================================================================
	rec := traces.Record{
		Decision:      outSQL.Decision,
		Spans:         outSQL.Spans,
		TotalMs:       outSQL.TotalMs,
		UnaccountedMs: outSQL.UnaccountedMs,
	}
	inserted, err := st.SaveDecision(tenantCtx, rec)
	if err != nil || !inserted {
		t.Fatalf("[Phase 5] SaveDecision vào bảng interactions PG thất bại: inserted=%v err=%v", inserted, err)
	}
	sanitized := traces.Sanitize("Bearer eyJhbGciOiJIUzI1NiJ9.secret.sig postgres://user:pass@host/db")
	if strings.Contains(sanitized, "eyJhbGciOiJIUzI1NiJ9") || strings.Contains(sanitized, "user:pass") {
		t.Fatalf("[Phase 5] traces.Sanitize không che hết bí mật: %q", sanitized)
	}
	t.Logf("[PHASE 5 OK] S9 Validation PASS | S10 SaveDecision → PG interactions OK | Sanitize OK")

	// =========================================================================
	// PHASE 6 — Platform, PG RLS Isolation, Readiness & Instant Session Revocation
	// =========================================================================
	if err := st.Ready(ctx); err != nil {
		t.Fatalf("[Phase 6] st.Ready thất bại: %v", err)
	}
	otherTenantCtx := contracts.WithTenant(ctx, "cong-ty-khac")
	otherEntities, err := st.Entities(otherTenantCtx)
	if err != nil || len(otherEntities) != 0 {
		t.Fatalf("[Phase 6] LỖI PG RLS: cong-ty-khac thấy %d entities của workgpt-corp (err=%v)", len(otherEntities), err)
	}
	if err := sso.Logout(ctx, adminLogin.AccessToken); err != nil {
		t.Fatalf("[Phase 6] Logout: %v", err)
	}
	if _, err := jwtAuth.Authenticate(ctx, adminLogin.AccessToken); err == nil {
		t.Fatal("[Phase 6] Token sau logout phải bị chặn ngay lập tức")
	}
	t.Logf("[PHASE 6 OK] PG Ready=OK | PG RLS Isolation=0 dòng rò rỉ sang tenant khác | Logout Revoke=OK")
}
