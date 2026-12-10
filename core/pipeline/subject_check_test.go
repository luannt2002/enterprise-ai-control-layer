package pipeline

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type modelCauSan struct{ cau, ten string }

func (m modelCauSan) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	return contracts.Draft{Text: m.cau, Model: m.ten, Claims: []contracts.Claim{{Text: m.cau, EvidenceIDs: []string{req.Evidence[0].ID}}}}, nil
}

var nhomNghi = [][][]string{{{"nghỉ phép năm"}, {"nghỉ thai sản", "thai sản"}}}

func TestKnowledgeCheckSubject(t *testing.T) {
	for _, c := range []struct {
		ten  string
		nhom [][][]string
		hoi  string
		dap  string
		bat  bool
	}{
		{"câu hỏi nêu đối tượng khác đoạn", nhomNghi, "Nghỉ thai sản phải gửi đơn trước bao lâu?", "Gửi đơn trước ít nhất 5 ngày làm việc.", true},
		{"câu trả lời gán đối tượng khác đoạn", nhomNghi, "Phải gửi đơn nghỉ trước bao lâu?", "Nghỉ thai sản phải gửi đơn trước ít nhất 5 ngày làm việc.", true},
		{"(i) không nêu đối tượng", nhomNghi, "Phải gửi đơn nghỉ trước bao lâu?", "Gửi đơn trước ít nhất 5 ngày làm việc.", false},
		{"(ii) đúng đối tượng", nhomNghi, "Nghỉ phép năm phải gửi đơn trước bao lâu?", "Nghỉ phép năm: gửi đơn trước ít nhất 5 ngày làm việc.", false},
		{"(iii) pack không khai nhóm", nil, "Nghỉ thai sản phải gửi đơn trước bao lâu?", "Gửi đơn trước ít nhất 5 ngày làm việc.", false},
	} {
		t.Run(c.ten, func(t *testing.T) {
			a, _ := soTayAsk(t)
			a.RT.ExclusiveSubjects = c.nhom
			a.Deps.Model = modelCauSan{cau: c.dap, ten: "gia"}
			out := hoiSoTay(t, a, "nhan-vien", "c1", c.hoi)
			r := out.Response
			if !c.bat {
				if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, c.dap) {
					t.Errorf("không được chặn, muốn RESOLVED chứa câu model; được %s %q %+v", r.Outcome, r.Answer, r.Verdict.Violations)
				}
				return
			}
			if r.Outcome != contracts.OutcomeInsufficientEvidence || r.Answer != a.RT.Templates["no_knowledge"] || len(r.Citations) != 0 {
				t.Errorf("muốn INSUFFICIENT_EVIDENCE + no_knowledge, không trích dẫn; được %s %q %v", r.Outcome, r.Answer, r.Citations)
			}
			if len(r.Verdict.Violations) != 1 || r.Verdict.Violations[0].Code != "SUBJECT_MISMATCH" || !strings.Contains(r.Verdict.Violations[0].Detail, "nghỉ phép năm") {
				t.Errorf("vết S9 phải nêu SUBJECT_MISMATCH và đối tượng của đoạn; được %+v", r.Verdict.Violations)
			}
			if rej := strings.Join(out.Decision.Why.Validate.Rejected, "\n"); !strings.Contains(rej, "bản nháp") {
				t.Errorf("S9 phải ghi bản nháp bị loại: %q", out.Decision.Why.Validate.Rejected)
			}
		})
	}
}

func TestKnowledgeTemplateDraftModel(t *testing.T) {
	const hoi = "Nghỉ phép năm phải gửi đơn trước bao lâu?"
	const dap = "Gửi đơn trước ít nhất 5 ngày làm việc."
	a, _ := soTayAsk(t)
	a.RT.Templates["knowledge_answer_model"] = "Theo {title} (diễn đạt lại): {procedure}"
	a.Deps.Model = modelCauSan{cau: dap, ten: "gia"}
	if r := hoiSoTay(t, a, "nhan-vien", "c1", hoi).Response; r.Outcome != contracts.OutcomeResolved || !strings.HasPrefix(r.Answer, "Theo Quy trình xin nghỉ phép năm (diễn đạt lại): "+dap) {
		t.Errorf("model viết lại + pack khai mẫu _model: được %s %q", r.Outcome, r.Answer)
	}
	a.Deps.Model = &models.Extractive{}
	if r := hoiSoTay(t, a, "nhan-vien", "c2", hoi).Response; r.Outcome != contracts.OutcomeResolved || strings.Contains(r.Answer, "diễn đạt lại") {
		t.Errorf("trích nguyên văn phải dùng mẫu chính: được %s %q", r.Outcome, r.Answer)
	}
	b, _ := soTayAsk(t)
	b.Deps.Model = modelCauSan{cau: dap, ten: "gia"}
	if r := hoiSoTay(t, b, "nhan-vien", "c3", hoi).Response; r.Answer != "Theo Quy trình xin nghỉ phép năm: "+dap {
		t.Errorf("pack cũ không khai mẫu _model: câu giao phải như trước, được %q", r.Answer)
	}
}

type khoDoan []contracts.Evidence

func (k khoDoan) Retrieve(context.Context, contracts.Principal, string, int) ([]contracts.Evidence, error) {
	return k, nil
}

func doanBang(id, ten, chu string) contracts.Evidence {
	return contracts.Evidence{ID: id + "#1", Kind: contracts.EvidencePassage, Text: chu,
		Source: contracts.SourceRef{SourceType: "document", Name: ten, DocumentID: id, DocumentVersion: 1}}
}

func TestKnowledgeCodeNumberSourceNotEvidence(t *testing.T) {
	a, _ := soTayAsk(t)

	a.Deps.Knowledge = khoDoan{
		doanBang("BANG-2-4", "Bảng 2.4. Thời hạn duyệt đơn nghỉ phép năm", "| Thời gian duyệt (ngày) | 2 |"),
		doanBang("BANG-2-6", "Bảng 2.6. Thời hạn duyệt khi vắng trưởng nhóm", "| Thời gian duyệt (ngày) | 4 |"),
		doanBang("HD-QC", "Hướng dẫn theo QCVN 16:2023/BXD", "| Giới hạn (g/L) | 50 |"),
		doanBang("SU-CO", "Quy trình xử lý sự cố trong 3 bước", "| Báo cáo trưởng ca (giờ) | 2 |"),
	}
	const hoi = "Theo quy trình, trưởng nhóm duyệt đơn thế nào?"
	for _, c := range []struct {
		dap  string
		want contracts.Outcome
	}{
		{"Trưởng nhóm duyệt trong 2 ngày; khi vắng trưởng nhóm là 4 ngày.", contracts.OutcomeResolved},
		{"Giới hạn 50 g/L.", contracts.OutcomeResolved},
		{"Theo Bảng 2.4: trưởng nhóm duyệt trong 2 ngày.", contracts.OutcomeSystemFailure},
		{"Bảng 2.4 ghi 2 ngày; bảng 2.6 ghi 4 ngày.", contracts.OutcomeSystemFailure},
		{"Theo QCVN 16:2023/BXD: giới hạn 50 g/L.", contracts.OutcomeSystemFailure},
		{"Theo Bảng 2.5: trưởng nhóm duyệt trong 2 ngày.", contracts.OutcomeSystemFailure},
		{"Trưởng nhóm duyệt trong 2,4 ngày.", contracts.OutcomeSystemFailure},
		{"Giới hạn 16 g/L.", contracts.OutcomeSystemFailure},
		{"Giới hạn ban hành năm 2023 là 50 g/L.", contracts.OutcomeSystemFailure},
		{"Báo cáo sự cố trong 3 ngày.", contracts.OutcomeSystemFailure},
	} {
		t.Run(c.dap, func(t *testing.T) {
			a.Deps.Model = modelCauSan{cau: c.dap, ten: "gia"}
			if r := hoiSoTay(t, a, "nhan-vien", "c1", hoi).Response; r.Outcome != c.want {
				t.Errorf("muốn %s, được %s %+v", c.want, r.Outcome, r.Verdict.Violations)
			}
		})
	}
}

type khoTheoY map[string]contracts.Evidence

func (k khoTheoY) Retrieve(_ context.Context, _ contracts.Principal, q string, _ int) ([]contracts.Evidence, error) {
	var out []contracts.Evidence
	for cum, e := range k {
		if strings.Contains(q, cum) {
			out = append(out, e)
		}
	}
	return out, nil
}

func TestKnowledgeMultiClaimAllWrongSubjectKeepsViolation(t *testing.T) {
	a, _ := soTayAsk(t)
	a.RT.ExclusiveSubjects = nhomNghi
	a.Deps.Knowledge = khoTheoY{
		"gửi đơn":  doanBang("NP-1", "Quy trình xin nghỉ phép năm", "Gửi đơn trước 5 ngày làm việc."),
		"mấy ngày": doanBang("NP-2", "Quy trình xin nghỉ phép năm", "Được nghỉ 12 ngày."),
	}
	a.Deps.Model = modelCauSan{cau: "Nghỉ thai sản: theo quy định.", ten: "gia"}
	out := hoiSoTay(t, a, "nhan-vien", "c1", "Nghỉ thai sản gửi đơn trước bao lâu? Nghỉ thai sản được mấy ngày?")
	r := out.Response
	if r.Outcome != contracts.OutcomeInsufficientEvidence {
		t.Fatalf("tiền đề: mọi ý bị chặn thì kết cục INSUFFICIENT_EVIDENCE, được %s %q", r.Outcome, r.Answer)
	}
	if r.Verdict.Pass || r.Verdict.Action != contracts.ActionFallback || !slices.ContainsFunc(r.Verdict.Violations, func(v contracts.Violation) bool { return v.Code == "SUBJECT_MISMATCH" }) {
		t.Errorf("phán quyết phải giữ vi phạm SUBJECT_MISMATCH (Pass false, fallback), được %+v", r.Verdict)
	}
	rec := traces.NewRecord(traces.Turn{Decision: out.Decision, Spans: out.Spans, TotalMs: out.TotalMs, UnaccountedMs: out.UnaccountedMs, Plan: out.Plan, Response: r})
	for _, s := range rec.Steps {
		if s.Status == traces.StatusDeviant || s.Status == traces.StatusError {
			if s.Stage != "S9" {
				t.Errorf("bước lệch đầu tiên là %s, muốn S9: %+v", s.Stage, s)
			}
			break
		}
	}
}
