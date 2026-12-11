package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyReleaseCLIGeneratesHTMLJSONAndCertificate(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "policy.md")
	if err := os.WriteFile(docPath, []byte("# Leave Policy\n\nEmployees receive 12 days of annual leave per calendar year.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	probesPath := filepath.Join(dir, "probes.json")
	probesJSON := `[
	  {"category": "factual", "query": "annual leave days", "expected_substrings": ["12 days"]},
	  {"category": "hard_case", "query": "nuclear reactor physics", "expect_out_of_scope": true}
	]`
	if err := os.WriteFile(probesPath, []byte(probesJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	outHTML := filepath.Join(dir, "release.html")
	outJSON := filepath.Join(dir, "release.json")
	var stdout, stderr bytes.Buffer
	code := runCtx(context.Background(), []string{
		"verify-release",
		"-input", docPath,
		"-probes", probesPath,
		"-out", outHTML,
		"-json", outJSON,
		"-min-pass-rate", "0.95",
		"-min-avg-score", "80",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-release failed (code=%d): stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "ready=true") {
		t.Fatalf("expected ready=true in stdout, got %q", stdout.String())
	}

	rawHTML, err := os.ReadFile(outHTML)
	if err != nil || !strings.Contains(string(rawHTML), "EAIS 5-Step Release Verification") {
		t.Fatalf("expected HTML report written, err=%v", err)
	}
	rawJSON, err := os.ReadFile(outJSON)
	if err != nil {
		t.Fatalf("read json: %v", err)
	}
	var payload releaseReportPayload
	if err := json.Unmarshal(rawJSON, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if !payload.ReadyForProd || len(payload.Certificates) != 2 || payload.Certificates[0] == "" {
		t.Fatalf("expected ReadyForProd=true and 2 SHA-256 certificates, got %+v", payload)
	}
}

func TestVerifyReleaseCLIBlocksOnFailure(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "empty.md")
	if err := os.WriteFile(docPath, []byte("tiny"), 0o600); err != nil {
		t.Fatal(err)
	}
	probesPath := filepath.Join(dir, "probes.json")
	if err := os.WriteFile(probesPath, []byte(`[{"category":"factual","query":"missing topic","expected_substrings":["nonexistent"]}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := runCtx(context.Background(), []string{
		"verify-release",
		"-input", docPath,
		"-probes", probesPath,
		"-out", filepath.Join(dir, "out.html"),
		"-min-pass-rate", "1.0",
		"-min-avg-score", "95",
	}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1 when release gate blocks, got %d (stdout=%s stderr=%s)", code, stdout.String(), stderr.String())
	}
}
