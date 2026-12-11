package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestUploadDocumentConvertsToMarkdownAndTracksJob(t *testing.T) {
	const tn = "upload-tenant"
	rt := loadExamplePack(t, tn)
	tmpData := t.TempDir()
	docsDir := filepath.Join(tmpData, tn, "docs")
	if err := os.MkdirAll(docsDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "acl.json"), []byte(`{"*":["quan-tri","nhan-vien"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := exampleApp(t, newMemStore(), rt, tmpData)
	a.dataRoot = tmpData
	a.docsOnly = true
	srv := newServer(a, map[string]contracts.Principal{
		"tok-admin": {ID: "u-admin", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"quan-tri"}},
		"tok-guest": {ID: "u-guest", TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{"khach"}},
		"tok-other": {ID: "u-other", TenantID: "other-tenant", Kind: contracts.PrincipalUser, Roles: []string{"quan-tri"}},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)

	postUpload := func(tok, filename, content string) *http.Response {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", filename)
		_, _ = io.WriteString(fw, content)
		_ = mw.Close()
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/ingest/upload", &buf)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	denied := postUpload("tok-guest", "policy.csv", "Col,Val\nA,1\n")
	denied.Body.Close()
	if denied.StatusCode != http.StatusForbidden {
		t.Fatalf("non-admin upload = %d, want 403", denied.StatusCode)
	}

	res := postUpload("tok-admin", "../Price List.csv", "Item,Price\nPro,100\n")
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("admin upload = %d, want 200 (body=%s)", res.StatusCode, body)
	}
	var payload struct {
		Job struct {
			ID         string `json:"job_id"`
			Status     string `json:"status"`
			DocumentID string `json:"document_id"`
		} `json:"job"`
		Markdown string `json:"markdown"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Job.Status != "completed" || payload.Job.DocumentID != "price_list" || !strings.Contains(payload.Markdown, "| Pro | 100 |") {
		t.Fatalf("unexpected upload response: %+v", payload)
	}

	jobReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/jobs/"+payload.Job.ID, nil)
	jobReq.Header.Set("Authorization", "Bearer tok-admin")
	jobRes, err := http.DefaultClient.Do(jobReq)
	if err != nil {
		t.Fatal(err)
	}
	jobRes.Body.Close()
	if jobRes.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/jobs/{id} = %d, want 200", jobRes.StatusCode)
	}

	otherReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/jobs/"+payload.Job.ID, nil)
	otherReq.Header.Set("Authorization", "Bearer tok-other")
	otherRes, err := http.DefaultClient.Do(otherReq)
	if err != nil {
		t.Fatal(err)
	}
	otherRes.Body.Close()
	if otherRes.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant GET /v1/jobs/{id} = %d, want 404", otherRes.StatusCode)
	}

	srv.ingestMu.Lock()
	conflict := postUpload("tok-admin", "concurrent.md", "# Test")
	srv.ingestMu.Unlock()
	conflict.Body.Close()
	if conflict.StatusCode != http.StatusConflict {
		t.Fatalf("concurrent upload while locked = %d, want 409", conflict.StatusCode)
	}
}
