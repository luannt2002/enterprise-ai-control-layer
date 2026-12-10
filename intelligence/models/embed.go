package models

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	ProtocolEmbeddings = "embeddings"
	ProtocolRerank     = "rerank"
)

type ServiceConfig struct {
	Provider string
	BaseURL  string
	APIKey   string
	Model    string
	Dim      int
	Batch    int

	QueryTask, PassageTask string
	MaxRetries             int

	FieldNames string

	GatewayProvider string
	ReasoningEffort string
}

func ServiceFromEnv(role string) ServiceConfig {
	env := func(k string) string { return os.Getenv("EAIS_" + role + "_" + k) }
	num := func(k string, def int) int {
		v := env(k)
		if v == "" {
			return def
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return -1
		}
		return n
	}
	return ServiceConfig{Provider: env("PROVIDER"), BaseURL: env("BASE_URL"), APIKey: env("API_KEY"), Model: env("MODEL"),
		Dim: num("DIM", 0), Batch: num("BATCH", 0), QueryTask: env("QUERY_TASK"), PassageTask: env("PASSAGE_TASK"), MaxRetries: num("MAX_RETRIES", 2),
		GatewayProvider: strings.TrimSpace(env("GATEWAY_PROVIDER")), FieldNames: env("FIELD_NAMES"), ReasoningEffort: strings.TrimSpace(env("REASONING_EFFORT"))}
}

func (c ServiceConfig) check(role, protocol string) (string, error) {
	if c.Provider != protocol {
		return "", contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_%s_PROVIDER %q chưa được hỗ trợ (có: %s)", role, c.Provider, protocol))
	}
	if c.Model == "" || c.APIKey == "" || c.BaseURL == "" {
		return "", contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_%s_PROVIDER %s cần EAIS_%s_MODEL, EAIS_%s_API_KEY và EAIS_%s_BASE_URL", role, protocol, role, role, role))
	}
	if !secureEndpoint(c.BaseURL) {
		return "", contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_%s_BASE_URL %q: khoá chỉ được gửi qua https, hoặc http tới loopback", role, EndpointForLog(c.BaseURL)))
	}
	if c.MaxRetries < 0 || c.MaxRetries > MaxRetriesLimit {
		return "", contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_%s_MAX_RETRIES phải là số trong [0, %d]", role, MaxRetriesLimit))
	}
	return strings.TrimRight(c.BaseURL, "/"), nil
}

func (c ServiceConfig) fieldNames(role string, core []string, allowed ...string) (map[string]string, error) {
	if c.FieldNames == "" {
		return nil, nil
	}
	out, used := map[string]string{}, map[string]bool{}
	for _, pair := range strings.Split(c.FieldNames, ",") {
		from, to, ok := strings.Cut(pair, ":")
		from, to = strings.TrimSpace(from), strings.TrimSpace(to)
		if !ok || to == "" || strings.ContainsFunc(to, unicode.IsSpace) || !slices.Contains(allowed, from) || out[from] != "" || used[to] ||
			slices.Contains(core, to) || slices.Contains(allowed, to) {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_%s_FIELD_NAMES %q: cần cặp cũ:mới, cũ thuộc %v, không lặp; mới không có khoảng trắng và không trùng trường của thân %v", role, c.FieldNames, allowed, append(slices.Clone(core), allowed...)))
		}
		out[from], used[to] = to, true
	}
	return out, nil
}

type keyRing struct {
	keys []string
	n    atomic.Uint32
}

func (k *keyRing) next() string { return k.keys[(k.n.Add(1)-1)%uint32(len(k.keys))] }

func (c ServiceConfig) ring(role string) (*keyRing, error) {
	r := &keyRing{}
	for _, k := range strings.Split(c.APIKey, ",") {
		if k = strings.TrimSpace(k); k == "" {
			return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("EAIS_%s_API_KEY: có khoá rỗng (nhiều khoá thì cách nhau đúng một dấu phẩy)", role))
		}
		r.keys = append(r.keys, k)
	}
	return r, nil
}

func renamed(in map[string]any, names map[string]string) map[string]any {
	for from, to := range names {
		if v, ok := in[from]; ok {
			delete(in, from)
			in[to] = v
		}
	}
	return in
}

func NewEmbedder(c ServiceConfig) (*Embedder, error) {
	base, err := c.check("EMBED", ProtocolEmbeddings)
	if err != nil {
		return nil, err
	}
	if c.Dim <= 0 {
		return nil, contracts.Errorf(contracts.FaultCode, "EAIS_EMBED_DIM phải là số nguyên dương")
	}
	if c.Batch < 0 {
		return nil, contracts.Errorf(contracts.FaultCode, "EAIS_EMBED_BATCH phải là số nguyên dương")
	}
	names, err := c.fieldNames("EMBED", []string{"model", "input"}, "dimensions", "task")
	if err != nil {
		return nil, err
	}
	keys, err := c.ring("EMBED")
	if err != nil {
		return nil, err
	}
	return &Embedder{&Embeddings{caller: caller{Provider: c.Provider, MaxRetries: c.MaxRetries}, BaseURL: base, APIKey: c.APIKey, Model: c.Model, Dim: c.Dim,
		Batch: c.Batch, QueryTask: c.QueryTask, PassageTask: c.PassageTask, names: names, keys: keys}}, nil
}

type Embedder struct{ e *Embeddings }

func (w *Embedder) Name() string { return w.e.Name() }

func (w *Embedder) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	return w.e.Embed(ctx, texts, query)
}

func NewReranker(c ServiceConfig) (*Reranker, error) {
	base, err := c.check("RERANK", ProtocolRerank)
	if err != nil {
		return nil, err
	}
	names, err := c.fieldNames("RERANK", []string{"model", "query", "documents"}, "top_n", "return_documents")
	if err != nil {
		return nil, err
	}
	keys, err := c.ring("RERANK")
	if err != nil {
		return nil, err
	}
	return &Reranker{&Rerank{caller: caller{Provider: c.Provider, MaxRetries: c.MaxRetries}, BaseURL: base, APIKey: c.APIKey, Model: c.Model, names: names, keys: keys}}, nil
}

type Reranker struct{ r *Rerank }

func (w *Reranker) Name() string { return w.r.Name() }

func (w *Reranker) Rerank(ctx context.Context, query string, docs []string) ([]float64, error) {
	return w.r.Rerank(ctx, query, docs)
}

type Embeddings struct {
	caller
	BaseURL, APIKey, Model string
	Dim                    int
	Batch                  int
	QueryTask, PassageTask string
	names                  map[string]string
	keys                   *keyRing
}

func (e *Embeddings) Name() string {
	if e.PassageTask != "" {
		return fmt.Sprintf("%s/%d/%s", e.Model, e.Dim, e.PassageTask)
	}
	return fmt.Sprintf("%s/%d", e.Model, e.Dim)
}

func (e *Embeddings) key() string {
	if e.keys == nil {
		return e.APIKey
	}
	return e.keys.next()
}

func (e *Embeddings) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	task := e.PassageTask
	if query {
		task = e.QueryTask
	}
	batch := e.Batch
	if batch <= 0 {
		batch = 40
	}
	out := make([][]float32, 0, len(texts))
	for i := 0; i < len(texts); i += batch {
		lot := texts[i:min(i+batch, len(texts))]
		var r struct {
			Data []struct {
				Index     *int      `json:"index"`
				Embedding []float32 `json:"embedding"`
			} `json:"data"`
		}
		in := map[string]any{"model": e.Model, "input": lot, "dimensions": e.Dim}
		if task != "" {
			in["task"] = task
		}
		if err := e.post(ctx, e.BaseURL+"/embeddings", http.Header{"Authorization": {"Bearer " + e.key()}}, renamed(in, e.names), &r); err != nil {
			return nil, err
		}
		if len(r.Data) != len(lot) {
			return nil, contracts.Errorf(contracts.ThirdParty(e.Provider, contracts.KindBadResponse), fmt.Sprintf("gửi %d chữ, nhận %d vector", len(lot), len(r.Data)))
		}
		got := make([][]float32, len(lot))
		for j, d := range r.Data {
			at := j
			if d.Index != nil {
				at = *d.Index
			}
			if at < 0 || at >= len(lot) || got[at] != nil || len(d.Embedding) != e.Dim {
				return nil, contracts.Errorf(contracts.ThirdParty(e.Provider, contracts.KindBadResponse),
					fmt.Sprintf("vector #%d: chỉ số %d lạ / lặp, hoặc %d chiều (cấu hình %d)", j, at, len(d.Embedding), e.Dim))
			}
			got[at] = d.Embedding
		}
		out = append(out, got...)
	}
	return out, nil
}

type Rerank struct {
	caller
	BaseURL, APIKey, Model string
	names                  map[string]string
	keys                   *keyRing
}

func (r *Rerank) Name() string { return r.Model }

func (r *Rerank) key() string {
	if r.keys == nil {
		return r.APIKey
	}
	return r.keys.next()
}

func (r *Rerank) Rerank(ctx context.Context, query string, docs []string) ([]float64, error) {
	if len(docs) == 0 {
		return nil, nil
	}
	type hit struct {
		Index int      `json:"index"`
		Score *float64 `json:"relevance_score"`
	}
	var resp struct {
		Results []hit `json:"results"`
		Data    []hit `json:"data"`
	}
	in := map[string]any{"model": r.Model, "query": query, "documents": docs, "top_n": len(docs), "return_documents": false}
	if err := r.post(ctx, r.BaseURL+"/rerank", http.Header{"Authorization": {"Bearer " + r.key()}}, renamed(in, r.names), &resp); err != nil {
		return nil, err
	}
	if len(resp.Results) == 0 {
		resp.Results = resp.Data
	}
	if len(resp.Results) != len(docs) {
		return nil, contracts.Errorf(contracts.ThirdParty(r.Provider, contracts.KindBadResponse), fmt.Sprintf("gửi %d đoạn, nhận %d điểm", len(docs), len(resp.Results)))
	}
	scores, seen := make([]float64, len(docs)), make([]bool, len(docs))
	for _, x := range resp.Results {
		if x.Index < 0 || x.Index >= len(docs) || seen[x.Index] || x.Score == nil {
			return nil, contracts.Errorf(contracts.ThirdParty(r.Provider, contracts.KindBadResponse), fmt.Sprintf("đoạn #%d: chỉ số lạ / lặp, hoặc thiếu relevance_score", x.Index))
		}
		scores[x.Index], seen[x.Index] = *x.Score, true
	}
	return scores, nil
}
