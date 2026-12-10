package traces

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"maps"
	"slices"
	"strings"
)

func (b *stepBuilder) fillExecuteConflicts(s *Step) {
	s.Status = StatusDeviant
	var reasons []string
	for _, c := range b.resp.Conflicts {
		chosen := "chưa chọn, chờ người duyệt"
		if c.ChosenID != "" {
			chosen = "chọn " + c.ChosenID
		}
		s.Output = append(s.Output, fmt.Sprintf("xung đột %s: %s theo %s", c.Key, chosen, c.Policy))
		reasons = append(reasons, c.Key+": "+c.Reason)
		for _, id := range c.EvidenceIDs {
			if id != c.ChosenID {
				s.Rejected = append(s.Rejected, fmt.Sprintf("bằng chứng %s (xung đột %s)", id, c.Key))
			}
		}
		for _, o := range c.Others {
			s.Rejected = append(s.Rejected, fmt.Sprintf("nguồn %s = %s %s (xung đột %s)", o.SourceType, o.Number, o.Unit, c.Key))
		}
	}
	s.Reason = strings.Join(reasons, "; ")
}

func (b *stepBuilder) fillContext(s *Step) {
	if !b.executed {
		skipStep(s, "không có chặng truy vấn nên không dựng ngữ cảnh")
		return
	}
	s.Output = slices.Clone(b.d.Evidence)
	for _, c := range b.resp.Citations {
		s.Evidence = append(s.Evidence, EvidenceRef{ID: c.EvidenceID, Source: c.Source})
	}
	s.Decision = fmt.Sprintf("%d bằng chứng được trích dẫn", len(b.d.Evidence))
	if n := b.d.Why.Context; n.Recorded() {
		s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
	} else {
		s.Reason = notRecorded("lý do chọn / loại bằng chứng (ContextPackage.Dropped) chưa xuất khỏi Handle")
		s.Rejected = []string{notRecorded("bằng chứng bị loại khỏi ngữ cảnh (ContextPackage.Dropped) chưa xuất khỏi Handle")}
	}
}

func (b *stepBuilder) fillGenerate(s *Step) {
	switch {
	case !b.route.Valid():
		skipStep(s, "route trống hoặc không hợp lệ nên không có cách dựng câu")
	case b.route.NeedsModel() && b.has("generate"):
		s.Decision = "model diễn đạt"
		switch {
		case genSays(b.d.Why.Generate, ModelRefused):
			s.Status, s.Decision = StatusDeviant, "model từ chối trả lời từ bằng chứng"
		case genSays(b.d.Why.Generate, ModelFailed):
			s.Status, s.Decision = StatusDeviant, "model lỗi"
		}
		if gen := b.d.Why.Generate; gen.Recorded() {
			s.Reason, s.Rejected = joinReasons(gen), slices.Clone(gen.Rejected)
		} else {
			s.Reason = notRecorded("model, bản nháp và usage (contracts.Draft) chưa xuất khỏi Handle")
			s.Rejected = []string{notRecorded("bản nháp bị loại chưa xuất khỏi Handle")}
		}
	case b.route.NeedsModel():
		s.Status, s.Decision = StatusSkipped, "model chưa được gọi"
		s.Reason = "route " + b.d.Route + " cần model nhưng không có span generate: lượt kết thúc sớm với outcome " + b.d.Outcome + ", câu dựng bằng mẫu của tenant; "
		if gen := b.d.Why.Generate; gen.Recorded() {
			s.Reason += joinReasons(gen)
			s.Rejected = slices.Clone(gen.Rejected)
		} else {
			s.Reason += notRecorded("lý do thoát sớm và tên mẫu chưa xuất khỏi Handle")
		}
	default:
		s.Decision = "mẫu câu của tenant " + usedTemplate(b.d.Why.Generate, b.plan.Template)
		s.Reason = "route " + b.d.Route + " không cần model (RouteKind.NeedsModel = false): dựng bằng mẫu câu, không gọi model"
		if gen := b.d.Why.Generate; gen.Recorded() {
			s.Reason += "; " + joinReasons(gen)
			s.Rejected = slices.Clone(gen.Rejected)
		}
	}
}

func (b *stepBuilder) fillValidate(s *Step) {
	s.Output = []string{"verdict=" + b.d.Verdict}
	if !b.has("validate") {
		s.Status, s.Decision = StatusSkipped, "verdict "+b.d.Verdict+" do route gán"
		s.Reason = "không có span validate: chặng kiểm không chạy ở route " + b.d.Route
		return
	}
	s.Decision = "verdict " + b.d.Verdict
	var vs []string
	for _, v := range b.resp.Verdict.Violations {
		vs = append(vs, fmt.Sprintf("%s/%s [%s]: %s", v.Validator, v.Code, v.Severity, v.Detail))
	}
	s.Reason = "không validator nào báo vi phạm"
	if len(vs) > 0 {
		s.Reason = strings.Join(vs, "; ")
	}
	if n := b.d.Why.Validate; n.Recorded() {
		s.Reason += "; " + joinReasons(n)
	}
	s.Rejected = slices.Clone(b.d.Why.Validate.Rejected)
	if !b.resp.Verdict.Pass && !slices.ContainsFunc(s.Rejected, func(x string) bool { return strings.Contains(x, RejectedDraft) }) {
		s.Rejected = append(s.Rejected, notRecorded("bản nháp bị loại khi kiểm trượt chưa xuất khỏi Handle"))
	}
	if !b.resp.Verdict.Pass || b.resp.Verdict.Action == contracts.ActionFallback || b.resp.Verdict.Action == contracts.ActionEscalate {
		s.Status = StatusDeviant
	}
}

func (b *stepBuilder) fillRespond(s *Step) {
	s.Input = []string{"verdict=" + b.d.Verdict}
	s.Output = []string{b.d.Answer}
	s.Decision = "outcome " + b.d.Outcome
	s.Reason = "outcome do chặng thực thi và kiểm quyết (RoutePlan.Outcome rỗng)"
	if b.plan.Outcome != "" {
		s.Reason = "router kết thúc sớm với outcome " + string(b.plan.Outcome)
	}
	if rep := b.d.Why.Respond; rep.Recorded() {
		s.Reason += "; " + joinReasons(rep)
		s.Rejected = slices.Clone(rep.Rejected)
		if strings.Contains(joinReasons(rep), DeliveredMismatch) {
			s.Status = StatusDeviant
		}
	}
	if b.d.Outcome != string(contracts.OutcomeResolved) {
		s.Status = StatusDeviant
	}
}

func usedTemplate(gen Notes, routed string) string {
	for _, r := range gen.Reasons {
		if rest, ok := strings.CutPrefix(r, "bản nháp "+TemplateDraftOpen); ok {
			if tmpl, _, ok := strings.Cut(rest, TemplateDraftClose); ok && tmpl != "" {
				return tmpl
			}
		}
	}
	return routed
}

func joinReasons(n Notes) string { return strings.Join(n.Reasons, "; ") }

func orNotRecorded(v, what string) string {
	if v != "" {
		return v
	}
	return notRecorded(what)
}

func stepText(st contracts.Step) string {
	s := string(st.Kind) + ":" + st.Name
	if len(st.Args) == 0 {
		return s
	}
	var args []string
	for _, k := range slices.Sorted(maps.Keys(st.Args)) {
		args = append(args, k+"="+st.Args[k])
	}
	return s + "{" + strings.Join(args, ",") + "}"
}

func genSays(n Notes, m string) bool {
	return slices.ContainsFunc(n.Reasons, func(l string) bool { return strings.Contains(l, m) })
}
