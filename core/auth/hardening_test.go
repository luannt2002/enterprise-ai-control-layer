package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestSSOUserInfoAndDelegationTTLCap(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	signer, err := NewHS256Signer([]byte("enterprise-hs256-secret-32-bytes"), "sso.eais.local", clock)
	if err != nil {
		t.Fatalf("NewHS256Signer: %v", err)
	}
	sessions := NewMemorySessionStore(clock)
	pwHash, err := HashPassword("StrongPass#2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	dir := NewMemoryIdentityDirectory([]DirectoryEntry{
		{
			Profile: UserProfile{
				UserID:      "u-bob",
				TenantID:    "tenant-corp",
				DisplayName: "Bob Tran",
				Email:       "bob@corp.local",
			},
			PasswordHash: pwHash,
			Principal: contracts.Principal{
				ID:          "u-bob",
				TenantID:    "tenant-corp",
				Kind:        contracts.PrincipalUser,
				Roles:       []string{"analyst"},
				Permissions: []string{"metrics.read"},
			},
		},
	})
	sso, err := NewDirectorySSOProvider(signer, sessions, dir, clock)
	if err != nil {
		t.Fatalf("NewDirectorySSOProvider: %v", err)
	}
	ctx := context.Background()

	if _, err := sso.Login(ctx, SSOLoginRequest{Email: "", Password: "x"}); err == nil {
		t.Fatal("expected FaultInput on empty email")
	}
	t0 := time.Now()
	if _, err := sso.Login(ctx, SSOLoginRequest{Email: "nonexistent@corp.local", Password: "WrongPassword#1"}); err == nil {
		t.Fatal("expected error for nonexistent email")
	}
	if elapsed := time.Since(t0); elapsed < 5*time.Millisecond {
		t.Fatalf("nonexistent email login returned in %v (<5ms); dummy bcrypt timing guard did not run", elapsed)
	}
	loginResp, err := sso.Login(ctx, SSOLoginRequest{Email: "bob@corp.local", Password: "StrongPass#2026"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if loginResp.Principal.WorkspaceID != contracts.DefaultWorkspaceID {
		t.Fatalf("expected default workspace fallback, got %q", loginResp.Principal.WorkspaceID)
	}

	profile, err := sso.UserInfo(ctx, loginResp.Principal)
	if err != nil {
		t.Fatalf("UserInfo valid: %v", err)
	}
	if profile.UserID != "u-bob" || profile.WorkspaceID != contracts.DefaultWorkspaceID {
		t.Fatalf("unexpected UserInfo profile: %+v", profile)
	}

	overridePr := loginResp.Principal.Clone()
	overridePr.WorkspaceID = "ws-custom"
	overrideProfile, err := sso.UserInfo(ctx, overridePr)
	if err != nil || overrideProfile.WorkspaceID != "ws-custom" {
		t.Fatalf("expected workspace override ws-custom, got %+v, err=%v", overrideProfile, err)
	}

	ghostPr := loginResp.Principal.Clone()
	ghostPr.ID = "u-unknown"
	if _, err := sso.UserInfo(ctx, ghostPr); err == nil {
		t.Fatal("expected error for unknown user in UserInfo")
	}

	delResp, err := sso.DelegateToAgent(ctx, loginResp.Principal, DelegateRequest{
		AgentID:    "agent-bob",
		Scopes:     []string{"metrics.read"},
		TTLSeconds: 86400,
	})
	if err != nil {
		t.Fatalf("DelegateToAgent: %v", err)
	}
	maxExpected := now.Add(defaultSessionTTL)
	if delResp.ExpiresAt.After(maxExpected) {
		t.Fatalf("delegation TTL %v exceeded parent session cap %v", delResp.ExpiresAt, maxExpected)
	}

	if err := sso.Logout(ctx, "invalid.jwt.token"); err == nil {
		t.Fatal("expected Logout to fail on invalid token")
	}
}

func TestHS256SignerSecurityAttackVectors(t *testing.T) {
	if _, err := NewHS256Signer([]byte("too-short-31-bytes-123456789012"), "iss", nil); err == nil {
		t.Fatal("expected NewHS256Signer to reject <32 byte secret")
	}

	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	secret := []byte("0123456789abcdef0123456789abcdef")
	signer, err := NewHS256Signer(secret, "sso.eais.local", func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewHS256Signer: %v", err)
	}

	enc := base64.RawURLEncoding
	signRaw := func(hdr map[string]any, pay map[string]any) string {
		hb, _ := json.Marshal(hdr)
		pb, _ := json.Marshal(pay)
		input := enc.EncodeToString(hb) + "." + enc.EncodeToString(pb)
		return input + "." + enc.EncodeToString(signer.mac(input))
	}

	validTok, err := signer.Sign(TokenClaims{
		SessionID: "sid-1",
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(time.Hour).Unix(),
	})
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	tamperedBytes := []byte(validTok)
	if tamperedBytes[len(tamperedBytes)-1] == 'A' {
		tamperedBytes[len(tamperedBytes)-1] = 'B'
	} else {
		tamperedBytes[len(tamperedBytes)-1] = 'A'
	}

	attackTokens := map[string]string{
		"alg none":         signRaw(map[string]any{"alg": "none", "typ": "JWT"}, map[string]any{"iss": "sso.eais.local", "sid": "s1", "exp": now.Add(time.Hour).Unix()}),
		"alg RS256":        signRaw(map[string]any{"alg": "RS256", "typ": "JWT"}, map[string]any{"iss": "sso.eais.local", "sid": "s1", "exp": now.Add(time.Hour).Unix()}),
		"tampered sig":     string(tamperedBytes),
		"wrong issuer":     signRaw(map[string]any{"alg": "HS256", "typ": "JWT"}, map[string]any{"iss": "evil.local", "sid": "s1", "exp": now.Add(time.Hour).Unix()}),
		"missing sid":      signRaw(map[string]any{"alg": "HS256", "typ": "JWT"}, map[string]any{"iss": "sso.eais.local", "exp": now.Add(time.Hour).Unix()}),
		"missing exp":      signRaw(map[string]any{"alg": "HS256", "typ": "JWT"}, map[string]any{"iss": "sso.eais.local", "sid": "s1"}),
		"iat >= exp":       signRaw(map[string]any{"alg": "HS256", "typ": "JWT"}, map[string]any{"iss": "sso.eais.local", "sid": "s1", "iat": now.Add(2 * time.Hour).Unix(), "exp": now.Add(time.Hour).Unix()}),
		"future iat":       signRaw(map[string]any{"alg": "HS256", "typ": "JWT"}, map[string]any{"iss": "sso.eais.local", "sid": "s1", "iat": now.Add(5 * time.Minute).Unix(), "exp": now.Add(time.Hour).Unix()}),
		"bad sig encoding": strings.Split(validTok, ".")[0] + "." + strings.Split(validTok, ".")[1] + ".***",
	}

	for name, tok := range attackTokens {
		if _, err := signer.Verify(tok); !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("%s: expected ErrUnauthenticated, got %v", name, err)
		}
	}
}

func TestPKCEInvalidStateDuplicatePutAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	store := NewPendingStateStore(0, 0)
	store.now = func() time.Time { return now }

	if err := store.Put("", "verifier", "/"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState on empty state, got %v", err)
	}
	if err := store.Put("state-1", "  ", "/"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState on empty verifier, got %v", err)
	}

	small := NewPendingStateStore(5*time.Minute, 2)
	small.now = func() time.Time { return now }
	_ = small.Put("s1", "v1", "/1")
	_ = small.Put("s2", "v2", "/2")
	_ = small.Put("s1", "v1-new", "/1-new")
	_ = small.Put("s3", "v3", "/3")

	if _, err := small.Take("s2"); !errors.Is(err, ErrStateNotFound) {
		t.Fatalf("expected oldest s2 evicted after s1 refresh, got %v", err)
	}
	got, err := small.Take("s1")
	if err != nil || got.Verifier != "v1-new" {
		t.Fatalf("expected refreshed s1 retained, got %+v, err=%v", got, err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			st := fmt.Sprintf("conc-state-%d", idx)
			_ = store.Put(st, "ver", "/cb")
			_, _ = store.Take(st)
		}(i)
	}
	wg.Wait()
}

func TestMemorySessionStoreLazyPurgeAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	store := NewMemorySessionStore(func() time.Time { return now })
	pr := contracts.Principal{ID: "u-1", TenantID: "t-1", Kind: contracts.PrincipalUser, Roles: []string{"user"}}
	ctx := context.Background()

	for i := 0; i < 1030; i++ {
		if err := store.Save(ctx, Session{
			ID:        fmt.Sprintf("exp-%d", i),
			Principal: pr,
			ExpiresAt: now.Add(-time.Second),
		}); err != nil {
			t.Fatalf("Save expired %d: %v", i, err)
		}
	}
	if err := store.Save(ctx, Session{ID: "live-1", Principal: pr, ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatalf("Save live-1: %v", err)
	}
	if removed := store.PurgeExpired(); removed != 6 {
		t.Fatalf("expected lazy purge at 1024 to leave exactly 6 expired sessions, got %d", removed)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sid := fmt.Sprintf("conc-sid-%d", idx)
			_ = store.Save(ctx, Session{ID: sid, Principal: pr, ExpiresAt: now.Add(time.Hour)})
			_, _ = store.Get(ctx, sid)
			_ = store.Revoke(ctx, sid)
		}(i)
	}
	wg.Wait()
}
