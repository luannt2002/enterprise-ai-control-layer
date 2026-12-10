package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

type modelNhacSo struct{ dau string }

func (m modelNhacSo) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	e := req.Evidence[0]
	return contracts.Draft{Text: m.dau + e.Text, Model: "gia", Claims: []contracts.Claim{{Text: e.Text, EvidenceIDs: []string{e.ID}}}}, nil
}

func TestKnowledgeNumberQuestion(t *testing.T) {
	a, _ := soTayAsk(t)
	const cau = "Theo khoản 2 Điều 11 của quy định nghỉ phép, phải báo trước bao lâu?"
	for _, c := range []struct {
		dau  string
		want contracts.Outcome
	}{
		{"Theo khoản 2 Điều 11: ", contracts.OutcomeResolved},
		{"Theo khoản 2 Điều 77: ", contracts.OutcomeSystemFailure},
		{"Theo khoản 2 Điều 211: ", contracts.OutcomeSystemFailure},
	} {
		a.Deps.Model = modelNhacSo{c.dau}
		r := hoiSoTay(t, a, "nhan-vien", "c1", cau).Response
		if r.Outcome != c.want {
			t.Errorf("model mở câu %q: muốn %s, được %s %+v → %q", c.dau, c.want, r.Outcome, r.Verdict.Violations, r.Answer)
		}
	}
}

func TestKnowledgeNumberQuestionMetricUserTyped(t *testing.T) {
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

func TestKnowledgeNumberQuestionMetricDiff(t *testing.T) {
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
		"hạn mục 19/10, báo cáo":           "",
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

func TestKnowledgeNumberQuestionLabelLineAm(t *testing.T) {
	a, _ := soTayAsk(t)
	for _, c := range []struct{ cau, dau string }{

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
