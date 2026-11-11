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

// Giao thức của dịch vụ phụ cho truy hồi. Code chỉ biết giao thức; nhà cung cấp, endpoint, model, khoá đến từ cấu hình.
const (
	ProtocolEmbeddings = "embeddings" // POST {base}/embeddings {model, input[], dimensions} → data[].embedding
	ProtocolRerank     = "rerank"     // POST {base}/rerank {model, query, documents[], top_n} → results[] (hoặc data[]){index, relevance_score}
)

// ServiceConfig là cấu hình một dịch vụ phụ của truy hồi (embedding, rerank) — đọc ở tầng khởi động, không hard code.
type ServiceConfig struct {
	Provider string // giao thức (Protocol*); "" = tắt
	BaseURL  string // bắt buộc — không có endpoint mặc định
	APIKey   string
	Model    string // bắt buộc — không có model mặc định
	Dim      int    // số chiều vector (chỉ embedding); bắt buộc vì vector đã lưu gắn với nó
	Batch    int    // số chữ mỗi yêu cầu (chỉ embedding); 0 = 40. Hạn mức tính theo từng chữ thì lô nhỏ mới qua được
	// QueryTask / PassageTask: giá trị trường "task" gửi kèm khi nhúng câu hỏi / đoạn (chỉ embedding; model phân biệt hai loại);
	// rỗng = không gửi trường này.
	QueryTask, PassageTask string
	MaxRetries             int
	// FieldNames: đổi tên trường GỬI ĐI cho nhà cung cấp cùng giao thức nhưng khác tên trường, dạng "cũ:mới,cũ:mới"
	// (embedding: dimensions, task; rerank: top_n, return_documents); rỗng = tên chuẩn của giao thức.
	FieldNames string
	// GatewayProvider: tên tài khoản ở cổng LLM phía sau, gửi thành trường "provider" của chat completions (cổng đòi chọn tài khoản
	// đích danh); rỗng = không gửi. Chỉ vai giao thức chat.
	GatewayProvider string
}

// ServiceFromEnv đọc EAIS_<role>_PROVIDER, _MODEL, _BASE_URL, _API_KEY, _DIM, _BATCH, _QUERY_TASK, _PASSAGE_TASK, _MAX_RETRIES
// (trống = 2), _GATEWAY_PROVIDER (chỉ vai chat; bỏ khoảng trắng hai đầu), _FIELD_NAMES (chỉ embedding / rerank); role là "EMBED" hoặc
// "RERANK" (hoặc "DECIDE", "REWRITE", "ANSWER"). Số viết sai thành -1 để constructor báo lỗi cấu hình, không lặng lẽ về mặc định.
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
		GatewayProvider: strings.TrimSpace(env("GATEWAY_PROVIDER")), FieldNames: env("FIELD_NAMES")}
}

// check kiểm cấu hình chung của role và trả BaseURL đã bỏ "/" cuối.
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

// fieldNames đọc FieldNames của role: chỉ đổi được các trường trong allowed; tên mới khác rỗng, không chứa khoảng trắng, không lặp, và
// KHÔNG trùng một trường của thân (core hay allowed) — trùng là ghi đè im lặng (vd "task:input" thay câu hỏi bằng kiểu nhiệm vụ; soát độc
// lập 04/11). Sai thì lỗi cấu hình lúc khởi động, không phải lúc hỏi.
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

// keyRing luân phiên các khoá của một vai: API_KEY nhiều khoá cách nhau bằng dấu phẩy thì mỗi yêu cầu dùng khoá kế tiếp (hạn mức tính theo
// khoá); một khoá thì như cũ. Chủ dự án quyết dùng nhiều khoá (04/11) — hạn mức / điều khoản của từng khoá là việc của người cấp khoá.
type keyRing struct {
	keys []string
	n    atomic.Uint32
}

func (k *keyRing) next() string { return k.keys[(k.n.Add(1)-1)%uint32(len(k.keys))] }

// ring tách APIKey thành các khoá (bỏ khoảng trắng hai đầu); khoá rỗng (",,", dấu phẩy thừa) là lỗi cấu hình, không lặng lẽ bỏ qua.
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

// renamed trả thân yêu cầu với các trường đã đổi tên theo names (nil = giữ nguyên).
func renamed(in map[string]any, names map[string]string) map[string]any {
	for from, to := range names {
		if v, ok := in[from]; ok {
			delete(in, from)
			in[to] = v
		}
	}
	return in
}

// NewEmbedder dựng embedder theo cấu hình. Provider trống là lỗi: gọi hàm này nghĩa là đã chọn bật embedding. Trả kiểu hẹp như Answerer:
// điểm cuối / khoá / model không gán lại được sau khi dựng (cổng TestKhongCoDuongGoiModelThat của cmd/eais dựa vào điều đó, D-RAG-09).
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

// Embedder là Embeddings dựng từ cấu hình của một vai (NewEmbedder), chỉ lộ Name / Embed.
type Embedder struct{ e *Embeddings }

// Name: như Embeddings.Name.
func (w *Embedder) Name() string { return w.e.Name() }

// Embed: như Embeddings.Embed.
func (w *Embedder) Embed(ctx context.Context, texts []string, query bool) ([][]float32, error) {
	return w.e.Embed(ctx, texts, query)
}

// NewReranker dựng reranker theo cấu hình; kiểu hẹp như NewEmbedder.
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

// Reranker là Rerank dựng từ cấu hình của một vai (NewReranker), chỉ lộ Name / Rerank.
type Reranker struct{ r *Rerank }

// Name: như Rerank.Name.
func (w *Reranker) Name() string { return w.r.Name() }

// Rerank: như Rerank.Rerank.
func (w *Reranker) Rerank(ctx context.Context, query string, docs []string) ([]float64, error) {
	return w.r.Rerank(ctx, query, docs)
}

// Embeddings nhúng chữ qua giao thức /embeddings. Dữ liệu ra ngoài: mọi chữ được nhúng.
type Embeddings struct {
	caller
	BaseURL, APIKey, Model string
	Dim                    int               // số chiều yêu cầu (dimensions) và phải nhận về
	Batch                  int               // số chữ mỗi yêu cầu; 0 = 40 (hạn mức theo số yêu cầu mỗi phút)
	QueryTask, PassageTask string            // trường "task" khi nhúng câu hỏi / đoạn; rỗng = không gửi
	names                  map[string]string // đổi tên trường gửi đi (ServiceConfig.FieldNames)
	keys                   *keyRing          // nil = một khoá APIKey (dựng thẳng struct, như test)
}

// Name định danh không gian vector: vector của hai Name khác nhau không so được với nhau. Kiểu nhiệm vụ của đoạn đổi vector đã lưu
// nên nằm trong Name; kiểu của câu hỏi chỉ đổi vector lúc hỏi.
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

// Embed trả vector theo đúng thứ tự texts; query chọn kiểu nhiệm vụ câu hỏi (true) hay đoạn (false) khi cấu hình có đặt.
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
				Index     *int      `json:"index"` // có nơi không trả: khi đó theo thứ tự gửi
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

// Rerank chấm lại mức liên quan của từng đoạn với câu hỏi qua giao thức /rerank. Dữ liệu ra ngoài: câu hỏi + các đoạn đưa vào.
type Rerank struct {
	caller
	BaseURL, APIKey, Model string
	names                  map[string]string // đổi tên trường gửi đi (ServiceConfig.FieldNames)
	keys                   *keyRing          // nil = một khoá APIKey (dựng thẳng struct, như test)
}

// Name định danh reranker (ngưỡng "biết im" gắn với nó).
func (r *Rerank) Name() string { return r.Model }

func (r *Rerank) key() string {
	if r.keys == nil {
		return r.APIKey
	}
	return r.keys.next()
}

// Rerank trả điểm theo đúng thứ tự docs.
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
		Data    []hit `json:"data"` // có nơi trả danh sách điểm ở "data" (cùng index / relevance_score)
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
