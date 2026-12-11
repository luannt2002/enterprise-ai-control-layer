package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestAuthEdgeCasesCredentialsJWTSessionAndRouter(t *testing.T) {
	if _, err := HashPassword(""); err == nil {
		t.Error("empty password should fail HashPassword")
	}
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Error(">72 byte password should fail bcrypt HashPassword")
	}
	if VerifyPassword("", "hash") || VerifyPassword("pw", "") {
		t.Error("empty password or hash should fail VerifyPassword")
	}

	if tok, ok := BearerToken("Bearer  abc123 "); !ok || tok != "abc123" {
		t.Errorf("BearerToken valid = %q %v", tok, ok)
	}
	for _, bad := range []string{"", "Basic abc", "Bearer ", "Bearer a b", "Bearer\tabc"} {
		if _, ok := BearerToken(bad); ok {
			t.Errorf("BearerToken(%q) should fail", bad)
		}
	}

	var nilStatic *StaticAuthenticator
	if _, err := nilStatic.Authenticate(context.Background(), "tok"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("nil StaticAuthenticator = %v", err)
	}
	badStatic := NewStaticAuthenticator(map[string]contracts.Principal{"bad": {ID: ""}})
	if _, err := badStatic.Authenticate(context.Background(), "bad"); err == nil {
		t.Error("StaticAuthenticator should reject invalid stored principal")
	}

	var nilRouter *TokenRouterAuthenticator
	if _, err := nilRouter.Authenticate(context.Background(), "a.b.c"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("nil TokenRouter = %v", err)
	}
	emptyRouter := NewTokenRouterAuthenticator(nil, nil)
	if _, err := emptyRouter.Authenticate(context.Background(), "a.b.c"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("router without jwtAuth = %v", err)
	}
	if _, err := emptyRouter.Authenticate(context.Background(), "opaque"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("router without fallback = %v", err)
	}

	if _, err := NewHS256Signer(nil, "iss", nil); err == nil {
		t.Error("empty secret should fail NewHS256Signer")
	}
	now := time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC)
	signer, err := NewHS256Signer([]byte("secret-key-with-at-least-32bytes"), "eais", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signer.Sign(TokenClaims{ExpiresAt: now.Add(time.Hour).Unix()}); err == nil {
		t.Error("Sign without sid should fail")
	}
	if _, err := signer.Sign(TokenClaims{SessionID: "s1"}); err == nil {
		t.Error("Sign without exp should fail")
	}
	if _, err := signer.Sign(TokenClaims{SessionID: "s1", IssuedAt: now.Unix(), ExpiresAt: now.Unix()}); err == nil {
		t.Error("Sign with iat >= exp should fail")
	}
	for _, badTok := range []string{"", "only.two", "a.b.c.d", "!!!.bbb.ccc"} {
		if _, err := signer.Verify(badTok); !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("Verify(%q) = %v, want ErrUnauthenticated", badTok, err)
		}
	}

	store := NewMemorySessionStore(func() time.Time { return now })
	pr := contracts.Principal{ID: "u-1", TenantID: "t-1", Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	if err := store.Save(context.Background(), Session{ID: "", Principal: pr, ExpiresAt: now.Add(time.Hour)}); err == nil {
		t.Error("Save without ID should fail")
	}
	if err := store.Save(context.Background(), Session{ID: "s-no-exp", Principal: pr}); err == nil {
		t.Error("Save without ExpiresAt should fail")
	}
	if err := store.Save(context.Background(), Session{ID: "s-expired", Principal: pr, ExpiresAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), Session{ID: "s-active", Principal: pr, ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(context.Background(), ""); !errors.Is(err, ErrUnauthenticated) {
		t.Error("Get empty sessionID should fail")
	}
	if _, err := store.Get(context.Background(), "s-expired"); !errors.Is(err, ErrUnauthenticated) {
		t.Error("Get expired session should fail")
	}
	if removed := store.PurgeExpired(); removed != 1 {
		t.Errorf("PurgeExpired = %d, want 1", removed)
	}
	if err := store.Revoke(context.Background(), ""); err != nil {
		t.Errorf("Revoke empty = %v", err)
	}

	var nilJWTAuth *JWTAuthenticator
	if _, err := nilJWTAuth.Authenticate(context.Background(), "a.b.c"); !errors.Is(err, ErrUnauthenticated) {
		t.Error("nil JWTAuthenticator should fail")
	}

	if _, err := NewDirectorySSOProvider(nil, store, NewMemoryIdentityDirectory(nil), nil); err == nil {
		t.Error("missing signer should fail")
	}
	if _, err := NewDirectorySSOProvider(signer, nil, NewMemoryIdentityDirectory(nil), nil); err == nil {
		t.Error("missing session store should fail")
	}
	if _, err := NewDirectorySSOProvider(signer, store, nil, nil); err == nil {
		t.Error("missing directory should fail")
	}

	dir := NewMemoryIdentityDirectory([]DirectoryEntry{{
		Profile:   UserProfile{UserID: "u-1", TenantID: "t-1", Email: "User@Example.com"},
		Principal: pr,
	}})
	if _, ok, _ := dir.FindByEmail(context.Background(), "  "); ok {
		t.Error("blank email should not match")
	}
	if _, ok, _ := dir.FindByEmail(context.Background(), "user@example.com"); !ok {
		t.Error("case-insensitive email lookup should match O(1)")
	}
	if _, ok, _ := dir.FindByTenantAndUser(context.Background(), "t-1", "u-1"); !ok {
		t.Error("FindByTenantAndUser should match O(1)")
	}
	if _, ok, _ := dir.FindByTenantAndUser(context.Background(), "t-2", "u-1"); ok {
		t.Error("cross-tenant lookup must not match")
	}
}
