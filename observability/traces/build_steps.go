package traces

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type stepBuilder struct {
	d        Decision
	plan     contracts.RoutePlan
	resp     contracts.AskResponse
	route    contracts.RouteKind
	spanMs   map[string]int64
	executed bool
	steps    []Step
}

func BuildSteps(t Turn) []Step {
	spanMs := make(map[string]int64, len(t.Spans))
	for _, sp := range t.Spans {
		spanMs[sp.Name] += sp.Ms
	}
	_, hasExec := spanMs["execute"]
	_, hasRet := spanMs["retrieve"]
	b := &stepBuilder{
		d:        t.Decision,
		plan:     t.Plan,
		resp:     t.Response,
		route:    contracts.RouteKind(t.Decision.Route),
		spanMs:   spanMs,
		executed: hasExec || hasRet,
		steps:    make([]Step, 0, 11),
	}
	b.add(StageAccept, "accept", b.fillAccept)
	b.add(StageTenant, "tenant", b.fillTenant)
	b.add(StageNormalize, "normalize", b.fillNormalize)
	b.add(StageResolve, "resolve", b.fillResolve)
	b.add(StageIntent, "intent", b.fillIntent)
	b.add(StageRoute, "route", b.fillRoute)
	b.add(StageExecute, "execute", b.fillExecute)
	b.add(StageContext, "context", b.fillContext)
	b.add(StageGenerate, "generate", b.fillGenerate)
	b.add(StageValidate, "validate", b.fillValidate)
	b.add(StageRespond, "respond", b.fillRespond)
	return b.steps
}

func (b *stepBuilder) has(name string) bool { _, ok := b.spanMs[name]; return ok }

func (b *stepBuilder) add(stage, name string, fill func(*Step)) {
	s := Step{
		TraceID: b.d.TraceID, Seq: len(b.steps), Stage: stage, Name: name, Status: StatusOK,
		PackVersion: b.d.PackVersion, CodeVersion: b.d.CodeVersion, DataVersion: b.d.DataVersion,
	}
	for _, n := range stageSpans[stage] {
		if ms, ok := b.spanMs[n]; ok {
			s.Ms, s.Timed = s.Ms+ms, true
		}
	}
	fill(&s)
	b.steps = append(b.steps, s)
}

func skipStep(s *Step, why string) {
	s.Status, s.Decision, s.Reason = StatusSkipped, "không chạy ở lượt này", why
}

func (b *stepBuilder) fillAccept(s *Step) {
	s.Input = []string{"question=" + b.d.Question}
	s.Output = []string{"accepted"}
	s.Decision = "accept"
	s.Reason = "đầu vào hợp lệ: lượt chạy tiếp được tới S2"
}

func (b *stepBuilder) fillTenant(s *Step) {
	s.Input = []string{"principal=" + b.d.Principal, "kind=" + b.d.Kind, "roles=" + strings.Join(b.d.Roles, ",")}
	for _, k := range slices.Sorted(maps.Keys(b.d.Attributes)) {
		s.Input = append(s.Input, "attr."+k+"="+b.d.Attributes[k])
	}
	s.Output = []string{"tenant=" + b.d.Tenant}
	s.Decision = "accept"
	s.Reason = "tenant lấy từ principal đã xác thực và khớp tenant của runtime; không lấy từ thân yêu cầu"
}

func (b *stepBuilder) fillNormalize(s *Step) {
	s.Input = []string{"question=" + b.d.Question}
	s.Output = slices.Clone(b.d.Normalized)
	s.Decision = fmt.Sprintf("%d đoạn đã chuẩn hoá", len(b.d.Normalized))
	if n := b.d.Why.Normalize; n.Recorded() {
		s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
	} else {
		s.Reason = notRecorded("luật sinh từng đoạn (Span.Rule) chưa xuất khỏi Handle")
		s.Rejected = []string{notRecorded("cách đọc khác của chỗ mơ hồ (NormalizedInput.Ambiguities) chưa xuất khỏi Handle")}
	}
	if slices.ContainsFunc(b.d.Normalized, func(x string) bool { return strings.HasSuffix(x, "=invalid") }) {
		s.Status = StatusDeviant
	}
}

func (b *stepBuilder) fillResolve(s *Step) {
	s.Input = slices.Clone(b.d.Normalized)
	s.Output = slices.Clone(b.d.Entities)
	ambiguous := 0
	for _, e := range b.d.Entities {
		if strings.HasPrefix(e, "?") {
			ambiguous++
		}
	}
	s.Decision = fmt.Sprintf("%d thực thể rõ, %d cụm mơ hồ", len(b.d.Entities)-ambiguous, ambiguous)
	if n := b.d.Why.Resolve; n.Recorded() {
		s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
	} else {
		s.Reason = notRecorded("bí danh / khoá khớp từng thực thể chưa xuất khỏi Handle")
		s.Rejected = []string{notRecorded("ứng viên bị loại của entityresolution.Resolve chưa xuất khỏi Handle (cụm mơ hồ ghi ở Output dạng ?id|id)")}
	}
	if ambiguous > 0 {
		s.Status = StatusDeviant
	}
}

func (b *stepBuilder) fillIntent(s *Step) {
	s.Input = slices.Clone(b.d.Entities)
	s.Output = append([]string{"intent=" + b.d.Intent}, b.d.Slots...)
	s.Decision = "không nhận ra ý định"
	if b.d.Intent != "" {
		s.Decision = "intent " + b.d.Intent
		if b.plan.Intent.Name == b.d.Intent {
			s.Decision += fmt.Sprintf(" (độ tin cậy %.2f)", b.plan.Intent.Confidence)
		}
	}
	if n := b.d.Why.Intent; n.Recorded() {
		s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
	} else {
		s.Reason = orNotRecorded(b.plan.Intent.Rule, "RoutePlan.Intent.Rule rỗng")
		s.Rejected = []string{notRecorded("ý định ứng viên khác (intent.Result.Candidates / Ambiguous) chưa xuất khỏi Handle")}
	}
	if b.d.Intent == "" || slices.ContainsFunc(b.d.Slots, func(x string) bool { return strings.HasSuffix(x, "=?") }) {
		s.Status = StatusDeviant
	}
}

func (b *stepBuilder) fillRoute(s *Step) {
	s.Input = []string{"intent=" + b.d.Intent}
	s.Output = []string{"route=" + b.d.Route}
	if b.plan.Template != "" {
		s.Output = append(s.Output, "template="+b.plan.Template)
	}
	for _, st := range b.plan.Steps {
		s.Output = append(s.Output, "step "+stepText(st))
	}
	s.Decision = "route " + b.d.Route
	if n := b.d.Why.Route; n.Recorded() {
		s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
	} else {
		s.Reason = orNotRecorded(b.plan.Reason, "RoutePlan.Reason rỗng")
		s.Rejected = []string{notRecorded("route khác router đã xét chưa xuất khỏi Handle")}
	}
	switch b.route {
	case contracts.RouteClarification, contracts.RouteReject, contracts.RouteHumanEscalation:
		s.Status = StatusDeviant
	}
}

func (b *stepBuilder) fillExecute(s *Step) {
	if !b.executed {
		reason := "không có span execute / retrieve: route " + b.d.Route + " không truy vấn nguồn"
		if b.route.NeedsModel() {
			reason = "không có span execute / retrieve: route " + b.d.Route + " cần truy xuất nhưng lượt thoát sớm trước truy xuất (lý do ở S8)"
		}
		skipStep(s, reason)
		return
	}
	s.Input = []string{"route=" + b.d.Route}
	s.Decision = "đã truy vấn nguồn"
	kn := b.d.Why.Execute
	switch {
	case len(b.resp.Conflicts) == 0 && kn.Recorded() && b.route == contracts.RouteRAG:
		s.Reason, s.Rejected = joinReasons(kn), slices.Clone(kn.Rejected)
	case len(b.resp.Conflicts) == 0:
		s.Reason = notRecorded("kết quả truy vấn (sourceoftruth.Result) chưa xuất khỏi Handle")
		s.Rejected = []string{notRecorded("nguồn / bằng chứng bị loại lúc truy vấn chưa xuất khỏi Handle")}
	default:
		b.fillExecuteConflicts(s)
	}
	if b.route == contracts.RouteHybrid && kn.Recorded() {
		s.Reason += "; " + joinReasons(kn)
		s.Rejected = append(s.Rejected, kn.Rejected...)
	}
	if b.d.Outcome == string(contracts.OutcomeInsufficientEvidence) && !genSays(b.d.Why.Generate, ModelRefused) && b.resp.Verdict.Pass {
		s.Status = StatusDeviant
		s.Decision = "đã truy vấn nguồn nhưng không đủ dữ liệu để trả lời"
		s.Output = append(s.Output, fmt.Sprintf("không đủ dữ liệu: outcome %s, %d bằng chứng được trích dẫn", b.d.Outcome, len(b.d.Evidence)))
	}
	if b.route == contracts.RouteHybrid && b.has("retrieve") && !b.has("generate") {
		s.Status = StatusDeviant
		s.Output = append(s.Output, "tri thức: truy xuất không trả đoạn nào người hỏi được đọc; phần quy trình không được nối vào câu")
	}
}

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
