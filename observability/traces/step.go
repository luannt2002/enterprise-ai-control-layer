package traces

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	StageAccept    = "S0"
	StageTenant    = "S1"
	StageNormalize = "S2"
	StageResolve   = "S3"
	StageIntent    = "S4"
	StageRoute     = "S5"
	StageExecute   = "S6"
	StageContext   = "S7"
	StageGenerate  = "S8"
	StageValidate  = "S9"
	StageRespond   = "S10"

	StageUnknown = "S?"
)

const (
	StageIngestRead       = "L1.read"
	StageIngestNormalize  = "L1.normalize"
	StageIngestEntity     = "L1.entity"
	StageIngestSemantic   = "L1.semantic"
	StageIngestTime       = "L1.time"
	StageIngestDomain     = "L1.domain"
	StageIngestQuarantine = "L1.quarantine"
	StageIngestReconcile  = "L1.reconcile"
)

const (
	StatusOK      = "ok"
	StatusSkipped = "skipped"
	StatusDeviant = "deviant"
	StatusError   = "error"
)

const NotRecorded = "chưa ghi — cần móc trong core/pipeline (làn 1)"

func notRecorded(what string) string { return NotRecorded + ": " + what }

func IsNotRecorded(s string) bool { return strings.HasPrefix(s, NotRecorded) }

const DeliveredMismatch = "KHÔNG chứa nguyên văn bản nháp"

const (
	TemplateDraftOpen  = "dựng bằng mẫu câu "
	TemplateDraftClose = " (không gọi model)"
)

const RejectedDraft = "bản nháp bị loại"

const (
	ModelRefused = "model từ chối: bằng chứng đã truy hồi không trả lời được câu hỏi"
	ModelFailed  = "model lỗi"
)

func ValidStage(s string) bool {
	if s == StageUnknown {
		return true
	}
	if rest, ok := strings.CutPrefix(s, "C"); ok {
		return s == "C4b" || (len(rest) == 1 && rest[0] >= '0' && rest[0] <= '7')
	}
	if rest, ok := strings.CutPrefix(s, "L1."); ok {
		return rest != ""
	}
	if rest, ok := strings.CutPrefix(s, "S"); ok {
		n, err := strconv.Atoi(rest)
		return err == nil && n >= 0 && n <= 10 && strconv.Itoa(n) == rest
	}
	return false
}

type EvidenceRef struct {
	ID     string              `json:"id"`
	Source contracts.SourceRef `json:"source"`
}

type Step struct {
	TraceID string `json:"trace_id"`
	Seq     int    `json:"seq"`
	Stage   string `json:"stage"`
	Name    string `json:"name"`
	Status  string `json:"status"`

	Input  []string `json:"input,omitempty"`
	Output []string `json:"output,omitempty"`

	Decision string `json:"decision"`

	Reason string `json:"reason"`

	Rejected []string      `json:"rejected,omitempty"`
	Evidence []EvidenceRef `json:"evidence,omitempty"`

	PackVersion string `json:"pack_version"`
	CodeVersion string `json:"code_version"`
	DataVersion string `json:"data_version"`

	Ms    int64  `json:"ms"`
	Timed bool   `json:"timed"`
	Fault string `json:"fault,omitempty"`
	Error string `json:"error,omitempty"`
}

type Turn struct {
	Decision      Decision
	Spans         []Span
	TotalMs       int64
	UnaccountedMs int64
	Plan          contracts.RoutePlan
	Response      contracts.AskResponse
}

var stageSpans = map[string][]string{
	StageNormalize: {"normalize"}, StageResolve: {"resolve"}, StageIntent: {"intent"}, StageRoute: {"route"},
	StageExecute: {"execute", "retrieve"}, StageGenerate: {"generate"}, StageValidate: {"validate"},
}

func SpanStage(name string) (stage string, ok bool) {
	for st, names := range stageSpans {
		if slices.Contains(names, name) {
			return st, true
		}
	}
	return "", false
}

func BuildSteps(t Turn) []Step {
	d, plan, resp := t.Decision, t.Plan, t.Response
	spanMs := map[string]int64{}
	for _, sp := range t.Spans {
		spanMs[sp.Name] += sp.Ms
	}
	has := func(name string) bool { _, ok := spanMs[name]; return ok }
	route := contracts.RouteKind(d.Route)
	executed := has("execute") || has("retrieve")

	steps := make([]Step, 0, 11)
	add := func(stage, name string, fill func(s *Step)) {
		s := Step{TraceID: d.TraceID, Seq: len(steps), Stage: stage, Name: name, Status: StatusOK,
			PackVersion: d.PackVersion, CodeVersion: d.CodeVersion, DataVersion: d.DataVersion}
		for _, n := range stageSpans[stage] {
			if ms, ok := spanMs[n]; ok {
				s.Ms, s.Timed = s.Ms+ms, true
			}
		}
		fill(&s)
		steps = append(steps, s)
	}
	skip := func(s *Step, why string) {
		s.Status, s.Decision, s.Reason = StatusSkipped, "không chạy ở lượt này", why
	}

	add(StageAccept, "accept", func(s *Step) {
		s.Input = []string{"question=" + d.Question}
		s.Output = []string{"accepted"}
		s.Decision = "accept"
		s.Reason = "đầu vào hợp lệ: lượt chạy tiếp được tới S2"
	})
	add(StageTenant, "tenant", func(s *Step) {
		s.Input = []string{"principal=" + d.Principal, "kind=" + d.Kind, "roles=" + strings.Join(d.Roles, ",")}
		for _, k := range slices.Sorted(maps.Keys(d.Attributes)) {
			s.Input = append(s.Input, "attr."+k+"="+d.Attributes[k])
		}
		s.Output = []string{"tenant=" + d.Tenant}
		s.Decision = "accept"
		s.Reason = "tenant lấy từ principal đã xác thực và khớp tenant của runtime; không lấy từ thân yêu cầu"
	})
	add(StageNormalize, "normalize", func(s *Step) {
		s.Input = []string{"question=" + d.Question}
		s.Output = slices.Clone(d.Normalized)
		s.Decision = fmt.Sprintf("%d đoạn đã chuẩn hoá", len(d.Normalized))
		if n := d.Why.Normalize; n.Recorded() {
			s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
		} else {
			s.Reason = notRecorded("luật sinh từng đoạn (Span.Rule) chưa xuất khỏi Handle")
			s.Rejected = []string{notRecorded("cách đọc khác của chỗ mơ hồ (NormalizedInput.Ambiguities) chưa xuất khỏi Handle")}
		}
		if slices.ContainsFunc(d.Normalized, func(x string) bool { return strings.HasSuffix(x, "=invalid") }) {
			s.Status = StatusDeviant
		}
	})
	add(StageResolve, "resolve", func(s *Step) {
		s.Input = slices.Clone(d.Normalized)
		s.Output = slices.Clone(d.Entities)
		ambiguous := 0
		for _, e := range d.Entities {
			if strings.HasPrefix(e, "?") {
				ambiguous++
			}
		}
		s.Decision = fmt.Sprintf("%d thực thể rõ, %d cụm mơ hồ", len(d.Entities)-ambiguous, ambiguous)
		if n := d.Why.Resolve; n.Recorded() {
			s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
		} else {
			s.Reason = notRecorded("bí danh / khoá khớp từng thực thể chưa xuất khỏi Handle")
			s.Rejected = []string{notRecorded("ứng viên bị loại của entityresolution.Resolve chưa xuất khỏi Handle (cụm mơ hồ ghi ở Output dạng ?id|id)")}
		}
		if ambiguous > 0 {
			s.Status = StatusDeviant
		}
	})
	add(StageIntent, "intent", func(s *Step) {
		s.Input = slices.Clone(d.Entities)
		s.Output = append([]string{"intent=" + d.Intent}, d.Slots...)
		s.Decision = "không nhận ra ý định"
		if d.Intent != "" {
			s.Decision = "intent " + d.Intent
			if plan.Intent.Name == d.Intent {
				s.Decision += fmt.Sprintf(" (độ tin cậy %.2f)", plan.Intent.Confidence)
			}
		}
		if n := d.Why.Intent; n.Recorded() {
			s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
		} else {
			s.Reason = orNotRecorded(plan.Intent.Rule, "RoutePlan.Intent.Rule rỗng")
			s.Rejected = []string{notRecorded("ý định ứng viên khác (intent.Result.Candidates / Ambiguous) chưa xuất khỏi Handle")}
		}
		if d.Intent == "" || slices.ContainsFunc(d.Slots, func(x string) bool { return strings.HasSuffix(x, "=?") }) {
			s.Status = StatusDeviant
		}
	})
	add(StageRoute, "route", func(s *Step) {
		s.Input = []string{"intent=" + d.Intent}
		s.Output = []string{"route=" + d.Route}
		if plan.Template != "" {
			s.Output = append(s.Output, "template="+plan.Template)
		}
		for _, st := range plan.Steps {
			s.Output = append(s.Output, "step "+stepText(st))
		}
		s.Decision = "route " + d.Route
		if n := d.Why.Route; n.Recorded() {
			s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
		} else {
			s.Reason = orNotRecorded(plan.Reason, "RoutePlan.Reason rỗng")
			s.Rejected = []string{notRecorded("route khác router đã xét chưa xuất khỏi Handle")}
		}
		switch route {
		case contracts.RouteClarification, contracts.RouteReject, contracts.RouteHumanEscalation:
			s.Status = StatusDeviant
		}
	})
	add(StageExecute, "execute", func(s *Step) {
		if !executed {
			reason := "không có span execute / retrieve: route " + d.Route + " không truy vấn nguồn"
			if route.NeedsModel() {
				reason = "không có span execute / retrieve: route " + d.Route + " cần truy xuất nhưng lượt thoát sớm trước truy xuất (lý do ở S8)"
			}
			skip(s, reason)
			return
		}
		s.Input = []string{"route=" + d.Route}
		s.Decision = "đã truy vấn nguồn"
		kn := d.Why.Execute
		switch {
		case len(resp.Conflicts) == 0 && kn.Recorded() && route == contracts.RouteRAG:
			s.Reason, s.Rejected = joinReasons(kn), slices.Clone(kn.Rejected)
		case len(resp.Conflicts) == 0:
			s.Reason = notRecorded("kết quả truy vấn (sourceoftruth.Result) chưa xuất khỏi Handle")
			s.Rejected = []string{notRecorded("nguồn / bằng chứng bị loại lúc truy vấn chưa xuất khỏi Handle")}
		default:

			s.Status = StatusDeviant
			var reasons []string
			for _, c := range resp.Conflicts {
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

		if route == contracts.RouteHybrid && kn.Recorded() {
			s.Reason += "; " + joinReasons(kn)
			s.Rejected = append(s.Rejected, kn.Rejected...)
		}

		if d.Outcome == string(contracts.OutcomeInsufficientEvidence) && !genSays(d.Why.Generate, ModelRefused) && resp.Verdict.Pass {
			s.Status = StatusDeviant
			s.Decision = "đã truy vấn nguồn nhưng không đủ dữ liệu để trả lời"
			s.Output = append(s.Output, fmt.Sprintf("không đủ dữ liệu: outcome %s, %d bằng chứng được trích dẫn", d.Outcome, len(d.Evidence)))
		}

		if route == contracts.RouteHybrid && has("retrieve") && !has("generate") {
			s.Status = StatusDeviant
			s.Output = append(s.Output, "tri thức: truy xuất không trả đoạn nào người hỏi được đọc; phần quy trình không được nối vào câu")
		}
	})
	add(StageContext, "context", func(s *Step) {
		if !executed {
			skip(s, "không có chặng truy vấn nên không dựng ngữ cảnh")
			return
		}
		s.Output = slices.Clone(d.Evidence)
		for _, c := range resp.Citations {
			s.Evidence = append(s.Evidence, EvidenceRef{ID: c.EvidenceID, Source: c.Source})
		}
		s.Decision = fmt.Sprintf("%d bằng chứng được trích dẫn", len(d.Evidence))
		if n := d.Why.Context; n.Recorded() {
			s.Reason, s.Rejected = joinReasons(n), slices.Clone(n.Rejected)
		} else {
			s.Reason = notRecorded("lý do chọn / loại bằng chứng (ContextPackage.Dropped) chưa xuất khỏi Handle")
			s.Rejected = []string{notRecorded("bằng chứng bị loại khỏi ngữ cảnh (ContextPackage.Dropped) chưa xuất khỏi Handle")}
		}
	})
	add(StageGenerate, "generate", func(s *Step) {
		switch {
		case !route.Valid():
			skip(s, "route trống hoặc không hợp lệ nên không có cách dựng câu")
		case route.NeedsModel() && has("generate"):
			s.Decision = "model diễn đạt"
			switch {
			case genSays(d.Why.Generate, ModelRefused):
				s.Status, s.Decision = StatusDeviant, "model từ chối trả lời từ bằng chứng"
			case genSays(d.Why.Generate, ModelFailed):
				s.Status, s.Decision = StatusDeviant, "model lỗi"
			}
			if gen := d.Why.Generate; gen.Recorded() {
				s.Reason, s.Rejected = joinReasons(gen), slices.Clone(gen.Rejected)
			} else {
				s.Reason = notRecorded("model, bản nháp và usage (contracts.Draft) chưa xuất khỏi Handle")
				s.Rejected = []string{notRecorded("bản nháp bị loại chưa xuất khỏi Handle")}
			}
		case route.NeedsModel():

			s.Status, s.Decision = StatusSkipped, "model chưa được gọi"
			s.Reason = "route " + d.Route + " cần model nhưng không có span generate: lượt kết thúc sớm với outcome " + d.Outcome + ", câu dựng bằng mẫu của tenant; "
			if gen := d.Why.Generate; gen.Recorded() {
				s.Reason += joinReasons(gen)
				s.Rejected = slices.Clone(gen.Rejected)
			} else {
				s.Reason += notRecorded("lý do thoát sớm và tên mẫu chưa xuất khỏi Handle")
			}
		default:
			s.Decision = "mẫu câu của tenant " + usedTemplate(d.Why.Generate, plan.Template)
			s.Reason = "route " + d.Route + " không cần model (RouteKind.NeedsModel = false): dựng bằng mẫu câu, không gọi model"
			if gen := d.Why.Generate; gen.Recorded() {
				s.Reason += "; " + joinReasons(gen)
				s.Rejected = slices.Clone(gen.Rejected)
			}
		}
	})
	add(StageValidate, "validate", func(s *Step) {
		s.Output = []string{"verdict=" + d.Verdict}
		if !has("validate") {
			s.Status, s.Decision = StatusSkipped, "verdict "+d.Verdict+" do route gán"
			s.Reason = "không có span validate: chặng kiểm không chạy ở route " + d.Route
			return
		}
		s.Decision = "verdict " + d.Verdict
		var vs []string
		for _, v := range resp.Verdict.Violations {
			vs = append(vs, fmt.Sprintf("%s/%s [%s]: %s", v.Validator, v.Code, v.Severity, v.Detail))
		}
		s.Reason = "không validator nào báo vi phạm"
		if len(vs) > 0 {
			s.Reason = strings.Join(vs, "; ")
		}

		n := d.Why.Validate
		if n.Recorded() {
			s.Reason += "; " + joinReasons(n)
		}
		s.Rejected = slices.Clone(n.Rejected)

		if !resp.Verdict.Pass && !slices.ContainsFunc(s.Rejected, func(x string) bool { return strings.Contains(x, RejectedDraft) }) {
			s.Rejected = append(s.Rejected, notRecorded("bản nháp bị loại khi kiểm trượt chưa xuất khỏi Handle"))
		}
		if !resp.Verdict.Pass || resp.Verdict.Action == contracts.ActionFallback || resp.Verdict.Action == contracts.ActionEscalate {
			s.Status = StatusDeviant
		}
	})
	add(StageRespond, "respond", func(s *Step) {
		s.Input = []string{"verdict=" + d.Verdict}
		s.Output = []string{d.Answer}
		s.Decision = "outcome " + d.Outcome
		s.Reason = "outcome do chặng thực thi và kiểm quyết (RoutePlan.Outcome rỗng)"
		if plan.Outcome != "" {
			s.Reason = "router kết thúc sớm với outcome " + string(plan.Outcome)
		}
		if rep := d.Why.Respond; rep.Recorded() {
			s.Reason += "; " + joinReasons(rep)
			s.Rejected = slices.Clone(rep.Rejected)
			if strings.Contains(joinReasons(rep), DeliveredMismatch) {
				s.Status = StatusDeviant
			}
		}
		if d.Outcome != string(contracts.OutcomeResolved) {
			s.Status = StatusDeviant
		}
	})
	return steps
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
