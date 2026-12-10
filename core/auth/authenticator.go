package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var ErrUnauthenticated = errors.New("chưa xác thực")

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (contracts.Principal, error)
}

func BearerToken(header string) (string, bool) {
	const scheme = "bearer "
	if len(header) <= len(scheme) || !strings.EqualFold(header[:len(scheme)], scheme) {
		return "", false
	}
	tok := strings.TrimSpace(header[len(scheme):])
	if tok == "" || strings.ContainsAny(tok, " \t") {
		return "", false
	}
	return tok, true
}

type StaticAuthenticator struct {
	tokens map[string]contracts.Principal
}

func NewStaticAuthenticator(tokens map[string]contracts.Principal) *StaticAuthenticator {
	cp := make(map[string]contracts.Principal, len(tokens))
	for k, v := range tokens {
		cp[k] = v.Clone()
	}
	return &StaticAuthenticator{tokens: cp}
}

func (s *StaticAuthenticator) Authenticate(_ context.Context, token string) (contracts.Principal, error) {
	if s == nil {
		return contracts.Principal{}, ErrUnauthenticated
	}
	pr, ok := s.tokens[token]
	if !ok {
		return contracts.Principal{}, ErrUnauthenticated
	}
	pr = pr.Clone()
	if err := pr.Validate(); err != nil {
		return contracts.Principal{}, err
	}
	return pr, nil
}

type TokenRouterAuthenticator struct {
	jwtAuth  Authenticator
	fallback Authenticator
}

func NewTokenRouterAuthenticator(jwtAuth, fallback Authenticator) *TokenRouterAuthenticator {
	return &TokenRouterAuthenticator{jwtAuth: jwtAuth, fallback: fallback}
}

func (r *TokenRouterAuthenticator) Authenticate(ctx context.Context, token string) (contracts.Principal, error) {
	if r == nil {
		return contracts.Principal{}, ErrUnauthenticated
	}
	if strings.Count(token, ".") == 2 {
		if r.jwtAuth == nil {
			return contracts.Principal{}, ErrUnauthenticated
		}
		return r.jwtAuth.Authenticate(ctx, token)
	}
	if r.fallback == nil {
		return contracts.Principal{}, ErrUnauthenticated
	}
	return r.fallback.Authenticate(ctx, token)
}
