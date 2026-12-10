package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func assertThinJWTPayload(t *testing.T, jwtToken string) {
	t.Helper()
	parts := strings.Split(jwtToken, ".")
	if len(parts) != 3 {
		t.Fatalf("JWT không đủ 3 phần: %q", jwtToken)
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload JWT thất bại: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal payload JWT thất bại: %v", err)
	}
	allowed := map[string]bool{"iss": true, "sid": true, "iat": true, "exp": true}
	for k := range payload {
		if !allowed[k] {
			t.Fatalf("JWT payload rò rỉ trường %q (chỉ được chứa iss/sid/iat/exp): %s", k, string(raw))
		}
	}
	if _, ok := payload["sid"]; !ok {
		t.Fatalf("JWT payload thiếu sid: %s", string(raw))
	}
}

func TestSSOAuthThinJWTAndAgentDelegationFlow(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	signer, err := NewHS256Signer([]byte("test-enterprise-secret-key"), "sso.corp.local", clock)
	if err != nil {
		t.Fatalf("NewHS256Signer: %v", err)
	}
	sessions := NewMemorySessionStore(clock)
	jwtAuth := NewJWTAuthenticator(signer, sessions)

	aliceHash, err := HashPassword("S3cur3-P@ss-Alice!")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	entries := []DirectoryEntry{
		{
			Profile: UserProfile{
				UserID:      "u-alice",
				TenantID:    "tenant-corp",
				WorkspaceID: "ws-ops",
				DisplayName: "Alice Nguyen",
				Email:       "alice@corp.local",
				Department:  "Operations",
			},
			PasswordHash: aliceHash,
			Principal: contracts.Principal{
				ID:          "u-alice",
				TenantID:    "tenant-corp",
				WorkspaceID: "ws-ops",
				Kind:        contracts.PrincipalUser,
				Roles:       []string{"manager"},
				Permissions: []string{"metrics.read", "knowledge.read", "approval.sign"},
				Attributes:  map[string]string{"entity_scope": "UNIT-1", "cost_center": "CC-100"},
			},
		},
	}

	dir := NewMemoryIdentityDirectory(entries)
	if _, err := NewDirectorySSOProvider(nil, sessions, dir, clock); err == nil {
		t.Fatal("kỳ vọng fail-fast khi signer=nil")
	}
	if _, err := NewDirectorySSOProvider(signer, nil, dir, clock); err == nil {
		t.Fatal("kỳ vọng fail-fast khi sessions=nil")
	}
	if _, err := NewDirectorySSOProvider(signer, sessions, nil, clock); err == nil {
		t.Fatal("kỳ vọng fail-fast khi directory=nil")
	}
	sso, err := NewDirectorySSOProvider(signer, sessions, dir, clock)
	if err != nil {
		t.Fatalf("NewDirectorySSOProvider: %v", err)
	}
	ctx := context.Background()

	// 1. Sai mật khẩu hoặc sai email đều trả ErrUnauthenticated (chống dò tài khoản)
	if _, err := sso.Login(ctx, SSOLoginRequest{Email: "alice@corp.local", Password: "wrong"}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("sai password phải trả ErrUnauthenticated, nhận: %v", err)
	}
	if _, err := sso.Login(ctx, SSOLoginRequest{Email: "ghost@corp.local", Password: "S3cur3-P@ss-Alice!"}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("sai email phải trả ErrUnauthenticated, nhận: %v", err)
	}

	// 2. Đăng nhập chuẩn: CHỈ gửi email + password → server tự lấy TenantID + WorkspaceID từ danh bạ
	loginResp, err := sso.Login(ctx, SSOLoginRequest{
		Email:    "alice@corp.local",
		Password: "S3cur3-P@ss-Alice!",
	})
	if err != nil {
		t.Fatalf("SSO Login thất bại: %v", err)
	}
	assertThinJWTPayload(t, loginResp.AccessToken)
	if loginResp.Principal.TenantID != "tenant-corp" || loginResp.Principal.WorkspaceID != "ws-ops" {
		t.Fatalf("Login phải tự trả đúng TenantID + WorkspaceID: %+v", loginResp.Principal)
	}

	pr, err := jwtAuth.Authenticate(ctx, loginResp.AccessToken)
	if err != nil {
		t.Fatalf("JWT Authenticate thất bại: %v", err)
	}
	if pr.ExecutionMode() != contracts.ModeHumanDirect {
		t.Fatalf("ExecutionMode = %q; muốn %q", pr.ExecutionMode(), contracts.ModeHumanDirect)
	}

	// 3. Đổi thẻ nhân viên sang phiên ủy quyền AI Agent (Thin JWT riêng, lưu ActedBy phía server)
	delResp, err := sso.DelegateToAgent(ctx, pr, DelegateRequest{
		AgentID:    "agent-ops-copilot",
		Scopes:     []string{"metrics.read", "knowledge.read"},
		TTLSeconds: 1800,
	})
	if err != nil {
		t.Fatalf("DelegateToAgent thất bại: %v", err)
	}
	assertThinJWTPayload(t, delResp.AccessToken)

	agentPr, err := jwtAuth.Authenticate(ctx, delResp.AccessToken)
	if err != nil {
		t.Fatalf("Authenticate token AI agent thất bại: %v", err)
	}
	if agentPr.ExecutionMode() != contracts.ModeAgentOnBehalfOfHuman || agentPr.WorkspaceID != "ws-ops" {
		t.Fatalf("Agent Principal sai chế độ/workspace: %+v", agentPr)
	}
	if !agentPr.DelegationAllows("metrics.read") || agentPr.DelegationAllows("approval.sign") {
		t.Fatal("AI agent không được vượt quá scope được ủy quyền")
	}

	// Chống leo thang quyền, TTL âm, và ủy quyền dây chuyền
	if _, err := sso.DelegateToAgent(ctx, pr, DelegateRequest{AgentID: "agent-ops-copilot", Scopes: []string{"superadmin.delete"}}); err == nil {
		t.Fatal("kỳ vọng chặn leo thang quyền")
	}
	if _, err := sso.DelegateToAgent(ctx, pr, DelegateRequest{AgentID: "agent-ops-copilot", Scopes: []string{"metrics.read"}, TTLSeconds: -10}); err == nil {
		t.Fatal("kỳ vọng chặn ttl_seconds âm")
	}
	if _, err := sso.DelegateToAgent(ctx, agentPr, DelegateRequest{AgentID: "agent-sub-02", Scopes: []string{"metrics.read"}}); err == nil {
		t.Fatal("kỳ vọng chặn ủy quyền dây chuyền")
	}

	// 4. Logout thu hồi tức thì
	if err := sso.Logout(ctx, loginResp.AccessToken); err != nil {
		t.Fatalf("Logout thất bại: %v", err)
	}
	if _, err := jwtAuth.Authenticate(ctx, loginResp.AccessToken); err == nil {
		t.Fatal("kỳ vọng token đã logout bị từ chối ngay")
	}

	// 5. Hết hạn token AI agent
	now = now.Add(2 * time.Hour)
	if _, err := jwtAuth.Authenticate(ctx, delResp.AccessToken); err == nil {
		t.Fatal("kỳ vọng từ chối token AI agent đã hết hạn")
	}
}

func TestTokenRouterAuthenticatorExplicitRouting(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	signer, _ := NewHS256Signer([]byte("secret-key"), "iss", clock)
	sessions := NewMemorySessionStore(clock)
	static := NewStaticAuthenticator(map[string]contracts.Principal{
		"dev-tok": {
			ID:       "u-dev",
			TenantID: "t-dev",
			Kind:     contracts.PrincipalUser,
			Roles:    []string{"admin"},
		},
	})
	router := NewTokenRouterAuthenticator(NewJWTAuthenticator(signer, sessions), static)

	pr, err := router.Authenticate(context.Background(), "dev-tok")
	if err != nil || pr.ID != "u-dev" {
		t.Fatalf("TokenRouterAuthenticator không định tuyến sang static token: %+v, err=%v", pr, err)
	}

	expiredTok, err := signer.Sign(TokenClaims{
		SessionID: "sid-exp",
		IssuedAt:  now.Add(-2 * time.Hour).Unix(),
		ExpiresAt: now.Add(-1 * time.Hour).Unix(),
	})
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if _, err := router.Authenticate(context.Background(), expiredTok); err == nil || err == ErrUnauthenticated {
		t.Fatalf("kỳ vọng giữ nguyên lỗi JWT hết hạn, nhận: %v", err)
	}
}
