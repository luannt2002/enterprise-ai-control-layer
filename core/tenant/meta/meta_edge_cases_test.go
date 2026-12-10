package meta

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMetaReadHashAndValidationEdgeCases(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if _, _, _, err := Read(dir); err == nil {
		t.Error("Read missing pack.yaml should error")
	}
	if _, err := Hash(filepath.Join(dir, "missing")); err == nil {
		t.Error("Hash missing dir should error")
	}

	write("empty.yaml", "")
	var out Meta
	if err := DecodeStrict(filepath.Join(dir, "empty.yaml"), &out); err == nil {
		t.Error("DecodeStrict empty file should error")
	}

	write("pack.yaml", `id: p1
tenant: t1
version: "1.0"
language: vi
timezone: Asia/Ho_Chi_Minh
answer_model: true
answer_mode: bang_chung_va_kien_thuc_nghe
answer_prompt: prompt.yaml
whole_tables: true
table_slots: 2
adjacent_chunks: 1
`)
	write("prompt.yaml", `version: "1"
effective_from: "2026-10-01"
role: "Trợ lý kiểm soát"
`)
	m, loc, problems, err := Read(dir)
	if err != nil || len(problems) > 0 || loc == nil || !m.ExpertMode() || m.Prompt == nil {
		t.Fatalf("valid pack failed: err=%v problems=%v loc=%v prompt=%v", err, problems, loc, m.Prompt)
	}
	h1, err := Hash(dir)
	if err != nil || len(h1) != 16 {
		t.Fatalf("Hash = %q %v", h1, err)
	}

	write("pack.yaml", `id: ""
tenant: ""
version: ""
language: ""
timezone: "Not/A_Zone"
answer_model: false
answer_mode: unknown_mode
answer_prompt: ../escape.yaml
whole_tables: false
table_slots: 9
adjacent_chunks: 5
knowledge_k: 99
`)
	_, _, problems, err = Read(dir)
	if err != nil || len(problems) < 6 {
		t.Fatalf("expected >= 6 validation problems, got err=%v problems=%v", err, problems)
	}
}
