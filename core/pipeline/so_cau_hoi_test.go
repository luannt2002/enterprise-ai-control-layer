package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

// modelNhacSo diễn đạt bằng đoạn đầu và mở câu bằng dau — như model thật hay nhắc lại "Theo khoản 2 Điều 11" của câu hỏi.
type modelNhacSo struct{ dau string }

func (m modelNhacSo) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	e := req.Evidence[0]
	return contracts.Draft{Text: m.dau + e.Text, Model: "gia", Claims: []contracts.Claim{{Text: e.Text, EvidenceIDs: []string{e.ID}}}}, nil
}

// S9 đường tri thức: số người hỏi gõ ("khoản 2", "Điều 11") mà câu trả lời nhắc lại không phải số thiếu bằng chứng — không chặn oan. Số không có trong câu
// hỏi lẫn bằng chứng vẫn bị chặn (fallback_unverified), kể cả khi nó đứng cạnh số của câu hỏi.
func TestKnowledgeSoCauHoi(t *testing.T) {
	a, _ := soTayAsk(t)
	const cau = "Theo khoản 2 Điều 11 của quy định nghỉ phép, phải báo trước bao lâu?"
	for _, c := range []struct {
		dau  string
		want contracts.Outcome
	}{
		{"Theo khoản 2 Điều 11: ", contracts.OutcomeResolved},
		{"Theo khoản 2 Điều 77: ", contracts.OutcomeSystemFailure},  // 77 không có trong câu hỏi lẫn bằng chứng
		{"Theo khoản 2 Điều 211: ", contracts.OutcomeSystemFailure}, // "11" của câu hỏi không che được đuôi của số lớn hơn
	} {
		a.Deps.Model = modelNhacSo{c.dau}
		r := hoiSoTay(t, a, "nhan-vien", "c1", cau).Response
		if r.Outcome != c.want {
			t.Errorf("model mở câu %q: muốn %s, được %s %+v → %q", c.dau, c.want, r.Outcome, r.Verdict.Violations, r.Answer)
		}
	}
}

// Số được miễn chỉ là số người hỏi GÕ ở lượt này: câu model viết lại mang được "11" từ lượt trước (rào checkRewrite cho phép số của lịch sử), nhưng câu trả lời
// nhắc "Điều 11" mà bằng chứng không có thì vẫn bị chặn.
func TestKnowledgeSoCauHoiChiSoNguoiGo(t *testing.T) {
	a, _ := soTayAsk(t)
	a.Deps.History = NewMemoryHistory(5)
	a.Deps.Rewriter = &vietLaiGia{bang: map[string]RewriteResult{
		"Còn khoản 2 thì sao?": viet("Theo khoản 2 Điều 11 của quy định nghỉ phép, phải báo trước bao lâu?"),
	}}
	a.Deps.Model = modelNhacSo{"Theo Điều 11: "}
	if r := hoiSoTay(t, a, "nhan-vien", "c-so", "Theo Điều 11 của quy định nghỉ phép, phải báo trước bao lâu?").Response; r.Outcome != contracts.OutcomeResolved {
		t.Fatalf("lượt 1 (người hỏi gõ Điều 11): muốn RESOLVED, được %s %q", r.Outcome, r.Answer)
	}
	a.Deps.Model = modelNhacSo{"Theo khoản 2 Điều 11: "}
	out := hoiSoTay(t, a, "nhan-vien", "c-so", "Còn khoản 2 thì sao?")
	s4Co(t, out, "→ dùng:")
	if r := out.Response; r.Outcome != contracts.OutcomeSystemFailure {
		t.Errorf("lượt 2: \"11\" chỉ có trong lịch sử — muốn bị chặn (SYSTEM_FAILURE), được %s %q", r.Outcome, r.Answer)
	}
}

// Chỉ SỐ HIỆU mục / văn bản người hỏi gõ được miễn. Lượng người hỏi gõ mà model lặp lại (kể cả xác nhận số sai) vẫn bị kiểm như mọi số; số hiệu "Điều 30"
// không che "30 ngày" đứng ở chỗ khác của câu trả lời. Số hiệu gõ không dấu khớp số hiệu có dấu của câu trả lời.
func TestKnowledgeSoCauHoiChiSoHieu(t *testing.T) {
	a, _ := soTayAsk(t)
	for _, c := range []struct {
		cau, dau string
		want     contracts.Outcome
	}{
		{"Nghỉ phép phải báo trước 30 ngày làm việc đúng không?", "Đúng, phải báo trước 30 ngày làm việc. ", contracts.OutcomeSystemFailure},
		{"Theo Điều 30 của quy định nghỉ phép, phải báo trước 30 ngày đúng không?", "Theo Điều 30: đúng, báo trước 30 ngày. ", contracts.OutcomeSystemFailure},
		{"Theo Điều 30 của quy định nghỉ phép, phải báo trước bao lâu?", "Theo Điều 30: ", contracts.OutcomeResolved},
		{"theo dieu 11 cua quy dinh nghi phep, phai bao truoc bao lau?", "Theo Điều 11: ", contracts.OutcomeResolved},
	} {
		a.Deps.Model = modelNhacSo{c.dau}
		r := hoiSoTay(t, a, "nhan-vien", "c1", c.cau).Response
		if r.Outcome != c.want {
			t.Errorf("%q, model mở câu %q: muốn %s, được %s %+v → %q", c.cau, c.dau, c.want, r.Outcome, r.Verdict.Violations, r.Answer)
		}
	}
}

// sectionRefs: chỉ số hiệu chắc là TÊN chỗ được nhắc. Nhãn đồng âm với danh từ mang lượng mà số dính lượng / tiền ("khoản 5 triệu") hay có chữ theo sau
// ("khoản 12 ngày", "Điều 30 ngày", "điểm 8 trở lên", "Điều 211 quy định") thì không; dính chữ ("Điều30") cũng không.
func TestSectionRefs(t *testing.T) {
	a, _ := soTayAsk(t)
	for s, want := range map[string]string{
		"Theo khoản 2 Điều 11, nghỉ phép":  "khoan 2|dieu 11",
		"Điều 211: quy định":               "dieu 211",
		"Thông tư số 09/2020/TT-NHNN":      "thong tu 09/2020",
		"theo dieu 11 cua quy dinh":        "dieu 11",
		"ĐIỀU 5, Phụ lục 2":                "dieu 5|phu luc 2",
		"Theo Điều 30: báo trước 30 ngày.": "dieu 30",
		"báo trước 30 ngày, 5 điều kiện":   "",
		"Điều kiện 3":                      "",
		"hỗ trợ khoản 5 triệu.":            "",
		"thưởng khoản 2 triệu đồng":        "",
		"khoản 500 nghìn được hoàn":        "",
		"khoản 12 ngày phép được cộng dồn": "",
		"Theo Điều 30 ngày: báo trước.":    "",
		"đạt điểm 8 trở lên":               "",
		"Điều 211 quy định":                "",
		"Theo Điều30: x":                   "",
		"hạn mục 19/10, báo cáo":           "", // số là ngày (span ngày của S2), không phải số hiệu
		"Điều 19/10/2026: x":               "",
	} {
		var got []string
		for _, r := range sectionRefs(a.RT.Normalizer.Normalize(s, normalization.Options{}), false) {
			got = append(got, r.key)
		}
		if g := strings.Join(got, "|"); g != want {
			t.Errorf("sectionRefs(%q) = %q, muốn %q", s, g, want)
		}
	}
}

// Nhãn số hiệu đồng âm với danh từ mang lượng ("khoản" = món tiền): model lặp lại lượng / tiền người hỏi gõ ngay sau nhãn đó vẫn bị chặn như mọi số; "Điều 30
// ngày" cũng vậy (số có chữ theo sau không phải số hiệu chắc chắn).
func TestKnowledgeSoCauHoiNhanDongAm(t *testing.T) {
	a, _ := soTayAsk(t)
	for _, c := range []struct{ cau, dau string }{
		// 7 triệu: không đoạn nào của kho có (S9 đối chiếu mọi đoạn trong ngữ cảnh — "5 triệu" có ở bảng mua sắm nên không dùng để thử)
		{"Theo quy định nghỉ phép, nhân viên được hỗ trợ khoản 7 triệu đúng không?", "Đúng, nhân viên được hỗ trợ khoản 7 triệu. "},
		{"Theo quy định nghỉ phép, được thưởng khoản 2 triệu đồng phải không?", "Đúng, được thưởng khoản 2 triệu đồng. "},
		{"Theo quy định nghỉ phép, khoản 500 nghìn có được hoàn không?", "Có, khoản 500 nghìn được hoàn. "},
		{"Theo quy định nghỉ phép, khoản 12 ngày phép có được cộng dồn không?", "Có, khoản 12 ngày phép được cộng dồn. "},
		{"Theo Điều 30 của quy định nghỉ phép, phải báo trước bao lâu?", "Theo Điều 30 ngày: báo trước. "},
	} {
		a.Deps.Model = modelNhacSo{c.dau}
		if r := hoiSoTay(t, a, "nhan-vien", "c1", c.cau).Response; r.Outcome != contracts.OutcomeSystemFailure {
			t.Errorf("%q, model mở câu %q: muốn bị chặn (SYSTEM_FAILURE), được %s %+v → %q", c.cau, c.dau, r.Outcome, r.Verdict.Violations, r.Answer)
		}
	}
}
