package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/safenet"
)

type EnterpriseRAGConfig struct {
	LayoutParserURL    string
	LayoutParserKey    string
	RetrievalStrategy  rag.RetrievalStrategy
	FullContextMaxRune int
	CRAGEnabled        bool
	CRAGConfidentHigh  float64
	EgressSSRFGuard    bool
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
	return cfg, nil
}

func BuildTieredParser(cfg EnterpriseRAGConfig, localPDF func(string) (string, error)) *rag.TieredParser {
	var sidecar rag.LayoutParser
	if cfg.LayoutParserURL != "" {
		client := &http.Client{Timeout: 30 * time.Second}
		if cfg.EgressSSRFGuard {
			client = safenet.NewClient(safenet.Options{Timeout: 30 * time.Second})
		}
		sidecar = &rag.HTTPLayoutParser{
			Endpoint: cfg.LayoutParserURL,
			APIKey:   cfg.LayoutParserKey,
			Client:   client,
		}
	}
	return &rag.TieredParser{LocalPDF: localPDF, Sidecar: sidecar}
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

func parseBoolEnv(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "1" || s == "true" || s == "yes"
}
