package pgstore

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// TestPGAuthStoreFullSSOLifecycle kiểm chứng toàn bộ luồng 1.1.1 trên PostgreSQL THẬT
// (migration 0012 → UpsertUser → Login → Thin JWT → Authenticate qua auth_sessions → Delegate AI Agent → Logout thu hồi tức thì).
func TestPGAuthStoreFullSSOLifecycle(t *testing.T) {
	adminDSN := os.Getenv("EAIS_ADMIN_DSN")
	appDSN := os.Getenv("EAIS_APP_DSN")
	if adminDSN == "" || appDSN == "" {
		t.Skip("chưa đặt EAIS_ADMIN_DSN / EAIS_APP_DSN — bỏ qua test PostgreSQL thật")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := Migrate(ctx, adminDSN); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	st, err := Open(ctx, appDSN)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	pwHash, err := auth.HashPassword("PG#Secret2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	tenantID := contracts.TenantID("pg-sso-" + time.Now().Format("150405.000"))
	email := "alice." + string(tenantID) + "@corp.local"

	if err := st.UpsertUser(ctx, auth.DirectoryEntry{
		Profile: auth.UserProfile{
			UserID:      "u-alice",
			TenantID:    tenantID,
			WorkspaceID: "ws-finance",
			DisplayName: "Alice PG",
			Email:       email,
			Department:  "Finance",
		},
		PasswordHash: pwHash,
		Principal: contracts.Principal{
			ID:          "u-alice",
			TenantID:    tenantID,
			WorkspaceID: "ws-finance",
			Kind:        contracts.PrincipalUser,
			Roles:       []string{"manager"},
			Permissions: []string{"metrics.read", "knowledge.read"},
			Attributes:  map[string]string{"cost_center": "FIN-01"},
		},
	}); err != nil {
		t.Fatalf("UpsertUser: %v", err)
	}

	signer, err := auth.NewHS256Signer([]byte("pg-e2e-signing-key"), "sso.pg.local", nil)
	if err != nil {
		t.Fatalf("NewHS256Signer: %v", err)
	}
	sso, err := auth.NewDirectorySSOProvider(signer, st, st, nil)
	if err != nil {
		t.Fatalf("NewDirectorySSOProvider: %v", err)
	}
	jwtAuth := auth.NewJWTAuthenticator(signer, st)

	// 1. Sai mật khẩu → ErrUnauthenticated
	if _, err := sso.Login(ctx, auth.SSOLoginRequest{Email: email, Password: "wrong"}); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("sai password phải trả ErrUnauthenticated, nhận: %v", err)
	}

	// 2. Đăng nhập thành công trên PostgreSQL → lưu auth_sessions + cấp Thin JWT
	loginResp, err := sso.Login(ctx, auth.SSOLoginRequest{Email: email, Password: "PG#Secret2026"})
	if err != nil {
		t.Fatalf("Login PG: %v", err)
	}
	if loginResp.Principal.TenantID != tenantID || loginResp.Principal.WorkspaceID != "ws-finance" {
		t.Fatalf("Principal sau login PG sai: %+v", loginResp.Principal)
	}

	// 3. Xác thực Thin JWT đọc ngược từ bảng auth_sessions trong PostgreSQL
	pr, err := jwtAuth.Authenticate(ctx, loginResp.AccessToken)
	if err != nil {
		t.Fatalf("Authenticate PG: %v", err)
	}
	if pr.ID != "u-alice" || pr.WorkspaceID != "ws-finance" || pr.ExecutionMode() != contracts.ModeHumanDirect {
		t.Fatalf("Principal từ auth_sessions PG sai: %+v", pr)
	}

	// 4. Ủy quyền AI Agent → lưu phiên riêng trong auth_sessions
	delResp, err := sso.DelegateToAgent(ctx, pr, auth.DelegateRequest{
		AgentID:    "agent-fin-copilot",
		Scopes:     []string{"metrics.read"},
		TTLSeconds: 600,
	})
	if err != nil {
		t.Fatalf("DelegateToAgent PG: %v", err)
	}
	agentPr, err := jwtAuth.Authenticate(ctx, delResp.AccessToken)
	if err != nil {
		t.Fatalf("Authenticate Agent PG: %v", err)
	}
	if agentPr.ExecutionMode() != contracts.ModeAgentOnBehalfOfHuman || !agentPr.DelegationAllows("metrics.read") || agentPr.DelegationAllows("knowledge.read") {
		t.Fatalf("Agent Principal từ PG sai: %+v", agentPr)
	}

	// 5. Logout thu hồi tức thì trên PostgreSQL → gọi lại Authenticate phải lỗi
	if err := sso.Logout(ctx, loginResp.AccessToken); err != nil {
		t.Fatalf("Logout PG: %v", err)
	}
	if _, err := jwtAuth.Authenticate(ctx, loginResp.AccessToken); err == nil {
		t.Fatal("token sau logout phải bị từ chối trên PostgreSQL")
	}
}

func TestTablePrefixValidation(t *testing.T) {
	var st Store
	if got := st.TablePrefix(); got != DefaultTablePrefix {
		t.Fatalf("default TablePrefix = %q; muốn %q", got, DefaultTablePrefix)
	}
	if got := st.authUsersTable(); got != "eais_auth_users" {
		t.Fatalf("authUsersTable = %q; muốn eais_auth_users", got)
	}
	if got := st.authSessionsTable(); got != "eais_auth_sessions" {
		t.Fatalf("authSessionsTable = %q; muốn eais_auth_sessions", got)
	}
	if err := st.SetTablePrefix("custom_"); err != nil || st.authUsersTable() != "custom_auth_users" {
		t.Fatalf("SetTablePrefix hợp lệ thất bại: err=%v table=%q", err, st.authUsersTable())
	}
	for _, bad := range []string{"", "EAIS_", "eais;DROP TABLE x;--", "eais-1"} {
		if err := st.SetTablePrefix(bad); err == nil {
			t.Errorf("SetTablePrefix(%q) phải báo lỗi nhưng trả nil", bad)
		}
	}
}
