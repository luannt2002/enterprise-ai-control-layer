package pipeline

import (
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

// B2: câu hỏi tri thức nhiều ý — mỗi ý truy xuất riêng với cùng quyền và ngày hỏi, câu giao phủ từng ý, trích dẫn gộp không trùng,
// vết S6 kể các ý đã tách, S10 không báo câu giao lệch bản nháp.
func TestKnowledgeNhieuY(t *testing.T) {
	a, m := soTayAsk(t)
	for _, c := range []struct {
		vai, cau string
		chua     []string
		tai      []string // tài liệu phải có trong trích dẫn
	}{
		{"nhan-vien", "Theo quy trình mua sắm, cần mấy báo giá và khoản trên 50 triệu ai duyệt?", []string{"hai nhà cung cấp", "Giám đốc điều hành"}, []string{"QT-MUA-SAM"}},
		{"quan-tri", "Theo quy định, nghỉ phép phải báo trước bao lâu và mật khẩu quản trị đổi sau bao nhiêu ngày?", []string{"5 ngày làm việc", "90 ngày"}, []string{"QT-NGHI-PHEP", "QT-BAO-MAT"}},
	} {
		m.Reset()
		out := hoiSoTay(t, a, c.vai, "c1", c.cau)
		r := out.Response
		if r.Outcome != contracts.OutcomeResolved || !r.Verdict.Pass {
			t.Errorf("%q: muốn RESOLVED, được %s %+v %q", c.cau, r.Outcome, r.Verdict, r.Answer)
			continue
		}
		for _, x := range c.chua {
			if !strings.Contains(r.Answer, x) {
				t.Errorf("%q: câu giao thiếu %q: %q", c.cau, x, r.Answer)
			}
		}
		var docs, ids []string
		for _, ci := range r.Citations {
			docs, ids = append(docs, ci.Source.DocumentID), append(ids, ci.EvidenceID)
		}
		for _, d := range c.tai {
			if !slices.Contains(docs, d) {
				t.Errorf("%q: trích dẫn thiếu %s: %v", c.cau, d, ids)
			}
		}
		if len(slices.Compact(slices.Sorted(slices.Values(ids)))) != len(ids) {
			t.Errorf("%q: trích dẫn trùng: %v", c.cau, ids)
		}
		if m.Calls() != 2 {
			t.Errorf("%q: mỗi ý một lần diễn đạt, muốn 2 lần gọi model, được %d", c.cau, m.Calls())
		}
		ex := strings.Join(out.Decision.Why.Execute.Reasons, "\n")
		if !strings.Contains(ex, "câu hỏi nhiều ý") || !strings.Contains(ex, "ý 1: ") || !strings.Contains(ex, "ý 2: ") {
			t.Errorf("%q: S6 phải kể các ý đã tách và truy xuất từng ý: %q", c.cau, out.Decision.Why.Execute.Reasons)
		}
		if s := strings.Join(out.Decision.Why.Respond.Reasons, "\n"); strings.Contains(s, traces.DeliveredMismatch) {
			t.Errorf("%q: S10 báo câu giao lệch bản nháp: %q", c.cau, s)
		}
	}
}

// Ý mà người hỏi không có tài liệu được đọc thì câu giao nói rõ ý đó chưa có — cùng câu "không có" như tài liệu không tồn tại (không lộ tồn tại
// tài liệu cấm, không lọt số của nó); các ý đều không có ⇒ INSUFFICIENT_EVIDENCE với đúng câu "không có" của một ý.
func TestKnowledgeNhieuYThieuY(t *testing.T) {
	a, _ := soTayAsk(t)
	cam := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, nghỉ phép phải báo trước bao lâu và mật khẩu quản trị đổi sau bao nhiêu ngày?").Response
	khong := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, nghỉ phép phải báo trước bao lâu và tên máy chủ đặt theo quy tắc nào?").Response
	nk := a.RT.Templates["no_knowledge"]
	for _, r := range []contracts.AskResponse{cam, khong} {
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "5 ngày làm việc") || !strings.Contains(r.Answer, "Về ý “") || !strings.Contains(r.Answer, nk) {
			t.Errorf("ý thiếu phải được nói rõ: %s %q", r.Outcome, r.Answer)
		}
		if strings.Contains(r.Answer, "90") || slices.ContainsFunc(r.Citations, func(c contracts.Citation) bool { return c.Source.DocumentID == "QT-BAO-MAT" }) {
			t.Errorf("lọt tài liệu người hỏi không được đọc: %q %v", r.Answer, r.Citations)
		}
	}
	het := hoiSoTay(t, a, "nhan-vien", "c1", "Theo quy định, tên máy chủ đặt theo quy tắc nào và căng tin mở cửa lúc nào?").Response
	if het.Outcome != contracts.OutcomeInsufficientEvidence || het.Answer != nk {
		t.Errorf("mọi ý đều không có: muốn INSUFFICIENT_EVIDENCE + %q, được %s %q", nk, het.Outcome, het.Answer)
	}
}

// Hai ý cùng được MỘT đoạn trả lời thì câu giao không lặp lại đoạn đó.
func TestKnowledgeNhieuYCungDoan(t *testing.T) {
	a, _ := soTayAsk(t)
	r := hoiSoTay(t, a, "quan-tri", "c1", "Mật khẩu quản trị dài bao nhiêu ký tự và mật khẩu quản trị đổi sau bao nhiêu ngày?").Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "16 ký tự") || !strings.Contains(r.Answer, "90 ngày") || strings.Count(r.Answer, "16 ký tự") != 1 {
		t.Errorf("muốn một lần đoạn mật khẩu, được %s %q", r.Outcome, r.Answer)
	}
}

// Hai ý cùng đoạn dẫn đầu thì không cần bằng chứng khác nhau — một lượt trả lời cho cả câu, MỘT lời gọi model, vết S6 nói vì sao
// không tách. Hai ý khác đoạn (TestKnowledgeNhieuY) vẫn mỗi ý một lời gọi.
func TestKnowledgeNhieuYCungDoanMotLoiGoi(t *testing.T) {
	a, m := soTayAsk(t)
	out := hoiSoTay(t, a, "quan-tri", "c1", "Mật khẩu quản trị dài bao nhiêu ký tự và mật khẩu quản trị đổi sau bao nhiêu ngày?")
	r := out.Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "16 ký tự") || !strings.Contains(r.Answer, "90 ngày") || m.Calls() != 1 {
		t.Errorf("muốn RESOLVED, đủ hai ý, 1 lời gọi model; được %s, %d lời gọi → %q", r.Outcome, m.Calls(), r.Answer)
	}
	if ex := strings.Join(out.Decision.Why.Execute.Reasons, "\n"); !strings.Contains(ex, "cùng đoạn dẫn đầu") || strings.Contains(ex, "ý 2: ") {
		t.Errorf("vết S6 phải nói các ý cùng đoạn dẫn đầu và không truy xuất từng ý để trả lời: %q", ex)
	}
}
