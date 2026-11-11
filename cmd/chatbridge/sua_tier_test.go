package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"
)

// Sửa tier 0–3 (02/11, case đề 13 câu): mã từ ảnh (A1), chia đều đoạn kho + KHO_K (A2), lịch sử phòng từ DB (A3), đường hội thoại (A4), trả từng câu (A5),
// lời dặn chuyên gia + reasoning_effort (A6), nhãn theo nguồn (A7), kiểm số sau sinh (A8), nhật ký lượt (A9).

// khoPhongGia là DB chat giả (roomStore): khởi động lại cầu = bridge mới gắn cùng kho giả.
type khoPhongGia struct {
	ms    []roomMsg
	fs    []attachment
	err   error
	calls atomic.Int32
}

func (k *khoPhongGia) history(context.Context, inbound, int) ([]roomMsg, error) {
	k.calls.Add(1)
	return k.ms, k.err
}

func (k *khoPhongGia) files(context.Context, inbound, time.Duration) ([]attachment, error) {
	k.calls.Add(1)
	return k.fs, k.err
}

// docxCau: docx một đoạn mỗi dòng.
func docxCau(t *testing.T, lines ...string) []byte {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(`<w:p><w:r><w:t>` + l + `</w:t></w:r></w:p>`)
	}
	return zipTep(t, map[string]string{"word/document.xml": `<w:document xmlns:w="w"><w:body>` + b.String() + `</w:body></w:document>`})
}

// modelTheo: model giả trả lời theo thân yêu cầu (chuỗi JSON thô) — e gán sau newEnv.
func modelTheo(e **tenv, f func(body string) (int, string)) func(int, http.ResponseWriter, *http.Request) {
	return func(n int, w http.ResponseWriter, _ *http.Request) {
		code, content := f(string((*e).up.bodyN((*e).t, n-1)))
		if code != http.StatusOK {
			w.WriteHeader(code)
			return
		}
		chatOK(content)(n, w, nil)
	}
}

// evidenceTexts: câu tra của mọi lần gọi /v1/evidence.
func evidenceTexts(t *testing.T, ea *recorder) (out []string) {
	paths, _, _ := ea.snap()
	for i, p := range paths {
		if p != "/v1/evidence" {
			continue
		}
		var q struct {
			Text string `json:"text"`
			K    int    `json:"k"`
		}
		if err := json.Unmarshal(ea.bodyN(t, i), &q); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s|k=%d", q.Text, q.K))
	}
	return out
}

func reqField(t *testing.T, body []byte, k string) (string, bool) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatal(err)
	}
	v, ok := m[k]
	s, _ := v.(string)
	return s, ok
}

// ---------------------------------------------------------------- A2

// khoBlock chia đều: câu 1 có 3 đoạn dài, câu 2 / 3 mỗi câu 1 đoạn; trần vừa 3 đoạn ⇒ mỗi câu được đoạn hạng 1 (đọc tuần tự thì câu 1 chiếm hết). Đoạn
// trùng id giữa hai câu chỉ in một lần; câu lỗi được đếm.
func TestKhoChiaDeu(t *testing.T) {
	ev := func(id string) khoEvidence {
		e := khoEvidence{ID: id, Text: strings.Repeat("x", 100)}
		e.Source.Name = "T"
		return e
	}
	one := utf8Len(fmt.Sprintf("\n\n[TÀI LIỆU KHO «T» · %s]\n%s\n[HẾT ĐOẠN]", "a1", strings.Repeat("x", 100)))
	rs := []khoResult{{q: "c1", ev: []khoEvidence{ev("a1"), ev("a2"), ev("a3")}}, {q: "c2", ev: []khoEvidence{ev("b1")}}, {q: "c3", ev: []khoEvidence{ev("c1")}},
		{q: "c4", err: errors.New("hỏng")}}
	block, ids, failed := khoBlock(rs, 3*one)
	if !slices.Equal(ids, []string{"a1", "b1", "c1"}) || failed != 1 || !strings.Contains(block, "· a1]") || !strings.Contains(block, "· b1]") || !strings.Contains(block, "· c1]") || strings.Contains(block, "· a2]") {
		t.Errorf("chia đều: đoạn %v, %d câu lỗi, khối:\n%s", ids, failed, block)
	}
	if strings.Index(block, "· a1]") > strings.Index(block, "· b1]") {
		t.Error("khối phải in theo thứ tự câu")
	}
	rs = []khoResult{{q: "c1", ev: []khoEvidence{ev("a1"), ev("a2")}}, {q: "c2", ev: []khoEvidence{ev("a1"), ev("b2")}}}
	if block, ids, _ = khoBlock(rs, 100*one); !slices.Equal(ids, []string{"a1", "a2", "b2"}) || strings.Count(block, "· a1]") != 1 {
		t.Errorf("trùng id: đoạn %v, a1 %d lần", ids, strings.Count(block, "· a1]"))
	}
}

func utf8Len(s string) int { return len([]rune(s)) }

// KHO_K đặt k của /v1/evidence; không đặt thì như cũ (khoK). Mỗi câu tra một dòng log "kho câu" có id:điểm, không chữ câu tra.
func TestKhoK(t *testing.T) {
	doc := docxCau(t, "Câu 1: Vì sao dùng MT-024?")
	for _, tc := range []struct {
		k    string
		want int
	}{{"", khoK}, {"6", 6}} {
		s := newAnhSrv(t, traAnh(doc))
		env := map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"}
		if tc.k != "" {
			env["KHO_K"] = tc.k
		}
		e, ea := cauLai(t, eaisKho(http.StatusOK), chatOK("đáp"), env)
		s.noiTep(e.b.files, true)
		e.hoiAnh("2", "r-1", "giải thích câu sau", tepKem("a.docx", "quoted"))
		qs := evidenceTexts(t, ea)
		if len(qs) == 0 || !strings.HasSuffix(qs[0], fmt.Sprintf("|k=%d", tc.want)) {
			t.Errorf("KHO_K=%q: câu tra %q, muốn k=%d", tc.k, qs, tc.want)
		}
		if logs := e.logs.String(); !strings.Contains(logs, "msg=\"kho câu\"") || !strings.Contains(logs, "TDS-MT024#1:0.000") || strings.Contains(logs, "Vì sao dùng") {
			t.Errorf("log kho câu thiếu id:điểm hoặc lộ câu tra:\n%s", logs)
		}
	}
}

// ---------------------------------------------------------------- cấu hình

func TestCauHinhSuaTier(t *testing.T) {
	base := map[string]string{"KEY": "k", "CALLBACK_HOSTS": "127.0.0.1:1", "LLM_BASE_URL": "http://127.0.0.1:2/v1", "LLM_MODEL": "m", "LLM_SYSTEM_PROMPT": "ngắn gọn"}
	load := func(extra map[string]string) (config, error) {
		env := map[string]string{}
		for k, v := range base {
			env[envPrefix+k] = v
		}
		for k, v := range extra {
			env[envPrefix+k] = v
		}
		return loadConfig(func(k string) string { return env[k] })
	}
	file := map[string]string{"FILE_ROOMS": "1", "FILE_HOSTS": "example.com", "CHAT_DB_URL": "postgres://x"}
	with := func(kv ...string) map[string]string {
		m := maps.Clone(file)
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	for name, extra := range map[string]map[string]string{
		"effort lạ":                       {"FILE_REASONING_EFFORT": "max"},
		"KHO_K 0":                         {"KHO_K": "0"},
		"HISTORY_DB_MESSAGES âm":          with("HISTORY_DB_MESSAGES", "-1"),
		"HISTORY_DB_MESSAGES thiếu DB":    {"HISTORY_DB_MESSAGES": "20", "FILE_ROOMS": "1", "FILE_HOSTS": "example.com"},
		"HISTORY_DB_MESSAGES thiếu phòng": {"HISTORY_DB_MESSAGES": "20", "CHAT_DB_URL": "postgres://x"},
		"FILE_ROOM_WINDOW sai":            with("FILE_ROOM_WINDOW", "60"),
		"FILE_ROOM_WINDOW âm":             with("FILE_ROOM_WINDOW", "-1m"),
		"FILE_ROOM_WINDOW thiếu DB":       {"FILE_ROOM_WINDOW": "60m", "FILE_ROOMS": "1", "FILE_HOSTS": "example.com"},
	} {
		if _, err := load(extra); err == nil {
			t.Errorf("%s: muốn lỗi khởi động", name)
		}
	}
	c, err := load(nil)
	if err != nil || c.ExpertPrompt != "ngắn gọn" || c.FileEffort != "" || c.KhoK != khoK || c.HistoryDBMessages != 0 || c.FileRoomWindow != 0 || c.TurnLogDir != "" {
		t.Errorf("mặc định: %+v %v", c, err)
	}
	c, err = load(with("EXPERT_SYSTEM_PROMPT", "chuyên gia", "FILE_REASONING_EFFORT", "high", "KHO_K", "6", "HISTORY_DB_MESSAGES", "40",
		"FILE_ROOM_WINDOW", "60m", "TURN_LOG_DIR", "/tmp/x"))
	if err != nil || c.ExpertPrompt != "chuyên gia" || c.FileEffort != "high" || c.KhoK != 6 || c.HistoryDBMessages != 40 || c.FileRoomWindow != time.Hour ||
		c.TurnLogDir != "/tmp/x" {
		t.Errorf("đặt đủ: %+v %v", c, err)
	}
}

// ---------------------------------------------------------------- A6

// Đường tệp: lời dặn EXPERT_SYSTEM_PROMPT + định dạng đủ ý (không "1–3 câu") + reasoning_effort khi đặt; đường chữ thường giữ LLM_SYSTEM_PROMPT, formatNote,
// không gửi reasoning_effort. Không đặt EXPERT / effort ⇒ đường tệp dùng LLM_SYSTEM_PROMPT, không có trường reasoning_effort.
func TestLoiDanChuyenGiaVaEffort(t *testing.T) {
	doc := docxTep(t)
	for _, tc := range []struct {
		name, expert, effort, wantSys string
	}{{"đặt", "CHUYEN-GIA", "high", "CHUYEN-GIA"}, {"không đặt", "", "", "sys"}} {
		env := map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com", "EXPERT_SYSTEM_PROMPT": tc.expert, "FILE_REASONING_EFFORT": tc.effort}
		e, s, _ := anhEnv(t, traAnh(doc), chatOK("đáp"), env)
		s.noiTep(e.b.files, true)
		e.hoiAnh("5", "r-1", "đọc tệp", tepKem("a.docx", "quoted"))
		_, head, _ := anhReq(t, e.up.bodyN(t, 0))
		if !strings.HasPrefix(head[0].Content, tc.wantSys+" ") || !strings.Contains(head[0].Content, expertFormatNote) || strings.Contains(head[0].Content, "1–3 câu") {
			t.Errorf("%s: lời dặn tệp %q", tc.name, head[0].Content)
		}
		if v, ok := reqField(t, e.up.bodyN(t, 0), "reasoning_effort"); v != tc.effort || ok != (tc.effort != "") {
			t.Errorf("%s: reasoning_effort %q (có trường %v)", tc.name, v, ok)
		}
		e.hoiAnh("5", "r-2", "câu chữ thường", nil)
		_, msgs := chatReq(t, e.up.bodyN(t, 1))
		if !strings.HasPrefix(msgs[0].Content, "sys ") || !strings.HasSuffix(msgs[0].Content, formatNote) {
			t.Errorf("%s: đường chữ phải giữ lời dặn cũ: %q", tc.name, msgs[0].Content)
		}
		if _, ok := reqField(t, e.up.bodyN(t, 1), "reasoning_effort"); ok {
			t.Errorf("%s: đường chữ không được gửi reasoning_effort", tc.name)
		}
	}
}

// ---------------------------------------------------------------- A1

// Phòng EAIS, tệp có ảnh dán: một lượt model ngắn đọc mã (effort low khi cấu hình có effort) ⇒ mã từ ảnh được tra kho riêng. Lượt đọc mã lỗi ⇒ lượt vẫn
// trả lời, chỉ thiếu mã từ ảnh.
func TestMaTuAnh(t *testing.T) {
	doc := docxAnh(t, pngAnh(4, 3), pngAnh(5, 2))
	for _, tc := range []struct {
		name     string
		codeCode int
		want     []string
	}{{"đọc được", http.StatusOK, []string{"U-6299", "SG-120W", "OS196"}}, {"lượt đọc mã lỗi", http.StatusBadRequest, nil}} {
		var e *tenv
		model := modelTheo(&e, func(body string) (int, string) {
			if strings.Contains(body, "Bạn đọc ảnh để lấy mã") {
				return tc.codeCode, "U-6299\nsg-120w\nOS196\nKHÔNG CÓ"
			}
			return http.StatusOK, "đáp"
		})
		s := newAnhSrv(t, traAnh(doc))
		e, ea := cauLai(t, eaisKho(http.StatusOK), model, map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com", "FILE_REASONING_EFFORT": "high"})
		s.noiTep(e.b.files, true)
		cbs := e.hoiAnh("2", "r-1", "phân tích công thức", tepKem("a.docx", "quoted"))
		if len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultFileKhoLabel) {
			t.Fatalf("%s: callback %+v", tc.name, cbs)
		}
		if v, _ := reqField(t, e.up.bodyN(t, 0), "reasoning_effort"); v != "low" {
			t.Errorf("%s: lượt đọc mã effort %q, muốn low", tc.name, v)
		}
		var got []string
		for _, q := range evidenceTexts(t, ea) {
			got = append(got, strings.TrimSuffix(q, fmt.Sprintf("|k=%d", khoK)))
		}
		for _, c := range []string{"U-6299", "SG-120W", "OS196"} {
			if slices.Contains(got, c) != slices.Contains(tc.want, c) {
				t.Errorf("%s: câu tra %q, mã %s có tra = %v", tc.name, got, c, slices.Contains(got, c))
			}
		}
	}
}

// ---------------------------------------------------------------- A3

// Lịch sử phòng từ DB (bền): cầu MỚI (khởi động lại, RAM rỗng) vẫn gửi model lịch sử phòng — tin bot = assistant, tin người có nhãn, tệp thành dòng, các tin
// liền nhau cùng vai gộp, tin có bí mật bị bỏ. DB lỗi ⇒ RAM. Phòng ngoài FILE_ROOMS ⇒ RAM, không đọc DB. Cờ tắt ⇒ RAM.
func TestLichSuPhongDB(t *testing.T) {
	kho := &khoPhongGia{ms: []roomMsg{
		{Sender: "2", Kind: "file", FileName: "Phân tích.docx"},
		{Sender: "2", Kind: "text", Text: "trả lời các câu hỏi sau"},
		{Bot: true, Kind: "text", Text: "1. đáp câu một"},
		{Bot: true, Kind: "text", Text: "2. đáp câu hai"},
		{Sender: "9", Kind: "text", Text: "khoá sk-abcdefghij0123456789zzzz"},
		{Sender: "2", Kind: "text", Text: "【người 7】 đối với câu 1"},
	}}
	want := []chatMessage{{"user", "[người 2] [tệp «Phân tích.docx»]\n[người 2] trả lời các câu hỏi sau"}, {"assistant", "1. đáp câu một\n2. đáp câu hai"},
		{"user", "[người 2] người 7 đối với câu 1"}}
	env := map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com", "CHAT_DB_URL": "postgres://x", "HISTORY_DB_MESSAGES": "40"}
	for i := range 2 { // lần 2 = cầu mới, cùng DB
		e := newEnv(t, chatOK("đáp"), statuses(), env)
		e.b.room = kho
		e.hoi("5", fmt.Sprintf("r-%d", i), "hỏi tiếp")
		if _, msgs := chatReq(t, e.up.bodyN(t, 0)); !slices.Equal(msgs[1:len(msgs)-1], want) {
			t.Errorf("cầu %d: lịch sử gửi model %+v\nmuốn %+v", i+1, msgs[1:len(msgs)-1], want)
		}
	}
	// DB lỗi ⇒ RAM (lượt trước của cầu này); phòng 7 (ngoài FILE_ROOMS) và cờ tắt ⇒ RAM, không đọc DB.
	e := newEnv(t, chatOK("đáp"), statuses(), env)
	e.b.room = &khoPhongGia{err: errors.New("DB sập")}
	e.hoi("5", "r-a", "câu một")
	e.hoi("5", "r-b", "câu hai")
	if _, msgs := chatReq(t, e.up.bodyN(t, 1)); len(msgs) != 4 || msgs[1].Content != "[người 300] câu một" {
		t.Errorf("DB lỗi phải dùng RAM: %+v", msgs)
	}
	if !strings.Contains(e.logs.String(), "nguồn=db-lỗi→ram") {
		t.Error("DB lỗi phải có log")
	}
	kho.calls.Store(0)
	e = newEnv(t, chatOK("đáp"), statuses(), env)
	e.b.room = kho
	e.hoi("7", "r-c", "phòng khác")
	off := maps.Clone(env)
	delete(off, "HISTORY_DB_MESSAGES")
	e2 := newEnv(t, chatOK("đáp"), statuses(), off)
	e2.b.room = kho
	e2.hoi("5", "r-d", "cờ tắt")
	if kho.calls.Load() != 0 {
		t.Errorf("phòng ngoài FILE_ROOMS / cờ tắt không được đọc DB: %d lần", kho.calls.Load())
	}
}

// Trần byte: giữ tin MỚI nhất trong maxHistoryBytes.
func TestLichSuPhongTranByte(t *testing.T) {
	ms := []roomMsg{{Sender: "1", Kind: "text", Text: strings.Repeat("a", maxHistoryBytes)}, {Bot: true, Kind: "text", Text: "mới"}}
	h, used := historyMessages(ms)
	if used != 1 || len(h) != 1 || h[0].Content != "mới" {
		t.Errorf("trần byte: %d tin dùng, %+v", used, h)
	}
}

// ---------------------------------------------------------------- A4 + A7

// Bảng chân trị refersBack trên câu thật 02/11 (ghi tay). Lượt đang kèm tệp: chỉ cụm trỏ ngược mạnh tính ("trả lời câu trong file này" là đề mới); không kèm tệp:
// nhắc "file" / "tệp" / "đáp án" / "câu N" cũng tính.
func TestRefersBack(t *testing.T) {
	for _, tc := range []struct {
		q             string
		kem, khongKem bool
	}{
		{"Dựa trên hai công thức sơn được cung cấp trong hình ảnh và các tài liệu TDS tương ứng của các nguyên liệu, hãy phân tích thông tin và trả lời các câu hỏi sau", false, false},
		{"đối với câu 1 MT 902 là MT- 822", false, true},
		{"Đây là đáp án cho các câu hỏi tôi đã đưa ra trước đó.", true, true},
		{"bạn không hiểu à, mình đang muốn bạn so sánh 2 kết quả của bạn và đáp án ở file mình", true, true},
		{"rồi còn các câu khác không cần đối chiếu à???", true, true},
		{"Hãy phân tích lại các ý sau - Đọc kỹ đáp án chuẩn tôi cung cấp và đối chiếu với câu trả lời trước đó", true, true},
		{"là vì không có TDS nên bạn không thể xác mình đúng ko, rõ ràng ở file có TDS FL 6772", false, true},
		{"oke, thế cho mình xem đáp án mình mong muốn.", false, true},
		{"trả lời các câu trong file này", false, true},
		{"so sánh độ nhớt hai mẫu sơn bóng và mờ", false, false},
		{"pH của sơn nên ở khoảng nào", false, false},
		{"profile công ty", false, false},
		{"câu chuyện về chất phá bọt", false, false},
	} {
		if got := refersBack(tc.q, true); got != tc.kem {
			t.Errorf("refersBack(%q, kèm tệp) = %v, muốn %v", tc.q, got, tc.kem)
		}
		if got := refersBack(tc.q, false); got != tc.khongKem {
			t.Errorf("refersBack(%q, không kèm tệp) = %v, muốn %v", tc.q, got, tc.khongKem)
		}
	}
}

// Đường hội thoại: phòng EAIS + FILE_ROOMS, FILE_ROOM_WINDOW bật, câu đính chính không kèm tệp ⇒ lấy tệp của người hỏi từ DB (bỏ trùng tên, giữ bản mới),
// lịch sử phòng, KHÔNG /v1/ask, KHÔNG /v1/evidence, nhãn hội thoại. Chặn: câu thường; không có tệp trong cửa sổ; cửa sổ tắt ⇒ đi EAIS như cũ.
func TestDuongHoiThoai(t *testing.T) {
	now := time.Now().UTC()
	tep := func(id, name string, ago time.Duration) attachment {
		return attachment{MessageID: id, Kind: "file", Relation: "recent", URL: "https://f.example.com/tep-" + id, FileName: name, SentAt: now.Add(-ago).Format(time.RFC3339)}
	}
	files := []attachment{tep("1042", "Đáp án.docx", time.Minute), tep("1013", "Đáp án.docx", 14*time.Minute), tep("983", "Phân tích.docx", 20*time.Minute)}
	srv := func(t *testing.T) *anhSrv {
		return newAnhSrv(t, func(_ int, w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/tep-983":
				_, _ = w.Write(docxCau(t, "Câu 1: Vì sao dùng MT-902 và MT-024?"))
			case "/tep-1042":
				_, _ = w.Write(docxCau(t, "Đáp án câu 1: MT-902 là polyether siloxane"))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
	}
	run := func(t *testing.T, q string, kho *khoPhongGia, window string) ([]callbackBody, []string, *tenv, *anhSrv) {
		s := srv(t)
		e, ea := cauLai(t, eaisWith("đáp kho", "RESOLVED", "RAG", true), chatOK("Câu 1. MT-822 là polyether siloxane."), map[string]string{"FILE_ROOMS": "2",
			"FILE_HOSTS": "example.com", "CHAT_DB_URL": "postgres://x", "HISTORY_DB_MESSAGES": "40", "FILE_ROOM_WINDOW": window})
		e.b.room = kho
		s.noiTep(e.b.files, true)
		cbs := e.hoi("2", "r-1", q)
		paths, _, _ := ea.snap()
		return cbs, paths, e, s
	}
	kho := &khoPhongGia{fs: files, ms: []roomMsg{{Bot: true, Kind: "text", Text: "1. MT-902 phá bọt vi mô"}}}
	cbs, paths, e, s := run(t, "@bot đối với câu 1 MT 902 là MT- 822", kho, "60m")
	// phòng 2 là phòng EAIS: đường hội thoại có tệp tra kho (/v1/evidence) như đường tệp, KHÔNG hỏi /v1/ask; EAIS giả ở đây không trả đoạn ⇒ nhãn tệp
	if slices.Contains(paths, "/v1/ask") || len(paths) == 0 || e.up.hits() != 1 || len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultConvFileLabel+"\n") {
		t.Fatalf("đường hội thoại: EAIS %v, model %d, callback %+v", paths, e.up.hits(), cbs)
	}
	_, head, last := anhReq(t, e.up.bodyN(t, 0))
	if !strings.Contains(head[0].Content, defaultConvPrompt) || head[1] != (chatMessage{"assistant", "1. MT-902 phá bọt vi mô"}) {
		t.Errorf("lời dặn / lịch sử: %+v", head)
	}
	txt := last[0].Text
	if !strings.Contains(txt, "[TỆP «Phân tích.docx»]") || strings.Count(txt, "[TỆP «Đáp án.docx»]") != 1 || !strings.Contains(txt, "MT-902 là polyether") ||
		strings.Index(txt, "Phân tích.docx") > strings.Index(txt, "Đáp án.docx") || s.hits.Load() != 2 {
		t.Errorf("tệp phòng (bỏ trùng tên, giữ bản mới, cũ → mới): %q", txt)
	}
	for _, tc := range []struct {
		name, q, window string
		kho             *khoPhongGia
	}{
		{"câu thường", "@bot pH của sơn nên ở khoảng nào", "60m", kho},
		{"không có tệp trong cửa sổ", "@bot đối với câu 1 MT 902 là MT- 822", "60m", &khoPhongGia{}},
		{"cửa sổ tắt", "@bot đối với câu 1 MT 902 là MT- 822", "0", kho},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cbs, paths, _, _ := run(t, tc.q, tc.kho, tc.window)
			if !slices.Equal(paths, []string{"/v1/ask"}) || len(cbs) != 1 || cbs[0].Answers[0] != "đáp kho" {
				t.Errorf("phải đi EAIS như cũ: %v, callback %+v", paths, cbs)
			}
		})
	}
}

// ---------------------------------------------------------------- A5

// Đề ≥ 3 câu + câu gọi đòi trả lời ⇒ mỗi câu một lời gọi (câu trùng số chỉ một lần), mỗi câu một khối "Câu N." không dòng trống bên trong, phòng EAIS tra kho
// riêng từng câu. Chặn: 2 câu; câu đối chiếu (đường hội thoại tắt) vẫn một lời gọi.
func TestTraTungCau(t *testing.T) {
	doc := docxCau(t, "Dựa vào 2 công thức trả lời:", "Câu 1: Vì sao dùng MT-902?", "Câu 2: Vì sao dùng W6169?", "Câu 3: pH bao nhiêu?", "Câu 3: pH bao nhiêu?")
	var e *tenv
	model := modelTheo(&e, func(body string) (int, string) {
		for _, n := range []string{"1", "2", "3"} {
			if strings.Contains(body, `[CÂU CẦN TRẢ LỜI] Câu `+n+`:`) {
				return http.StatusOK, "Câu " + n + ". Kết luận " + n + ".\n\nCơ chế " + n + "."
			}
		}
		return http.StatusOK, "một lượt"
	})
	s := newAnhSrv(t, traAnh(doc))
	e, ea := cauLai(t, eaisKho(http.StatusOK), model, map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com", "FILE_REASONING_EFFORT": "medium"})
	s.noiTep(e.b.files, true)
	cbs := e.hoiAnh("2", "r-1", "@bot hãy trả lời các câu hỏi sau", tepKem("a.docx", "quoted"))
	if e.up.hits() != 3 || len(cbs) != 1 {
		t.Fatalf("model %d lần (muốn 3), callback %+v", e.up.hits(), cbs)
	}
	for i := range 3 {
		if v, _ := reqField(t, e.up.bodyN(t, i), "reasoning_effort"); v != "medium" {
			t.Errorf("lời gọi câu %d: reasoning_effort %q, muốn medium", i+1, v)
		}
	}
	want := []string{defaultFileKhoLabel + "\nCâu 1. Kết luận 1.\nCơ chế 1.", "Câu 2. Kết luận 2.\nCơ chế 2.", "Câu 3. Kết luận 3.\nCơ chế 3."}
	if !slices.Equal(cbs[0].Answers, want) {
		t.Errorf("callback %q\nmuốn %q", cbs[0].Answers, want)
	}
	qs := evidenceTexts(t, ea)
	for _, q := range []string{"Câu 1: Vì sao dùng MT-902?", "MT-902", "W6169", "Câu 3: pH bao nhiêu?"} {
		if !slices.Contains(qs, fmt.Sprintf("%s|k=%d", q, khoK)) {
			t.Errorf("thiếu câu tra %q trong %q", q, qs)
		}
	}
	if !strings.Contains(e.logs.String(), `msg="từng câu"`) {
		t.Error("thiếu log từng câu")
	}
	for _, tc := range []struct{ name, q string }{{"câu đối chiếu", "@bot đối chiếu với câu trả lời trước đó"}, {"không đòi trả lời", "@bot tệp này của ai"}} {
		s := newAnhSrv(t, traAnh(doc))
		e2, _ := cauLai(t, eaisKho(http.StatusOK), chatOK("một lượt"), map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"})
		s.noiTep(e2.b.files, true)
		if cbs := e2.hoiAnh("2", "r-x", tc.q, tepKem("a.docx", "quoted")); e2.up.hits() != 1 || len(cbs) != 1 {
			t.Errorf("%s: phải một lời gọi, được %d", tc.name, e2.up.hits())
		}
	}
	s2 := newAnhSrv(t, traAnh(docxCau(t, "Câu 1: a?", "Câu 2: b?")))
	e3, _ := cauLai(t, eaisKho(http.StatusOK), chatOK("một lượt"), map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"})
	s2.noiTep(e3.b.files, true)
	if e3.hoiAnh("2", "r-y", "trả lời các câu sau", tepKem("a.docx", "quoted")); e3.up.hits() != 1 {
		t.Errorf("2 câu: phải một lời gọi, được %d", e3.up.hits())
	}
}

// 13 câu, model trả mỗi câu rất dài ⇒ mọi câu vẫn có mặt (không lặng lẽ cắt đuôi), câu bị rút gọn có ghi rõ, trần callback không phải cắt gì; một câu lỗi
// có câu báo riêng.
func TestTraTungCauTranCallback(t *testing.T) {
	var lines []string
	for i := 1; i <= 13; i++ {
		lines = append(lines, fmt.Sprintf("Câu %d: hỏi điều %d?", i, i))
	}
	doc := docxCau(t, lines...)
	var e *tenv
	model := modelTheo(&e, func(body string) (int, string) {
		if strings.Contains(body, "[CÂU CẦN TRẢ LỜI] Câu 7:") {
			return http.StatusBadRequest, ""
		}
		return http.StatusOK, strings.Repeat("ý dài có dấu tiếng Việt. ", 900)
	})
	s := newAnhSrv(t, traAnh(doc))
	e, _ = cauLai(t, eaisKho(http.StatusOK), model, map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	cbs := e.hoiAnh("5", "r-1", "trả lời:", tepKem("a.docx", "quoted"))
	if len(cbs) != 1 || len(cbs[0].Answers) != maxAnswerParts {
		t.Fatalf("callback %d, %d tin", len(cbs), len(cbs[0].Answers))
	}
	all := cbs[0].text()
	for i := 1; i <= 13; i++ {
		if !strings.Contains(all, fmt.Sprintf("Câu %d. ", i)) {
			t.Errorf("thiếu câu %d", i)
		}
		if i != 7 && !strings.Contains(all, fmt.Sprintf("(Câu %d bị rút gọn vì trần độ dài tin nhắn", i)) {
			t.Errorf("câu %d bị rút gọn mà không ghi rõ", i)
		}
	}
	if !strings.Contains(all, "Câu 7. Em chưa trả lời được câu này") {
		t.Error("câu lỗi phải có câu báo riêng")
	}
	if !strings.Contains(e.logs.String(), "tin_bị_cắt=0") {
		t.Errorf("trần callback không được phải cắt thêm:\n%s", e.logs.String())
	}
}

// Câu trả lời nhiều dòng ngắn: phần thoát JSON ("\n" thêm 1 byte) lớn hơn ngân sách ⇒ cách trừ thẳng cũ ra giới hạn âm, truncate panic, sập cầu (soát 02/11).
func TestTraTungCauNhieuDong(t *testing.T) {
	var lines []string
	for i := 1; i <= 13; i++ {
		lines = append(lines, fmt.Sprintf("Câu %d: hỏi điều %d?", i, i))
	}
	doc := docxCau(t, lines...)
	var e *tenv
	model := modelTheo(&e, func(string) (int, string) { return http.StatusOK, strings.Repeat("- x\n", 5000) })
	s := newAnhSrv(t, traAnh(doc))
	e, _ = cauLai(t, eaisKho(http.StatusOK), model, map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	cbs := e.hoiAnh("5", "r-1", "trả lời:", tepKem("a.docx", "quoted"))
	if len(cbs) != 1 {
		t.Fatalf("callback %d", len(cbs))
	}
	all := cbs[0].text()
	for i := 1; i <= 13; i++ {
		if !strings.Contains(all, fmt.Sprintf("(Câu %d bị rút gọn vì trần độ dài tin nhắn", i)) {
			t.Errorf("câu %d bị rút gọn mà không ghi rõ", i)
		}
	}
	if got := truncate("abcdef", -5); got != ellipsis {
		t.Errorf("truncate giới hạn âm: %q", got)
	}
	if !strings.Contains(e.logs.String(), "tin_bị_cắt=0") {
		t.Errorf("ngân sách từng câu phải đủ, trần callback không được cắt thêm:\n%s", e.logs.String())
	}
}

// ---------------------------------------------------------------- A8

func TestSoChuaDoiChieu(t *testing.T) {
	for _, tc := range []struct {
		ans, hay string
		want     []string
	}{
		{"Độ nhớt 53 KU và 78 KU; hàm rắn 47,1 %; chênh 25 KU.", "Bảng 3.11: 53 | 78 KU. Hàm rắn 47.1%", []string{"25 KU"}},
		{"Cỡ hạt 1–3 μm, < 7 µm.", "particle size 1-3 um; <7um", nil},
		{"Dùng 5 gói, 2 mg, 1.234 kg.", "", nil},
		{"Sức căng 25 mN/m so với 35–45 mN/m, khô 30 phút ở 25 °C.", "35-45 mN/m", []string{"25 mN/m", "30 phút", "25 °C"}},
		{"Hàm rắn 33,5%.", "33.5 % theo bảng", nil},
	} {
		if got := unverifiedNumbers(tc.ans, tc.hay); !slices.Equal(got, tc.want) {
			t.Errorf("%q: %q, muốn %q", tc.ans, got, tc.want)
		}
	}
	if unverifiedNote(nil, true) != "" || unverifiedNote([]string{"25 KU"}, true) != "" || !strings.Contains(unverifiedNote([]string{"25 KU"}, false), "25 KU") {
		t.Error("dòng ghi chú sai")
	}
}

// Đường tệp: số có đơn vị không có trong tệp / câu hỏi ⇒ dòng cuối + nhật ký; số có trong tệp ⇒ không dòng nào. Đường chữ thường không kiểm (EAIS có S9).
func TestSoChuaDoiChieuDuongTep(t *testing.T) {
	doc := docxCau(t, "Độ nhớt mẫu bóng 53 KU")
	for _, tc := range []struct {
		ans  string
		note bool
	}{{"Mẫu bóng 53 KU, mẫu mờ 78 KU.", true}, {"Mẫu bóng 53 KU.", false}} {
		e, s, _ := anhEnv(t, traAnh(doc), chatOK(tc.ans), map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com"})
		s.noiTep(e.b.files, true)
		cbs := e.hoiAnh("5", "r-1", "so sánh độ nhớt", tepKem("a.docx", "quoted"))
		got := strings.Contains(cbs[0].text(), "Số chưa đối chiếu được với chữ của tệp / tài liệu đã nạp: 78 KU")
		if got != tc.note || strings.Contains(cbs[0].text(), "53 KU;") {
			t.Errorf("%q: ghi chú %v, muốn %v: %q", tc.ans, got, tc.note, cbs[0].text())
		}
	}
	e := newEnv(t, chatOK("Mẫu mờ 78 KU."), statuses(), nil)
	if cbs := e.hoi("100", "r-2", "độ nhớt"); strings.Contains(cbs[0].text(), "Số chưa đối chiếu") {
		t.Error("đường chữ thường không được thêm ghi chú")
	}
}

// ---------------------------------------------------------------- A9

// Nhật ký lượt: đúng một dòng JSON mỗi lượt trong luot-YYYY-MM-DD.jsonl (quyền 600) — đường đi, tệp, câu tra + id:điểm, lời gọi model, chặng, câu trả lời,
// nhãn, kết cục, callback; không khoá, không request_id / callback_url / URL tệp; câu có bí mật đã che. Dòng tóm tắt "lượt" ở stderr không nội dung.
func TestNhatKyLuot(t *testing.T) {
	dir := t.TempDir()
	doc := docxCau(t, "Câu 1: Vì sao dùng MT-024?")
	s := newAnhSrv(t, traAnh(doc))
	e, _ := cauLai(t, eaisKho(http.StatusOK), chatOK("Dùng MT-024 vì 0,5 %."), map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com", "TURN_LOG_DIR": dir})
	s.noiTep(e.b.files, true)
	e.hoiAnh("2", "r-1", "@bot giải thích câu trong tệp", tepKem("Phân tích.docx", "quoted"))
	e.hoi("2", "r-2", "khoá của tôi là sk-abcdefghij0123456789zzzz")
	path := filepath.Join(dir, "luot-"+time.Now().Format("2006-01-02")+".jsonl")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Errorf("quyền tệp %v, muốn 600", st.Mode().Perm())
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("muốn 2 dòng (2 lượt), được %d", len(lines))
	}
	var l struct {
		ID       string           `json:"id"`
		MsgID    string           `json:"message_id"`
		Duong    string           `json:"duong"`
		CauHoi   string           `json:"cau_hoi"`
		TraLoi   string           `json:"tra_loi"`
		Nhan     string           `json:"nhan"`
		KetCuc   string           `json:"ket_cuc"`
		Tep      []turnFile       `json:"tep"`
		Kho      []khoLog         `json:"kho"`
		Model    []modelLog       `json:"model"`
		MSChang  map[string]int64 `json:"ms_chang"`
		SoChua   []string         `json:"so_chua_doi_chieu"`
		Callback int              `json:"callback_status"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &l); err != nil {
		t.Fatal(err)
	}
	if l.ID == "" || l.MsgID != "200" || l.Duong != "tệp + kho" || l.CauHoi != "giải thích câu trong tệp" || l.KetCuc != "answered" || l.Callback != 200 ||
		len(l.Tep) != 1 || l.Tep[0].Name != "Phân tích.docx" || l.Tep[0].Runes == 0 || len(l.Kho) == 0 || len(l.Kho[0].Hits) == 0 ||
		l.Kho[0].Hits[0] != "TDS-MT024#1:0.000" || len(l.Model) != 1 || l.Model[0].Purpose != "trả lời" || l.Nhan != defaultFileKhoLabel ||
		!strings.Contains(l.TraLoi, "Dùng MT-024") || len(l.MSChang) == 0 || !slices.Equal(l.SoChua, []string{"0,5 %"}) {
		t.Errorf("dòng nhật ký thiếu trường: %s", lines[0])
	}
	for _, bad := range []string{testLLMKey, testEAISTok, testReqID, "cbsecret", "tep-136", "sk-abcdefghij0123456789zzzz"} {
		if strings.Contains(string(raw), bad) {
			t.Errorf("nhật ký lộ %q", bad)
		}
	}
	logs := e.logs.String()
	if strings.Count(logs, "msg=lượt ") != 2 || strings.Contains(logs, "giải thích câu trong tệp") {
		t.Errorf("dòng tóm tắt stderr: %d, hoặc lộ nội dung:\n%s", strings.Count(logs, "msg=lượt "), logs)
	}
}

// docTurns: các dòng nhật ký lượt hôm nay, dạng map (soát trường theo tên JSON).
func docTurns(t *testing.T, dir string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "luot-"+time.Now().Format("2006-01-02")+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

// Lỗ log (soát 02/11): lượt hội thoại giao cho EAIS ghi đúng đường + bắt được rơi dự phòng, có cụm trỏ ngược đã khớp; lý do KHÔNG trả từng câu; mọi câu lỗi
// có lỗi; câu tra kho đã che bí mật; tin_bi_cat có trong nhật ký.
func TestNhatKyLuotLo(t *testing.T) {
	file := map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"}
	with := func(extra map[string]string) map[string]string {
		m := maps.Clone(file)
		maps.Copy(m, extra)
		return m
	}
	t.Run("hội thoại giao EAIS rơi dự phòng", func(t *testing.T) {
		dir := t.TempDir()
		e, _ := cauLai(t, eaisWith("không có", "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp model"), with(map[string]string{"CHAT_DB_URL": "postgres://x",
			"FILE_ROOM_WINDOW": "60m", "EAIS_FALLBACK_LLM": "1", "TURN_LOG_DIR": dir}))
		e.b.room = &khoPhongGia{}
		e.hoi("2", "r-1", "@bot đối chiếu với câu trả lời trước đó")
		l := docTurns(t, dir)[0]
		if l["duong"] != "eais → model dự phòng" || !strings.Contains(fmt.Sprint(l["ly_do"]), `cụm "đối chiếu"`) {
			t.Errorf("đường %q, lý do %q", l["duong"], l["ly_do"])
		}
	})
	t.Run("lý do không trả từng câu", func(t *testing.T) {
		dir := t.TempDir()
		s := newAnhSrv(t, traAnh(docxCau(t, "Câu 1: a?", "Câu 2: b?")))
		e, _ := cauLai(t, eaisKho(http.StatusOK), chatOK("một lượt"), with(map[string]string{"TURN_LOG_DIR": dir}))
		s.noiTep(e.b.files, true)
		e.hoiAnh("2", "r-1", "trả lời các câu sau", tepKem("a.docx", "quoted"))
		if l := docTurns(t, dir)[0]; !strings.Contains(fmt.Sprint(l["ly_do"]), "không trả từng câu: 2 câu đánh số") ||
			!strings.Contains(e.logs.String(), `msg="từng câu" message_id=200 "kết quả"=không "số câu"=2`) {
			t.Errorf("lý do %q\n%s", l["ly_do"], e.logs.String())
		}
	})
	t.Run("mọi câu lỗi", func(t *testing.T) {
		dir := t.TempDir()
		s := newAnhSrv(t, traAnh(docxCau(t, "Câu 1: a?", "Câu 2: b?", "Câu 3: c?")))
		e, _ := cauLai(t, eaisKho(http.StatusOK), func(_ int, w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }, with(map[string]string{"TURN_LOG_DIR": dir}))
		s.noiTep(e.b.files, true)
		e.hoiAnh("2", "r-1", "trả lời:", tepKem("a.docx", "quoted"))
		if l := docTurns(t, dir)[0]; !strings.Contains(fmt.Sprint(l["loi"]), "mọi câu lỗi: cả 3 câu lỗi; câu ") {
			t.Errorf("lỗi %q", l["loi"])
		}
	})
	t.Run("che câu tra kho + tin_bi_cat", func(t *testing.T) {
		dir := t.TempDir()
		s := newAnhSrv(t, traAnh(docxCau(t, "Câu 1: khoá sk-abcdefghij0123456789zzzz là gì?")))
		e, _ := cauLai(t, eaisKho(http.StatusOK), chatOK("không biết"), with(map[string]string{"TURN_LOG_DIR": dir}))
		s.noiTep(e.b.files, true)
		e.hoiAnh("2", "r-1", "giải thích câu trong tệp", tepKem("a.docx", "quoted"))
		l := docTurns(t, dir)[0]
		raw, _ := json.Marshal(l)
		if _, ok := l["tin_bi_cat"]; !ok || len(l["kho"].([]any)) == 0 || strings.Contains(string(raw), "sk-abcdefghij0123456789zzzz") {
			t.Errorf("nhật ký: %s", raw)
		}
	})
}

// Đường hội thoại: một tệp cũ trong cửa sổ phòng tải lỗi (URL hết hạn) ⇒ bỏ tệp đó, lượt vẫn trả lời bằng tệp còn lại + lịch sử, nhật ký ghi lỗi tệp.
func TestDuongHoiThoaiTepLoi(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	s := newAnhSrv(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tep-1" {
			_, _ = w.Write(docxCau(t, "Câu 1: Vì sao dùng MT-902?"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	dir := t.TempDir()
	e, _ := cauLai(t, eaisKho(http.StatusOK), chatOK("Câu 1. MT-822."), map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com",
		"CHAT_DB_URL": "postgres://x", "FILE_ROOM_WINDOW": "60m", "TURN_LOG_DIR": dir})
	e.b.room = &khoPhongGia{fs: []attachment{{MessageID: "1", Kind: "file", URL: "https://f.example.com/tep-1", FileName: "Đề.docx", SentAt: now},
		{MessageID: "2", Kind: "file", URL: "https://f.example.com/tep-2", FileName: "Hết hạn.docx", SentAt: now}}}
	s.noiTep(e.b.files, true)
	cbs := e.hoi("2", "r-1", "@bot đính chính câu 1 MT 902 là MT-822")
	if len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultConvKhoLabel+"\n") || e.up.hits() != 1 { // phòng EAIS + kho trả đoạn ⇒ nhãn hội thoại + kho
		t.Fatalf("phải trả lời bằng tệp còn lại: model %d, callback %+v", e.up.hits(), cbs)
	}
	l := docTurns(t, dir)[0]
	if !strings.Contains(fmt.Sprint(l["ly_do"]), `cụm "đính chính"`) {
		t.Errorf("lý do thiếu cụm trỏ ngược: %q", l["ly_do"])
	}
	tep := l["tep"].([]any)
	if len(tep) != 2 || !strings.Contains(fmt.Sprint(tep), "Hết hạn.docx") || !strings.Contains(e.logs.String(), `"bỏ tệp lỗi"`) {
		t.Errorf("nhật ký tệp %v", tep)
	}
}

// Đường hội thoại có tệp ở phòng EAIS tra kho như đường tệp (đo 02/11, tin 1046: thiếu kho ⇒ "không thấy TDS nhựa", "không có số đo" dù kho có): câu hỏi
// đưa model mang đoạn [TÀI LIỆU KHO …], lời dặn kho, nhãn hội thoại + kho, nhật ký đường "hội thoại + kho". Phòng không phải EAIS: không tra kho.
func TestDuongHoiThoaiTraKho(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	for _, tc := range []struct {
		room string
		kho  bool
	}{{"2", true}, {"5", false}} {
		s := newAnhSrv(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(docxCau(t, "Câu 1: Vì sao dùng MT-024?"))
		})
		dir := t.TempDir()
		e, ea := cauLai(t, eaisKho(http.StatusOK), chatOK("Câu 1. sửa lại."), map[string]string{"FILE_ROOMS": "2,5", "FILE_HOSTS": "example.com",
			"CHAT_DB_URL": "postgres://x", "FILE_ROOM_WINDOW": "60m", "TURN_LOG_DIR": dir})
		e.b.room = &khoPhongGia{fs: []attachment{{MessageID: "1", Kind: "file", URL: "https://f.example.com/tep-1", FileName: "Đề.docx", SentAt: now}}}
		s.noiTep(e.b.files, true)
		cbs := e.hoi(tc.room, "r-"+tc.room, "@bot đối chiếu lại câu trả lời trước với đáp án")
		paths, _, _ := ea.snap()
		_, head, last := anhReq(t, e.up.bodyN(t, 0))
		gotKho := strings.Contains(last[0].Text, "[TÀI LIỆU KHO «TDS MT-024» · TDS-MT024#1]")
		if gotKho != tc.kho || slices.Contains(paths, "/v1/ask") || strings.Contains(head[0].Content, defaultFileKhoPrompt) != tc.kho {
			t.Errorf("phòng %s: đoạn kho %v (muốn %v), EAIS %v", tc.room, gotKho, tc.kho, paths)
		}
		want, path := defaultConvFileLabel, "hội thoại"
		if tc.kho {
			want, path = defaultConvKhoLabel, "hội thoại + kho"
		}
		if len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], want+"\n") || fmt.Sprint(docTurns(t, dir)[0]["duong"]) != path {
			t.Errorf("phòng %s: nhãn / đường: %+v %v", tc.room, cbs, docTurns(t, dir)[0]["duong"])
		}
	}
}

// Mã chung (đọc từ ảnh) chỉ vào câu LIÊN QUAN (cụm hai âm tiết ngoài khung câu hỏi, hoặc từ Latin chung), không vào mọi câu (CHAM-WPA-S1: mỗi câu ~60
// đoạn, ≤ 6 của chính câu ⇒ model bỏ số đã đưa). Chặn: câu khác chức năng; cụm khung "vì sao / sử dụng / kết hợp" không tính là liên quan.
func TestRelatedTo(t *testing.T) {
	ev := func(name, text string) khoEvidence {
		e := khoEvidence{Text: text}
		e.Source.Name = name
		return e
	}
	// thân = dòng #1 THẬT của TDS trong kho (câu khuôn "tên đầy đủ… thẩm quyền cao hơn đồ án…") — soát M1: dữ liệu giả cắt câu khuôn đã che lỗi
	khuon := func(code string) string {
		return code + " — chức năng: x. Tên đầy đủ trên TDS: " + code + " Agent. Hãng: X. Tài liệu gốc: TDS của nhà sản xuất (thẩm quyền cao hơn đồ án, báo cáo, ghi chú)."
	}
	tdsU := ev("TDS U-6299 — Rheology Modifier (tạo đặc HEUR (cắt thấp – trung bình))", khuon("U-6299"))
	tdsWax := ev("TDS WAX 2515 — 2515 Matte hardening wax emulsion (nhũ tương sáp PE, mờ, tăng cứng)", "")
	tdsPH := ev("TDS OS-196 — Multi Functional Agent (trung hoà / chỉnh pH)", "")
	for _, tc := range []struct {
		q    string
		e    khoEvidence
		want bool
	}{
		{"Câu 9: Vì sao lại sử dụng kết hợp 2 loại tạo đặc.", tdsU, true},
		{"Câu 5: Vì sao khi nghĩ đến việc cải thiện độ cứng lại thay đổi wax.", tdsWax, true},
		{"Câu 3: Vì sao pH của sơn lại phải điều chỉnh trong khoảng 8-9.", tdsPH, true},
		{"Câu 10: Các nguyên nhân có thể gây hiện tượng hố bom", tdsU, false},
		{"Câu 9: Vì sao lại sử dụng kết hợp 2 loại tạo đặc.", tdsWax, false},
		{"Câu 1: Vì sao lại sử dụng kết hợp trong công thức", ev("Tài liệu: vì sao lại sử dụng kết hợp trong công thức", ""), false},
		// soát N1 (d): tiền tố mã "MT" và âm tiết Việt không dấu ("cao") không phải từ Latin chung
		{"Câu 8: Nếu chỉ dùng chống thối MT CIDE 320 thì đủ không", ev("TDS MT-024 — MT-024 Defoaming Agent (phá bọt)", ""), false},
		{"Câu 3: Vì sao độ bóng cao hơn", ev("TDS U-6920 — Rheology Modifier (tạo đặc HEUR (cắt cao))", khuon("U-6920")), false},
		// soát M1: câu khuôn trong thân đoạn không được làm "liên quan" ("cao hơn", "đầy đủ")
		{"Câu 3: Vì sao độ bóng cao hơn", ev("TDS SG-120W — Rheology control agent (chống chảy / chống lắng)", khuon("SG-120W")), false},
		{"Câu 8: Nếu chỉ dùng 1 loại chống thối thì có cung cấp đầy đủ tính năng ko", ev("TDS OS-196 — Multi Functional Agent (trung hoà / chỉnh pH)", khuon("OS-196")), false},
		// soát M2: "theo TDS" không khớp mọi tên TDS; từ Latin chỉ so với TÊN, không với thân
		{"Câu 4: Theo TDS thì liều bao nhiêu", tdsWax, false},
		{"Câu 5: wax có tác dụng gì", ev("TDS F45 — leveling agent (láng mặt)", "dùng cùng wax"), false},
		// soát vòng 5: lối cụm hai âm tiết cũng bỏ mã — "nhựa PA-4855" không khớp tên có "nhựa PA-4853" qua cụm "nhựa pa"
		{"Câu 4: So sánh nhựa PA-4855 với mẫu khác", ev("TDS OS-196 — chỉnh pH cho nhựa PA-4853", ""), false},
		// soát N5: câu ở dạng NFD (docx) vẫn nhận cụm "tạo đặc"
		{norm.NFD.String("Câu 9: Vì sao lại sử dụng kết hợp 2 loại tạo đặc."), tdsU, true},
	} {
		if got := relatedTo(tc.q, tc.e); got != tc.want {
			t.Errorf("relatedTo(%q, %q) = %v, muốn %v", tc.q, tc.e.Source.Name, got, tc.want)
		}
	}
}

// Nối dây của lọc mã chung ở lượt từng câu: mã chung (ở đây đến từ câu gọi bot) chỉ vào câu liên quan, tối đa 2 đoạn CÓ NỘI DUNG của chính tài liệu
// mã; câu không liên quan không nhận đoạn của mã đó. Đột biến "đưa mọi mã chung vào mọi câu" phải làm test ĐỎ.
func TestTraTungCauLocMaChung(t *testing.T) {
	doc := docxCau(t, "Câu 1: Vì sao dùng hai loại tạo đặc?", "Câu 2: Nguyên nhân gây hố bom?", "Câu 3: Hàm lượng rắn ảnh hưởng gì?")
	var e *tenv
	model := modelTheo(&e, func(body string) (int, string) {
		for _, n := range []string{"1", "2", "3"} {
			if strings.Contains(body, `[CÂU CẦN TRẢ LỜI] Câu `+n+`:`) {
				return http.StatusOK, "Câu " + n + ". đáp."
			}
		}
		return http.StatusOK, "một lượt"
	})
	var ea *recorder
	eais := func(n int, w http.ResponseWriter, _ *http.Request) {
		var q struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(ea.bodyN(t, n-1), &q) // bộ ghi đã đọc hết thân trước khi gọi hàm trả lời
		ev := []map[string]any{{"id": "CAU#" + q.Text, "kind": "passage", "text": "đoạn của " + q.Text, "source": map[string]any{"name": "Đồ án"}}}
		if q.Text == "U-6299" { // hạng 1 là tài liệu khác, hạng 2 là dòng "Nguồn:", rồi mới tới đoạn số liệu của chính TDS (giống kho thật, soát N1)
			tds := map[string]any{"name": "TDS U-6299 — Rheology Modifier (tạo đặc HEUR (cắt thấp – trung bình))"}
			ev = []map[string]any{{"id": "KO-DE-AN-BANG-3-5@v1#0", "kind": "passage", "text": "Bảng 3.5 công thức", "source": map[string]any{"name": "Đồ án — Bảng 3.5"}},
				{"id": "TDS-U-6299@v1#0", "kind": "passage", "text": "Nguồn: tệp «U6299.pdf», trang 1; trích máy", "source": tds},
				{"id": "TDS-U-6299@v1#4", "kind": "passage", "text": "Liều dùng 0,2–1,0 %", "source": tds},
				{"id": "TDS-U-6299@v1#5", "kind": "passage", "text": "Độ nhớt Brookfield", "source": tds},
				{"id": "TDS-U-6299@v1#6", "kind": "passage", "text": "đoạn thứ ba", "source": tds}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"evidence": ev})
	}
	s := newAnhSrv(t, traAnh(doc))
	e, ea = cauLai(t, eais, model, map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	e.hoiAnh("2", "r-1", "@bot trả lời các câu sau, công thức dùng U-6299", tepKem("a.docx", "quoted"))
	got := map[string]string{}
	for i := range e.up.hits() {
		b := string(e.up.bodyN(t, i))
		for _, n := range []string{"1", "2", "3"} {
			if strings.Contains(b, `[CÂU CẦN TRẢ LỜI] Câu `+n+`:`) {
				got[n] = b
			}
		}
	}
	if len(got) != 3 {
		t.Fatalf("thiếu lời gọi từng câu: %d", len(got))
	}
	// câu 1: đúng 2 đoạn CÓ NỘI DUNG của chính TDS (#4, #5) — không dòng "Nguồn:" (#0), không đoạn thứ ba (#6), không tài liệu khác
	if !strings.Contains(got["1"], "TDS-U-6299@v1#4") || !strings.Contains(got["1"], "TDS-U-6299@v1#5") || strings.Contains(got["1"], "TDS-U-6299@v1#0]") ||
		strings.Contains(got["1"], "TDS-U-6299@v1#6") || strings.Contains(got["1"], "KO-DE-AN-BANG-3-5") {
		t.Error("câu 1 (tạo đặc) phải có đúng 2 đoạn có nội dung của chính TDS U-6299")
	}
	for _, n := range []string{"2", "3"} {
		if strings.Contains(got[n], "TDS-U-6299@") {
			t.Errorf("câu %s không liên quan mà nhận đoạn của mã chung", n)
		}
	}
}

// Nhật ký lượt ghi số lần thử của từng câu tra kho: EAIS bận (503) rồi được ⇒ lan_thu = 2 (để thấy câu chậm vì hạn mức phía sau mà không cần log EAIS).
func TestNhatKyLanThuKho(t *testing.T) {
	old := khoRetry
	khoRetry = []time.Duration{time.Millisecond, time.Millisecond, 0}
	t.Cleanup(func() { khoRetry = old })
	doc := docxCau(t, "Câu 1: Vì sao dùng thêm phá bọt?")
	ok := eaisKho(http.StatusOK)
	dir := t.TempDir()
	s := newAnhSrv(t, traAnh(doc))
	e, _ := cauLai(t, func(n int, w http.ResponseWriter, r *http.Request) {
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		ok(n, w, r)
	}, chatOK("đáp"), map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com", "TURN_LOG_DIR": dir})
	s.noiTep(e.b.files, true)
	e.hoiAnh("2", "r-1", "trả lời câu trong tệp", tepKem("a.docx", "quoted"))
	var tries []string
	for _, k := range docTurns(t, dir)[0]["kho"].([]any) {
		tries = append(tries, fmt.Sprint(k.(map[string]any)["lan_thu"]))
	}
	slices.Sort(tries)
	if !slices.Equal(tries, []string{"1", "2"}) {
		t.Errorf("lan_thu theo câu tra: %v, muốn [1 2]", tries)
	}
	// doan_dua: đoạn thực sự vào lời gọi model (đề 1 câu đi đường addKho: một phần tử cho cả lượt) — phễu kiểm định dùng để tách lỗi tầng tra với tầng model
	g, _ := docTurns(t, dir)[0]["doan_dua"].([]any)
	if len(g) != 1 || len(g[0].(map[string]any)["doan"].([]any)) == 0 {
		t.Errorf("doan_dua: %v, muốn 1 phần tử có đoạn", g)
	}
}

// Khử trùng câu tra theo mã (soát M3): mã của câu viết "W6169" và mã chung viết "W-6169" chỉ tra MỘT lần — tra hai lần làm nặng thêm 429 phía sau.
func TestTraTungCauKhuTrungMa(t *testing.T) {
	doc := docxCau(t, "Câu 1: Vì sao dùng W6169?", "Câu 2: Vì sao dùng MT245?", "Câu 3: pH bao nhiêu?")
	var e *tenv
	model := modelTheo(&e, func(string) (int, string) { return http.StatusOK, "Câu 1. đáp." })
	s := newAnhSrv(t, traAnh(doc))
	dir := t.TempDir()
	e, ea := cauLai(t, eaisKho(http.StatusOK), model, map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com", "TURN_LOG_DIR": dir})
	s.noiTep(e.b.files, true)
	e.hoiAnh("2", "r-1", "@bot trả lời các câu sau, công thức có W-6169 và MT-245", tepKem("a.docx", "quoted"))
	// doan_dua theo từng câu của đề: đủ 3 câu, đúng số câu, mỗi câu có đoạn
	var qs []string
	for _, x := range docTurns(t, dir)[0]["doan_dua"].([]any) {
		if m := x.(map[string]any); len(m["doan"].([]any)) > 0 {
			qs = append(qs, m["cau"].(string))
		}
	}
	if !slices.Equal(qs, []string{"1", "2", "3"}) {
		t.Errorf("doan_dua theo câu: %v, muốn [1 2 3]", qs)
	}
	n := 0
	for _, q := range evidenceTexts(t, ea) {
		if k := codeKey(strings.SplitN(q, "|", 2)[0]); k == "W6169" || k == "MT245" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("mã W6169 / MT245 tra %d lần, muốn mỗi mã 1 lần (2): %q", n, evidenceTexts(t, ea))
	}
}

// codeChunks (soát M4): id tài liệu không phiên bản có dạng "mã#vị-trí" — số vị trí không được khớp nhầm mã số trơn; dòng "Nguồn:" bỏ; tối đa n đoạn.
func TestCodeChunks(t *testing.T) {
	e := func(id, text string) khoEvidence { return khoEvidence{ID: id, Text: text} }
	ev := []khoEvidence{e("KO-DE-AN-C3#2515", "đoạn ở vị trí 2515"), e("TDS-WAX-2515@v1#0", "Nguồn: tệp «2515.pdf»"), e("TDS-WAX-2515@v1#4", "PE wax"),
		e("TDS-WAX-2515@v1#5", "hạt 1–3 μm"), e("TDS-WAX-2515@v1#6", "đoạn ba")}
	var ids []string
	for _, c := range codeChunks("2515", ev, 2) {
		ids = append(ids, c.ID)
	}
	if !slices.Equal(ids, []string{"TDS-WAX-2515@v1#4", "TDS-WAX-2515@v1#5"}) {
		t.Errorf("codeChunks: %v", ids)
	}
}

// byKey (soát vòng 5): mã chung "W-6169" bị khử trùng vào câu tra "W6169" của câu 1 — câu 2 (thấm ướt) vẫn phải nhận đoạn của mã đó qua mã chuẩn,
// không lặng lẽ mất. Cùng lúc, cụm hai âm tiết bỏ mã: "Theo TDS MT-245" không khớp tên TDS của mã khác.
func TestTraTungCauByKey(t *testing.T) {
	doc := docxCau(t, "Câu 1: Vì sao dùng W6169?", "Câu 2: Vì sao cần chất thấm ướt?", "Câu 3: Theo TDS MT-245 thì liều bao nhiêu?")
	var e *tenv
	model := modelTheo(&e, func(string) (int, string) { return http.StatusOK, "Câu 1. đáp." })
	var ea *recorder
	eais := func(n int, w http.ResponseWriter, _ *http.Request) {
		var q struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(ea.bodyN(t, n-1), &q)
		ev := []map[string]any{{"id": "CAU#" + q.Text, "kind": "passage", "text": "đoạn", "source": map[string]any{"name": "Đồ án"}}}
		switch q.Text {
		case "W6169", "W-6169":
			ev = []map[string]any{{"id": "TDS-W-6169@v1#4", "kind": "passage", "text": "thấm ướt nền", "source": map[string]any{"name": "TDS W-6169 — Wetting Agent (thấm ướt nền)"}}}
		case "MT-024":
			ev = []map[string]any{{"id": "TDS-MT-024@v1#4", "kind": "passage", "text": "phá bọt", "source": map[string]any{"name": "TDS MT-024 — Defoaming Agent (phá bọt)"}}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"evidence": ev})
	}
	s := newAnhSrv(t, traAnh(doc))
	e, ea = cauLai(t, eais, model, map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	e.hoiAnh("2", "r-1", "@bot trả lời các câu sau, công thức có W-6169 và MT-024", tepKem("a.docx", "quoted"))
	got := map[string]string{}
	for i := range e.up.hits() {
		b := string(e.up.bodyN(t, i))
		for _, n := range []string{"1", "2", "3"} {
			if strings.Contains(b, `[CÂU CẦN TRẢ LỜI] Câu `+n+`:`) {
				got[n] = b
			}
		}
	}
	if !strings.Contains(got["2"], "TDS-W-6169@v1#4") {
		t.Error("câu 2 (thấm ướt) phải nhận đoạn của mã chung W-6169 qua mã chuẩn (byKey)")
	}
	if strings.Contains(got["3"], "TDS-MT-024@") {
		t.Error(`câu 3 ("Theo TDS MT-245") không được nhận TDS MT-024 qua cụm "tds mt"`)
	}
}
