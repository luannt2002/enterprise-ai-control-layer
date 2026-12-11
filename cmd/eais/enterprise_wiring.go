package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/safenet"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

type EnterpriseRAGConfig struct {
	LayoutParserURL     string
	LayoutParserKey     string
	RetrievalStrategy   rag.RetrievalStrategy
	FullContextMaxRune  int
	CRAGEnabled         bool
	CRAGConfidentHigh   float64
	EgressSSRFGuard     bool
	ExcludeSheets       []string
	LayoutMaxBatchBytes int
}

func LoadEnterpriseRAGConfig(getenv func(string) string) (EnterpriseRAGConfig, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	cfg := EnterpriseRAGConfig{
		LayoutParserURL:    strings.TrimSpace(getenv("EAIS_LAYOUT_PARSER_URL")),
		LayoutParserKey:    strings.TrimSpace(getenv("EAIS_LAYOUT_PARSER_KEY")),
		RetrievalStrategy:  rag.StrategyRAG,
		FullContextMaxRune: 32000,
		CRAGConfidentHigh:  0.65,
		EgressSSRFGuard:    parseBoolEnv(getenv("EAIS_EGRESS_SSRF_GUARD")),
	}
	if raw := strings.ToUpper(strings.TrimSpace(getenv("EAIS_RETRIEVAL_STRATEGY"))); raw != "" {
		st := rag.RetrievalStrategy(raw)
		if !st.Valid() {
			return cfg, fmt.Errorf("EAIS_RETRIEVAL_STRATEGY invalid %q (expected AUTO, RAG, or FULL_CONTEXT)", raw)
		}
		cfg.RetrievalStrategy = st
	}
	if raw := strings.TrimSpace(getenv("EAIS_FULL_CONTEXT_MAX_RUNES")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("EAIS_FULL_CONTEXT_MAX_RUNES must be a positive integer, got %q", raw)
		}
		cfg.FullContextMaxRune = n
	}
	cfg.CRAGEnabled = parseBoolEnv(getenv("EAIS_CRAG_ENABLED"))
	if raw := strings.TrimSpace(getenv("EAIS_CRAG_CONFIDENT_HIGH")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v <= 0 || v > 1 {
			return cfg, fmt.Errorf("EAIS_CRAG_CONFIDENT_HIGH must be in (0, 1], got %q", raw)
		}
		cfg.CRAGConfidentHigh = v
	}
	if raw := strings.TrimSpace(getenv("EAIS_XLSX_EXCLUDE_SHEETS")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if s := strings.TrimSpace(part); s != "" {
				cfg.ExcludeSheets = append(cfg.ExcludeSheets, s)
			}
		}
	}
	if raw := strings.TrimSpace(getenv("EAIS_LAYOUT_MAX_BATCH_BYTES")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("EAIS_LAYOUT_MAX_BATCH_BYTES must be a positive integer, got %q", raw)
		}
		cfg.LayoutMaxBatchBytes = n
	}
	return cfg, nil
}

func BuildTieredParser(cfg EnterpriseRAGConfig, localPDF func(string) (string, error)) *rag.TieredParser {
	var sidecar rag.LayoutParser
	if cfg.LayoutParserURL != "" {
		client := &http.Client{Timeout: 30 * time.Second}
		if cfg.EgressSSRFGuard {
			client = safenet.NewClient(safenet.Options{Timeout: 30 * time.Second})
		}
		sidecar = &rag.BatchLayoutParser{
			Inner: &rag.HTTPLayoutParser{
				Endpoint: cfg.LayoutParserURL,
				APIKey:   cfg.LayoutParserKey,
				Client:   client,
			},
			MaxBatchBytes: cfg.LayoutMaxBatchBytes,
		}
	}
	return &rag.TieredParser{LocalPDF: localPDF, Sidecar: sidecar, ExcludeSheets: cfg.ExcludeSheets}
}

func BuildAutoContextualizer(summarizer rag.TextSummarizer) *rag.AutoContextualizer {
	return &rag.AutoContextualizer{Model: summarizer}
}

func WireKnowledgeRetriever(ix *rag.MemoryIndex, cfg EnterpriseRAGConfig, glossary *rag.WorkspaceGlossary, rewriter rag.QueryRewriter) pipeline.KnowledgeRetriever {
	if ix == nil {
		return nil
	}
	if glossary != nil {
		ix.Glossary = glossary
	}
	var base rag.Retriever = ix
	if cfg.RetrievalStrategy != rag.StrategyRAG {
		base = rag.NewAdaptiveRetriever(ix, cfg.RetrievalStrategy, cfg.FullContextMaxRune)
	}
	if cfg.CRAGEnabled && rewriter != nil {
		return &rag.CorrectiveRetriever{
			Base:          base,
			Rewriter:      rewriter,
			ConfidentHigh: cfg.CRAGConfidentHigh,
		}
	}
	return base
}

type glossaryRetriever struct {
	base     pipeline.KnowledgeRetriever
	glossary *rag.WorkspaceGlossary
}

func (g *glossaryRetriever) Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error) {
	epoch := ""
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok {
		epoch = kq.EpochSignature
	}
	if expanded, ok := g.glossary.Expand(pr, epoch, query); ok {
		query = expanded
	}
	return g.base.Retrieve(ctx, pr, query, k)
}

func WrapKnowledgeWithGlossary(base pipeline.KnowledgeRetriever, tenantID contracts.TenantID, epoch string, terms map[string]string) pipeline.KnowledgeRetriever {
	if base == nil || len(terms) == 0 {
		return base
	}
	return &glossaryRetriever{
		base:     base,
		glossary: rag.NewWorkspaceGlossary(tenantID, "", epoch, terms),
	}
}

func OpenFailureRecorderFromEnv(path string, dlp *validation.DLPGuard) (*traces.FailureRecorder, io.Closer, error) {
	p := strings.TrimSpace(path)
	if p == "" {
		return nil, nil, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return nil, nil, fmt.Errorf("failure flywheel mkdir: %w", err)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("failure flywheel open: %w", err)
	}
	var scrub func(string) (string, bool)
	if dlp != nil {
		scrub = dlp.Scrub
	}
	return traces.NewFailureRecorder(f, scrub), f, nil
}

func parseBoolEnv(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "1" || s == "true" || s == "yes"
}
