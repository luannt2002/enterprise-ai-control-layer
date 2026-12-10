package router

import (
	"maps"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

const (
	tplClarifyIntent      = "clarify_intent"
	tplClarifyMissing     = "clarify_missing"
	tplForbidden          = "forbidden"
	tplUnsupportedMeaning = "unsupported_meaning"
	tplCompareTotal       = "compare_total"
	ruleIntentFallback    = "intent:fallback"
)

type Settings struct {
	UnmatchedRoute    string     `yaml:"unmatched_route"`
	UnmatchedTemplate string     `yaml:"unmatched_template"`
	NarrowParent      ParentType `yaml:"narrow_parent"`
}

type ParentType struct {
	Type  string `yaml:"type"`
	Label string `yaml:"label"`
}

type checkFn func(rule string, route contracts.RouteKind, fired bool, detail string) bool

func Route(set *intent.Set, cls intent.Result, in contracts.NormalizedInput, pr contracts.Principal, pol policy.Policy, st Settings,
	lineage func(e contracts.EntityRef) []string) (plan contracts.RoutePlan) {

	var checked []contracts.RouteCheck
	var narrowed contracts.Narrowing
	defer func() { plan.Checked, plan.Narrowed = checked, narrowed }()

	check := func(rule string, route contracts.RouteKind, fired bool, detail string) bool {
		checked = append(checked, contracts.RouteCheck{Rule: rule, Route: route, Fired: fired, Detail: detail})
		return fired
	}

	if early, done := routeUnresolvedIntent(set, cls, pr, pol, st, lineage, check); done {
		return early
	}

	def, _ := set.Def(cls.Intent.Name)
	held := pol.Holding(pr, def.Capability)
	if cls.Compare != "" {
		cdef, _ := set.Def(cls.Compare)
		held = pol.Holding(held, cdef.Capability)
	}

	var it contracts.Intent
	it, narrowed = narrow(cls, def, held, pol, st.NarrowParent, lineage)
	plan = contracts.RoutePlan{Intent: it}
	cls.Intent = plan.Intent

	if blocked, denied := checkCapabilities(set, cls, def, pr, pol, check); denied {
		plan.Route, plan.Template, plan.Outcome, plan.Reason = blocked.Route, blocked.Template, blocked.Outcome, blocked.Reason
		return plan
	}
	if blocked, denied := checkEntityScopes(cls, held, pol, lineage, check); denied {
		plan.Route, plan.Template, plan.Outcome, plan.Reason = blocked.Route, blocked.Template, blocked.Outcome, blocked.Reason
		return plan
	}

	if check("thiếu khe bắt buộc", contracts.RouteClarification, len(cls.Intent.Missing) > 0, orNone(strings.Join(cls.Intent.Missing, ", "), "mọi khe bắt buộc đã có")) {
		plan.Route, plan.Template, plan.Outcome = contracts.RouteClarification, tplClarifyMissing, contracts.OutcomeClarificationRequired
		plan.Reason = "thiếu khe bắt buộc: " + strings.Join(cls.Intent.Missing, ", ")
		if cls.Unclear.Any() {
			plan.Reason = "câu nêu nhiều giá trị khác nhau hoặc ngày hỏng cho khe: " + strings.Join(cls.Intent.Missing, ", ")
		}
		if len(in.Ambiguities) > 0 {
			plan.Reason += " (có viết tắt mơ hồ)"
		}
		return plan
	}

	plan.Route, plan.Template = contracts.RouteKind(def.Route), def.Template
	plan.Reason = "ý định " + def.Name + " khớp luật"
	if cls.Intent.Rule == ruleIntentFallback {
		plan.Reason = "ý định " + def.Name + " do dự phòng S4 chọn"
	}
	check("route khai của ý định", plan.Route, true, def.Name+" → "+def.Route)

	if check("câu so sánh hai nghĩa", contracts.RouteCalculation, cls.Compare != "", orNone(cls.Compare, "không có vế so sánh")) {
		plan.Route, plan.Template = contracts.RouteCalculation, tplCompareTotal
		plan.Reason += ", so với " + cls.Compare
	}
	if check("ý định tri thức khớp kèm", contracts.RouteHybrid, cls.Knowledge != "" && (plan.Route == contracts.RouteSQLQuery || plan.Route == contracts.RouteCalculation),
		orNone(cls.Knowledge, "không có ý định tri thức khớp kèm")) {
		plan.Route = contracts.RouteHybrid
		plan.Reason += " + tri thức " + cls.Knowledge
	}
	plan.Outcome = terminalOutcome(plan.Route)
	plan.Steps = buildSteps(plan.Route)
	return plan
}

func routeUnresolvedIntent(set *intent.Set, cls intent.Result, pr contracts.Principal, pol policy.Policy, st Settings,
	lineage func(contracts.EntityRef) []string, check checkFn) (contracts.RoutePlan, bool) {

	switch {
	case check("nhiều ý định cùng khớp", contracts.RouteClarification, len(cls.Ambiguous) > 0, orNone(strings.Join(cls.Ambiguous, ", "), "không có ý định nào hoà nhau")):
		return contracts.RoutePlan{
			Route: contracts.RouteClarification, Template: tplClarifyIntent,
			Reason:  "nhiều ý định cùng khớp: " + strings.Join(cls.Ambiguous, ", "),
			Outcome: contracts.OutcomeClarificationRequired,
		}, true
	case check("thiếu thuật ngữ bắt buộc", contracts.RouteClarification, len(cls.NeedTerm) > 0, orNone(strings.Join(cls.NeedTerm, ", "), "không có ý định nào khớp từ khoá mà thiếu thuật ngữ")):
		return contracts.RoutePlan{
			Route: contracts.RouteClarification, Template: tplClarifyIntent,
			Reason:  "khớp từ khoá nhưng thiếu thuật ngữ bắt buộc: " + strings.Join(cls.NeedTerm, ", "),
			Outcome: contracts.OutcomeClarificationRequired,
		}, true
	case check("hỏi lại nghĩa số liệu", contracts.RouteClarification, len(cls.NeedMeaning) > 0, orNone(strings.Join(cls.NeedMeaning, ", "), "không rơi vào trường hợp có thực thể và thuật ngữ mà không từ khoá nào khớp")):
		for _, e := range cls.Mentioned {
			keys := lineage(e)
			out := !slices.ContainsFunc(cls.NeedMeaning, func(m string) bool {
				d, _ := set.Def(m)
				return pol.InScope(pol.Holding(pr, d.Capability), keys)
			})
			if check("phạm vi dữ liệu (câu hỏi nghĩa số liệu)", contracts.RouteReject, out, e.Key+": "+pick(out, "ngoài phạm vi", "trong phạm vi")) {
				return contracts.RoutePlan{
					Route: contracts.RouteReject, Template: tplForbidden, Outcome: contracts.OutcomePermissionDenied,
					Reason: "thực thể " + e.Key + " ngoài phạm vi dữ liệu của người hỏi",
				}, true
			}
		}
		plan := contracts.RoutePlan{
			Route: contracts.RouteClarification, Template: tplClarifyIntent,
			Reason:  "có thực thể và thuật ngữ nhưng không từ khoá ý định nào khớp: " + strings.Join(cls.NeedMeaning, ", "),
			Outcome: contracts.OutcomeClarificationRequired,
		}
		if len(cls.Unsupported) > 0 {
			names := make([]string, len(cls.Unsupported))
			for i, u := range cls.Unsupported {
				names[i] = u.Name
			}
			plan.Template, plan.Reason = tplUnsupportedMeaning, "nghĩa chưa hỗ trợ: "+strings.Join(names, ", ")
		}
		return plan, true
	case check("không ý định nào khớp", contracts.RouteKind(st.UnmatchedRoute), cls.Intent.Name == "", pick(cls.Intent.Name == "", "route do pack chọn cho câu không khớp ý định nào", "đã có ý định "+cls.Intent.Name)):
		r := contracts.RouteKind(st.UnmatchedRoute)
		return contracts.RoutePlan{
			Route: r, Template: st.UnmatchedTemplate,
			Reason: "không ý định nào khớp", Outcome: terminalOutcome(r),
		}, true
	}
	return contracts.RoutePlan{}, false
}

func checkCapabilities(set *intent.Set, cls intent.Result, def intent.Def, pr contracts.Principal, pol policy.Policy, check checkFn) (contracts.RoutePlan, bool) {
	if def.Capability != "" {
		ok := pol.Allows(pr, def.Capability)
		if check("capability của ý định", contracts.RouteReject, !ok, def.Capability+": "+pick(ok, "có", "thiếu")+" (vai "+strings.Join(pr.Roles, ", ")+")") {
			return contracts.RoutePlan{
				Route: contracts.RouteReject, Template: tplForbidden, Outcome: contracts.OutcomePermissionDenied,
				Reason: "thiếu capability " + def.Capability,
			}, true
		}
	}
	if cls.Compare != "" {
		if cdef, _ := set.Def(cls.Compare); cdef.Capability != "" {
			ok := pol.Allows(pr, cdef.Capability)
			if check("capability của vế so sánh", contracts.RouteReject, !ok, cdef.Capability+": "+pick(ok, "có", "thiếu")) {
				return contracts.RoutePlan{
					Route: contracts.RouteReject, Template: tplForbidden, Outcome: contracts.OutcomePermissionDenied,
					Reason: "thiếu capability " + cdef.Capability + " cho vế so sánh",
				}, true
			}
		}
	}
	if cls.Knowledge != "" {
		if kdef, _ := set.Def(cls.Knowledge); kdef.Capability != "" {
			ok := pol.Allows(pr, kdef.Capability)
			if check("capability của phần tri thức", contracts.RouteReject, !ok, kdef.Capability+": "+pick(ok, "có", "thiếu")) {
				return contracts.RoutePlan{
					Route: contracts.RouteReject, Template: tplForbidden, Outcome: contracts.OutcomePermissionDenied,
					Reason: "thiếu capability " + kdef.Capability + " cho phần tri thức",
				}, true
			}
		}
	}
	return contracts.RoutePlan{}, false
}

func checkEntityScopes(cls intent.Result, held contracts.Principal, pol policy.Policy, lineage func(contracts.EntityRef) []string, check checkFn) (contracts.RoutePlan, bool) {
	for _, name := range slices.Sorted(maps.Keys(cls.Intent.Slots)) {
		s := cls.Intent.Slots[name]
		if s.Entity == nil {
			continue
		}
		out := !pol.InScope(held, lineage(*s.Entity))
		if check("phạm vi dữ liệu", contracts.RouteReject, out, s.Entity.Key+": "+pick(out, "ngoài phạm vi", "trong phạm vi")+" của người hỏi") {
			return contracts.RoutePlan{
				Route: contracts.RouteReject, Template: tplForbidden, Outcome: contracts.OutcomePermissionDenied,
				Reason: "thực thể " + s.Entity.Key + " ngoài phạm vi dữ liệu của người hỏi",
			}, true
		}
	}
	return contracts.RoutePlan{}, false
}

var routeStepTemplates = map[contracts.RouteKind][]contracts.Step{
	contracts.RouteSQLQuery:    {{Kind: contracts.StepTool, Name: "metric_total"}},
	contracts.RouteCalculation: {{Kind: contracts.StepCalculate, Name: "derived_metric"}},
	contracts.RouteRAG:         {{Kind: contracts.StepRetrieve, Name: "knowledge"}, {Kind: contracts.StepGenerate, Name: "answer"}},
	contracts.RouteHybrid: {
		{Kind: contracts.StepTool, Name: "metric_total"},
		{Kind: contracts.StepRetrieve, Name: "knowledge"},
		{Kind: contracts.StepCalculate, Name: "compare"},
		{Kind: contracts.StepGenerate, Name: "answer"},
	},
}

func buildSteps(route contracts.RouteKind) []contracts.Step {
	return slices.Clone(routeStepTemplates[route])
}

func narrow(cls intent.Result, def intent.Def, pr contracts.Principal, pol policy.Policy, parent ParentType, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	it := cls.Intent
	if len(cls.Candidates) == 0 {
		return it, contracts.Narrowing{}
	}
	slot := ""
	for _, sd := range def.Slots {
		if sd.From == "entity" {
			slot = sd.Name
			break
		}
	}
	if slot == "" {
		return it, contracts.Narrowing{}
	}
	nar := contracts.Narrowing{Slot: slot, Before: keysOf(cls.Candidates)}
	var keep []contracts.EntityRef
	if cur, ok := it.Slots[slot]; ok && cur.Entity != nil {
		if parent.Type == "" || cur.Entity.Type != parent.Type {
			return it, contracts.Narrowing{}
		}
		nar.By, nar.ByLabel = parent.Type, parent.Label
		for _, c := range cls.Candidates {
			if slices.Contains(lineage(c), cur.Entity.Key) {
				keep = append(keep, c)
			}
		}
		nar.After = keysOf(keep)
		if len(keep) != 1 {
			delete(it.Slots, slot)
			it.Missing = append(it.Missing, slot)
			return it, nar
		}
	} else {
		nar.By = contracts.NarrowByScope
		for _, c := range cls.Candidates {
			if pol.InScope(pr, lineage(c)) {
				keep = append(keep, c)
			}
		}
		nar.After = keysOf(keep)
		if len(keep) != 1 {
			return it, nar
		}
		var rest []string
		for _, m := range it.Missing {
			if m != slot {
				rest = append(rest, m)
			}
		}
		it.Missing = rest
	}
	slots := make(map[string]contracts.Slot, len(it.Slots)+1)
	maps.Copy(slots, it.Slots)
	ref := keep[0]
	slots[slot] = contracts.Slot{Name: slot, Entity: &ref}
	it.Slots = slots
	nar.Chosen = ref.Key
	return it, nar
}

func keysOf(refs []contracts.EntityRef) []string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.Key
	}
	return out
}

func terminalOutcome(r contracts.RouteKind) contracts.Outcome {
	switch r {
	case contracts.RouteClarification:
		return contracts.OutcomeClarificationRequired
	case contracts.RouteReject:
		return contracts.OutcomeOutOfScope
	}
	return ""
}

func pick(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func orNone(s, none string) string {
	if s == "" {
		return none
	}
	return s
}
