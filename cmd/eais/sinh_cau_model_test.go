package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

// mayModelGia là máy chủ giao thức chat giả của vai ANSWER. Chế độ "ok": trả lời bằng đoạn bằng chứng ĐẦU TIÊN trong thẻ (tiền tố "MÔ HÌNH:"),
// kèm id của nó và usage 11 / 7 token. Lỗi: "500", "400", "rong" (không lựa chọn nào), "het-gio" (treo tới khi bên gọi huỷ). Sai khuôn (API trả
// 200, có usage): "van-xuoi" (không phải JSON), "thieu-answer", "id-rong" (answer có chữ, evidence_ids rỗng), "cat" (finish_reason length — client
// coi là lỗi bad_response). "tu-choi": answer rỗng — từ chối ĐÚNG khuôn. Đếm yêu cầu, giữ phần người dùng của yêu cầu cuối.
type mayModelGia struct {
	srv         *httptest.Server
	n           atomic.Int32
	cheDo, user atomic.Value
}

var theBangChung = regexp.MustCompile(`<bang_chung id="([^"]+)"[^>]*>\n([\s\S]*?)\n</bang_chung>`)

func newMayModelGia(t *testing.T) *mayModelGia {
	t.Helper()
	m := &mayModelGia{}
	m.cheDo.Store("ok")
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.n.Add(1)
		var in struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if len(in.Messages) == 2 {
			m.user.Store(in.Messages[1].Content)
		}
		switch m.cheDo.Load() {
		case "500":
			w.WriteHeader(http.StatusInternalServerError)
			return
		case "400":
			w.WriteHeader(http.StatusBadRequest)
			return
		case "rong":
			_, _ = w.Write([]byte(`{"choices":[]}`))
			return
		case "het-gio":
			<-r.Context().Done()
			return
		}
		g := theBangChung.FindStringSubmatch(in.Messages[1].Content)
		if g == nil {
			g = []string{"", "", ""}
		}
		ans := map[string]any{"answer": "MÔ HÌNH: " + g[2], "evidence_ids": []string{g[1]}}
		switch m.cheDo.Load() {
		case "thieu-answer":
			ans = map[string]any{"evidence_ids": []string{g[1]}}
		case "id-rong":
			ans["evidence_ids"] = []string{}
		case "tu-choi":
			ans = map[string]any{"answer": "", "evidence_ids": []string{}}
		}
		b, _ := json.Marshal(ans)
		if m.cheDo.Load() == "van-xuoi" {
			b = []byte("MÔ HÌNH: " + g[2])
		}
		finish := "stop"
		if m.cheDo.Load() == "cat" {
			finish = "length"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(b)}, "finish_reason": finish}},
			"usage": map[string]int{"prompt_tokens": 11, "completion_tokens": 7}})
	}))
	t.Cleanup(m.srv.Close)
	return m
}

// datBienAnswer đặt đủ biến vai ANSWER trỏ về máy giả (không thử lại: mỗi lượt đúng một yêu cầu).
func datBienAnswer(t *testing.T, base string) {
	t.Setenv("EAIS_ANSWER_PROVIDER", models.ProtocolChat)
	t.Setenv("EAIS_ANSWER_BASE_URL", base)
	t.Setenv("EAIS_ANSWER_MODEL", "m-gia")
	t.Setenv("EAIS_ANSWER_API_KEY", "k")
	t.Setenv("EAIS_ANSWER_MAX_RETRIES", "0")
}

// nhanMau / nhanMauModel: đầu mẫu câu tri thức của pack construction (knowledge_answer, nói "trích") và của mẫu _model mà s8Env thêm khi bật model.
const (
	nhanMau      = "Trích văn bản quy trình"
	nhanMauModel = "Diễn đạt lại từ văn bản quy trình"
)

// s8Env dựng app trên pack construction (khi bat: bật answer_model + thêm mẫu knowledge_answer_model mà pack bật model phải có) + kho bộ nhớ đã
// nạp, và server HTTP với hai token: director (hỏi số liệu) và kỹ sư PRJ-A (hỏi tài liệu). Trả cả lỗi newApp để test cấu hình hỏng.
func s8Env(t *testing.T, bat bool) (*env, error) {
	t.Helper()
	tn := uniqTenant("s8")
	packDir, dataRoot := tenantFixtures(t, tn)
	if bat {
		batAnswerModel(t, packDir)
	}
	logs := &syncBuffer{}
	log := slog.New(slog.NewTextHandler(logs, nil))
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest, Answer: true}, newMemStore(), log)
	if err != nil {
		return nil, err
	}
	if _, err := a.ingest(context.Background()); err != nil {
		t.Fatalf("nạp: %v", err)
	}
	pr := func(id, role, scope string) contracts.Principal {
		p := contracts.Principal{ID: id, TenantID: contracts.TenantID(tn), Kind: contracts.PrincipalUser, Roles: []string{role}}
		if scope != "" {
			p.Attributes = map[string]string{"entity_scope": scope}
		}
		return p
	}
	srv := newServer(a, map[string]contracts.Principal{tokDirector: pr("u-director", "director", ""), tokEng: pr("u-eng-a", "site_engineer", "PRJ-A")}, log)
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)
	return &env{t: t, app: a, srv: srv, ts: ts, logs: logs}, nil
}

// batAnswerModel bật answer_model ở pack chép packDir và thêm mẫu knowledge_answer_model mà pack bật model phải có.
func batAnswerModel(t *testing.T, packDir string) {
	t.Helper()
	for name, line := range map[string]string{"pack.yaml": "answer_model: true\n",
		"templates.yaml": "  knowledge_answer_model: \" " + nhanMauModel + " ({title}): {procedure}\"\n"} {
		p := filepath.Join(packDir, name)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, append(b, line...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// hoiS8 hỏi một câu, đòi HTTP 200, trả câu trả lời và usage của lượt (đọc lại qua GET /v1/trace).
func hoiS8(t *testing.T, e *env, tok, q string) (contracts.AskResponse, usageJSON, string) {
	t.Helper()
	r := e.ask(tok, q)
	if r.status != http.StatusOK {
		t.Fatalf("%q: HTTP %d %s", q, r.status, r.body)
	}
	resp := decodeAs[contracts.AskResponse](t, r)
	tr := e.getTrace(tok, resp.TraceID)
	if len(tr.Usage) != 1 {
		t.Fatalf("%q: muốn đúng một bản ghi usage, được %+v", q, tr.Usage)
	}
	b, _ := json.Marshal(tr.Record)
	return resp, tr.Usage[0], string(b)
}

// D-RAG-08: model sinh câu S8 CHỈ khi pack bật answer_model VÀ biến vai ANSWER đặt; route số liệu vẫn 0 lời gọi model; lời gọi và token tính vào
// usage của lượt; bằng chứng đi trong thẻ (dữ liệu, không phải lệnh); câu trả lời mang trích dẫn và ra bằng mẫu <mẫu>_model (không nhãn "trích").
func TestSinhCauModelBatTheoPack(t *testing.T) {
	m := newMayModelGia(t)
	datBienAnswer(t, m.srv.URL)
	extractive := func(name string, e *env) {
		t.Helper()
		if _, ok := e.app.model.inner.(*models.Extractive); !ok || e.app.model.name != "extractive" {
			t.Fatalf("%s: S8 phải là extractive, được %T %q", name, e.app.model.inner, e.app.model.name)
		}
		if _, u, _ := hoiS8(t, e, tokEng, qRAG); m.n.Load() != 0 || u.Model != "extractive" || u.Calls != 1 {
			t.Errorf("%s: muốn 0 yêu cầu tới model, usage extractive 1 lời gọi; được %d yêu cầu, %+v", name, m.n.Load(), u)
		}
	}
	e, err := s8Env(t, false) // pack tham chiếu construction: biến đặt đủ mà pack không bật
	if err != nil {
		t.Fatal(err)
	}
	extractive("pack không bật", e)
	t.Setenv("EAIS_ANSWER_PROVIDER", "")
	if e, err = s8Env(t, true); err != nil {
		t.Fatal(err)
	}
	extractive("pack bật, biến trống", e)

	datBienAnswer(t, m.srv.URL)
	if e, err = s8Env(t, true); err != nil {
		t.Fatal(err)
	}
	if r, u, _ := hoiS8(t, e, tokDirector, qSQL); r.Route == contracts.RouteRAG || !strings.Contains(r.Answer, "3.850") || m.n.Load() != 0 || u.Calls != 0 {
		t.Errorf("route số liệu: muốn 3.850, 0 yêu cầu tới model, usage 0 lời gọi; được %s %q, %d yêu cầu, %+v", r.Route, r.Answer, m.n.Load(), u)
	}
	r, u, vet := hoiS8(t, e, tokEng, qRAG)
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "MÔ HÌNH:") || !strings.Contains(r.Answer, "24 giờ") || len(r.Citations) == 0 {
		t.Errorf("route tri thức: muốn câu model viết (qua S9) kèm trích dẫn, được %s %q %+v", r.Outcome, r.Answer, r.Citations)
	}
	if !strings.Contains(r.Answer, nhanMauModel) || strings.Contains(r.Answer, nhanMau) {
		t.Errorf("câu model viết phải ra bằng mẫu _model, không mang nhãn trích: %q", r.Answer)
	}
	if m.n.Load() != 1 || u.Model != "m-gia" || u.Calls != 1 || u.InputTokens != 11 || u.OutputTokens != 7 {
		t.Errorf("muốn 1 yêu cầu tới model, usage m-gia 1 lời gọi 11 / 7 token; được %d yêu cầu, %+v", m.n.Load(), u)
	}
	if user, _ := m.user.Load().(string); !strings.Contains(user, `<bang_chung id="`) || !strings.Contains(vet, "do model m-gia diễn đạt") {
		t.Errorf("bằng chứng phải đi trong thẻ và vết S8 nêu model: %q", user)
	}

	t.Setenv("EAIS_ANSWER_PROVIDER", "giao-thuc-la")
	if _, err := s8Env(t, true); err == nil || !strings.Contains(err.Error(), "EAIS_ANSWER") {
		t.Errorf("pack bật + giao thức lạ: newApp phải lỗi cấu hình nêu EAIS_ANSWER_*, được %v", err)
	}
}

// Model lỗi (5xx, 4xx, phản hồi rỗng, hết giờ) hay trả bản nháp SAI KHUÔN (văn xuôi, thiếu answer, evidence_ids rỗng — soát KO-5S P1-2): lượt đó
// trả ĐÚNG câu trích nguyên văn, bằng mẫu thường, như pack không bật — không hỏng lượt. Lời gọi vẫn tính vào usage (API trả 200 có usage: cả token
// đã tiêu, kể cả phản hồi bị cắt — P2-F); vết S8 ghi "dự phòng" kèm lý do (P2-5); 4xx là lỗi cấu hình ⇒ log ERROR; log không chứa chữ model viết (P2-B).
func TestSinhCauModelLoiThiTrich(t *testing.T) {
	m := newMayModelGia(t)
	datBienAnswer(t, m.srv.URL)
	goc, err := s8Env(t, false)
	if err != nil {
		t.Fatal(err)
	}
	want, _, _ := hoiS8(t, goc, tokEng, qRAG)
	if want.Outcome != contracts.OutcomeResolved || len(want.Citations) == 0 {
		t.Fatalf("mốc extractive: %s %q", want.Outcome, want.Answer)
	}
	for cheDo, lyDo := range map[string]string{"500": "model lỗi third_party:", "400": "model lỗi code", "rong": "model lỗi third_party:",
		"het-gio": "model lỗi third_party:", "van-xuoi": "bản nháp sai khuôn CLAIM_UNBOUND", "thieu-answer": "bản nháp sai khuôn CLAIM_UNBOUND",
		"id-rong": "bản nháp sai khuôn CLAIM_UNBOUND", "cat": "model lỗi third_party:"} {
		e, err := s8Env(t, true)
		if err != nil {
			t.Fatal(err)
		}
		f := e.app.model.inner.(answerFallback)
		f.budget = 300 * time.Millisecond // hết giờ trong test: không chờ trần thật
		e.app.model.inner = f
		m.cheDo.Store(cheDo)
		before := m.n.Load()
		r, u, vet := hoiS8(t, e, tokEng, qRAG)
		if r.Outcome != want.Outcome || r.Answer != want.Answer || len(r.Citations) != len(want.Citations) ||
			!strings.Contains(r.Answer, nhanMau) || strings.Contains(r.Answer, nhanMauModel) {
			t.Errorf("%s: muốn đúng câu trích của extractive bằng mẫu thường %s %q, được %s %q", cheDo, want.Outcome, want.Answer, r.Outcome, r.Answer)
		}
		coToken := strings.HasPrefix(lyDo, "bản nháp") || cheDo == "cat" // API trả 200 kèm usage
		if m.n.Load()-before != 1 || u.Model != "m-gia" || u.Calls != 1 || coToken != (u.InputTokens == 11) {
			t.Errorf("%s: muốn 1 yêu cầu tới model, 1 lời gọi trong usage (API trả 200: kèm 11 token vào); được %d, %+v", cheDo, m.n.Load()-before, u)
		}
		if !strings.Contains(vet, "do model extractive (dự phòng — "+lyDo) {
			t.Errorf("%s: vết S8 phải ghi dự phòng kèm lý do %q", cheDo, lyDo)
		}
		if l := e.serverLog(); strings.Contains(l, "MÔ HÌNH") || !strings.Contains(l, "lượt này trích nguyên văn") || (cheDo == "400") != strings.Contains(l, "level=ERROR msg=\"model sinh câu bị từ chối: lỗi CẤU HÌNH") {
			t.Errorf("%s: log phải ghi dự phòng, không chứa chữ model viết; riêng 4xx là ERROR cấu hình", cheDo)
		}
	}
}

// Từ chối ĐÚNG khuôn (answer rỗng) là câu trả lời của model, không phải lỗi: "không có" như khi không đoạn nào khớp, KHÔNG quay về trích nguyên văn
// (soát KO-5S P2-3).
func TestSinhCauModelTuChoiGiuNguyen(t *testing.T) {
	m := newMayModelGia(t)
	datBienAnswer(t, m.srv.URL)
	e, err := s8Env(t, true)
	if err != nil {
		t.Fatal(err)
	}
	m.cheDo.Store("tu-choi")
	r, u, vet := hoiS8(t, e, tokEng, qRAG)
	if r.Outcome != contracts.OutcomeInsufficientEvidence || len(r.Citations) != 0 || strings.Contains(r.Answer, "24 giờ") || m.n.Load() != 1 || u.Calls != 1 ||
		strings.Contains(vet, "dự phòng") {
		t.Errorf("từ chối: muốn INSUFFICIENT_EVIDENCE, không trích, không dự phòng, 1 lời gọi; được %s %q, %d yêu cầu, %+v", r.Outcome, r.Answer, m.n.Load(), u)
	}
}

// HYBRID KHÔNG gọi model (soát KO-5S vòng 2 — đổi thiết kế sau hai vòng rò vế số liệu): phần số liệu giữ nguyên, phần tài liệu trích nguyên văn bằng
// mẫu thường — câu giao y hệt khi pack không bật; 0 yêu cầu tới model, 0 lời gọi trong usage. Câu một vế nối bằng "và" (không tách được vế tri thức)
// là ca từng đưa vế số liệu ra model.
func TestSinhCauModelHybridKhongGoiModel(t *testing.T) {
	const hoi = "Hôm qua máy 03 được cấp bao nhiêu dầu và quy trình đối soát khi lệch là gì?"
	m := newMayModelGia(t)
	datBienAnswer(t, m.srv.URL)
	goc, err := s8Env(t, false)
	if err != nil {
		t.Fatal(err)
	}
	want, _, _ := hoiS8(t, goc, tokDirector, hoi)
	e, err := s8Env(t, true)
	if err != nil {
		t.Fatal(err)
	}
	r, u, _ := hoiS8(t, e, tokDirector, hoi)
	if want.Route != contracts.RouteHybrid || !strings.Contains(want.Answer, "3.850") || !strings.Contains(want.Answer, nhanMau) {
		t.Fatalf("mốc (pack không bật): muốn HYBRID có 3.850 và phần quy trình trích; được %s %q", want.Route, want.Answer)
	}
	if r.Route != want.Route || r.Outcome != want.Outcome || r.Answer != want.Answer || m.n.Load() != 0 || u.Calls != 0 {
		t.Errorf("pack bật model: HYBRID phải y hệt khi không bật, 0 yêu cầu tới model, usage 0 lời gọi; được %s %q, %d yêu cầu, %+v", r.Route, r.Answer, m.n.Load(), u)
	}
}

// Câu hỏi mang chuỗi giống bí mật (khoá API, mật khẩu…) không gửi ra model — như lớp viết lại (D-RAG-06, hoi_thoai.go): lượt đó trích nguyên văn bằng
// mẫu thường, 0 yêu cầu tới model, usage 0 lời gọi, vết S8 ghi lý do (soát KO-5S, P2-3).
func TestSinhCauModelBiMatKhongGui(t *testing.T) {
	const hoi = qRAG + " api_key=Abcd1234xyz9876qwe"
	if traces.Sanitize(hoi) == hoi {
		t.Fatal("tiền đề: bộ che phải nhận chuỗi này là bí mật")
	}
	m := newMayModelGia(t)
	datBienAnswer(t, m.srv.URL)
	e, err := s8Env(t, true)
	if err != nil {
		t.Fatal(err)
	}
	r, u, vet := hoiS8(t, e, tokEng, hoi)
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "24 giờ") || !strings.Contains(r.Answer, nhanMau) || strings.Contains(r.Answer, nhanMauModel) {
		t.Errorf("câu mang bí mật: muốn câu trích nguyên văn bằng mẫu thường, được %s %q", r.Outcome, r.Answer)
	}
	if m.n.Load() != 0 || u.Calls != 0 || !strings.Contains(vet, "dự phòng — câu có chuỗi giống bí mật, không gửi ra ngoài") {
		t.Errorf("câu mang bí mật: muốn 0 yêu cầu tới model, usage 0 lời gọi, vết ghi lý do; được %d yêu cầu, %+v", m.n.Load(), u)
	}
}

// Token bí mật đứng ngay sau một chữ toàn chiều rộng (soát KO-5T P2-1): ở câu người gõ có ranh giới từ nên bộ làm sạch nhận ra, còn ở in.Raw — chữ đã gấp
// về ASCII dính liền — thì không. Phép kiểm phải xét cả câu gốc như lớp viết lại: 0 yêu cầu tới model, câu trích nguyên văn.
func TestSinhCauModelBiMatSauChuToanKho(t *testing.T) {
	const hoi = qRAG + " \uFF58sk-AAAAAAAAAAAAAAAAAAAA"
	if traces.Sanitize(hoi) == hoi {
		t.Fatal("tiền đề: bộ che phải nhận câu gốc là có bí mật")
	}
	m := newMayModelGia(t)
	datBienAnswer(t, m.srv.URL)
	e, err := s8Env(t, true)
	if err != nil {
		t.Fatal(err)
	}
	r, u, vet := hoiS8(t, e, tokEng, hoi)
	if m.n.Load() != 0 || u.Calls != 0 || !strings.Contains(r.Answer, nhanMau) || !strings.Contains(vet, "dự phòng — câu có chuỗi giống bí mật, không gửi ra ngoài") {
		t.Errorf("token sau chữ toàn chiều rộng: muốn 0 yêu cầu tới model, câu trích, vết ghi lý do; được %d yêu cầu, %+v, %s %q", m.n.Load(), u, r.Outcome, r.Answer)
	}
}

// Lưới thứ hai: Request đến không mang cờ Secret (bên gọi khác pipeline) mà Question có chuỗi bộ làm sạch nhận ra thì answerFallback vẫn không gửi.
func TestSinhCauModelBiMatLuoiThuHai(t *testing.T) {
	var n atomic.Int32
	dem := gatewayFunc(func(context.Context, models.Request) (contracts.Draft, error) {
		n.Add(1)
		return contracts.Draft{}, nil
	})
	f := answerFallback{model: dem, budget: answerBudget, log: slog.New(slog.DiscardHandler)}
	d, err := f.Generate(context.Background(), models.Request{Question: "Hỏi api_key=Abcd1234xyz9876qwe", Evidence: []contracts.Evidence{{ID: "D#1", Text: "đoạn"}}})
	if err != nil || n.Load() != 0 || !d.Verbatim || !strings.Contains(d.Model, "chuỗi giống bí mật") {
		t.Errorf("Question mang bí mật, cờ Secret tắt: muốn không gọi model, trích dự phòng; được %d lời gọi, %+v %v", n.Load(), d, err)
	}
}

// Trần mỗi lời gọi theo hạn còn lại của lượt (soát KO-5S P2-4, P2-F, P2-G): hạn còn ít hơn answerReserve thì KHÔNG gọi model — dự phòng ngay — và
// usage của lượt không tính lời gọi nào (qua đúng meteredModel của app).
func TestSinhCauModelTheoHanLuot(t *testing.T) {
	var n atomic.Int32
	treo := gatewayFunc(func(ctx context.Context, _ models.Request) (contracts.Draft, error) {
		n.Add(1)
		<-ctx.Done()
		return contracts.Draft{}, contracts.Label(contracts.ThirdParty(models.ProtocolChat, contracts.KindTimeout), ctx.Err())
	})
	mm := &meteredModel{inner: answerFallback{model: treo, budget: answerBudget, log: slog.New(slog.DiscardHandler)}, name: "m"}
	acc := &usageAcc{}
	ctx, cancel := context.WithTimeout(context.WithValue(context.Background(), usageKey{}, acc), answerReserve-time.Second)
	defer cancel()
	t0 := time.Now()
	d, err := mm.Generate(ctx, models.Request{Question: "q", Evidence: []contracts.Evidence{{ID: "D#1", Text: "đoạn"}}})
	took := time.Since(t0)
	if err != nil || !d.Verbatim || d.Text != "đoạn" || !strings.Contains(d.Model, "dự phòng — hạn lượt") || took > 1500*time.Millisecond {
		t.Errorf("hạn lượt còn < answerReserve: muốn trích dự phòng ngay; được %+v %v sau %s", d, err, took)
	}
	if n.Load() != 0 || acc.record("t", "m").Calls != 0 {
		t.Errorf("không gọi model thì không tính lời gọi: model được gọi %d lần, usage %+v", n.Load(), acc.record("t", "m"))
	}
}

type gatewayFunc func(context.Context, models.Request) (contracts.Draft, error)

func (g gatewayFunc) Generate(ctx context.Context, req models.Request) (contracts.Draft, error) {
	return g(ctx, req)
}

// Lệnh không hỏi (ingest, soát KO-5S P2-7): không dựng model sinh câu, không nói gì về nó, và cấu hình EAIS_ANSWER_* hỏng không chặn được nạp.
func TestSinhCauModelIngestKhongDung(t *testing.T) {
	t.Setenv("EAIS_ANSWER_PROVIDER", "giao-thuc-la")
	packDir, dataRoot := tenantFixtures(t, uniqTenant("s8i"))
	batAnswerModel(t, packDir)
	logs := &syncBuffer{}
	a, err := newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.NewTextHandler(logs, nil)))
	if err != nil {
		t.Fatalf("ingest: cấu hình ANSWER hỏng không được chặn nạp: %v", err)
	}
	if _, ok := a.model.inner.(*models.Extractive); !ok || strings.Contains(logs.String(), "model sinh câu") {
		t.Errorf("ingest không dựng model, không log về nó: %T %q", a.model.inner, logs.String())
	}
}
