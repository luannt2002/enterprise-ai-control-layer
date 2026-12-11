package keyvault

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

func TestKeyVaultHardeningNilPrecompiledAEADSanitizeAndConcurrency(t *testing.T) {
	var nilRing *KeyRing
	if _, err := nilRing.Encrypt("secret", "aad"); !errors.Is(err, ErrUnknownKEKVersion) {
		t.Fatalf("nil KeyRing.Encrypt expected ErrUnknownKEKVersion, got %v", err)
	}
	if _, err := nilRing.Decrypt("v1:a:b:c", "aad"); !errors.Is(err, ErrUnknownKEKVersion) {
		t.Fatalf("nil KeyRing.Decrypt expected ErrUnknownKEKVersion, got %v", err)
	}

	if _, err := NewKeyRing(1, nil); !errors.Is(err, ErrInvalidKEK) {
		t.Fatalf("empty keys expected ErrInvalidKEK, got %v", err)
	}
	if _, err := NewKeyRing(0, map[int]string{0: strings.Repeat("k", 32)}); !errors.Is(err, ErrInvalidKEK) {
		t.Fatalf("version 0 expected ErrInvalidKEK, got %v", err)
	}
	if _, err := NewKeyRing(1, map[int]string{1: "short"}); !errors.Is(err, ErrInvalidKEK) {
		t.Fatalf("short key expected ErrInvalidKEK, got %v", err)
	}

	kr, err := NewKeyRing(1, map[int]string{1: strings.Repeat("a", 32)})
	if err != nil {
		t.Fatalf("NewKeyRing: %v", err)
	}
	ct, err := kr.Encrypt("top-secret-api-key", BuildAAD("t1", "k1", "llm-provider"))
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := kr.Decrypt(ct, BuildAAD("t2", "k1", "llm-provider")); !errors.Is(err, ErrDecryptFailed) {
		t.Fatalf("wrong AAD expected ErrDecryptFailed, got %v", err)
	}
	if _, err := kr.Decrypt("bad-format", "aad"); !errors.Is(err, ErrMalformedCipher) {
		t.Fatalf("malformed cipher expected ErrMalformedCipher, got %v", err)
	}

	longVI := strings.Repeat("Lỗi kết nối hệ thống nội bộ: ", 20) + "Bearer sk-1234567890abcdef123456"
	sanitized := SanitizeProviderMessage(longVI)
	if !utf8.ValidString(sanitized) || len(sanitized) > 300 {
		t.Fatalf("SanitizeProviderMessage must preserve valid UTF-8 and <=300B, len=%d valid=%v", len(sanitized), utf8.ValidString(sanitized))
	}
	if Last4("abc") != "****" || Last4("sk-123456") != "3456" {
		t.Fatalf("Last4 mismatch")
	}
	if Fingerprint([]byte("sec"), []byte("pep")) == "" {
		t.Fatal("Fingerprint must be non-empty")
	}
	if ClassifyProviderError(401, "") != ProviderErrAuth ||
		ClassifyProviderError(429, "") != ProviderErrQuota ||
		ClassifyProviderError(503, "") != ProviderErrTransient ||
		ClassifyProviderError(400, "model not found") != ProviderErrModel ||
		ClassifyProviderError(400, "invalid request") != ProviderErrRequest {
		t.Fatal("ClassifyProviderError mismatch")
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			enc, err := kr.Encrypt("hello", "aad")
			if err != nil {
				t.Errorf("concurrent Encrypt: %v", err)
				return
			}
			dec, err := kr.Decrypt(enc, "aad")
			if err != nil || dec != "hello" {
				t.Errorf("concurrent Decrypt: %v %q", err, dec)
			}
		}()
	}
	wg.Wait()
}
