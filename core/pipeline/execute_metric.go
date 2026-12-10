package pipeline

import (
	"context"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"strconv"
	"strings"
	"time"
)

func (a *Ask) answerMetric(ctx context.Context, tr *traces.Trace, now time.Time, plan *contracts.RoutePlan,
	in contracts.NormalizedInput, names []mention, it contracts.Intent, resp *contracts.AskResponse, vars map[string]string, why *traces.Why) error {

	entitySlot, metric := firstEntitySlot(it), it.Slots["metric"].Text
	ids, err := entityresolution.Expand(ctx, a.Deps.Directory, entitySlot.Entity.ID)
	if err != nil {
		return err
	}
	from, to, err := periodBounds(it, now)
	if err != nil {
		return err
	}

	result, err := traces.Measure(tr, "execute", func() (sourceoftruth.Result, error) {
		if cm := it.Slots["compare_metric"].Text; cm != "" {
			return a.RT.Metrics.Compare(ctx, a.Deps.Facts, metric, cm, ids, from, to)
		}
		if _, derived := a.RT.Metrics.Derived(metric); derived {
			return a.RT.Metrics.Derive(ctx, a.Deps.Facts, metric, ids, from, to)
		}
		return a.RT.Metrics.Query(ctx, a.Deps.Facts, sourceoftruth.MetricQuery{Metric: metric, EntityIDs: ids, From: from, To: to})
	})
	if err != nil {
		return err
	}

	pkg := contracts.ContextPackage{Evidence: result.Evidence, Conflicts: result.Conflicts}
	resp.Conflicts = result.Conflicts
	prefix := ""
	if plan.Route == contracts.RouteHybrid {
		prefix = "số liệu: "
	}

	if !a.noWhy {
		defer func() { a.noteMetricContext(why, prefix, result, pkg, entitySlot.Entity.Key, len(ids)) }()
	}
	for _, e := range result.Evidence {
		resp.Citations = append(resp.Citations, contracts.Citation{EvidenceID: e.ID, Source: e.Source})
	}

	vars["metric_label"] = a.metricLabel(metric)
	vars["entity_name"], vars["entity_key"] = entitySlot.Entity.Name, entitySlot.Entity.Key
	vars["period"] = displayPeriod(from, to)
	if def, ok := a.RT.Intents.Def(it.Name); ok && def.Assumption != "" {

		vars["assumption_note"] = " " + def.Assumption
	}

	switch {
	case result.NeedsReview:

		plan.Route, plan.Template = contracts.RouteHumanEscalation, "needs_review"
		resp.Route = plan.Route
		var reasons []string
		for _, c := range result.Conflicts {
			if c.NeedsReview {
				reasons = append(reasons, c.Reason)
			}
		}
		vars["reason"] = strings.Join(reasons, "; ")

		plan.Reason = "nguồn ngang thẩm quyền lệch quá dung sai, cần người duyệt: " + vars["reason"]
		resp.Answer = a.render("needs_review", vars)
		a.noteTemplateDraft(ctx, why, prefix, "needs_review", resp.Answer)
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionEscalate}
		resp.Outcome = contracts.OutcomeHumanReviewRequired
		return nil
	case result.Total == nil:
		resp.Answer = a.render("no_data", vars)
		a.noteTemplateDraft(ctx, why, prefix, "no_data", resp.Answer)
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		resp.Outcome = contracts.OutcomeInsufficientEvidence
		return nil
	}

	vars["value"] = displayNumber(result.Total.Number)
	vars["unit"] = a.unitLabel(result.Total.Unit)
	if result.Approx {
		vars["approx_note"] = a.RT.Templates["approx_note"]
	}

	subject, period := entitySlot.Entity.ID, sourceoftruth.PeriodKey(from, to)
	stampSubject(pkg.Evidence, subject)
	claims := []contracts.Claim{{Subject: subject, Metric: result.Metric, Period: period, Value: result.Total,
		Source: "calculation", EvidenceIDs: []string{"calc:" + result.Metric}}}
	compare := it.Slots["compare_metric"].Text
	if compare != "" {

		vars["left_label"], vars["right_label"] = a.metricLabel(metric), lowerFirst(a.metricLabel(compare))
		for _, side := range []struct{ id, key string }{{metric, "left_value"}, {compare, "right_value"}} {
			for _, e := range result.Evidence {
				if e.ID == "calc:"+side.id && len(e.Values) == 1 {
					v := e.Values[0]
					vars[side.key] = displayNumber(v.Number)
					claims = append(claims, contracts.Claim{Subject: subject, Metric: side.id, Period: period, Value: &v,
						Source: "calculation", EvidenceIDs: []string{e.ID}})
				}
			}
		}
	}
	items, itemClaims := a.conflictItems(result.Conflicts)
	claims = append(claims, itemClaims...)
	if len(items) > 0 {

		shown := items
		if len(shown) > 3 {
			shown = items[:3]
			vars["count"] = strconv.Itoa(len(items) - 3)
			vars["conflict_more"] = a.fragment("conflict_more", vars)
			count := contracts.Value{Number: vars["count"]}
			pkg.Evidence = append(pkg.Evidence, contracts.Evidence{ID: "count:conflicts", Kind: contracts.EvidenceCalculation,
				Text: "số chỗ lệch không kê ra", Values: []contracts.Value{count}, Source: contracts.SourceRef{SourceType: "calculation"},
				Subject: subject, Metric: "conflict_count", Period: period})
			claims = append(claims, contracts.Claim{Subject: subject, Metric: "conflict_count", Period: period, Value: &count,
				Source: "calculation", EvidenceIDs: []string{"count:conflicts"}})
		}
		vars["conflicts"] = strings.Join(shown, "; ")
		vars["conflict_note"] = a.fragment("conflict_note", vars)
	}
	ignore := []string{entitySlot.Entity.Name, entitySlot.Entity.Key}
	tmpl := plan.Template
	withheld := ""
	claimed, confirm := a.claimedValue(in, names, metric)
	if confirm && compare == "" {
		def, _ := a.RT.Metrics.Metric(metric)
		subj, err := a.subjectOf(ctx, entitySlot.Entity.ID)
		if err != nil {
			return err
		}
		if withheld = a.verdictGap(in, names, it, def, claimed, subj, result.UsedSources); withheld != "" {
			plan.Reason = "câu xác nhận chưa giải đủ chiều: " + withheld
		}
	}
	if confirm && compare == "" && withheld == "" {

		tmpl = "confirm_no"
		if c, err := decimal.Cmp(claimed.Number, result.Total.Number); err == nil && c == 0 {
			tmpl = "confirm_yes"
		}
		vars["claimed"] = displayNumber(claimed.Number) + " " + a.unitLabel(claimed.Unit)
		ignore = append(ignore, vars["claimed"])

		pkg.Evidence = append(pkg.Evidence, contracts.Evidence{ID: "question", Kind: contracts.EvidenceQuestion, Text: in.Raw,
			Values: []contracts.Value{claimed}, Source: contracts.SourceRef{SourceType: "question"}, Subject: subject, Metric: metric, Period: period})
		claims = append(claims, contracts.Claim{Subject: subject, Metric: metric, Period: period, Value: &claimed,
			Source: "question", EvidenceIDs: []string{"question"}})
		others, ev, otherClaims := a.otherMetrics(ctx, metric, ids, from, to, subject)
		if others != "" {
			vars["others"] = others
			vars["others_note"] = a.fragment("others_note", vars)
		}
		pkg.Evidence = append(pkg.Evidence, ev...)
		claims = append(claims, otherClaims...)
	}
	_, base := a.RT.Metrics.Metric(metric)
	if !a.noWhy {
		a.noteGate(why, gate{in: in, metric: metric, base: base, confirming: a.confirming(in.Raw), confirm: confirm, compare: compare != "", withheld: withheld,
			tmpl: tmpl, claimed: claimed, total: result.Total, subject: entitySlot.Entity.Key, used: result.UsedSources})
	}

	text := a.render(tmpl, vars)
	if withheld != "" {
		text += a.fragment("confirm_withheld", vars)
	}
	draft := contracts.Draft{Text: text, FromTemplate: true, Claims: claims}
	used := tmpl
	if withheld != "" {
		used += " + confirm_withheld"
	}
	a.noteTemplateDraft(ctx, why, prefix, used, draft.Text)

	violations, _ := traces.Measure(tr, "validate", func() ([]contracts.Violation, error) {
		v := validation.Fidelity(a.RT.Normalizer, draft, pkg, ignore, now)
		return append(v, validation.BindClaims(draft.Text, ignore[:2], draft.Claims, pkg.Evidence)...), nil
	})
	if len(violations) > 0 {
		a.noteRejected(ctx, why, prefix, draft.Text)
		resp.Answer = a.render("fallback_unverified", vars)
		resp.Verdict = contracts.Verdict{Pass: false, Violations: violations, Action: contracts.ActionFallback}
		resp.Outcome = contracts.OutcomeSystemFailure
		return nil
	}
	resp.Answer = draft.Text
	resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	resp.Outcome = contracts.OutcomeResolved
	return nil
}
