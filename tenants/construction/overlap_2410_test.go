package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func buocCua(o pipeline.Outcome) map[string]traces.Step {
	out := map[string]traces.Step{}
	for _, s := range traces.NewRecord(traces.Turn{Decision: o.Decision, Spans: o.Spans, TotalMs: o.TotalMs, UnaccountedMs: o.UnaccountedMs,
		Plan: o.Plan, Response: o.Response}).Steps {
		out[s.Stage] = s
	}
	return out
}

func chuBuoc(s traces.Step) string {
	return strings.Join(append(append([]string{s.Decision, s.Reason}, s.Output...), s.Rejected...), "\n")
}

func TestOverlapHoursCountIsDeadlineOfProcedure(t *testing.T) {
	a, _ := newAskPhienBan(t, sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	for _, q := range []string{"Theo quy trình, lệch dầu thì bao lâu phải lập biên bản?", "Theo quy trình, lệch dầu thì mấy tiếng phải lập biên bản?"} {
		if r := ask(t, a, user("director", ""), q).Response; r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "48 giờ") {
			t.Errorf("%q: muốn trả lời từ quy trình (48 giờ), được %s → %q", q, r.Outcome, r.Answer)
		}
	}

	if r := ask(t, a, user("director", ""), "Theo quy trình, lệch dầu mấy lít thì phải lập biên bản?").Response; r.Outcome == contracts.OutcomeResolved && strings.Contains(r.Answer, "lít") {
		t.Errorf("hỏi lượng dầu không được trả bằng số của tài liệu: %q", r.Answer)
	}
}

func TestOverlapCommandWriteUnaccentedWordMay(t *testing.T) {
	a := newAsk(t)
	for _, q := range []string{"ghi nhan may xuc 03 tieu thu 3782 L dau hom nay", "ghi nhan EX-03 tieu thu 3782 L dau hom nay",
		"may xuc 03 hom nay tieu thu 3782 L dau"} {
		if r := ask(t, a, user("director", ""), q).Response; r.Outcome == contracts.OutcomeResolved {
			t.Errorf("%q: lệnh ghi có giá trị phải hỏi lại / từ chối, được RESOLVED → %q", q, r.Answer)
		}
	}
}

func TestOverlapTraceErrorToKnowledge(t *testing.T) {

	a, _ := newAskPhienBan(t, sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	a.Deps.Model = modelTuChoi{}
	b := buocCua(ask(t, a, user("director", ""), cauQuyTrinh))
	if s := b[traces.StageGenerate]; s.Status != traces.StatusDeviant || !strings.Contains(s.Decision, "từ chối") {
		t.Errorf("model từ chối: S8 phải lệch và nói từ chối, được %s %q", s.Status, s.Decision)
	}
	if s := b[traces.StageExecute]; s.Status == traces.StatusDeviant {
		t.Errorf("model từ chối: S6 đã trả đoạn, không được là bước lệch: %q", chuBuoc(s))
	}
	if s := chuBuoc(b[traces.StageRespond]); strings.Contains(s, "chứa nguyên văn bản nháp ở S8 (0 ký tự") {
		t.Errorf("S10 không được nói câu giao chứa bản nháp rỗng: %q", s)
	}

	a, _ = newAskPhienBan(t, sopBan(1, rag.StatusApproved, "2025-01-01", "", "24 giờ"), sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	b = buocCua(ask(t, a, user("director", ""), cauQuyTrinh))
	if s := chuBuoc(b[traces.StageGenerate]); !strings.Contains(s, "knowledge_version_conflict") || strings.Contains(s, traces.NotRecorded) {
		t.Errorf("thông báo phiên bản: S8 phải nêu mẫu knowledge_version_conflict, không có ô chưa ghi: %q", s)
	}
	if s := chuBuoc(b[traces.StageRespond]); !strings.Contains(s, "câu giao trùng bản nháp ở S8") {
		t.Errorf("thông báo phiên bản: S10 phải đối chiếu được câu giao với bản nháp mẫu câu ở S8: %q", s)
	}

	a, _ = newAskPhienBan(t, sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	a.Deps.Model = modelLoi{}
	if s := b2s(buocCua(ask(t, a, user("director", ""), cauGhep)), traces.StageGenerate); !strings.Contains(s, traces.ModelFailed) {
		t.Errorf("HYBRID + model lỗi: S8 phải nói model lỗi: %q", s)
	}
	a.Deps.Knowledge = loiTruyXuat{}
	if s := b2s(buocCua(ask(t, a, user("director", ""), cauGhep)), traces.StageExecute); !strings.Contains(s, "truy xuất lỗi") {
		t.Errorf("HYBRID + truy xuất lỗi: S6 phải nói truy xuất lỗi: %q", s)
	}
}

func b2s(b map[string]traces.Step, stage string) string { return chuBuoc(b[stage]) }

func TestOverlapFallbackNoRescueMeaningUnsupported(t *testing.T) {
	a, _ := newAskPhienBan(t, sopBan(2, rag.StatusApproved, "2026-03-01", "", "48 giờ"))
	cau := []string{"Nhắc tôi khi tổ trưởng kho đối soát", "Dự báo tổ trưởng kho đối soát khi nào?"}
	truoc := map[string]contracts.Outcome{}
	for _, q := range cau {
		truoc[q] = ask(t, a, user("director", ""), q).Response.Outcome
	}
	a.Deps.IntentFallback = pipeline.KnowledgeProbe{Knowledge: a.Deps.Knowledge, Name: "sop_question"}
	for _, q := range cau {
		if got := ask(t, a, user("director", ""), q).Response.Outcome; got != truoc[q] {
			t.Errorf("%q: dự phòng không được đổi kết quả của câu nghĩa chưa hỗ trợ: %s → %s", q, truoc[q], got)
		}
	}
}
