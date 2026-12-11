package keyvault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrInvalidKEK        = errors.New("keyvault: invalid key encryption key")
	ErrUnknownKEKVersion = errors.New("keyvault: unknown kek version")
	ErrMalformedCipher   = errors.New("keyvault: malformed ciphertext")
	ErrDecryptFailed     = errors.New("keyvault: decryption failed")
)

type KeyRing struct {
	active int
	keys   map[int][32]byte
}

func NewKeyRing(active int, rawKeys map[int]string) (*KeyRing, error) {
	if len(rawKeys) == 0 {
		return nil, ErrInvalidKEK
	}
	parsed := make(map[int][32]byte, len(rawKeys))
	for ver, raw := range rawKeys {
		if ver <= 0 {
			return nil, ErrInvalidKEK
		}
		k, err := deriveKEK(raw)
		if err != nil {
			return nil, err
		}
		parsed[ver] = k
	}
	if _, ok := parsed[active]; !ok {
		return nil, ErrUnknownKEKVersion
	}
	return &KeyRing{active: active, keys: parsed}, nil
}

func deriveKEK(raw string) ([32]byte, error) {
	var out [32]byte
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return out, ErrInvalidKEK
	}
	if decoded, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(decoded) == 32 {
		copy(out[:], decoded)
		return out, nil
	}
	if len(trimmed) < 32 {
		return out, ErrInvalidKEK
	}
	return sha256.Sum256([]byte(trimmed)), nil
}

func BuildAAD(tenantID, keyID, provider string) string {
	return strings.TrimSpace(tenantID) + "|" + strings.TrimSpace(keyID) + "|" + strings.TrimSpace(provider)
}

func (r *KeyRing) Encrypt(plaintext, aad string) (string, error) {
	key, ok := r.keys[r.active]
	if !ok {
		return "", ErrUnknownKEKVersion
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, nonce, []byte(plaintext), []byte(aad))
	tagStart := len(sealed) - gcm.Overhead()
	ct := sealed[:tagStart]
	tag := sealed[tagStart:]
	return fmt.Sprintf("v%d:%s:%s:%s",
		r.active,
		base64.StdEncoding.EncodeToString(nonce),
		base64.StdEncoding.EncodeToString(ct),
		base64.StdEncoding.EncodeToString(tag),
	), nil
}

func (r *KeyRing) Decrypt(encoded, aad string) (string, error) {
	parts := strings.Split(strings.TrimSpace(encoded), ":")
	if len(parts) != 4 || !strings.HasPrefix(parts[0], "v") {
		return "", ErrMalformedCipher
	}
	ver, err := strconv.Atoi(strings.TrimPrefix(parts[0], "v"))
	if err != nil || ver <= 0 {
		return "", ErrMalformedCipher
	}
	key, ok := r.keys[ver]
	if !ok {
		return "", ErrUnknownKEKVersion
	}
	nonce, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ErrMalformedCipher
	}
	ct, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return "", ErrMalformedCipher
	}
	tag, err := base64.StdEncoding.DecodeString(parts[3])
	if err != nil {
		return "", ErrMalformedCipher
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(nonce) != gcm.NonceSize() || len(tag) != gcm.Overhead() {
		return "", ErrMalformedCipher
	}
	sealed := make([]byte, 0, len(ct)+len(tag))
	sealed = append(sealed, ct...)
	sealed = append(sealed, tag...)
	plain, err := gcm.Open(nil, nonce, sealed, []byte(aad))
	if err != nil {
		return "", ErrDecryptFailed
	}
	return string(plain), nil
}

func Fingerprint(secret, pepper []byte) string {
	mac := hmac.New(sha256.New, pepper)
	mac.Write(secret)
	return hex.EncodeToString(mac.Sum(nil))[:24]
}

func Last4(secret string) string {
	s := strings.TrimSpace(secret)
	if len(s) <= 4 {
		return "****"
	}
	return s[len(s)-4:]
}

type ProviderErrorKind string

const (
	ProviderErrAuth      ProviderErrorKind = "auth"
	ProviderErrQuota     ProviderErrorKind = "quota"
	ProviderErrModel     ProviderErrorKind = "model"
	ProviderErrTransient ProviderErrorKind = "transient"
	ProviderErrRequest   ProviderErrorKind = "request"
)

var (
	quotaMsgRe   = regexp.MustCompile(`(?i)quota|rate.?limit|insufficient|credit|balance|billing|usage.?limit|spending.?limit|exceeded`)
	authMsgRe    = regexp.MustCompile(`(?i)invalid.?api.?key|unauthorized|authentication|permission|forbidden|revoked|api.?key`)
	modelMsgRe   = regexp.MustCompile(`(?i)model.*not.?found|does.?not.?exist|unsupported.?model|unknown.?model|not.?supported`)
	networkMsgRe = regexp.MustCompile(`(?i)timeout|timed.?out|econnreset|econnrefused|eof|connection.?reset|temporarily.?unavailable|overloaded`)
	secretTokenRe = regexp.MustCompile(`(?i)(?:bearer\s+[a-z0-9._\-+/=]{12,}|sk-[a-z0-9_\-]{12,}|[a-z0-9_\-]{32,})`)
)

func ClassifyProviderError(status int, message string) ProviderErrorKind {
	if status == 401 || status == 403 {
		return ProviderErrAuth
	}
	if status == 402 || status == 429 {
		return ProviderErrQuota
	}
	if status == 408 || status >= 500 {
		return ProviderErrTransient
	}
	if quotaMsgRe.MatchString(message) {
		return ProviderErrQuota
	}
	if authMsgRe.MatchString(message) {
		return ProviderErrAuth
	}
	if modelMsgRe.MatchString(message) {
		return ProviderErrModel
	}
	if networkMsgRe.MatchString(message) {
		return ProviderErrTransient
	}
	return ProviderErrRequest
}

func SanitizeProviderMessage(msg string) string {
	clean := secretTokenRe.ReplaceAllString(strings.TrimSpace(msg), "[REDACTED]")
	if len(clean) > 300 {
		return clean[:300]
	}
	return clean
}
