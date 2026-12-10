package meta

import (
	"os"
	"path/filepath"
	"testing"
)

func writePackYAML(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pack.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestReadAcceptsValidRAGConfig(t *testing.T) {
	dir := writePackYAML(t, `
id: demo
tenant: t1
version: "1.0"
language: vi
timezone: Asia/Ho_Chi_Minh
hybrid_retrieval: true
lexical_scoring: bm25
max_context_tokens: 4000
boost_rules:
  - name: sop-code
    query_regex: 'SOP-\d{3}'
    bonus: 0.90
    head_bonus: 0.96
    head_runes: 120
rerank_thresholds:
  model: openrouter-rerank
  min_score: 0.50
  chunk_floor: 0.25
  min_ratio: 0.50
  calibration: relative_peak
  min_raw_peak: 0.05
`)
	m, _, problems, err := Read(dir)
	if err != nil || len(problems) > 0 {
		t.Fatalf("unexpected error=%v problems=%v", err, problems)
	}
	if m.LexicalScoring != LexicalBM25 || m.MaxContextTokens != 4000 || len(m.BoostRules) != 1 {
		t.Fatalf("unexpected meta RAG config: %+v", m)
	}
	if m.RerankThresholds == nil || m.RerankThresholds.Calibration != CalibrationRelativePeak || m.RerankThresholds.MinRawPeak != 0.05 {
		t.Fatalf("unexpected calibration config: %+v", m.RerankThresholds)
	}
}

func TestReadRejectsInvalidRAGConfig(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "unknown-lexical-scoring",
			yaml: "id: d\ntenant: t\nversion: '1'\nlanguage: vi\ntimezone: UTC\nlexical_scoring: magic\n",
		},
		{
			name: "context-budget-too-small",
			yaml: "id: d\ntenant: t\nversion: '1'\nlanguage: vi\ntimezone: UTC\nmax_context_tokens: 50\n",
		},
		{
			name: "invalid-boost-regex",
			yaml: "id: d\ntenant: t\nversion: '1'\nlanguage: vi\ntimezone: UTC\nboost_rules:\n  - name: bad\n    query_regex: '[unclosed'\n    bonus: 0.9\n",
		},
		{
			name: "boost-bonus-out-of-range",
			yaml: "id: d\ntenant: t\nversion: '1'\nlanguage: vi\ntimezone: UTC\nboost_rules:\n  - name: bad\n    query_regex: 'SOP-\\d+'\n    bonus: 1.5\n",
		},
		{
			name: "unknown-calibration",
			yaml: "id: d\ntenant: t\nversion: '1'\nlanguage: vi\ntimezone: UTC\nhybrid_retrieval: true\nrerank_thresholds:\n  model: m\n  min_score: 0.5\n  calibration: unknown\n",
		},
		{
			name: "relative-peak-with-sigmoid-scale",
			yaml: "id: d\ntenant: t\nversion: '1'\nlanguage: vi\ntimezone: UTC\nhybrid_retrieval: true\nrerank_thresholds:\n  model: m\n  min_score: 0.5\n  calibration: relative_peak\n  sigmoid_scale: 2.0\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writePackYAML(t, tc.yaml)
			_, _, problems, err := Read(dir)
			if err == nil && len(problems) == 0 {
				t.Fatalf("case %q: expected validation problem, got none", tc.name)
			}
		})
	}
}
