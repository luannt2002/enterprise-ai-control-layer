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
	"runtime/debug"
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

	in, _ := traces.Measure(tr, "normalize", func() (contracts.NormalizedInput, error) {
		return a.RT.Normalizer.Normalize(req.Text, normalization.Options{Now: now}), nil
	})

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
		histErr = h.Append(ctx, pr.TenantID, pr.ID, req.ConversationID, Turn{Question: req.Text, Answer: resp.Answer})
	}
	if !a.noWhy {
		if histErr != nil {
			why.Respond.Reason("không ghi được lượt vào lịch sử hội thoại (%s)", contracts.FaultOf(histErr))
		}

		a.noteDelivered(&why, d.Answer, led)
		d.Why = finalWhy(why, red)
	}
	return Outcome{
		Response: resp, Plan: plan, Decision: d,
		Spans: tr.Spans(), TotalMs: tr.TotalMs(), UnaccountedMs: tr.Unaccounted(),
	}, nil
}

var codeVersion = func() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "(unknown)"
	}
	rev, dirty := "", false
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return bi.Main.Version
	}
	if dirty {
		rev += "+dirty"
	}
	return rev
}()

func (a *Ask) decision(pr contracts.Principal, now time.Time, question string, in contracts.NormalizedInput,
	res contracts.Resolution, it contracts.Intent, resp contracts.AskResponse) traces.Decision {

	d := traces.Decision{
		TraceID: resp.TraceID, Tenant: string(pr.TenantID), Principal: pr.ID, Kind: string(pr.Kind), Roles: pr.Roles,
		Attributes: pr.Attributes, Now: now, PackVersion: a.RT.PackVersion, CodeVersion: codeVersion,
		DataVersion: a.Deps.DataVersion, Question: question,
		Intent: it.Name, Route: string(resp.Route), Outcome: string(resp.Outcome), Answer: resp.Answer,
	}
	for _, sp := range in.Spans {
		d.Normalized = append(d.Normalized, fmt.Sprintf("%s:%s=%s", sp.Kind, sp.Raw, valueText(sp.Value)))
	}
	for _, raw := range in.InvalidDates {
		d.Normalized = append(d.Normalized, fmt.Sprintf("%s:%s=invalid", contracts.ValueDate, raw))
	}
	for _, e := range res.Entities {
		d.Entities = append(d.Entities, e.ID)
	}
	for _, m := range res.Ambiguous {
		ids := make([]string, 0, len(m.Candidates))
		for _, c := range m.Candidates {
			ids = append(ids, c.ID)
		}
		d.Entities = append(d.Entities, "?"+strings.Join(ids, "|"))
	}
	names := make([]string, 0, len(it.Slots))
	for n := range it.Slots {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		s, v := it.Slots[n], it.Slots[n].Text
		switch {
		case s.Entity != nil:
			v = s.Entity.ID
		case s.Value != nil:
			v = valueText(*s.Value)
		}
		d.Slots = append(d.Slots, n+"="+v)
	}
	for _, m := range it.Missing {
		d.Slots = append(d.Slots, m+"=?")
	}
	for _, c := range resp.Citations {
		d.Evidence = append(d.Evidence, c.EvidenceID)
	}
	d.Verdict = fmt.Sprintf("%t|%s", resp.Verdict.Pass, resp.Verdict.Action)
	for i, v := range resp.Verdict.Violations {
		sep := ","
		if i == 0 {
			sep = "|"
		}
		d.Verdict += sep + v.Code
	}
	return d
}

func valueText(v contracts.Value) string {
	s := v.Number + v.Unit + v.Text
	if v.Approx {
		s += "~"
	}
	return s
}

func (a *Ask) Replay(ctx context.Context, d traces.Decision) ([]string, error) {
	if d.PackVersion != a.RT.PackVersion || d.DataVersion != a.Deps.DataVersion {
		return nil, contracts.Errorf(contracts.FaultInput, "phát lại cần đúng phiên bản pack và dữ liệu đã ghi")
	}
	re := *a
	re.Deps.Now = func() time.Time { return d.Now }
	re.Deps.History = nil
	re.Deps.Rewriter = nil
	pr := contracts.Principal{ID: d.Principal, TenantID: contracts.TenantID(d.Tenant), Kind: contracts.PrincipalKind(d.Kind),
		Roles: d.Roles, Attributes: d.Attributes}
	out, err := re.Handle(ctx, pr, contracts.AskRequest{ConversationID: "replay", MessageID: d.TraceID, Text: d.Question})
	if err != nil {
		return nil, err
	}
	return traces.Diff(d, out.Decision), nil
}
