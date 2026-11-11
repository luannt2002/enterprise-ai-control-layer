package models

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// Embeddings: chia lô, giữ thứ tự (theo index nếu có, theo thứ tự gửi nếu không), chờ theo thời gian nhà cung cấp bảo khi 429,
// chặn phản hồi sai số vector / số chiều / chỉ số. Máy chủ giả trên máy.
func TestEmbeddings(t *testing.T) {
	var lots []int
	var tasks []string
	fail429, withIndex, reversed, wrongDim := 1, true, false, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" || r.Header.Get("Authorization") != "Bearer khoa-test" {
			t.Errorf("yêu cầu sai: %s", r.URL.Path)
		}
		if fail429 > 0 {
			fail429--
			w.WriteHeader(429)
			_, _ = io.WriteString(w, `{"error":{"details":[{"retryDelay": "12s"}]}}`)
			return
		}
		var in struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
			Dim   int      `json:"dimensions"`
			Task  *string  `json:"task"`
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &in)
		if in.Model != "m-embed" || in.Dim != 3 {
			t.Errorf("thân sai: %+v", in)
		}
		lots = append(lots, len(in.Input))
		task := "<không gửi>"
		if in.Task != nil {
			task = *in.Task
		}
		tasks = append(tasks, task)
		var vs []string
		for i, s := range in.Input {
			d := in.Dim
			if wrongDim {
				d--
			}
			v := make([]string, d)
			for j := range v {
				v[j] = "0"
			}
			v[0] = s[1:] // chữ "t<n>" → vector [n, 0, …]: kiểm thứ tự
			item := `"embedding":[` + strings.Join(v, ",") + `]`
			if withIndex {
				item = fmt.Sprintf(`"index":%d,`, i) + item
			}
			vs = append(vs, "{"+item+"}")
		}
		if reversed {
			for i, j := 0, len(vs)-1; i < j; i, j = i+1, j-1 {
				vs[i], vs[j] = vs[j], vs[i]
			}
		}
		_, _ = io.WriteString(w, `{"data":[`+strings.Join(vs, ",")+`]}`)
	}))
	defer srv.Close()
	var waits []time.Duration
	e, err := NewEmbedder(ServiceConfig{Provider: ProtocolEmbeddings, BaseURL: srv.URL + "/v1/", APIKey: "khoa-test", Model: "m-embed", Dim: 3, MaxRetries: 2})
	if err != nil {
		t.Fatal(err)
	}
	e.e.Batch, e.e.sleep = 2, func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	v, err := e.Embed(context.Background(), []string{"t1", "t2", "t3", "t4", "t5"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(lots) != "[2 2 1]" || len(v) != 5 || v[0][0] != 1 || v[4][0] != 5 || len(v[2]) != 3 || tasks[0] != "<không gửi>" {
		t.Errorf("lô %v, vector %v, kiểu nhiệm vụ %v (không cấu hình thì không gửi)", lots, v, tasks)
	}
	if len(waits) != 1 || waits[0] < 12*time.Second {
		t.Errorf("429 có retryDelay 12s: phải chờ ≥ 12s, đã chờ %v", waits)
	}
	if e.Name() != "m-embed/3" {
		t.Errorf("Name = %q", e.Name())
	}
	// Có cấu hình kiểu nhiệm vụ: câu hỏi và đoạn gửi đúng giá trị của mình; kiểu của đoạn nằm trong Name (đổi nó là đổi vector đã lưu).
	e.e.QueryTask, e.e.PassageTask, tasks = "kieu-hoi", "kieu-doan", nil
	_, err1 := e.Embed(context.Background(), []string{"t1"}, true)
	_, err2 := e.Embed(context.Background(), []string{"t1"}, false)
	if err1 != nil || err2 != nil || fmt.Sprint(tasks) != "[kieu-hoi kieu-doan]" || e.Name() != "m-embed/3/kieu-doan" {
		t.Errorf("kiểu nhiệm vụ: gửi %v, Name %q, %v %v", tasks, e.Name(), err1, err2)
	}
	e.e.QueryTask, e.e.PassageTask = "", ""
	reversed = true // trả ngược thứ tự nhưng có index: vẫn đúng chỗ
	if v, err := e.Embed(context.Background(), []string{"t1", "t2"}, false); err != nil || v[0][0] != 1 || v[1][0] != 2 {
		t.Errorf("trả ngược có index: %v %v", v, err)
	}
	reversed, withIndex = false, false // không index: theo thứ tự gửi
	if v, err := e.Embed(context.Background(), []string{"t1", "t2"}, false); err != nil || v[0][0] != 1 || v[1][0] != 2 {
		t.Errorf("không index: %v %v", v, err)
	}
	wrongDim = true
	if _, err := e.Embed(context.Background(), []string{"t1"}, true); contracts.FaultOf(err) != contracts.ThirdParty(ProtocolEmbeddings, contracts.KindBadResponse) {
		t.Errorf("sai số chiều: muốn bad_response, được %v", err)
	}
}

// Rerank: điểm trả về theo thứ tự đoạn gửi đi (API trả theo điểm giảm dần); thiếu / lặp / lạ chỉ số là phản hồi hỏng.
func TestRerank(t *testing.T) {
	reply := `{"results":[{"index":2,"relevance_score":0.9},{"index":0,"relevance_score":0.5},{"index":1,"relevance_score":0.1}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/rerank" || r.Header.Get("Authorization") != "Bearer khoa-test" {
			t.Errorf("yêu cầu sai: %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, reply)
	}))
	defer srv.Close()
	r, err := NewReranker(ServiceConfig{Provider: ProtocolRerank, BaseURL: srv.URL + "/v1", APIKey: "khoa-test", Model: "m-rr"})
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Rerank(context.Background(), "q", []string{"a", "b", "c"})
	if err != nil || fmt.Sprint(s) != "[0.5 0.1 0.9]" {
		t.Errorf("điểm theo thứ tự đoạn: %v %v", s, err)
	}
	for _, bad := range []string{
		`{"results":[{"index":2,"relevance_score":0.9},{"index":2,"relevance_score":0.5},{"index":1,"relevance_score":0.1}]}`,
		`{"results":[{"index":2,"relevance_score":0.9}]}`,
		`{"results":[{"index":7,"relevance_score":0.9},{"index":0,"relevance_score":0.5},{"index":1,"relevance_score":0.1}]}`,
		`{"results":[{"index":2,"score":0.9},{"index":0,"score":0.5},{"index":1,"score":0.1}]}`, // thiếu relevance_score: không thành 0 im lặng
	} {
		reply = bad
		if _, err := r.Rerank(context.Background(), "q", []string{"a", "b", "c"}); contracts.FaultOf(err) != contracts.ThirdParty(ProtocolRerank, contracts.KindBadResponse) {
			t.Errorf("%s: muốn bad_response, được %v", bad, err)
		}
	}
}

func TestServiceConfig(t *testing.T) {
	t.Setenv("EAIS_EMBED_PROVIDER", ProtocolEmbeddings)
	t.Setenv("EAIS_EMBED_MODEL", "m")
	t.Setenv("EAIS_EMBED_API_KEY", "k")
	t.Setenv("EAIS_EMBED_BASE_URL", "https://embed.example/v1")
	t.Setenv("EAIS_EMBED_DIM", "768")
	if _, err := NewEmbedder(ServiceFromEnv("EMBED")); err != nil {
		t.Fatalf("cấu hình đủ: %v", err)
	}
	ok := ServiceConfig{Provider: ProtocolEmbeddings, Model: "m", APIKey: "k", Dim: 3, BaseURL: "https://embed.example/v1"}
	for name, mut := range map[string]func(*ServiceConfig){
		"giao thức lạ":     func(c *ServiceConfig) { c.Provider = "khac" },
		"thiếu khoá":       func(c *ServiceConfig) { c.APIKey = "" },
		"thiếu model":      func(c *ServiceConfig) { c.Model = "" },
		"thiếu endpoint":   func(c *ServiceConfig) { c.BaseURL = "" },
		"thiếu số chiều":   func(c *ServiceConfig) { c.Dim = 0 },
		"http ngoài máy":   func(c *ServiceConfig) { c.BaseURL = "http://embed.example/v1" },
		"thử lại viết sai": func(c *ServiceConfig) { c.MaxRetries = -1 },
		"cỡ lô viết sai":   func(c *ServiceConfig) { c.Batch = -1 },
	} {
		c := ok
		mut(&c)
		if _, err := NewEmbedder(c); contracts.FaultOf(err) != contracts.FaultCode {
			t.Errorf("%s: muốn lỗi cấu hình, được %v", name, err)
		}
	}
	t.Setenv("EAIS_EMBED_DIM", "nhiều")
	if _, err := NewEmbedder(ServiceFromEnv("EMBED")); err == nil {
		t.Error("EAIS_EMBED_DIM viết sai phải là lỗi cấu hình")
	}
	if _, err := NewReranker(ServiceConfig{Provider: ProtocolRerank, Model: "m", BaseURL: "https://rr.example/v1"}); contracts.FaultOf(err) != contracts.FaultCode {
		t.Errorf("reranker thiếu khoá: %v", err)
	}
}

// Kiểu hẹp (D-RAG-09, như Answerer — soát KO-5S P1-1): điểm cuối / khoá / model của vai không gán lại được sau khi dựng.
func TestEmbedderRerankerKieuHep(t *testing.T) {
	for _, ty := range []reflect.Type{reflect.TypeOf(Embedder{}), reflect.TypeOf(Reranker{})} {
		if ty.NumField() != 1 || ty.Field(0).IsExported() {
			t.Errorf("%s phải chỉ có một trường không xuất, được %d trường", ty.Name(), ty.NumField())
		}
	}
}

// FieldNames: nhà cung cấp cùng giao thức nhưng khác tên trường (vd output_dimension / input_type / top_k) — thân gửi đi mang tên mới, KHÔNG
// mang tên cũ (nơi nhận từ chối trường lạ); điểm xếp lại trả ở "data" cũng đọc được như "results". Cặp viết sai là lỗi cấu hình lúc dựng.
func TestDoiTenTruongGuiDi(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = map[string]any{}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		if r.URL.Path == "/v1/rerank" {
			_, _ = io.WriteString(w, `{"object":"list","data":[{"relevance_score":0.9,"index":1},{"relevance_score":0.2,"index":0}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"index":0,"embedding":[0.1,0.2]}]}`)
	}))
	defer srv.Close()
	e, err := NewEmbedder(ServiceConfig{Provider: ProtocolEmbeddings, BaseURL: srv.URL + "/v1", APIKey: "k", Model: "m", Dim: 2, QueryTask: "query",
		FieldNames: "dimensions:output_dimension, task: input_type"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Embed(context.Background(), []string{"a"}, true); err != nil {
		t.Fatal(err)
	}
	if _, cu := got["dimensions"]; cu || got["output_dimension"] != float64(2) || got["input_type"] != "query" || got["task"] != nil {
		t.Errorf("thân nhúng phải đổi tên trường: %v", got)
	}
	r, err := NewReranker(ServiceConfig{Provider: ProtocolRerank, BaseURL: srv.URL + "/v1", APIKey: "k", Model: "m", FieldNames: "top_n:top_k"})
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Rerank(context.Background(), "q", []string{"a", "b"})
	if err != nil || fmt.Sprint(s) != "[0.2 0.9]" {
		t.Errorf("điểm ở \"data\" theo thứ tự đoạn: %v %v", s, err)
	}
	if _, cu := got["top_n"]; cu || got["top_k"] != float64(2) {
		t.Errorf("thân xếp lại phải đổi top_n → top_k: %v", got)
	}
	for _, bad := range []string{"dimensions", "dimensions:", "dimension:x", "top_n:top_k", "dimensions:a,task:a", "dimensions:a,dimensions:b",
		"task:input", "task:model", "dimensions:task", "task:input type"} { // trùng trường của thân = ghi đè im lặng
		if _, err := NewEmbedder(ServiceConfig{Provider: ProtocolEmbeddings, BaseURL: "https://e.example/v1", APIKey: "k", Model: "m", Dim: 2, FieldNames: bad}); contracts.FaultOf(err) != contracts.FaultCode {
			t.Errorf("FIELD_NAMES %q của nhúng: muốn lỗi cấu hình, được %v", bad, err)
		}
	}
	for _, bad := range []string{"task:x", "top_n:query", "top_n:documents"} {
		if _, err := NewReranker(ServiceConfig{Provider: ProtocolRerank, BaseURL: "https://r.example/v1", APIKey: "k", Model: "m", FieldNames: bad}); contracts.FaultOf(err) != contracts.FaultCode {
			t.Errorf("FIELD_NAMES %q của xếp lại: muốn lỗi cấu hình, được %v", bad, err)
		}
	}
	// dây nối biến môi trường: EAIS_EMBED_FIELD_NAMES phải tới được constructor (bỏ đọc biến thì cặp sai lọt qua)
	t.Setenv("EAIS_EMBED_PROVIDER", ProtocolEmbeddings)
	t.Setenv("EAIS_EMBED_MODEL", "m")
	t.Setenv("EAIS_EMBED_API_KEY", "k")
	t.Setenv("EAIS_EMBED_BASE_URL", "https://embed.example/v1")
	t.Setenv("EAIS_EMBED_DIM", "2")
	t.Setenv("EAIS_EMBED_FIELD_NAMES", "x")
	if _, err := NewEmbedder(ServiceFromEnv("EMBED")); contracts.FaultOf(err) != contracts.FaultCode {
		t.Errorf("EAIS_EMBED_FIELD_NAMES sai phải là lỗi cấu hình, được %v", err)
	}
}

// Nhiều khoá (API_KEY "k1, k2,k3"): mỗi yêu cầu dùng khoá kế tiếp, vòng lại từ đầu; khoá rỗng là lỗi cấu hình. Một khoá: như cũ.
func TestNhieuKhoaLuanPhien(t *testing.T) {
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if r.URL.Path == "/v1/rerank" {
			_, _ = io.WriteString(w, `{"results":[{"index":0,"relevance_score":0.5}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"index":0,"embedding":[0.1,0.2]}]}`)
	}))
	defer srv.Close()
	e, err := NewEmbedder(ServiceConfig{Provider: ProtocolEmbeddings, BaseURL: srv.URL + "/v1", APIKey: "k1, k2,k3", Model: "m", Dim: 2, Batch: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Embed(context.Background(), []string{"a", "b", "c", "d"}, false); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(auth) != "[k1 k2 k3 k1]" {
		t.Errorf("nhúng 4 lô phải luân phiên k1 k2 k3 k1, được %v", auth)
	}
	auth = nil
	r, err := NewReranker(ServiceConfig{Provider: ProtocolRerank, BaseURL: srv.URL + "/v1", APIKey: "r1,r2", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := r.Rerank(context.Background(), "q", []string{"a"}); err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprint(auth) != "[r1 r2 r1]" {
		t.Errorf("xếp lại 3 lần phải luân phiên r1 r2 r1, được %v", auth)
	}
	for _, bad := range []string{"k1,,k2", "k1,", ",k1", " , "} {
		if _, err := NewEmbedder(ServiceConfig{Provider: ProtocolEmbeddings, BaseURL: "https://e.example/v1", APIKey: bad, Model: "m", Dim: 2}); contracts.FaultOf(err) != contracts.FaultCode {
			t.Errorf("API_KEY %q: muốn lỗi cấu hình, được %v", bad, err)
		} else if strings.Contains(err.Error(), "k1") {
			t.Errorf("lỗi cấu hình không được lộ khoá: %v", err)
		}
	}
}
