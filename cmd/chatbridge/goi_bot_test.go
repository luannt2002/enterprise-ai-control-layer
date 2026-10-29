package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// Dấu gọi bot (KO-15): ứng dụng chat thay mỗi chỗ tag bot trong question bằng đúng "@bot". Cầu bỏ dấu gọi trước khi hỏi EAIS / model.

// eaisText đọc text của yêu cầu thứ i mà EAIS giả nhận.
func eaisText(t *testing.T, ea *recorder, i int) string {
	t.Helper()
	var sent struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(ea.bodyN(t, i), &sent); err != nil {
		t.Fatal(err)
	}
	return sent.Text
}

// EAIS nhận ĐÚNG câu không có "@bot" (so với chính câu đó viết không có dấu gọi); "@botanic", "@bota", "a@bot.vn", "@An" giữ nguyên.
func TestGoiBotBoTruocKhiHoiEAIS(t *testing.T) {
	for q, want := range map[string]string{
		"@bot tại sao bề mặt bị rỗ?":               "tại sao bề mặt bị rỗ?",
		"Cho hỏi @bot giá bao nhiêu":               "Cho hỏi giá bao nhiêu",
		"@bot hỏi @An giúp":                        "hỏi @An giúp",
		"hỏi giúp @bot":                            "hỏi giúp",
		"hỏi @bot\ngiúp":                           "hỏi\ngiúp",
		"@bot, cho hỏi lịch họp":                   "cho hỏi lịch họp", // dấu câu thừa ở đầu sau khi bỏ dấu gọi bị cắt (KO-15 lượt 2)
		"(@bot) hỏi giờ họp":                       "hỏi giờ họp",
		"@bot@bot hỏi giờ họp":                     "hỏi giờ họp",
		"@bot (gấp) hỏi giờ họp":                   "(gấp) hỏi giờ họp",
		"@bot -5 độ thì sao":                       "-5 độ thì sao",
		"@bot  @bot   hai lần\n@bot dòng hai":      "hai lần\ndòng hai",
		"@botanic là gì":                           "@botanic là gì",
		"@bota ơi":                                 "@bota ơi",
		"gửi về a@bot.vn được không":               "gửi về a@bot.vn được không",
		"câu không gọi   giữ nguyên  khoảng trắng": "câu không gọi   giữ nguyên  khoảng trắng",
	} {
		e, ea := cauLai(t, eaisWith("đáp kho", "RESOLVED", "RAG", true), chatOK("đáp chung"), nil)
		cbs := e.hoi("2", "r-1", q)
		if ea.hits() != 1 || e.up.hits() != 0 || len(cbs) != 1 {
			t.Fatalf("%q: EAIS %d, model %d, callback %d", q, ea.hits(), e.up.hits(), len(cbs))
		}
		if got := eaisText(t, ea, 0); got != want {
			t.Errorf("%q: EAIS nhận %q, muốn %q", q, got, want)
		}
	}
}

// Câu chỉ là lời gọi (rỗng sau khi bỏ dấu gọi, dấu câu, emoji; hoặc chỉ một thán từ gọi): KHÔNG hỏi EAIS, KHÔNG hỏi model — kể cả phòng EAIS có cầu
// lai bật và phòng llm —, trả đúng CALL_ONLY_REPLY, không ghi lịch sử. Lời chào có nội dung ("chào bạn", "hello") vẫn đi đường thường.
func TestGoiBotChiLoiGoiKhongHoiAi(t *testing.T) {
	for _, room := range []string{"2", "5"} {
		for _, q := range []string{"@bot", "@bot ơi", "@bot alo", "@bot a lô!", "@bot Ê", "@bot nè 🙏", "@bot ???", "  @bot  ", "@bot\n@bot ơi",
			"@bot alooo", "@bot aloo", "@bot ơi ơi", "@bot@bot"} {
			e, ea := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
			cbs := e.hoi(room, "r-1", q)
			if ea.hits() != 0 || e.up.hits() != 0 || len(cbs) != 1 || !slices.Equal(cbs[0].Answers, []string{defaultCallOnlyReply}) {
				t.Errorf("phòng %s, %q: EAIS %d, model %d, callback %+v; muốn 0, 0 và câu hỏi lại", room, q, ea.hits(), e.up.hits(), cbs)
			}
			if h := e.b.ans.(*llmAnswerer).hist.get(room, time.Now()); len(h) != 0 {
				t.Errorf("phòng %s, %q: câu chỉ lời gọi mà lịch sử có %+v", room, q, h)
			}
			if !strings.Contains(e.logs.String(), `"kết cục"=answered`) || !strings.Contains(e.logs.String(), "câu_cố_định=call_only") {
				t.Errorf("phòng %s, %q: dòng việc xong thiếu câu_cố_định=call_only (kết cục vẫn answered):\n%s", room, q, e.logs)
			}
		}
		for _, q := range []string{"@bot chào bạn", "@bot hello", "@bot ơi cho hỏi giờ họp", "@bot aloe là gì"} {
			e, ea := cauLai(t, eaisWith("đáp kho", "RESOLVED", "RAG", true), chatOK("đáp chung"), nil)
			if cbs := e.hoi(room, "r-1", q); ea.hits()+e.up.hits() != 1 || len(cbs) != 1 || cbs[0].text() == defaultCallOnlyReply {
				t.Errorf("phòng %s, %q: lời chào có nội dung phải đi đường thường; EAIS %d, model %d, callback %+v", room, q, ea.hits(), e.up.hits(), cbs)
			}
			if !strings.Contains(e.logs.String(), `câu_cố_định=""`) {
				t.Errorf("phòng %s, %q: câu thường phải có câu_cố_định rỗng:\n%s", room, q, e.logs)
			}
		}
	}
	e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"CALL_ONLY_REPLY": "Hỏi gì ạ?"})
	if cbs := e.hoi("2", "r-1", "@bot"); len(cbs) != 1 || cbs[0].text() != "Hỏi gì ạ?" {
		t.Errorf("CALL_ONLY_REPLY tự đặt: callback %+v", cbs)
	}
}

// Phòng llm, và lượt dự phòng của phòng EAIS: model nhận câu không có "@bot"; lịch sử (cả lượt sau gửi lại cho model) không chứa "@bot".
func TestGoiBotBoTruocKhiHoiModel(t *testing.T) {
	for _, room := range []string{"5", "2"} {
		e, ea := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
		e.hoi(room, "r-1", "@bot tại sao bề mặt bị rỗ?")
		e.hoi(room, "r-2", "Cho hỏi @bot giá bao nhiêu")
		if e.up.hits() != 2 {
			t.Fatalf("phòng %s: model %d lần, muốn 2", room, e.up.hits())
		}
		if room == "2" && (eaisText(t, ea, 0) != "tại sao bề mặt bị rỗ?" || eaisText(t, ea, 1) != "Cho hỏi giá bao nhiêu") {
			t.Errorf("phòng 2: EAIS nhận %q, %q", eaisText(t, ea, 0), eaisText(t, ea, 1))
		}
		_, msgs := chatReq(t, e.up.bodyN(t, 1))
		if last := msgs[len(msgs)-1].Content; last != "[người 300] Cho hỏi giá bao nhiêu" {
			t.Errorf("phòng %s: model nhận %q", room, last)
		}
		for _, m := range msgs {
			if strings.Contains(m.Content, "@bot") {
				t.Errorf("phòng %s: lời gửi model còn @bot: %q", room, m.Content)
			}
		}
		for _, m := range e.b.ans.(*llmAnswerer).hist.get(room, time.Now()) {
			if strings.Contains(m.Content, "@bot") {
				t.Errorf("phòng %s: lịch sử còn @bot: %q", room, m.Content)
			}
		}
	}
}

// MODE=eais (mọi phòng hỏi EAIS): cũng bỏ dấu gọi, câu chỉ lời gọi cũng không hỏi EAIS.
func TestGoiBotCheDoEAIS(t *testing.T) {
	ea := newRecorder(t, eaisWith("đáp kho", "RESOLVED", "RAG", true))
	e := newEnv(t, chatOK("đáp model"), statuses(), map[string]string{"MODE": "eais", "EAIS_URL": ea.srv.URL})
	e.hoi("9", "r-1", "@bot tại sao bề mặt bị rỗ?")
	if ea.hits() != 1 || eaisText(t, ea, 0) != "tại sao bề mặt bị rỗ?" {
		t.Errorf("MODE=eais: EAIS %d lần, nhận %q", ea.hits(), eaisText(t, ea, 0))
	}
	if cbs := e.hoi("9", "r-2", "@bot ơi"); ea.hits() != 1 || len(cbs) != 1 || cbs[0].text() != defaultCallOnlyReply {
		t.Errorf("MODE=eais, chỉ lời gọi: EAIS %d lần, callback %+v", ea.hits(), cbs)
	}
}

// Câu trỏ tới ảnh / hình kèm theo (ca thật: ảnh kèm chú thích, payload không mang ảnh): KHÔNG hỏi EAIS, KHÔNG hỏi model — phòng EAIS có cầu lai bật và
// phòng llm —, trả đúng IMAGE_REF_REPLY, không ghi lịch sử, dòng việc xong có câu_cố_định=image_ref. Tiếng Việt ghép theo âm tiết nên "hình" / "ảnh"
// trong từ ghép ("tình hình", "mô hình", "ảnh hưởng", "hình thành"), "hình như" (= có vẻ), "anh" (đại từ) và "Ảnh 05" (tên tài liệu trong kho) đi đường thường.
func TestGoiBotTroToiAnhKhongHoiAi(t *testing.T) {
	that := "@bot tôi có công thức như hình trên, sau khi thử nghiệm thì lại có hiện tượng như hình trên. Bạn có thể giúp tôi tìm hiểu nguyên nhân được ko"
	for _, room := range []string{"2", "5"} {
		for _, q := range []string{that, "trong ảnh có gì", "Ảnh này bị gì", "hình trên bị gì vậy", "như hình em gửi", "xem ảnh giúp em",
			"theo hình thì sao", "@bot xem hình giúp em", "lỗi như ảnh", "mẫu ở hình\nnày là gì", "vết ở hi\u0300nh trên là gì", "Chào em. Ảnh này bị gì?"} {
			e, ea := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
			cbs := e.hoi(room, "r-1", q)
			if ea.hits() != 0 || e.up.hits() != 0 || len(cbs) != 1 || cbs[0].text() != defaultImageRefReply {
				t.Errorf("phòng %s, %q: EAIS %d, model %d, callback %+v; muốn 0, 0 và câu hỏi lại về ảnh", room, q, ea.hits(), e.up.hits(), cbs)
			}
			if h := e.b.ans.(*llmAnswerer).hist.get(room, time.Now()); len(h) != 0 {
				t.Errorf("phòng %s, %q: lịch sử có %+v", room, q, h)
			}
			if !strings.Contains(e.logs.String(), "câu_cố_định=image_ref") {
				t.Errorf("phòng %s, %q: dòng việc xong thiếu câu_cố_định=image_ref:\n%s", room, q, e.logs)
			}
		}
		for _, q := range []string{"với tình hình này thì xử lý sao", "tình hình trên", "mô hình này", "cấu hình này", "màn hình trên máy pha màu báo lỗi",
			"loại hình này", "địa hình này", "điển hình này", "vô hình trên bề mặt", "định hình trên khuôn", "tạo hình này",
			"vai trò của chất trợ tạo màng trong hình thành màng", "trong ảnh hưởng của nhiệt độ", "cần xem ảnh hưởng của độ ẩm", "như ảnh hưởng gì",
			"như hình thức", "trong hình dạng hạt", "sơn rạn trong ảnh 05 công thức gồm gì", "Hình như bề mặt bị rỗ", "@bot hình như bị lỗi",
			"anh xem giúp em", "nhờ anh này xem giúp", "anh trên nhóm hỏi gì", "ảnh hưởng này", "không ảnh hưởng gì"} {
			e, ea := cauLai(t, eaisWith("đáp kho", "RESOLVED", "RAG", true), chatOK("đáp chung"), nil)
			if cbs := e.hoi(room, "r-1", q); ea.hits()+e.up.hits() != 1 || len(cbs) != 1 || cbs[0].text() == defaultImageRefReply {
				t.Errorf("phòng %s, %q: không trỏ tới ảnh, phải đi đường thường; EAIS %d, model %d, callback %+v", room, q, ea.hits(), e.up.hits(), cbs)
			}
		}
	}
	e, _ := cauLai(t, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", true), chatOK("đáp chung"), map[string]string{"IMAGE_REF_REPLY": "Gõ nội dung ảnh giúp em."})
	if cbs := e.hoi("2", "r-1", "trong ảnh có gì"); len(cbs) != 1 || cbs[0].text() != "Gõ nội dung ảnh giúp em." {
		t.Errorf("IMAGE_REF_REPLY tự đặt: callback %+v", cbs)
	}
}

// Câu hỏi lại mặc định về ảnh KHÔNG mời người hỏi gõ công thức / tỉ lệ / số liệu nội bộ vào nhóm chat — chỉ xin mô tả hiện tượng và lúc xuất hiện.
func TestCauHoiLaiAnhKhongXinSoLieuNoiBo(t *testing.T) {
	for _, cam := range []string{"tỉ lệ", "tỷ lệ", "công thức", "%", "thành phần"} {
		if strings.Contains(strings.ToLower(defaultImageRefReply), cam) {
			t.Errorf("câu hỏi lại về ảnh xin %q: %q", cam, defaultImageRefReply)
		}
	}
}
