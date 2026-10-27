package traces_test

import (
	"context"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

// modelDoiTuongKhac diễn đạt đúng đoạn đầu nhưng gán nó cho một đối tượng khác — kiểm đối tượng ở S9 phải chặn.
type modelDoiTuongKhac struct{}

func (modelDoiTuongKhac) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	t := "Với điện năng: " + req.Evidence[0].Text
	return contracts.Draft{Text: t, Model: "gia", Claims: []contracts.Claim{{Text: t, EvidenceIDs: []string{req.Evidence[0].ID}}}}, nil
}

// Lượt THẬT bị S9 chặn vì sai đối tượng: kết cục INSUFFICIENT_EVIDENCE nhưng nguyên nhân là S9 (verdict false), không phải chặng truy vấn — S6 truy vấn
// y hệt lượt tốt. Bước lệch đầu tiên của vết phải là S9 (đối chiếu TestSoHaiLuotThatKiemTruotChiS9).
func TestDoiTuongLechS9KhongPhaiS6(t *testing.T) {
	a := realAsk(t)
	q, director := "Quy trình xử lý chênh lệch nhiên liệu là gì?", person("director", "")
	a.RT.ExclusiveSubjects = [][][]string{{{"nhiên liệu"}, {"điện năng"}}}
	if good := traces.NewRecord(realTurn(t, a, director, q)); good.Decision.Outcome != "RESOLVED" {
		t.Fatalf("tiền đề: model tất định trả đúng đối tượng phải RESOLVED, được %q", good.Decision.Outcome)
	}
	a.Deps.Model = modelDoiTuongKhac{}
	bad := traces.NewRecord(realTurn(t, a, director, q))
	if bad.Decision.Outcome != "INSUFFICIENT_EVIDENCE" || !strings.HasPrefix(bad.Decision.Verdict, "false|fallback") {
		t.Fatalf("tiền đề: lượt sai đối tượng phải bị S9 chặn thành INSUFFICIENT_EVIDENCE, được %q %q", bad.Decision.Outcome, bad.Decision.Verdict)
	}
	if got := firstDeviant(bad.Steps); got != "S9" {
		t.Errorf("bước lệch đầu tiên là %s, muốn S9 (S6 truy vấn y hệt lượt tốt)", got)
	}
	if s6 := stepOf(t, bad.Steps, "S6"); s6.Status != traces.StatusOK {
		t.Errorf("chặng truy vấn của lượt bị S9 chặn vẫn bình thường: %+v", s6)
	}
	if s9 := stepOf(t, bad.Steps, "S9"); !strings.Contains(s9.Reason, "SUBJECT_MISMATCH") {
		t.Errorf("S9 phải nêu vi phạm đối tượng: %q", s9.Reason)
	}
}

// HYBRID: phía câu hỏi của kiểm đối tượng là VẾ TRI THỨC, không phải cả câu — đối tượng nêu ở vế số liệu không được chặn phần quy trình. Nhóm chỉ để thử
// cơ chế: vế số liệu nêu "dầu", đoạn quy trình nêu "nhiên liệu", vế tri thức không nêu đối tượng nào.
func TestDoiTuongHybridChiXetVeTriThuc(t *testing.T) {
	a := realAsk(t)
	a.RT.ExclusiveSubjects = [][][]string{{{"dầu"}, {"nhiên liệu"}}}
	out := realTurn(t, a, person("director", ""), "EX-03 hôm nay được cấp bao nhiêu dầu, và theo quy trình thì khi lệch phải làm gì?")
	r := out.Response
	if out.Plan.Route != contracts.RouteHybrid || r.Outcome != contracts.OutcomeResolved {
		t.Fatalf("tiền đề: câu HYBRID RESOLVED, được %s %s", out.Plan.Route, r.Outcome)
	}
	if !strings.Contains(r.Answer, "biên bản đối soát") || strings.Contains(r.Answer, strings.TrimSpace(a.RT.Templates["hybrid_no_knowledge"])) {
		t.Errorf("phần quy trình bị chặn vì đối tượng ở vế số liệu: %q %+v", r.Answer, r.Verdict.Violations)
	}
}
