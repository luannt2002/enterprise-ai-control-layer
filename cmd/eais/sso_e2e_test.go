package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// TestSSOLoginThinJWTAndFullAPIFlow kiểm chứng trọn luồng 1.1.1 đơn giản, chuẩn thực tế (1 User → 1 Tenant + 1 Workspace):
//
//	[1] POST /v1/auth/sso/login (email + password; sai password → 401; tự lấy TenantID + WorkspaceID từ danh bạ)
//	→ [2] Kiểm chứng Thin JWT không rò rỉ payload + GET /v1/auth/userinfo
//	→ [3] POST /v1/evidence, POST /v1/auth/sso/delegate (AI Agent), POST /v1/auth/sso/logout (401), và chặn cross-tenant (403).
func TestSSOLoginThinJWTAndFullAPIFlow(t *testing.T) {
	const tenantID = "so-tay-sso-demo"
	rt := loadExamplePack(t, tenantID)
	app := exampleApp(t, newMemStore(), rt, repoPath("examples/01-knowledge-base/docs"))

	alicePass, _ := auth.HashPassword("Alice#2026")
	bobPass, _ := auth.HashPassword("Bob#2026")
	otherPass, _ := auth.HashPassword("Other#2026")

	seedDirectory := []auth.DirectoryEntry{
		{
			Profile: auth.UserProfile{
				UserID:      "u-alice",
				TenantID:    tenantID,
				WorkspaceID: "ws-hr",
				DisplayName: "Alice Tran",
				Email:       "alice@demo-corp.local",
				Department:  "Human Resources",
			},
			PasswordHash: alicePass,
			Principal: contracts.Principal{
				ID:          "u-alice",
				TenantID:    tenantID,
				WorkspaceID: "ws-hr",
				Kind:        contracts.PrincipalUser,
				Roles:       []string{"nhan-vien"},
				Permissions: []string{"knowledge.read", "metrics.read"},
				Attributes:  map[string]string{"cost_center": "HR-01"},
			},
		},
		{
			Profile: auth.UserProfile{
				UserID:      "u-bob",
				TenantID:    tenantID,
				WorkspaceID: "ws-guest",
				DisplayName: "Bob Le",
				Email:       "bob@demo-corp.local",
				Department:  "External",
			},
			PasswordHash: bobPass,
			Principal: contracts.Principal{
				ID:          "u-bob",
				TenantID:    tenantID,
				WorkspaceID: "ws-guest",
				Kind:        contracts.PrincipalUser,
				Roles:       []string{"khach"},
			},
		},
		{
			Profile: auth.UserProfile{
				UserID:      "u-other",
				TenantID:    "tenant-khac",
				WorkspaceID: "ws-default",
				DisplayName: "Other Corp User",
				Email:       "other@other-corp.local",
			},
			PasswordHash: otherPass,
			Principal: contracts.Principal{
				ID:          "u-other",
				TenantID:    "tenant-khac",
				WorkspaceID: "ws-default",
				Kind:        contracts.PrincipalUser,
				Roles:       []string{"nhan-vien"},
			},
		},
	}

	signer, err := auth.NewHS256Signer([]byte("test-e2e-sso-secret"), "sso.demo-corp.local", nil)
	if err != nil {
		t.Fatalf("NewHS256Signer: %v", err)
	}
	sessions := auth.NewMemorySessionStore(nil)
	dir := auth.NewMemoryIdentityDirectory(seedDirectory)
	sso, err := auth.NewDirectorySSOProvider(signer, sessions, dir, nil)
	if err != nil {
		t.Fatalf("NewDirectorySSOProvider: %v", err)
	}

	srv := newServer(app, nil, slog.New(slog.NewTextHandler(io.Discard, nil))).
		withSSO(sso, auth.NewJWTAuthenticator(signer, sessions))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	doReq := func(method, path, token, body string) (int, []byte) {
		t.Helper()
		var r io.Reader
		if body != "" {
			r = bytes.NewBufferString(body)
		}
		req, err := http.NewRequest(method, ts.URL+path, r)
		if err != nil {
			t.Fatal(err)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b
	}

	// [1a] Sai mật khẩu → 401 Unauthorized
	code, _ := doReq(http.MethodPost, "/v1/auth/sso/login", "", `{"email":"alice@demo-corp.local","password":"wrong"}`)
	if code != http.StatusUnauthorized {
		t.Fatalf("sai password phải trả 401, nhận: %d", code)
	}

	// [1b] Login SSO đúng chuẩn: CHỈ gửi email + password → tự lấy TenantID + WorkspaceID ("ws-hr")
	code, body := doReq(http.MethodPost, "/v1/auth/sso/login", "", `{"email":"alice@demo-corp.local","password":"Alice#2026"}`)
	if code != http.StatusOK {
		t.Fatalf("POST /v1/auth/sso/login = %d, body=%s", code, string(body))
	}
	var loginResp auth.SSOLoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginResp.Principal.TenantID != tenantID || loginResp.Principal.WorkspaceID != "ws-hr" {
		t.Fatalf("sau login phải có sẵn TenantID + WorkspaceID (ws-hr): %+v", loginResp.Principal)
	}

	// [2] Kiểm chứng Thin JWT payload không rò rỉ thông tin riêng tư / phân quyền
	jwtParts := strings.Split(loginResp.AccessToken, ".")
	payloadRaw, err := base64.RawURLEncoding.DecodeString(jwtParts[1])
	if err != nil {
		t.Fatalf("decode JWT payload: %v", err)
	}
	payloadStr := string(payloadRaw)
	for _, forbidden := range []string{"tenant_id", "workspace_id", "roles", "permissions", "attributes", "alice", "HR-01", "nhan-vien"} {
		if strings.Contains(payloadStr, forbidden) {
			t.Fatalf("Thin JWT bị rò rỉ %q trong payload: %s", forbidden, payloadStr)
		}
	}

	// [2b] GET /v1/auth/userinfo → trả UserProfile kèm workspace "ws-hr"
	code, body = doReq(http.MethodGet, "/v1/auth/userinfo", loginResp.AccessToken, "")
	if code != http.StatusOK || !strings.Contains(string(body), "ws-hr") {
		t.Fatalf("GET /v1/auth/userinfo = %d, body=%s", code, string(body))
	}

	// [3a] Gọi POST /v1/evidence bằng Thin JWT của Alice → 200 OK
	code, body = doReq(http.MethodPost, "/v1/evidence", loginResp.AccessToken, `{"text":"nghỉ phép năm được bao nhiêu ngày"}`)
	if code != http.StatusOK {
		t.Fatalf("POST /v1/evidence (Alice) = %d, body=%s", code, string(body))
	}

	// [3b] Alice ủy quyền cho AI Agent → Agent gọi POST /v1/evidence → 200 OK
	code, body = doReq(http.MethodPost, "/v1/auth/sso/delegate", loginResp.AccessToken, `{"agent_id":"agent-hr-copilot","scopes":["knowledge.read"],"ttl_seconds":900}`)
	if code != http.StatusOK {
		t.Fatalf("POST /v1/auth/sso/delegate = %d, body=%s", code, string(body))
	}
	var delResp auth.DelegateResponse
	_ = json.Unmarshal(body, &delResp)
	code, _ = doReq(http.MethodPost, "/v1/evidence", delResp.AccessToken, `{"text":"nghỉ phép năm được bao nhiêu ngày"}`)
	if code != http.StatusOK {
		t.Fatalf("POST /v1/evidence (Agent thay mặt Alice) = %d", code)
	}

	// [3c] Logout thu hồi phiên của Alice → token chết ngay (401)
	code, _ = doReq(http.MethodPost, "/v1/auth/sso/logout", loginResp.AccessToken, "")
	if code != http.StatusOK {
		t.Fatalf("POST /v1/auth/sso/logout = %d", code)
	}
	code, _ = doReq(http.MethodPost, "/v1/evidence", loginResp.AccessToken, `{"text":"nghỉ phép năm được bao nhiêu ngày"}`)
	if code != http.StatusUnauthorized {
		t.Fatalf("token sau logout phải bị chặn 401, nhận: %d", code)
	}

	// [3d] Cross-tenant isolation: user công ty khác login hợp lệ nhưng gọi API công ty này bị chặn 403
	code, body = doReq(http.MethodPost, "/v1/auth/sso/login", "", `{"email":"other@other-corp.local","password":"Other#2026"}`)
	if code != http.StatusOK {
		t.Fatalf("login u-other = %d, body=%s", code, string(body))
	}
	var otherLogin auth.SSOLoginResponse
	_ = json.Unmarshal(body, &otherLogin)
	code, _ = doReq(http.MethodPost, "/v1/evidence", otherLogin.AccessToken, `{"text":"nghỉ phép năm"}`)
	if code != http.StatusForbidden {
		t.Fatalf("user tenant khác gọi /v1/evidence phải bị chặn 403, nhận: %d", code)
	}
}
