package main

import (
	"log/slog"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
)

func TestConfigureKnowledgeWiresBM25AndBoostEngine(t *testing.T) {
	ps := &pgstore.Store{}
	a := &app{
		rt: &tenant.Runtime{
			Meta: meta.Meta{
				LexicalScoring:           meta.LexicalBM25,
				RetrievalCacheTTLSeconds: 120,
				DLPProfile:               meta.DLPProfileVNStandard,
				BoostRules: []meta.BoostRuleConfig{
					{Name: "sop", QueryRegex: `SOP-\d{3}`, Bonus: 0.9, HeadBonus: 0.95, HeadRunes: 100},
				},
			},
		},
		st:  ps,
		log: slog.New(slog.DiscardHandler),
	}
	if err := a.configureKnowledge(); err != nil {
		t.Fatalf("configureKnowledge error: %v", err)
	}
	if _, ok := ps.LexicalScorer.(rag.BM25Scorer); !ok {
		t.Fatalf("expected BM25Scorer wired, got %T", ps.LexicalScorer)
	}
	if ps.Booster == nil || ps.Booster.Compute("Check SOP-123", "SOP-123 overview") != 0.95 {
		t.Fatalf("expected BoostEngine wired and active")
	}
	if ps.Cache == nil {
		t.Fatal("expected RetrievalCache wired when retrieval_cache_ttl_seconds > 0")
	}
	if a.dlp == nil {
		t.Fatal("expected DLPGuard wired when dlp_profile is configured")
	}
	if scrubbed, changed := a.dlp.Scrub("SĐT 0912345678"); !changed || scrubbed == "SĐT 0912345678" {
		t.Fatalf("expected DLPGuard to scrub phone number, got %q", scrubbed)
	}
}

func TestBuildCalibratorSelectsConfiguredStrategy(t *testing.T) {
	if c := buildCalibrator(meta.RerankThresholds{}); c != nil {
		t.Fatalf("default calibration should be nil, got %T", c)
	}
	c1 := buildCalibrator(meta.RerankThresholds{Calibration: meta.CalibrationRelativePeak, MinRawPeak: 0.05})
	if rp, ok := c1.(rag.RelativePeakCalibrator); !ok || rp.MinRawPeak != 0.05 {
		t.Fatalf("expected RelativePeakCalibrator{0.05}, got %#v", c1)
	}
	c2 := buildCalibrator(meta.RerankThresholds{Calibration: meta.CalibrationSigmoidLogit, SigmoidScale: 0.8, SigmoidBias: -0.2})
	if sg, ok := c2.(rag.SigmoidLogitCalibrator); !ok || sg.Scale != 0.8 || sg.Bias != -0.2 {
		t.Fatalf("expected SigmoidLogitCalibrator{0.8, -0.2}, got %#v", c2)
	}
}

func TestConfigureVectorBackendFromEnv(t *testing.T) {
	ps := &pgstore.Store{}
	t.Setenv("EAIS_VECTOR_BACKEND", "")
	if err := configureVectorBackend(ps); err != nil {
		t.Fatalf("default backend failed: %v", err)
	}
	if _, ok := ps.VectorBackend.(pgstore.ArrayVectorBackend); !ok {
		t.Fatalf("expected ArrayVectorBackend, got %T", ps.VectorBackend)
	}

	t.Setenv("EAIS_VECTOR_BACKEND", "pgvector")
	t.Setenv("EAIS_PGVECTOR_TABLE", "custom_vec_tbl")
	if err := configureVectorBackend(ps); err != nil {
		t.Fatalf("pgvector backend failed: %v", err)
	}
	if b, ok := ps.VectorBackend.(pgstore.PgVectorBackend); !ok || b.Table != "custom_vec_tbl" {
		t.Fatalf("expected PgVectorBackend{custom_vec_tbl}, got %#v", ps.VectorBackend)
	}

	t.Setenv("EAIS_PGVECTOR_TABLE", "bad;drop")
	if err := configureVectorBackend(ps); err == nil {
		t.Fatal("expected error for invalid pgvector table name")
	}

	t.Setenv("EAIS_VECTOR_BACKEND", "unknown")
	if err := configureVectorBackend(ps); err == nil {
		t.Fatal("expected error for unknown vector backend")
	}
}
