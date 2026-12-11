package pipeline

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type routeExecContext struct {
	tr     *traces.Trace
	now    time.Time
	pr     contracts.Principal
	reader contracts.Principal
	in     contracts.NormalizedInput
	cls    intent.Result
	rw     rewritten
	names  []mention
	notes  []string
	rival  bool
	doubt  bool
	group  bool
	plan   *contracts.RoutePlan
	resp   *contracts.AskResponse
	vars   map[string]string
	why    *traces.Why
	ci     *clarifyInfo
}

type routeHandler func(a *Ask, ctx context.Context, rc *routeExecContext) error

var routeExecutors = map[contracts.RouteKind]routeHandler{
	contracts.RouteClarification:   (*Ask).execClarification,
	contracts.RouteReject:          (*Ask).execStaticTemplate,
	contracts.RouteHumanEscalation: (*Ask).execStaticTemplate,
	contracts.RouteSQLQuery:        (*Ask).execMetricOrHybrid,
	contracts.RouteCalculation:     (*Ask).execMetricOrHybrid,
	contracts.RouteHybrid:          (*Ask).execMetricOrHybrid,
	contracts.RouteRAG:             (*Ask).execRAG,
}

func (a *Ask) execClarification(ctx context.Context, rc *routeExecContext) error {
	asked := append(slices.Clone(rc.cls.Candidates), rc.cls.Unclear.Entities...)
	visible, hidden := a.visibleCandidates(ctx, rc.reader, asked)
	*rc.ci = clarifyInfo{used: true, before: asked, shown: visible, hidden: hidden}
	if rc.rival || rc.doubt {
		visible = nil
		rc.ci.shown, rc.ci.suppressed = nil, "câu hỏi lại về con số hay mốc thời gian, thực thể đã rõ (router đã gỡ bí danh mơ hồ)"
	}
	if rc.group {
		visible, rc.ci.shown, rc.ci.suppressed = nil, nil, "câu hỏi lại về cách đọc nhóm số, thực thể đã rõ (router đã gỡ bí danh mơ hồ)"
	}
	missing, cands := a.clarificationDetails(rc.plan.Intent, visible, rc.notes)
	rc.resp.Clarification = &contracts.Clarification{Missing: rc.plan.Intent.Missing, Candidates: visible}
	rc.vars["missing"] = missing
	rc.vars["candidates"] = cands
	rc.vars["options"] = a.intentOptions(slices.Concat(rc.cls.Ambiguous, rc.cls.NeedTerm, rc.cls.NeedMeaning))
	var unsupported []string
	for _, u := range rc.cls.Unsupported {
		unsupported = append(unsupported, a.render(u.Template, nil))
	}
	rc.vars["unsupported_note"] = strings.Join(unsupported, " ")
	rc.resp.Answer = a.render(rc.plan.Template, rc.vars)
	a.noteTemplateDraft(ctx, rc.why, "", rc.plan.Template, rc.resp.Answer)
	rc.resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionClarify}
	rc.resp.Clarification.Question = rc.resp.Answer
	return nil
}

func (a *Ask) execStaticTemplate(ctx context.Context, rc *routeExecContext) error {
	rc.resp.Answer = a.render(rc.plan.Template, rc.vars)
	a.noteTemplateDraft(ctx, rc.why, "", rc.plan.Template, rc.resp.Answer)
	action := contracts.ActionAccept
	if rc.plan.Route == contracts.RouteHumanEscalation {
		action = contracts.ActionEscalate
	}
	rc.resp.Verdict = contracts.Verdict{Pass: true, Action: action}
	return nil
}

func (a *Ask) execMetricOrHybrid(ctx context.Context, rc *routeExecContext) error {
	if err := a.answerMetric(ctx, rc.tr, rc.now, rc.plan, rc.in, rc.names, rc.plan.Intent, rc.resp, rc.vars, rc.why); err != nil {
		return err
	}
	if rc.plan.Route != contracts.RouteHybrid {
		return nil
	}
	if rc.resp.Outcome != contracts.OutcomeResolved {
		a.noteHybridSkipped(rc.why, rc.resp.Outcome)
		return nil
	}
	kdef, _ := a.RT.Intents.Def(rc.cls.Knowledge)
	kin := rc.in
	if part := knowledgePart(rc.in.Raw, kdef.Keywords); part != "" {
		kin = a.RT.Normalizer.Normalize(part, normalization.Options{Now: rc.now})
		rc.why.Execute.Reason("tri thức: chỉ vế mang từ khoá của ý định %s đi truy xuất: %s", kdef.Name, contracts.Quote(part))
	}
	return a.answerKnowledge(ctx, rc.tr, rc.now, a.RT.Policy.Holding(rc.pr, kdef.Capability), rc.in, kin, kdef.Template, rc.resp, true, "", rc.why)
}

func (a *Ask) execRAG(ctx context.Context, rc *routeExecContext) error {
	def, _ := a.RT.Intents.Def(rc.plan.Intent.Name)
	kpr := a.RT.Policy.Holding(rc.pr, def.Capability)
	var err error
	switch {
	case len(rc.rw.parts) > 1:
		err = a.answerParts(ctx, rc.tr, rc.now, kpr, rc.rw.parts, "câu viết lại của model ở S4", rc.plan.Template, rc.resp, rc.why)
	case len(normalization.SplitQuestions(rc.in.Raw)) > 1:
		parts := normalization.SplitQuestions(rc.in.Raw)
		if !a.sameLead(ctx, rc.tr, rc.now, kpr, parts, rc.why) {
			err = a.answerParts(ctx, rc.tr, rc.now, kpr, parts, "tách tất định: các vế nối bằng “và” / “,” / “?”, mỗi vế có chữ hỏi", rc.plan.Template, rc.resp, rc.why)
		} else {
			err = a.answerKnowledge(ctx, rc.tr, rc.now, kpr, rc.in, rc.in, rc.plan.Template, rc.resp, false, "", rc.why)
		}
	default:
		err = a.answerKnowledge(ctx, rc.tr, rc.now, kpr, rc.in, rc.in, rc.plan.Template, rc.resp, false, "", rc.why)
	}
	if err != nil {
		return err
	}
	if rc.resp.Outcome == contracts.OutcomeResolved && len(rc.rw.dropped) > 0 {
		rc.resp.Answer += fmt.Sprintf("\nCòn %d ý khác trong câu hỏi: %s", len(rc.rw.dropped), a.render("no_knowledge", nil))
	}
	return nil
}
