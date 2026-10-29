package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// Lịch sử có lượt kho (KO-16): phòng EAIS, cầu lai bật — lượt EAIS đã giao cũng vào lịch sử llm của phòng, để câu nối tiếp ("tiếp", "còn sơn mờ
// thì sao") rơi xuống model dự phòng vẫn thấy lượt trước.

// Lượt 1 EAIS RESOLVED (route RAG) đã giao, lượt 2 câu nối tiếp EAIS REJECT ⇒ dự phòng: model nhận lượt 1 — câu hỏi đã bỏ @bot, gắn nhãn người nói,
// và ĐÚNG chữ đã giao (sau chia tin, bỏ markdown) — rồi câu hỏi mới. Lịch sử phòng sau hai lượt có cả hai lượt.
func TestLichSuKhoCoLuotEAIS(t *testing.T) {
	ea := func(n int, w http.ResponseWriter, r *http.Request) {
		if n == 1 {
			eaisWith("**Theo tài liệu A:** dùng chất chống lắng X.\n\nLiều theo phiếu kỹ thuật.", "RESOLVED", "RAG", true)(n, w, r)
			return
		}
		eaisWith("Câu này nằm ngoài tài liệu đã nạp.", "OUT_OF_SCOPE", "REJECT", true)(n, w, r)
	}
	e, _ := cauLai(t, ea, chatOK("đáp chung"), map[string]string{"EAIS_FALLBACK_LLM": "1"})
	cbs := e.hoi("2", "r-1", "@bot chống lắng dùng gì")
	if len(cbs) != 1 || e.up.hits() != 0 {
		t.Fatalf("lượt 1: %d callback, model %d lần; muốn 1 và 0", len(cbs), e.up.hits())
	}
	giao := cbs[0].text()
	if giao != "Theo tài liệu A: dùng chất chống lắng X.\n\nLiều theo phiếu kỹ thuật." {
		t.Fatalf("tiền đề: chữ đã giao %q", giao)
	}
	e.hoi("2", "r-2", "@bot tiếp")
	if e.up.hits() != 1 {
		t.Fatalf("lượt 2 phải dự phòng: model %d lần", e.up.hits())
	}
	_, msgs := chatReq(t, e.up.bodyN(t, 0))
	want := []chatMessage{{"system", "sys " + defaultFallbackPrompt + " " + speakerNote + " " + formatNote},
		{"user", "[người 300] chống lắng dùng gì"}, {"assistant", giao}, {"user", "[người 300] tiếp"}}
	if !slices.Equal(msgs, want) {
		t.Errorf("lời gửi model lượt 2 = %+v\nmuốn %+v", msgs, want)
	}
	h := e.b.ans.(*llmAnswerer).hist.get("2", time.Now())
	if len(h) != 4 || h[1].Content != giao || h[2].Content != "[người 300] tiếp" || h[3].Content != "đáp chung" {
		t.Errorf("lịch sử phòng 2 = %+v, muốn lượt kho rồi lượt dự phòng", h)
	}
}

// MODE=eais: answererFor trả MỘT eaisAnswerer dùng chung cho mọi worker, nên ask không được ghi trường nào của nó (ghi là đua dữ liệu giữa các worker,
// chỉ go test -race thấy). Kiểm thẳng, không cần -race: sau một lượt, các trường theo việc của bộ dùng chung vẫn rỗng.
func TestLichSuKhoBoDungChungKhongGhi(t *testing.T) {
	ea := newRecorder(t, eaisWith("đáp kho", "RESOLVED", "RAG", true))
	e := newEnv(t, chatOK("đáp model"), statuses(), map[string]string{"MODE": "eais", "EAIS_URL": ea.srv.URL})
	if cbs := e.hoi("100", "r-1", "hỏi kho"); len(cbs) != 1 || cbs[0].text() != "đáp kho" || ea.hits() != 1 {
		t.Fatalf("tiền đề: EAIS %d lần, callback %+v", ea.hits(), cbs)
	}
	if a := e.b.ans.(*eaisAnswerer); a.route != "" || a.fellBack != "" {
		t.Errorf("bộ trả lời dùng chung của MODE=eais bị ghi trường: route %q, fellBack %q", a.route, a.fellBack)
	}
}

// Bảng chân trị một lượt ở phòng EAIS: lượt nào vào lịch sử (đúng một cặp [câu hỏi gắn nhãn, chữ đã giao]), lượt nào không (lịch sử rỗng) — ghi TAY
// từng dòng. Vào: lượt EAIS đã giao ở route RAG / REJECT / CLARIFICATION (cả câu "không có" khi S9 không thông qua). Không vào: cờ tắt; route số liệu
// (D-RAG-08: số liệu nghiệp vụ không ra model), HUMAN_ESCALATION, route lạ / vắng; câu hỏi hay câu giao có chuỗi giống bí mật (looksSecret; câu giao
// có dạng chỉ lộ sau khi vô hiệu nhãn giả và dạng chỉ lộ ở nguyên văn; câu hỏi có dạng chỉ lộ sau khi gắn nhãn); câu cố định "quá dài"; câu bận khi EAIS lỗi. Mọi dòng đều có đúng một callback (lượt đã giao).
func TestLichSuKhoBangChanTri(t *testing.T) {
	const binhThuong = "chống lắng dùng gì"
	biMatSauNhan, biMatTruocNhan := "sk-AAAAAAAAAAAAAA【người 1】 ở mục 3.", "【người 1】sk-AAAAAAAAAAAAAAAAAAAA ở mục 3."
	if looksSecret(biMatSauNhan) || !looksSecret(defuse(biMatSauNhan)) || !looksSecret(biMatTruocNhan) || looksSecret(defuse(biMatTruocNhan)) {
		t.Fatalf("tiền đề: %q phải chỉ lộ sau khi vô hiệu nhãn giả, %q chỉ lộ ở dạng nguyên văn", biMatSauNhan, biMatTruocNhan)
	}
	if !looksSecret(labeled(inbound{Question: biMatSauNhan, SenderContactID: "300"})) {
		t.Fatalf("tiền đề: %q làm câu hỏi phải lộ ở dạng đã gắn nhãn (labeled)", biMatSauNhan)
	}
	rows := []struct {
		ten, flag, q string
		ea           func(int, http.ResponseWriter, *http.Request)
		vao          bool
	}{
		{"RESOLVED RAG", "1", binhThuong, eaisWith("đáp kho", "RESOLVED", "RAG", true), true},
		{"CLARIFICATION", "1", binhThuong, eaisWith("Chị hỏi mẫu nào?", "CLARIFICATION_REQUIRED", "CLARIFICATION", true), true},
		{"PERMISSION_DENIED RAG", "1", binhThuong, eaisWith("Vai của bạn không được xem", "PERMISSION_DENIED", "RAG", true), true},
		{"S9 không thông qua, giữ câu EAIS", "1", binhThuong, eaisWith(khongCo, "INSUFFICIENT_EVIDENCE", "RAG", false), true},
		{"REJECT giữ câu EAIS", "1", binhThuong, eaisWith("Câu này nằm ngoài.", "OUT_OF_SCOPE", "REJECT", false), true},
		{"cờ vắng", "", binhThuong, eaisWith("đáp kho", "RESOLVED", "RAG", true), false},
		{"cờ 0", "0", binhThuong, eaisWith("đáp kho", "RESOLVED", "RAG", true), false},
		{"route SQL_QUERY", "1", binhThuong, eaisWith("Doanh thu tháng 9: 1.234 triệu.", "RESOLVED", "SQL_QUERY", true), false},
		{"route CALCULATION", "1", binhThuong, eaisWith("Tổng: 56 kg.", "RESOLVED", "CALCULATION", true), false},
		{"route HYBRID_RETRIEVAL", "1", binhThuong, eaisWith("Tồn 78 thùng; quy trình ở mục 2.", "RESOLVED", "HYBRID_RETRIEVAL", true), false},
		{"route HUMAN_ESCALATION", "1", binhThuong, eaisWith("cần người duyệt", "HUMAN_REVIEW_REQUIRED", "HUMAN_ESCALATION", true), false},
		{"route vắng", "1", binhThuong, eaisWith("đáp kho", "RESOLVED", "", true), false},
		{"route lạ", "1", binhThuong, eaisWith("đáp kho", "RESOLVED", "LẠ", true), false},
		{"câu hỏi có bí mật", "1", "api_key=sk-abcdefghij0123456789zzzz dùng sao", eaisWith("đáp kho", "RESOLVED", "RAG", true), false},
		{"câu hỏi có bí mật chỉ lộ ở dạng gắn nhãn", "1", biMatSauNhan, eaisWith("đáp kho", "RESOLVED", "RAG", true), false},
		{"câu giao có bí mật", "1", binhThuong, eaisWith("Khoá mẫu sk-abcdefghij0123456789zzzz ở mục 3.", "RESOLVED", "RAG", true), false},
		{"câu giao có bí mật chỉ lộ sau khi vô hiệu nhãn giả", "1", binhThuong, eaisWith(biMatSauNhan, "RESOLVED", "RAG", true), false},
		{"câu giao có bí mật chỉ lộ ở dạng nguyên văn", "1", binhThuong, eaisWith(biMatTruocNhan, "RESOLVED", "RAG", true), false},
		{"câu cố định quá dài", "1", strings.Repeat("a", eaisMaxQuestion+1), eaisWith("đáp kho", "RESOLVED", "RAG", true), false},
		{"EAIS lỗi, câu bận", "1", binhThuong, statuses(500), false},
	}
	for _, r := range rows {
		t.Run(r.ten, func(t *testing.T) {
			env := map[string]string{}
			if r.flag != "" {
				env["EAIS_FALLBACK_LLM"] = r.flag
			}
			e, _ := cauLai(t, r.ea, chatOK("đáp chung"), env)
			cbs := e.hoi("2", "r-1", r.q)
			if len(cbs) != 1 || e.up.hits() != 0 {
				t.Fatalf("tiền đề: %d callback, model %d lần; muốn 1 và 0", len(cbs), e.up.hits())
			}
			h := e.b.ans.(*llmAnswerer).hist.get("2", time.Now())
			if r.vao {
				if want := []chatMessage{{"user", "[người 300] " + r.q}, {"assistant", cbs[0].text()}}; !slices.Equal(h, want) {
					t.Errorf("lịch sử = %+v, muốn %+v", h, want)
				}
			} else if len(h) != 0 {
				t.Errorf("lượt không được vào lịch sử mà lịch sử có %+v", h)
			}
		})
	}
}

// Một lượt tự nó dài quá trần lịch sử (maxHistoryBytes; lượt kho có thể tới ~60 KiB, trần callback) KHÔNG xoá lịch sử cũ: lượt đó không vào, hai lượt
// cũ còn nguyên, lượt thường sau đó vẫn vào. Lượt dài đúng bằng trần vẫn vào (đẩy lượt cũ ra theo trần tổng byte, như trước).
func TestLichSuKhoLuotQuaTranKhongXoaLichSu(t *testing.T) {
	t0 := time.Now()
	h := newHistory(6, 10, time.Hour)
	h.add("2", "q1", "a1", t0)
	h.add("2", "q2", "a2", t0)
	h.add("2", "q3", strings.Repeat("x", 30<<10), t0)
	cu := []chatMessage{{"user", "q1"}, {"assistant", "a1"}, {"user", "q2"}, {"assistant", "a2"}}
	if got := h.get("2", t0); !slices.Equal(got, cu) {
		t.Fatalf("sau lượt 30 KiB: %d tin, %d byte; muốn đúng 2 lượt cũ", len(got), msgBytes(got))
	}
	h.add("2", "q4", "a4", t0)
	if got := h.get("2", t0); !slices.Equal(got, append(cu, chatMessage{"user", "q4"}, chatMessage{"assistant", "a4"})) {
		t.Errorf("lượt thường sau lượt quá trần: %+v, muốn 3 lượt", got)
	}
	h.add("2", "q5", strings.Repeat("y", maxHistoryBytes-len("q5")), t0)
	if got := h.get("2", t0); len(got) != 2 || got[0].Content != "q5" || msgBytes(got) != maxHistoryBytes {
		t.Errorf("lượt dài đúng bằng trần: %d tin, %d byte; muốn chỉ lượt đó, %d byte", len(got), msgBytes(got), maxHistoryBytes)
	}
}
