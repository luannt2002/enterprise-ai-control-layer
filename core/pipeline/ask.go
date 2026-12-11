package pipeline

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/router"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"slices"
	"strings"
	"time"
)

const MaxTextRunes = 2000

const knowledgeK = 3

func (a *Ask) contextK() int {
	if k := a.RT.Meta.KnowledgeK; k > 0 {
		return k
	}
	return knowledgeK
}

const howLongTie = 0.75

type KnowledgeRetriever interface {
	Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error)
}

type IntentFallback interface {
	Intent() string
	Fallback(ctx context.Context, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result) (use bool, conf float64, why string, err error)
}

type Deps struct {
	Directory entityresolution.Directory
	Facts     sourceoftruth.Store

	Knowledge KnowledgeRetriever
	Model     models.Gateway

	IntentFallback IntentFallback

	Rewriter QueryRewriter
	History  ConversationHistory
	DLP      *validation.DLPGuard

	DataVersion string

	Now func() time.Time
}

type Ask struct {
	RT   *tenant.Runtime
	Deps Deps

	noWhy bool

	beforeDecision func(resp *contracts.AskResponse)

	afterDecision func(d *traces.Decision)
}

type Outcome struct {
	Response contracts.AskResponse
	Plan     contracts.RoutePlan

	Decision traces.Decision
	Spans    []traces.Span
	TotalMs  int64

	UnaccountedMs int64
}

func (a *Ask) Handle(ctx context.Context, pr contracts.Principal, req contracts.AskRequest) (Outcome, error) {
	tr := traces.New(nil)
	now := a.now()
	var why traces.Why

	if err := validateRequest(req); err != nil {
		return Outcome{}, err
	}

	if err := pr.Validate(); err != nil {
		return Outcome{}, err
	}
	if string(pr.TenantID) != a.RT.Meta.Tenant {
		return Outcome{}, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của runtime")
	}

	ctx = contracts.WithTenant(ctx, pr.TenantID)
	if pr.WorkspaceID != "" {
		ctx = contracts.WithWorkspace(ctx, pr.WorkspaceID)
	}
	ctx = context.WithValue(ctx, askedKey{}, req.Text)
	ctx = context.WithValue(ctx, conversationKey{}, req.ConversationID)
	var led *draftLedger
	if !a.noWhy {
		ctx, led = withLedger(ctx)
	}

	fl := traces.FlowLoggerFrom(ctx)
	traceID := traces.TraceIDFrom(ctx)
	if traceID == "" {
		traceID = req.MessageID
	}
	if fl.Enabled() {
		fl.StageStart(traceID, "S0_NORMALIZE", map[string]any{"tenant": pr.TenantID, "principal_id": pr.ID, "text": req.Text})
	}
	in, _ := traces.Measure(tr, "normalize", func() (contracts.NormalizedInput, error) {
		return a.RT.Normalizer.Normalize(req.Text, normalization.Options{Now: now}), nil
	})
	if fl.Enabled() {
		fl.StageEnd(traceID, "S0_NORMALIZE", tr.TotalMs(), map[string]any{"spans": len(in.Spans)})
	}

	res, err := traces.Measure(tr, "resolve", func() (contracts.Resolution, error) {
		return entityresolution.Resolve(ctx, a.Deps.Directory, in)
	})
	if err != nil {
		return Outcome{}, err
	}

	var rw rewritten
	cls, err := traces.Measure(tr, "intent", func() (intent.Result, error) {
		r := a.RT.Intents.Classify(in, res, now)
		f := a.Deps.IntentFallback
		probe := func(r intent.Result) (intent.Result, error) {

			def, _ := a.RT.Intents.Def(f.Intent())
			return a.fallbackIntent(ctx, now, a.RT.Policy.Holding(pr, def.Capability), in, r, f)
		}

		probed := false
		if f != nil && r.Intent.Name == "" && a.Deps.Rewriter != nil {
			hist, err := a.hasHistory(ctx, pr, req.ConversationID)
			if err != nil {
				return intent.Result{}, err
			}
			if !hist {
				if r, err = probe(r); err != nil || r.Intent.Name != "" {
					return r, err
				}
				probed = true
			}
		}
		var err error
		if rw, err = a.rewrite(ctx, now, pr, req.ConversationID, in, res, r); err != nil {
			return intent.Result{}, err
		}
		in, res = rw.in, rw.res
		if f != nil && !rw.used && !probed {
			return probe(rw.cls)
		}
		return rw.cls, nil
	})
	if err != nil {
		return Outcome{}, err
	}

	unseen := func(n string) bool {
		d, _ := a.RT.Intents.Def(n)
		return d.Capability != "" && !a.RT.Policy.Allows(pr, d.Capability)
	}
	cls.Ambiguous = slices.DeleteFunc(slices.Clone(cls.Ambiguous), unseen)
	cls.NeedTerm = slices.DeleteFunc(slices.Clone(cls.NeedTerm), unseen)
	cls.NeedMeaning = slices.DeleteFunc(cls.NeedMeaning, unseen)

	var lineageErr error
	lineage := func(e contracts.EntityRef) []string {
		keys, err := entityresolution.Lineage(ctx, a.Deps.Directory, e.ID)
		if err != nil {
			lineageErr = err
		}
		return keys
	}
	plan, _ := traces.Measure(tr, "route", func() (contracts.RoutePlan, error) {
		return router.Route(a.RT.Intents, cls, in, pr, a.RT.Policy, a.RT.Router, lineage), nil
	})
	if fl.Enabled() {
		fl.Decision(traceID, "S4_ROUTER", string(plan.Route), plan.Reason, map[string]any{
			"intent":   plan.Intent.Name,
			"entities": len(res.Entities),
		})
	}
	if lineageErr != nil {

		return Outcome{}, lineageErr
	}
	routed := plan

	notes := a.unclearNotes(cls.Unclear, now.Location())
	names := mentionsOf(res)
	claims := a.confirmClaims(plan, in, names)
	rival, doubt := len(claims.values) > 1, len(claims.doubts) > 0
	if rival || doubt {
		plan.Route, plan.Template, plan.Outcome, plan.Steps = contracts.RouteClarification, "clarify_missing", contracts.OutcomeClarificationRequired, nil
	}
	if rival {
		plan.Intent.Missing = append(slices.Clone(plan.Intent.Missing), "claimed")
		plan.Reason = "câu xác nhận nêu nhiều con số khác nhau"
		notes = append(notes, "Câu hỏi nêu nhiều con số khác nhau; mỗi lượt chỉ xác nhận được một con số.")
	}
	if doubt {

		plan.Intent.Missing = append(slices.Clone(plan.Intent.Missing), "period")
		plan.Reason = "câu xác nhận nêu mốc thời gian không đọc được"
		notes = append(notes, "Chưa đọc được mốc thời gian: "+strings.Join(claims.doubts, ", ")+". Bạn cho biết ngày hoặc khoảng ngày cụ thể.")
	}
	group := len(claims.groups) > 0
	if group {

		plan.Route, plan.Outcome = contracts.RouteClarification, contracts.OutcomeClarificationRequired
		plan.Template, plan.Steps = "clarify_missing", nil
		if !slices.Contains(plan.Intent.Missing, "claimed") {
			plan.Intent.Missing = slices.Concat(plan.Intent.Missing, []string{"claimed"})
		}
		plan.Reason = "câu xác nhận có nhóm số chưa phân định"
		notes = append(notes, "Chưa rõ cách đọc \""+strings.Join(claims.groups, "\", \"")+"\": một lượng, hay số hiệu đứng trước một lượng? Bạn viết lại con số liền (không dấu cách) hoặc có dấu chấm ngăn nghìn.")
	}

	resp := contracts.AskResponse{
		Route: plan.Route, Outcome: plan.Outcome, Intent: plan.Intent.Name, PackVersion: a.RT.PackVersion, TraceID: uuid.NewString(),
	}
	vars := map[string]string{"reason": plan.Reason}
	var ci clarifyInfo

	reader := a.RT.Policy.Holding(pr, policy.CapMetricsRead)

	execCtx := &routeExecContext{
		tr: tr, now: now, pr: pr, reader: reader,
		in: in, cls: cls, rw: rw, names: names, notes: notes,
		rival: rival, doubt: doubt, group: group,
		plan: &plan, resp: &resp, vars: vars, why: &why, ci: &ci,
	}
	handler, ok := routeExecutors[plan.Route]
	if !ok {
		return Outcome{}, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("route %s chưa có capability trong luồng hỏi", plan.Route))
	}
	if err := handler(a, ctx, execCtx); err != nil {
		return Outcome{}, err
	}

	red := a.newScopeRedactor(ctx, reader, req.Text, entityRefs(res, cls, ci, routed, plan)...)
	if !a.noWhy {
		why.Normalize = explainNormalize(in)

		why.Resolve = explainResolve(in, res, routed.Narrowed, ci, a.RT.Policy.InScope(reader, nil))
		why.Intent = explainIntent(cls, ci)
		why.Route = a.explainRoute(routed, plan)
		led.settle(&why, red)
	}

	if traces.Sanitize(in.Raw) != in.Raw || traces.Sanitize(req.Text) != req.Text || slices.ContainsFunc(cls.Why.Reasons, func(l string) bool { return traces.Sanitize(l) != l }) {
		why = why.WithholdQuoted()
	}
	if a.Deps.DLP != nil {
		if resp.Answer != "" {
			if scrubbed, changed := a.Deps.DLP.Scrub(resp.Answer); changed {
				resp.Answer = scrubbed
			}
		}
		if resp.Clarification != nil && resp.Clarification.Question != "" {
			if scrubbed, changed := a.Deps.DLP.Scrub(resp.Clarification.Question); changed {
				resp.Clarification.Question = scrubbed
			}
		}
	}
	if a.beforeDecision != nil {
		a.beforeDecision(&resp)
	}
	d := a.decision(pr, now, req.Text, in, res, plan.Intent, resp)
	if a.afterDecision != nil {
		a.afterDecision(&d)
	}
	red.decision(&d)
	var histErr error

	if h := a.Deps.History; h != nil && plan.Route == contracts.RouteRAG {
		histQ := req.Text
		if a.Deps.DLP != nil {
			histQ, _ = a.Deps.DLP.Scrub(histQ)
		}
		histErr = h.Append(ctx, pr.TenantID, pr.ID, req.ConversationID, Turn{Question: histQ, Answer: resp.Answer})
	}
	if !a.noWhy {
		if histErr != nil {
			why.Respond.Reason("không ghi được lượt vào lịch sử hội thoại (%s)", contracts.FaultOf(histErr))
		}

		a.noteDelivered(&why, d.Answer, led)
		d.Why = finalWhy(why, red)
	}
	if fl.Enabled() {
		fl.Decision(traceID, "S9_VALIDATE", string(resp.Verdict.Action), "", map[string]any{
			"pass":       resp.Verdict.Pass,
			"violations": len(resp.Verdict.Violations),
		})
		fl.StageEnd(traceID, "S10_COMPLETE", tr.TotalMs(), map[string]any{
			"outcome":   resp.Outcome,
			"route":     plan.Route,
			"citations": len(resp.Citations),
		})
	}
	return Outcome{
		Response: resp, Plan: plan, Decision: d,
		Spans: tr.Spans(), TotalMs: tr.TotalMs(), UnaccountedMs: tr.Unaccounted(),
	}, nil
}
