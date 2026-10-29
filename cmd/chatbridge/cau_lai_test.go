package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"golang.org/x/text/unicode/norm"
)

// Cầu lai (KO-9, EAIS_FALLBACK_LLM): phòng EAIS hỏi tiếp model khi EAIS trả lời "không có tài liệu / ngoài phạm vi".

const khongCo = "Chưa có tài liệu nào trong kho trả lời được câu này."

// eaisWith là EAIS giả trả answer, outcome, route và verdict.pass (như contracts.AskResponse).
func eaisWith(answer, outcome, route string, pass bool) func(int, http.ResponseWriter, *http.Request) {
	return func(n int, w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"answer": answer, "trace_id": fmt.Sprintf("tr-%d", n), "outcome": outcome, "route": route,
			"verdict": map[string]any{"pass": pass}})
	}
}

// cauLai dựng cầu MODE=llm, EAIS_ROOMS=2 với EAIS giả ea và model giả model; env đè thêm (vd. EAIS_FALLBACK_LLM).
func cauLai(t *testing.T, ea, model func(int, http.ResponseWriter, *http.Request), env map[string]string) (*tenv, *recorder) {
	t.Helper()
	r := newRecorder(t, ea)
	vars := map[string]string{"EAIS_ROOMS": "2", "EAIS_URL": r.srv.URL}
	for k, v := range env {
		vars[k] = v
	}
	return newEnv(t, model, statuses(), vars), r
}

// hoi gửi một câu vào phòng room, chờ xong, trả mọi callback mới (0 hoặc 1).
func (e *tenv) hoi(room, reqID, q string) []callbackBody {
	e.t.Helper()
	before := e.chat.hits()
	if c := e.post(e.body(map[string]any{"conversation_id": room, "request_id": reqID, "question": q})); c != http.StatusAccepted {
		e.t.Fatalf("phòng %s: webhook %d", room, c)
	}
	e.b.wg.Wait()
	var out []callbackBody
	for i := before; i < e.chat.hits(); i++ {
		out = append(out, e.callbackN(i))
	}
	return out
}

// Bảng chân trị: mọi kết cục EAIS × cờ (vắng / 0 / 1), cộng các điều kiện chặn khi cờ bật (S9 không thông qua, route số liệu / lạ / vắng, câu
// EAIS rỗng). fb = cờ bật thì có dự phòng không — ghi TAY từng dòng, không tính lại bằng luật của mã. Dự phòng: model đúng 1 lời gọi, callback là
// nhãn + câu model, một dòng log "dự phòng" kết quả model. Không dự phòng: model 0 lời gọi, callback đúng câu EAIS (rỗng thì không callback).
func TestCauLaiBangChanTri(t *testing.T) {
	rows := []struct {
		outcome, route string
		pass           bool
		answer         string
		fb             bool
	}{
		{"RESOLVED", "RAG", true, "đáp kho", false},
		{"CLARIFICATION_REQUIRED", "CLARIFICATION", true, "Chị hỏi mẫu nào?", false},
		{"PERMISSION_DENIED", "RAG", true, "Vai của bạn không được xem", false},
		{"SYSTEM_FAILURE", "RAG", false, "Hệ thống chưa kiểm được câu trả lời này nên chưa gửi.", false},
		{"SYSTEM_FAILURE", "RAG", true, "Hệ thống chưa kiểm được câu trả lời này nên chưa gửi.", false},
		{"SOURCE_CONFLICT", "RAG", true, "hai bản lệch nhau", false},
		{"HUMAN_REVIEW_REQUIRED", "SQL_QUERY", true, "cần người duyệt", false},
		{"", "RAG", true, khongCo, false},
		{"LẠ", "RAG", true, khongCo, false},
		{"OUT_OF_SCOPE", "REJECT", true, "Câu này nằm ngoài tài liệu đã nạp.", true},
		{"INSUFFICIENT_EVIDENCE", "RAG", true, khongCo, true},
		{"INSUFFICIENT_EVIDENCE", "RAG", false, khongCo, false},        // S9 chặn (SUBJECT_MISMATCH — câu bẫy B1–B3 của mock)
		{"OUT_OF_SCOPE", "REJECT", false, "Câu này nằm ngoài.", false}, // không thông qua là không thông qua, kết cục nào cũng vậy
		{"INSUFFICIENT_EVIDENCE", "SQL_QUERY", true, "Chưa có số liệu.", false},
		{"INSUFFICIENT_EVIDENCE", "CALCULATION", true, "Chưa có số liệu.", false},
		{"INSUFFICIENT_EVIDENCE", "HYBRID_RETRIEVAL", true, "Chưa có số liệu.", false},
		{"INSUFFICIENT_EVIDENCE", "", true, khongCo, false},
		{"INSUFFICIENT_EVIDENCE", "LẠ", true, khongCo, false},
		{"OUT_OF_SCOPE", "REJECT", true, "", false},
		{"INSUFFICIENT_EVIDENCE", "RAG", true, " \n ", false},
	}
	for _, flag := range []string{"", "0", "1"} {
		for _, r := range rows {
			t.Run(fmt.Sprintf("cờ=%q/%s/%s/pass=%v/answer=%q", flag, r.outcome, r.route, r.pass, r.answer), func(t *testing.T) {
				env := map[string]string{}
				if flag != "" {
					env["EAIS_FALLBACK_LLM"] = flag
				}
				e, ea := cauLai(t, eaisWith(r.answer, r.outcome, r.route, r.pass), chatOK("đáp chung"), env)
				cbs := e.hoi("2", "r-1", testQuestion)
				fb := flag == "1" && r.fb
				wantModel, want := 0, []string{strings.TrimSpace(r.answer)}
				if fb {
					wantModel, want = 1, []string{defaultFallbackLabel + "\nđáp chung"}
				}
				if ea.hits() != 1 || e.up.hits() != wantModel {
					t.Fatalf("EAIS %d lần, model %d lần; muốn 1 và %d", ea.hits(), e.up.hits(), wantModel)
				}
				switch {
				case strings.TrimSpace(r.answer) == "":
					if len(cbs) != 0 {
						t.Errorf("câu EAIS rỗng mà vẫn callback %q", cbs[0].Answers)
					}
				case len(cbs) != 1 || !slices.Equal(cbs[0].Answers, want):
					t.Errorf("callback %+v, muốn %q", cbs, want)
				}
				logs := e.logs.String()
				if n := strings.Count(logs, `msg="dự phòng"`); (flag != "1" && n != 0) || (fb && (n != 1 || !strings.Contains(logs, "eais_outcome="+r.outcome) ||
					!strings.Contains(logs, `"kết quả"="dùng model" `))) {
					t.Errorf("dòng log dự phòng sai (%d dòng):\n%s", n, logs)
				}
				for _, s := range []string{testQuestion, "đáp chung", khongCo} {
					if strings.Contains(logs, s) {
						t.Errorf("log lộ nội dung %q:\n%s", s, logs)
					}
				}
			})
		}
	}
}

// Cờ BẬT mà EAIS lỗi (500, 401, 400, treo tới hạn, 200 không phải JSON, câu rỗng — kể cả rỗng kèm OUT_OF_SCOPE): như khi cờ tắt
// (TestPhongEAISLoiKhongRoiVeModel) — câu bận, hoặc không gửi gì khi rỗng; model KHÔNG nhận lời gọi nào.
func TestCauLaiEAISLoiKhongGoiModel(t *testing.T) {
	for name, reply := range map[string]func(int, http.ResponseWriter, *http.Request){
		"500":                 statuses(500),
		"401":                 statuses(401),
		"400":                 statuses(400),
		"treo":                func(_ int, _ http.ResponseWriter, r *http.Request) { <-r.Context().Done() },
		"200 không phải JSON": func(_ int, w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>bận</html>")) },
		"rỗng":                eaisOK(""),
		"rỗng OUT_OF_SCOPE":   eaisWith("", "OUT_OF_SCOPE", "REJECT", true),
	} {
		e, ea := cauLai(t, reply, chatOK("đáp model"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
		e.b.reserve = 2 * time.Second // như TestPhongEAISLoiKhongRoiVeModel: ca treo bị huỷ 1 giây sau khi gửi, còn 2 giây cho callback
		e.post(e.body(map[string]any{"conversation_id": "2", "expires_at": time.Now().Add(3 * time.Second).Format(time.RFC3339Nano)}))
		e.b.wg.Wait()
		if ea.hits() != 1 || e.up.hits() != 0 {
			t.Errorf("%s: EAIS %d lần, model %d lần; muốn 1 và 0", name, ea.hits(), e.up.hits())
		}
		if strings.HasPrefix(name, "rỗng") {
			if e.chat.hits() != 0 {
				t.Errorf("%s: không có gì để gửi mà vẫn callback %d lần", name, e.chat.hits())
			}
		} else if e.chat.hits() != 1 || e.callbackN(0).text() != busyAnswer {
			t.Errorf("%s: callback %d lần, muốn đúng 1 câu bận:\n%s", name, e.chat.hits(), e.logs)
		}
	}
	// EAIS chết (cổng đóng, lỗi mạng ngay — còn nhiều thời gian trước hạn): vẫn câu bận, model 0 lời gọi
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dead := "http://" + ln.Addr().String()
	ln.Close()
	e := newEnv(t, chatOK("đáp model"), statuses(), map[string]string{"EAIS_ROOMS": "2", "EAIS_URL": dead, "EAIS_FALLBACK_LLM": "1"})
	if cbs := e.hoi("2", "r-1", testQuestion); e.up.hits() != 0 || len(cbs) != 1 || cbs[0].text() != busyAnswer {
		t.Errorf("EAIS chết: model %d lần, callback %+v; muốn 0 và câu bận", e.up.hits(), cbs)
	}
}

// Dự phòng mà model lỗi (5xx hết lượt thử, 4xx, không phải JSON) hoặc rỗng (chuỗi rỗng, chỉ khoảng trắng, chỉ ký tự markdown, không có lựa chọn nào): gửi ĐÚNG câu
// "không có" của EAIS — không câu bận, không nhãn; lịch sử llm ghi lượt đó với đúng câu EAIS đã giao (KO-16), không có câu model; dòng log nói model lỗi / rỗng.
func TestCauLaiModelLoiGuiCauEAIS(t *testing.T) {
	for name, tc := range map[string]struct {
		model func(int, http.ResponseWriter, *http.Request)
		log   string
	}{
		"500 ba lần":               {statuses(500, 500, 500), "model lỗi, giữ EAIS"},
		"400":                      {statuses(400), "model lỗi, giữ EAIS"},
		"không phải JSON":          {func(_ int, w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }, "model lỗi, giữ EAIS"},
		"rỗng":                     {chatOK(""), "model rỗng, giữ EAIS"},
		"chỉ khoảng trắng":         {chatOK(" \n\n "), "model rỗng, giữ EAIS"},
		"chỉ markdown":             {chatOK("**"), "model rỗng, giữ EAIS"},
		"markdown và khoảng trắng": {chatOK(" ** \n\n `` \n\n**"), "model rỗng, giữ EAIS"},
		"không có lựa chọn":        {func(_ int, w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"choices":[]}`)) }, "model rỗng, giữ EAIS"},
	} {
		e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), tc.model, map[string]string{"EAIS_FALLBACK_LLM": "1"})
		cbs := e.hoi("2", "r-1", testQuestion)
		if e.up.hits() == 0 || len(cbs) != 1 || !slices.Equal(cbs[0].Answers, []string{khongCo}) {
			t.Errorf("%s: model %d lần, callback %+v; muốn câu EAIS nguyên văn", name, e.up.hits(), cbs)
		}
		if h := e.b.ans.(*llmAnswerer).hist.get("2", time.Now()); len(h) != 2 || h[1].Content != khongCo {
			t.Errorf("%s: model không trả lời; lịch sử %+v, muốn đúng lượt câu EAIS đã giao", name, h)
		}
		if !strings.Contains(e.logs.String(), tc.log) || !strings.Contains(e.logs.String(), `"kết cục"=answered`) {
			t.Errorf("%s: log thiếu %q hoặc kết cục answered:\n%s", name, tc.log, e.logs)
		}
	}
}

// Nhãn ở dòng đầu của TIN ĐẦU, đúng một lần, dù câu model bị chia nhiều tin, gộp (quá maxAnswerParts đoạn), cắt theo trần byte, hay mở đầu bằng
// tiêu đề markdown; nhãn tự đặt (FALLBACK_LABEL) cũng vậy.
func TestCauLaiNhanOTinDau(t *testing.T) {
	many := make([]string, 12)
	for i := range many {
		many[i] = fmt.Sprintf("Đoạn %d có đủ một câu.", i+1)
	}
	for name, tc := range map[string]struct {
		answer, label string
		parts         int // số tin muốn (0 = không kiểm)
	}{
		"ba đoạn":       {"Ý một.\n\nÝ hai.\n\nÝ ba.", defaultFallbackLabel, 3},
		"mười hai đoạn": {strings.Join(many, "\n\n"), defaultFallbackLabel, maxAnswerParts},
		"quá trần byte": {strings.Repeat("ạ", maxAnswerBytes) + "\n\nĐoạn sau.", defaultFallbackLabel, 2},
		"tiêu đề":       {"# Nguyên nhân\n\nDo co ngót.\n\nCách kiểm: đo lại.", defaultFallbackLabel, 3},
		"nhãn tự đặt":   {"Ý một.\n\nÝ hai.", "Ngoài tài liệu:", 2},
		"một đoạn ngắn": {"Bốn.", defaultFallbackLabel, 1},
	} {
		env := map[string]string{"EAIS_FALLBACK_LLM": "1"}
		if tc.label != defaultFallbackLabel {
			env["FALLBACK_LABEL"] = tc.label
		}
		e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK(tc.answer), env)
		cbs := e.hoi("2", "r-1", testQuestion)
		if len(cbs) != 1 {
			t.Fatalf("%s: %d callback", name, len(cbs))
		}
		a := cbs[0].Answers
		if !strings.HasPrefix(a[0], tc.label+"\n") || strings.Count(strings.Join(a, "\n\n"), tc.label) != 1 || (tc.parts > 0 && len(a) != tc.parts) {
			t.Errorf("%s: %d tin, tin đầu %.80q; muốn %d tin, nhãn %q đúng một lần ở đầu tin đầu", name, len(a), a[0], tc.parts, tc.label)
		}
	}
}

// Lịch sử: nhánh dự phòng dùng lịch sử llm của chính phòng đó, có lượt dự phòng VÀ lượt EAIS đã giao (KO-16: trước đây lượt RESOLVED không vào —
// tên test giữ cho so_ten), câu model lưu không nhãn; lời dặn hệ thống = LLM_SYSTEM_PROMPT + FALLBACK_SYSTEM_PROMPT (mặc định) + ghi chú nhãn người nói / định dạng.
func TestCauLaiLichSuChiLuotDuPhong(t *testing.T) {
	ea := func(n int, w http.ResponseWriter, r *http.Request) {
		switch n {
		case 2:
			eaisWith("đáp kho có căn cứ", "RESOLVED", "RAG", true)(n, w, r)
		case 3:
			eaisWith("Câu này nằm ngoài tài liệu đã nạp.", "OUT_OF_SCOPE", "REJECT", true)(n, w, r)
		default:
			eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true)(n, w, r)
		}
	}
	model := func(n int, w http.ResponseWriter, r *http.Request) { chatOK(fmt.Sprintf("đáp chung %d", n))(n, w, r) }
	e, _ := cauLai(t, ea, model, map[string]string{"EAIS_FALLBACK_LLM": "1"})
	e.hoi("2", "r-1", "hỏi một")
	if cbs := e.hoi("2", "r-2", "hỏi hai"); len(cbs) != 1 || cbs[0].text() != "đáp kho có căn cứ" || e.up.hits() != 1 {
		t.Fatalf("lượt RESOLVED: callback %+v, model %d lần; muốn câu EAIS, model 1 lần (của lượt 1)", cbs, e.up.hits())
	}
	e.hoi("2", "r-3", "hỏi ba")
	if e.up.hits() != 2 {
		t.Fatalf("model %d lần, muốn 2", e.up.hits())
	}
	_, first := chatReq(t, e.up.bodyN(t, 0))
	wantSys := "sys " + defaultFallbackPrompt + " " + speakerNote + " " + formatNote
	if len(first) != 2 || first[0].Content != wantSys || first[1].Content != "[người 300] hỏi một" {
		t.Errorf("lời gửi model lượt 1: %+v", first)
	}
	_, third := chatReq(t, e.up.bodyN(t, 1))
	want := []chatMessage{{"system", wantSys}, {"user", "[người 300] hỏi một"}, {"assistant", "đáp chung 1"},
		{"user", "[người 300] hỏi hai"}, {"assistant", "đáp kho có căn cứ"}, {"user", "[người 300] hỏi ba"}}
	if !slices.Equal(third, want) {
		t.Errorf("lời gửi model lượt 3 = %+v\nmuốn %+v (có lượt RESOLVED, câu model không nhãn)", third, want)
	}
	if h := e.b.ans.(*llmAnswerer).hist.get("2", time.Now()); len(h) != 6 || h[5].Content != "đáp chung 2" {
		t.Errorf("lịch sử phòng 2 = %+v, muốn 2 lượt dự phòng và lượt RESOLVED giữa", h)
	}
}

// Cờ bật không đổi gì ở phòng ngoài EAIS_ROOMS: đi thẳng model với lời dặn của chế độ llm (không lời dặn dự phòng), không nhãn, EAIS 0 lời gọi.
func TestCauLaiPhongKhacKhongDoi(t *testing.T) {
	e, ea := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp model"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
	cbs := e.hoi("5", "r-5", "hỏi phòng 5")
	if ea.hits() != 0 || e.up.hits() != 1 || len(cbs) != 1 || !slices.Equal(cbs[0].Answers, []string{"đáp model"}) {
		t.Fatalf("phòng 5: EAIS %d, model %d, callback %+v", ea.hits(), e.up.hits(), cbs)
	}
	if _, msgs := chatReq(t, e.up.bodyN(t, 0)); msgs[0].Content != "sys "+speakerNote+" "+formatNote {
		t.Errorf("phòng 5 nhận lời dặn %q", msgs[0].Content)
	}
	if strings.Contains(e.logs.String(), "dự phòng") {
		t.Errorf("phòng 5 có dòng dự phòng:\n%s", e.logs)
	}
}

// EAIS_FALLBACK_LLM: vắng / 0 = tắt, 1 = bật; giá trị khác, hoặc 1 mà không có EAIS_ROOMS (kể cả MODE=eais), là lỗi khởi động. Lời dặn và nhãn
// có mặc định, đặt được qua env.
func TestCauHinhCauLai(t *testing.T) {
	load := func(vars map[string]string) (config, error) {
		return loadConfig(func(k string) string { return vars[strings.TrimPrefix(k, envPrefix)] })
	}
	vars := map[string]string{"KEY": "k", "CALLBACK_HOSTS": "a:1", "LLM_BASE_URL": "http://127.0.0.1:1", "LLM_MODEL": "m",
		"EAIS_ROOMS": "2", "EAIS_URL": "http://127.0.0.1:2", "EAIS_TOKEN": "t"}
	if c, err := load(vars); err != nil || c.EAISFallbackLLM || c.FallbackPrompt != defaultFallbackPrompt || c.FallbackLabel != defaultFallbackLabel {
		t.Errorf("vắng cờ: %v %v %q %q", err, c.EAISFallbackLLM, c.FallbackPrompt, c.FallbackLabel)
	}
	for v, on := range map[string]bool{"0": false, " 1 ": true} {
		vars["EAIS_FALLBACK_LLM"] = v
		if c, err := load(vars); err != nil || c.EAISFallbackLLM != on {
			t.Errorf("EAIS_FALLBACK_LLM=%q: %v %v", v, c.EAISFallbackLLM, err)
		}
	}
	for _, bad := range []string{"2", "yes", "true", "on", "01"} {
		vars["EAIS_FALLBACK_LLM"] = bad
		if _, err := load(vars); err == nil || !strings.Contains(err.Error(), "EAIS_FALLBACK_LLM") {
			t.Errorf("EAIS_FALLBACK_LLM=%q mà không lỗi: %v", bad, err)
		}
	}
	vars["EAIS_FALLBACK_LLM"], vars["FALLBACK_SYSTEM_PROMPT"], vars["FALLBACK_LABEL"] = "1", "dặn riêng", "Nhãn riêng:"
	if c, err := load(vars); err != nil || c.FallbackPrompt != "dặn riêng" || c.FallbackLabel != "Nhãn riêng:" {
		t.Errorf("lời dặn / nhãn tự đặt: %q %q %v", c.FallbackPrompt, c.FallbackLabel, err)
	}
	delete(vars, "EAIS_ROOMS")
	if _, err := load(vars); err == nil || !strings.Contains(err.Error(), "EAIS_FALLBACK_LLM=1 cần EAIS_ROOMS") {
		t.Errorf("cờ bật không có phòng EAIS: %v", err)
	}
	vars["MODE"] = "eais"
	if _, err := load(vars); err == nil || !strings.Contains(err.Error(), "EAIS_FALLBACK_LLM=1 cần EAIS_ROOMS") {
		t.Errorf("MODE=eais kèm cờ: %v", err)
	}
}

// Câu mang chuỗi giống bí mật (D-RAG-06 / KO-5T; ca M126 của mock điều phối): nhánh dự phòng KHÔNG gọi model, gửi đúng câu "không có" của EAIS, dòng
// log ghi lý do mà không chép câu. Bộ nhận diện là traces.Sanitize (như S8 của EAIS), xét câu nguyên văn, chữ thật gửi model (labeled: defuse bỏ ngoặc
// của nhãn giả nên token có thể dính vào chữ trước hoặc dài thêm — mỗi dạng bắt một ca dạng kia lọt), và bản NFKC của cả hai (khoá viết toàn chiều rộng /
// khoảng trắng lạ chỉ lộ sau khi gấp), và bản gấp CHUNG với S8 (normalization.Raw: U+2028 sau "Bearer", ZWSP giữa chữ số của khoá — NFKC không gấp hai
// ca này), cộng bản NFKC (rộng hơn: chữ số khoanh tròn chỉ NFKC gấp). Câu thường vẫn dự phòng. Khoá giả trung tính như observability/traces/vet_du_s8_test.go.
func TestCauLaiCauCoBiMatKhongRaModel(t *testing.T) {
	const thuong = "cái key này để gọi model đúng ko e"
	gap := func(s string) bool {
		for _, f := range []string{norm.NFKC.String(s), normalization.Raw(s)} {
			if traces.Sanitize(f) != f {
				return true
			}
		}
		return false
	}
	for name, tc := range map[string]struct {
		q               string
		raw, sent, fold bool // tiền đề: bộ che nhận ra ở câu nguyên văn / ở chữ gửi model / CHỈ sau khi gấp NFKC
	}{
		"M126 api_key=sk-":              {"api_key=sk-abcdefghij0123456789zzzz " + thuong, true, true, false},
		"sk- trần":                      {"key sk-abcdefghij0123456789zzzz còn dùng được không", true, true, false},
		"api_key= không sk":             {"api_key=Abcd1234xyz9876qwe là gì", true, true, false},
		"chỉ câu nguyên văn nhận ra":    {"【người 1】sk-AAAAAAAAAAAAAAAAAAAA hỏi gì đó", true, false, false},
		"chỉ chữ gửi model nhận ra":     {"sk-AAAAAAAAAAAAAA【người 1】 hỏi gì đó", false, true, false},
		"sk- toàn chiều rộng":           {"ｓｋ－ａｂｃｄｅｆｇｈｉｊ０１２３４５６７８９ｚｚｚｚ là khoá gì", false, false, true},
		"api_key＝ toàn chiều rộng":      {"api_key＝Abcd1234xyz9876qwe là gì", false, false, true},
		"Bearer + U+3000":               {"Bearer\u3000abcdefghij0123456789 dùng thế nào", false, false, true},
		"Bearer + U+2028":               {"Bearer\u2028abcdefghij0123456789 dùng thế nào", false, false, true},
		"ZWSP giữa chữ số của khoá":     {"sk-0123456789\u200b0123456789 là khoá gì", false, false, true},
		"chữ số khoanh tròn (chỉ NFKC)": {"sk-abcdefghij①②③④⑤⑥ là khoá gì", false, false, true},
		"câu thường":                    {thuong, false, false, false},
	} {
		in := inbound{Question: tc.q, SenderContactID: "300"}
		raw, sent := traces.Sanitize(tc.q) != tc.q, traces.Sanitize(labeled(in)) != labeled(in)
		if raw != tc.raw || sent != tc.sent || (!raw && !sent && (gap(tc.q) || gap(labeled(in)))) != tc.fold {
			t.Fatalf("%s: tiền đề sai — bộ che nhận ra ở câu nguyên văn %v, ở chữ gửi model %v, chỉ sau khi gấp %v", name, tc.raw, tc.sent, tc.fold)
		}
		e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
		cbs := e.hoi("2", "r-1", tc.q)
		logs := e.logs.String()
		if !tc.raw && !tc.sent && !tc.fold {
			if e.up.hits() != 1 || len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultFallbackLabel) {
				t.Errorf("%s: câu thường phải dự phòng; model %d lần, callback %+v", name, e.up.hits(), cbs)
			}
			continue
		}
		if e.up.hits() != 0 || len(cbs) != 1 || !slices.Equal(cbs[0].Answers, []string{khongCo}) {
			t.Errorf("%s: model %d lần, callback %+v; muốn 0 và đúng câu EAIS", name, e.up.hits(), cbs)
		}
		if h := e.b.ans.(*llmAnswerer).hist.get("2", time.Now()); len(h) != 0 { // KO-16: lượt EAIS đã giao vào lịch sử, trừ lượt có bí mật
			t.Errorf("%s: câu có bí mật mà lịch sử có %d tin", name, len(h))
		}
		if !strings.Contains(logs, `"kết quả"="dự phòng bỏ qua: câu có chuỗi giống bí mật"`) || strings.Contains(logs, "abcdefghij") || strings.Contains(logs, "Abcd1234") {
			t.Errorf("%s: log thiếu lý do hoặc lộ khoá:\n%s", name, logs)
		}
	}
}

// Lịch sử của lượt dự phòng là chữ ĐÃ GIAO (sau chia / bỏ markdown / cắt theo trần byte), bỏ nhãn — như chế độ llm lưu strings.Join(parts) — không phải câu
// thô của model: câu thô ở đây dài ~49 KB, quá trần lịch sử 24 KiB nên lưu thô thì lượt đó rơi khỏi lịch sử.
func TestCauLaiLichSuLaChuDaGiao(t *testing.T) {
	raw := "**Ý một** ngắn.\n\n" + strings.Repeat("ạ", maxAnswerBytes)
	e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK(raw), map[string]string{"EAIS_FALLBACK_LLM": "1"})
	cbs := e.hoi("2", "r-1", "hỏi một")
	if len(cbs) != 1 || len(cbs[0].Answers) != 2 || !strings.HasSuffix(cbs[0].Answers[1], ellipsis) {
		t.Fatalf("tiền đề: muốn 2 tin, tin cuối bị cắt; được %d callback", len(cbs))
	}
	want := strings.TrimPrefix(cbs[0].text(), defaultFallbackLabel+"\n")
	h := e.b.ans.(*llmAnswerer).hist.get("2", time.Now())
	if len(h) != 2 || h[1].Content != want || strings.Contains(h[1].Content, "**") || strings.Contains(h[1].Content, defaultFallbackLabel) {
		t.Errorf("lịch sử phòng 2 = %d tin; muốn lượt dự phòng với đúng chữ đã giao, không nhãn, không markdown", len(h))
	}
}

// Câu dài quá trần của EAIS (2000 ký tự) ở phòng EAIS, cờ bật: cầu trả câu cố định báo dài, không gọi EAIS, KHÔNG gọi model.
func TestCauLaiCauHoiDaiKhongGoiModel(t *testing.T) {
	e, ea := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
	cbs := e.hoi("2", "r-1", strings.Repeat("a", eaisMaxQuestion+1))
	if ea.hits() != 0 || e.up.hits() != 0 || len(cbs) != 1 || cbs[0].text() != tooLongAnswer {
		t.Errorf("câu dài: EAIS %d, model %d, callback %+v; muốn 0, 0 và câu báo dài", ea.hits(), e.up.hits(), cbs)
	}
}

// Model treo ở lượt dự phòng: lời gọi bị huỷ ở hạn của việc (expires_at − reserve), cầu vẫn giao đúng câu "không có" của EAIS TRƯỚC expires_at.
func TestCauLaiModelTreoVanGiaoCauEAIS(t *testing.T) {
	treo := func(_ int, _ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), treo, map[string]string{"EAIS_FALLBACK_LLM": "1"})
	e.b.reserve = 2 * time.Second // như TestPhongEAISLoiKhongRoiVeModel: huỷ 1 giây sau khi gửi, còn 2 giây cho callback
	exp := time.Now().Add(3 * time.Second)
	e.post(e.body(map[string]any{"conversation_id": "2", "expires_at": exp.Format(time.RFC3339Nano)}))
	e.b.wg.Wait()
	_, _, at := e.chat.snap()
	if e.up.hits() == 0 || len(at) != 1 || !at[0].Before(exp) || !slices.Equal(e.callbackN(0).Answers, []string{khongCo}) {
		t.Errorf("model treo: model %d lần, %d callback; muốn câu EAIS giao trước expires_at:\n%s", e.up.hits(), len(at), e.logs)
	}
}
