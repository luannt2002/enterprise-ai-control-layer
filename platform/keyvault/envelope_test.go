package keyvault

import (
	"errors"
	"strings"
	"testing"
)

func TestKeyRingEncryptDecryptMultiVersionAndAAD(t *testing.T) {
	ring, err := NewKeyRing(2, map[int]string{
		1: "first-version-secret-master-key-32bytes!",
		2: "second-version-secret-master-key-32bytes",
	})
	if err != nil {
		t.Fatalf("NewKeyRing: %v", err)
	}
	aad := BuildAAD("tenant-a", "key-1", "chat")
	ct, err := ring.Encrypt("sk-test-secret-1234567890", aad)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if !strings.HasPrefix(ct, "v2:") {
		t.Fatalf("expected v2 prefix, got %q", ct)
	}
	plain, err := ring.Decrypt(ct, aad)
	if err != nil || plain != "sk-test-secret-1234567890" {
		t.Fatalf("Decrypt = %q, %v", plain, err)
	}
	if _, err := ring.Decrypt(ct, BuildAAD("tenant-b", "key-1", "chat")); !errors.Is(err, ErrDecryptFailed) {
		t.Fatalf("expected ErrDecryptFailed on cross-tenant AAD, got %v", err)
	}

	ringV1, err := NewKeyRing(1, map[int]string{1: "first-version-secret-master-key-32bytes!"})
	if err != nil {
		t.Fatalf("NewKeyRing v1: %v", err)
	}
	ctV1, err := ringV1.Encrypt("old-secret", aad)
	if err != nil {
		t.Fatalf("Encrypt v1: %v", err)
	}
	gotOld, err := ring.Decrypt(ctV1, aad)
	if err != nil || gotOld != "old-secret" {
		t.Fatalf("expected multi-version decrypt of v1 ciphertext, got %q, %v", gotOld, err)
	}
}

func TestFingerprintAndErrorClassifier(t *testing.T) {
	fp1 := Fingerprint([]byte("secret-a"), []byte("pepper"))
	fp2 := Fingerprint([]byte("secret-a"), []byte("pepper"))
	fp3 := Fingerprint([]byte("secret-a"), []byte("other"))
	if fp1 != fp2 || fp1 == fp3 || len(fp1) != 24 {
		t.Fatalf("unexpected fingerprints: %q %q %q", fp1, fp2, fp3)
	}
	if Last4("abcdefgh") != "efgh" || Last4("abc") != "****" {
		t.Fatal("unexpected Last4 output")
	}
	if ClassifyProviderError(400, "usage limit exceeded for this billing period") != ProviderErrQuota {
		t.Fatal("expected 400 quota message to classify as ProviderErrQuota")
	}
	if ClassifyProviderError(401, "invalid api key") != ProviderErrAuth {
		t.Fatal("expected 401 to classify as ProviderErrAuth")
	}
	if ClassifyProviderError(503, "overloaded") != ProviderErrTransient {
		t.Fatal("expected 503 to classify as ProviderErrTransient")
	}
	san := SanitizeProviderMessage("failed with Bearer eyJhbGciOiJIUzI1NiJ9.abcdef123456 and sk-secretkey999999999")
	if strings.Contains(san, "eyJhbGci") || strings.Contains(san, "sk-secretkey") {
		t.Fatalf("SanitizeProviderMessage leaked secret: %q", san)
	}
}
