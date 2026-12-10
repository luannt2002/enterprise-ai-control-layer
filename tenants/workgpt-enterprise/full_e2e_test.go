package workgpt_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
	workgpt "github.com/luannt2002/enterprise-ai-control-layer/tenants/workgpt-enterprise"
)

// TestWorkGPTFullE2EFromUATToPGStore chứng minh trọn bộ kiến trúc nhúng AI vào doanh nghiệp WorkGPT qua EAIS:
//
//	[1] Read-Only Bridge kéo dữ liệu thật từ uat_workgpt_ai (customer, bot, callcenter_cdrs, zalo_workgpt_messages)
//	[2] Nạp vào PostgreSQL EAIS local dưới role eais_app (bị ràng buộc bởi RLS)
//	[3] Đăng nhập SSO (1.1.1) → Thin JWT → PostgreSQL eais_auth_sessions → Principal (Admin, Sales ABAC, AI Agent)
//	[4] Chạy trọn Pipeline S0 → S1 → S2 → S3 → S4 → S5 → S6 (SQL_QUERY) → S9 (Validation) → S10 (Trace)
func TestWorkGPTFullE2EFromUATToPGStore(t *testing.T) {
	uatDSN := os.Getenv("WORKGPT_UAT_DSN")
	adminDSN := os.Getenv("EAIS_ADMIN_DSN")
	appDSN := os.Getenv("EAIS_APP_DSN")
	if uatDSN == "" || adminDSN == "" || appDSN == "" {
		t.Skip("cần WORKGPT_UAT_DSN, EAIS_ADMIN_DSN, EAIS_APP_DSN để chạy Full E2E thật")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Nạp Tenant Pack WorkGPT Enterprise
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("tenant.Load: %v", err)
	}
	loc, err := time.LoadLocation(rt.Meta.Timezone)
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}

	// 2. Migrate & mở PostgreSQL EAIS local bằng role eais_app (NOSUPERUSER NOBYPASSRLS)
	if err := pgstore.Migrate(ctx, adminDSN); err != nil {
		t.Fatalf("pgstore.Migrate: %v", err)
	}
	st, err := pgstore.Open(ctx, appDSN)
	if err != nil {
		t.Fatalf("pgstore.Open: %v", err)
	}
	defer st.Close()

	// 3. Kéo dữ liệu thật READ-ONLY từ uat_workgpt_ai và nạp vào PostgreSQL local có RLS
	snap, err := workgpt.ExtractFromUAT(ctx, uatDSN)
	if err != nil {
		t.Fatalf("ExtractFromUAT: %v", err)
	}
	if len(snap.Entities) == 0 || len(snap.Facts) == 0 {
		t.Fatalf("UAT snapshot rỗng: entities=%d facts=%d", len(snap.Entities), len(snap.Facts))
	}
	loadCtx := contracts.WithTenant(ctx, workgpt.TenantID)
	if err := st.Load(loadCtx, snap.Entities, snap.Facts, nil); err != nil {
		t.Fatalf("st.Load vào PostgreSQL RLS thất bại: %v", err)
	}
	t.Logf("[BRIDGE OK] Trích từ uat_workgpt_ai → nạp PG RLS: %d entities, %d facts", len(snap.Entities), len(snap.Facts))

	// 4. Đăng ký user vào eais_auth_users + Login SSO (1.1.1) → Thin JWT + AI Agent Delegation
	adminHash, _ := auth.HashPassword("Admin#WorkGPT2026")
	salesHash, _ := auth.HashPassword("Sales#WorkGPT2026")
	if err := st.UpsertUser(ctx, auth.DirectoryEntry{
		Profile: auth.UserProfile{
			UserID: "u-admin", TenantID: workgpt.TenantID, WorkspaceID: "ws-exec",
			DisplayName: "WorkGPT Admin", Email: "admin@workgpt.local",
		},
		PasswordHash: adminHash,
		Principal: contracts.Principal{
			ID: "u-admin", TenantID: workgpt.TenantID, WorkspaceID: "ws-exec",
			Kind: contracts.PrincipalUser, Roles: []string{"admin"}, Permissions: []string{"metrics.read"},
		},
	}); err != nil {
		t.Fatalf("UpsertUser admin: %v", err)
	}
	if err := st.UpsertUser(ctx, auth.DirectoryEntry{
		Profile: auth.UserProfile{
			UserID: "u-sales", TenantID: workgpt.TenantID, WorkspaceID: "ws-sales",
			DisplayName: "WorkGPT Sales", Email: "sales@workgpt.local",
		},
		PasswordHash: salesHash,
		Principal: contracts.Principal{
			ID: "u-sales", TenantID: workgpt.TenantID, WorkspaceID: "ws-sales",
			Kind: contracts.PrincipalUser, Roles: []string{"sales_agent"}, Permissions: []string{"metrics.read"},
			Attributes: map[string]string{"entity_scope": snap.OtherCustomerKey},
		},
	}); err != nil {
		t.Fatalf("UpsertUser sales: %v", err)
	}

	signer, _ := auth.NewHS256Signer([]byte("workgpt-e2e-signing-key"), "workgpt-sso", nil)
	sso, _ := auth.NewDirectorySSOProvider(signer, st, st, nil)
	jwtAuth := auth.NewJWTAuthenticator(signer, st)

	adminLogin, err := sso.Login(ctx, auth.SSOLoginRequest{Email: "admin@workgpt.local", Password: "Admin#WorkGPT2026"})
	if err != nil {
		t.Fatalf("Admin Login: %v", err)
	}
	adminPr, err := jwtAuth.Authenticate(ctx, adminLogin.AccessToken)
	if err != nil {
		t.Fatalf("Admin Authenticate: %v", err)
	}

	salesLogin, err := sso.Login(ctx, auth.SSOLoginRequest{Email: "sales@workgpt.local", Password: "Sales#WorkGPT2026"})
	if err != nil {
		t.Fatalf("Sales Login: %v", err)
	}
	salesPr, err := jwtAuth.Authenticate(ctx, salesLogin.AccessToken)
	if err != nil {
		t.Fatalf("Sales Authenticate: %v", err)
	}

	delResp, err := sso.DelegateToAgent(ctx, adminPr, auth.DelegateRequest{
		AgentID: "agent-workgpt-ops", Scopes: []string{"metrics.read"}, TTLSeconds: 600,
	})
	if err != nil {
		t.Fatalf("DelegateToAgent: %v", err)
	}
	agentPr, err := jwtAuth.Authenticate(ctx, delResp.AccessToken)
	if err != nil {
		t.Fatalf("Agent Authenticate: %v", err)
	}

	// 5. Chạy trọn Pipeline EAIS (S0 → S10) trên dữ liệu thật của WorkGPT!
	ask := &pipeline.Ask{
		RT: rt,
		Deps: pipeline.Deps{
			Directory: st,
			Facts:     st,
			Now:       func() time.Time { return time.Date(2026, 12, 10, 14, 0, 0, 0, loc) },
		},
	}

	// Flow A: Admin hỏi thời lượng tổng đài thật từ callcenter_cdrs
	if snap.CallCustomerKey != "" {
		qCall := fmt.Sprintf("Thời lượng gọi tổng đài của %s ngày %s là bao nhiêu?",
			snap.CallCustomerKey, snap.CallSampleDay.Format("02/01/2006"))
		out, err := ask.Handle(ctx, adminPr, contracts.AskRequest{ConversationID: "conv-workgpt", MessageID: "msg-1", Text: qCall})
		if err != nil {
			t.Fatalf("Flow A (CallCenter SQL_QUERY) lỗi: %v", err)
		}
		wantNum := strconv.Itoa(snap.CallExpectedSec)
		if out.Response.Outcome != contracts.OutcomeResolved || out.Plan.Route != contracts.RouteSQLQuery {
			t.Fatalf("Flow A sai outcome/route: outcome=%q route=%q answer=%q", out.Response.Outcome, out.Plan.Route, out.Response.Answer)
		}
		if !strings.Contains(out.Response.Answer, wantNum) {
			t.Fatalf("Flow A answer không chứa số thật %s: %q", wantNum, out.Response.Answer)
		}
		t.Logf("[FLOW A — CALLCENTER SQL_QUERY OK] Q=%q → A=%q (Route=%s, Spans=%d)", qCall, out.Response.Answer, out.Plan.Route, len(out.Spans))

		// Flow B: Sales bị chặn ABAC khi hỏi khách ngoài entity_scope của mình
		if snap.OtherCustomerKey != "" {
			denied, err := ask.Handle(ctx, salesPr, contracts.AskRequest{ConversationID: "conv-workgpt", MessageID: "msg-2", Text: qCall})
			if err != nil {
				t.Fatalf("Flow B (ABAC) lỗi: %v", err)
			}
			if denied.Response.Outcome != contracts.OutcomePermissionDenied {
				t.Fatalf("Flow B kỳ vọng PERMISSION_DENIED, nhận: %q (%q)", denied.Response.Outcome, denied.Response.Answer)
			}
			t.Logf("[FLOW B — ABAC PERMISSION_DENIED OK] Sales (scope=%s) hỏi %s → Outcome=%s",
				snap.OtherCustomerKey, snap.CallCustomerKey, denied.Response.Outcome)
		}
	}

	// Flow C: AI Agent thay mặt Admin hỏi sản lượng tin nhắn Zalo thật từ zalo_workgpt_messages
	if snap.MsgBotKey != "" {
		qMsg := fmt.Sprintf("Sản lượng tin nhắn Zalo của %s ngày %s là bao nhiêu?",
			snap.MsgBotKey, snap.MsgSampleDay.Format("02/01/2006"))
		out, err := ask.Handle(ctx, agentPr, contracts.AskRequest{ConversationID: "conv-workgpt", MessageID: "msg-3", Text: qMsg})
		if err != nil {
			t.Fatalf("Flow C (Agent Zalo SQL_QUERY) lỗi: %v", err)
		}
		wantNum := strconv.Itoa(snap.MsgExpectedCount)
		if out.Response.Outcome != contracts.OutcomeResolved || !strings.Contains(out.Response.Answer, wantNum) {
			t.Fatalf("Flow C sai: outcome=%q answer=%q (muốn chứa %s)", out.Response.Outcome, out.Response.Answer, wantNum)
		}
		t.Logf("[FLOW C — AI AGENT DELEGATED SQL_QUERY OK] AuditIdentity=%q | Q=%q → A=%q",
			agentPr.AuditIdentity(), qMsg, out.Response.Answer)
	}

	// Flow D: Hỏi ngày phi lý "31/02" → chặn đoán mò
	badOut, err := ask.Handle(ctx, adminPr, contracts.AskRequest{
		ConversationID: "conv-workgpt",
		MessageID:      "msg-4",
		Text:           fmt.Sprintf("Thời lượng gọi tổng đài của %s ngày 31/02 là bao nhiêu?", snap.CallCustomerKey),
	})
	if err != nil {
		t.Fatalf("Flow D lỗi: %v", err)
	}
	if badOut.Response.Outcome == contracts.OutcomeResolved {
		t.Fatalf("Flow D: ngày 31/02 không được phép trả RESOLVED: %q", badOut.Response.Answer)
	}
	t.Logf("[FLOW D — INVALID DATE GUARD OK] Q='...ngày 31/02' → Outcome=%s", badOut.Response.Outcome)
}
