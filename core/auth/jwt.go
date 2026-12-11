package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	jwtAlgHS256         = "HS256"
	minHS256SecretBytes = 32
	jwtClockSkewSeconds = 60
)

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type TokenClaims struct {
	Issuer    string `json:"iss"`
	SessionID string `json:"sid"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

type TokenVerifier interface {
	Verify(token string) (TokenClaims, error)
}

type TokenCodec interface {
	TokenVerifier
	Sign(claims TokenClaims) (string, error)
}

type HS256Signer struct {
	secret []byte
	issuer string
	now    func() time.Time
}

func NewHS256Signer(secret []byte, issuer string, now func() time.Time) (*HS256Signer, error) {
	if len(secret) < minHS256SecretBytes {
		return nil, fmt.Errorf("jwt signer: khóa bí mật HS256 phải có ít nhất %d bytes", minHS256SecretBytes)
	}
	if now == nil {
		now = time.Now
	}
	cp := make([]byte, len(secret))
	copy(cp, secret)
	return &HS256Signer{secret: cp, issuer: issuer, now: now}, nil
}

func (s *HS256Signer) Sign(claims TokenClaims) (string, error) {
	if strings.TrimSpace(claims.SessionID) == "" {
		return "", fmt.Errorf("jwt sign: bắt buộc phải có sid")
	}
	if claims.ExpiresAt <= 0 {
		return "", fmt.Errorf("jwt sign: bắt buộc phải có exp")
	}
	if claims.IssuedAt > 0 && claims.IssuedAt >= claims.ExpiresAt {
		return "", fmt.Errorf("jwt sign: iat phải nhỏ hơn exp")
	}
	if claims.Issuer == "" {
		claims.Issuer = s.issuer
	}
	hdrJSON, err := json.Marshal(jwtHeader{Alg: jwtAlgHS256, Typ: "JWT"})
	if err != nil {
		return "", err
	}
	payJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString(hdrJSON) + "." + enc.EncodeToString(payJSON)
	return signingInput + "." + enc.EncodeToString(s.mac(signingInput)), nil
}

func (s *HS256Signer) Verify(token string) (TokenClaims, error) {
	headerPart, payloadPart, sigPart, ok := splitJWT(token)
	if !ok {
		return TokenClaims{}, fmt.Errorf("%w: định dạng jwt không hợp lệ", ErrUnauthenticated)
	}
	if err := s.verifyHeaderAndSignature(headerPart, payloadPart, sigPart); err != nil {
		return TokenClaims{}, err
	}
	payBytes, err := base64.RawURLEncoding.DecodeString(payloadPart)
	if err != nil {
		return TokenClaims{}, fmt.Errorf("%w: payload jwt hỏng", ErrUnauthenticated)
	}
	var claims TokenClaims
	if err := json.Unmarshal(payBytes, &claims); err != nil {
		return TokenClaims{}, fmt.Errorf("%w: giải mã claims thất bại", ErrUnauthenticated)
	}
	if err := s.validateClaims(claims); err != nil {
		return TokenClaims{}, err
	}
	return claims, nil
}

func splitJWT(token string) (header, payload, sig string, ok bool) {
	header, rest, ok := strings.Cut(token, ".")
	if !ok {
		return "", "", "", false
	}
	payload, sig, ok = strings.Cut(rest, ".")
	if !ok || strings.Contains(sig, ".") {
		return "", "", "", false
	}
	return header, payload, sig, true
}

func (s *HS256Signer) verifyHeaderAndSignature(headerPart, payloadPart, sigPart string) error {
	enc := base64.RawURLEncoding
	hdrBytes, err := enc.DecodeString(headerPart)
	if err != nil {
		return fmt.Errorf("%w: header jwt hỏng", ErrUnauthenticated)
	}
	var hdr jwtHeader
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil || hdr.Alg != jwtAlgHS256 {
		return fmt.Errorf("%w: thuật toán jwt không được chấp nhận", ErrUnauthenticated)
	}
	sigBytes, err := enc.DecodeString(sigPart)
	if err != nil {
		return fmt.Errorf("%w: chữ ký jwt hỏng", ErrUnauthenticated)
	}
	if !hmac.Equal(sigBytes, s.mac(headerPart+"."+payloadPart)) {
		return fmt.Errorf("%w: chữ ký jwt không khớp", ErrUnauthenticated)
	}
	return nil
}

func (s *HS256Signer) validateClaims(claims TokenClaims) error {
	if strings.TrimSpace(claims.SessionID) == "" {
		return fmt.Errorf("%w: token thiếu sid", ErrUnauthenticated)
	}
	if claims.ExpiresAt <= 0 {
		return fmt.Errorf("%w: token thiếu exp", ErrUnauthenticated)
	}
	if claims.IssuedAt > 0 && claims.IssuedAt >= claims.ExpiresAt {
		return fmt.Errorf("%w: token có iat >= exp", ErrUnauthenticated)
	}
	nowUnix := s.now().Unix()
	if claims.IssuedAt > nowUnix+jwtClockSkewSeconds {
		return fmt.Errorf("%w: token có iat nằm trong tương lai", ErrUnauthenticated)
	}
	if nowUnix >= claims.ExpiresAt {
		return fmt.Errorf("%w: token đã hết hạn", ErrUnauthenticated)
	}
	if s.issuer != "" && claims.Issuer != s.issuer {
		return fmt.Errorf("%w: issuer không khớp", ErrUnauthenticated)
	}
	return nil
}

func (s *HS256Signer) mac(signingInput string) []byte {
	h := hmac.New(sha256.New, s.secret)
	h.Write([]byte(signingInput))
	return h.Sum(nil)
}

type JWTAuthenticator struct {
	verifier TokenVerifier
	sessions SessionStore
}

func NewJWTAuthenticator(verifier TokenVerifier, sessions SessionStore) *JWTAuthenticator {
	return &JWTAuthenticator{verifier: verifier, sessions: sessions}
}

func (a *JWTAuthenticator) Authenticate(ctx context.Context, token string) (contracts.Principal, error) {
	if a == nil || a.verifier == nil || a.sessions == nil {
		return contracts.Principal{}, ErrUnauthenticated
	}
	claims, err := a.verifier.Verify(token)
	if err != nil {
		return contracts.Principal{}, err
	}
	sess, err := a.sessions.Get(ctx, claims.SessionID)
	if err != nil {
		return contracts.Principal{}, err
	}
	if err := sess.Principal.Validate(); err != nil {
		return contracts.Principal{}, err
	}
	return sess.Principal.Clone(), nil
}
