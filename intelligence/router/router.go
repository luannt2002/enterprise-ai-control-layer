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

var terminalOutcomes = map[contracts.RouteKind]contracts.Outcome{
	contracts.RouteClarification: contracts.OutcomeClarificationRequired,
	contracts.RouteReject:        contracts.OutcomeOutOfScope,
}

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

	cls.Intent, narrowed = narrow(cls, def, held, pol, st.NarrowParent, lineage)
	plan = contracts.RoutePlan{Intent: cls.Intent}

	if blocked, denied := checkCapabilities(set, cls, def, pr, pol, check); denied {
		return applyBlocked(plan, blocked)
	}
	if blocked, denied := checkEntityScopes(cls, held, pol, lineage, check); denied {
		return applyBlocked(plan, blocked)
	}
	if clarify, missing := checkMissingSlots(cls, in, check); missing {
		return applyBlocked(plan, clarify)
	}

	return resolveFinalPlan(plan, cls, def, check)
}

func applyBlocked(plan, blocked contracts.RoutePlan) contracts.RoutePlan {
	plan.Route, plan.Template, plan.Outcome, plan.Reason = blocked.Route, blocked.Template, blocked.Outcome, blocked.Reason
	return plan
}

func checkMissingSlots(cls intent.Result, in contracts.NormalizedInput, check checkFn) (contracts.RoutePlan, bool) {
	if !check("thiếu khe bắt buộc", contracts.RouteClarification, len(cls.Intent.Missing) > 0, orNone(strings.Join(cls.Intent.Missing, ", "), "mọi khe bắt buộc đã có")) {
		return contracts.RoutePlan{}, false
	}
	reason := "thiếu khe bắt buộc: " + strings.Join(cls.Intent.Missing, ", ")
	if cls.Unclear.Any() {
		reason = "câu nêu nhiều giá trị khác nhau hoặc ngày hỏng cho khe: " + strings.Join(cls.Intent.Missing, ", ")
	}
	if len(in.Ambiguities) > 0 {
		reason += " (có viết tắt mơ hồ)"
	}
	return contracts.RoutePlan{
		Route:    contracts.RouteClarification,
		Template: tplClarifyMissing,
		Outcome:  contracts.OutcomeClarificationRequired,
		Reason:   reason,
	}, true
}

func resolveFinalPlan(plan contracts.RoutePlan, cls intent.Result, def intent.Def, check checkFn) contracts.RoutePlan {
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
	plan.Outcome = terminalOutcomes[plan.Route]
	plan.Steps = slices.Clone(routeStepTemplates[plan.Route])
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
		return routeNeedMeaning(set, cls, pr, pol, lineage, check), true
	case check("không ý định nào khớp", contracts.RouteKind(st.UnmatchedRoute), cls.Intent.Name == "", pick(cls.Intent.Name == "", "route do pack chọn cho câu không khớp ý định nào", "đã có ý định "+cls.Intent.Name)):
		r := contracts.RouteKind(st.UnmatchedRoute)
		return contracts.RoutePlan{
			Route: r, Template: st.UnmatchedTemplate,
			Reason: "không ý định nào khớp", Outcome: terminalOutcomes[r],
		}, true
	}
	return contracts.RoutePlan{}, false
}

func routeNeedMeaning(set *intent.Set, cls intent.Result, pr contracts.Principal, pol policy.Policy, lineage func(contracts.EntityRef) []string, check checkFn) contracts.RoutePlan {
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
			}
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
	return plan
}

type capabilityRequirement struct {
	rule       string
	capability string
	reasonTail string
	showRoles  bool
}

func checkCapabilities(set *intent.Set, cls intent.Result, def intent.Def, pr contracts.Principal, pol policy.Policy, check checkFn) (contracts.RoutePlan, bool) {
	reqs := []capabilityRequirement{
		{rule: "capability của ý định", capability: def.Capability, showRoles: true},
	}
	if cls.Compare != "" {
		cdef, _ := set.Def(cls.Compare)
		reqs = append(reqs, capabilityRequirement{rule: "capability của vế so sánh", capability: cdef.Capability, reasonTail: " cho vế so sánh"})
	}
	if cls.Knowledge != "" {
		kdef, _ := set.Def(cls.Knowledge)
		reqs = append(reqs, capabilityRequirement{rule: "capability của phần tri thức", capability: kdef.Capability, reasonTail: " cho phần tri thức"})
	}
	for _, req := range reqs {
		if req.capability == "" {
			continue
		}
		ok := pol.Allows(pr, req.capability)
		detail := req.capability + ": " + pick(ok, "có", "thiếu")
		if req.showRoles {
			detail += " (vai " + strings.Join(pr.Roles, ", ") + ")"
		}
		if check(req.rule, contracts.RouteReject, !ok, detail) {
			return contracts.RoutePlan{
				Route: contracts.RouteReject, Template: tplForbidden, Outcome: contracts.OutcomePermissionDenied,
				Reason: "thiếu capability " + req.capability + req.reasonTail,
			}, true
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

func narrow(cls intent.Result, def intent.Def, pr contracts.Principal, pol policy.Policy, parent ParentType, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	it := cls.Intent
	if len(cls.Candidates) == 0 {
		return it, contracts.Narrowing{}
	}
	slot := entitySlotName(def)
	if slot == "" {
		return it, contracts.Narrowing{}
	}
	if cur, ok := it.Slots[slot]; ok && cur.Entity != nil {
		return narrowByParent(it, slot, cur.Entity, cls.Candidates, parent, lineage)
	}
	return narrowByScope(it, slot, cls.Candidates, pr, pol, lineage)
}

func entitySlotName(def intent.Def) string {
	for _, sd := range def.Slots {
		if sd.From == "entity" {
			return sd.Name
		}
	}
	return ""
}

func narrowByParent(it contracts.Intent, slot string, cur *contracts.EntityRef, candidates []contracts.EntityRef, parent ParentType, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	if parent.Type == "" || cur.Type != parent.Type {
		return it, contracts.Narrowing{}
	}
	var keep []contracts.EntityRef
	for _, c := range candidates {
		if slices.Contains(lineage(c), cur.Key) {
			keep = append(keep, c)
		}
	}
	nar := contracts.Narrowing{
		Slot: slot, By: parent.Type, ByLabel: parent.Label,
		Before: keysOf(candidates), After: keysOf(keep),
	}
	slots := maps.Clone(it.Slots)
	if len(keep) != 1 {
		delete(slots, slot)
		it.Slots = slots
		it.Missing = append(slices.Clone(it.Missing), slot)
		return it, nar
	}
	return assignNarrowedSlot(it, slots, slot, keep[0], nar)
}

func narrowByScope(it contracts.Intent, slot string, candidates []contracts.EntityRef, pr contracts.Principal, pol policy.Policy, lineage func(contracts.EntityRef) []string) (contracts.Intent, contracts.Narrowing) {
	var keep []contracts.EntityRef
	for _, c := range candidates {
		if pol.InScope(pr, lineage(c)) {
			keep = append(keep, c)
		}
	}
	nar := contracts.Narrowing{
		Slot: slot, By: contracts.NarrowByScope,
		Before: keysOf(candidates), After: keysOf(keep),
	}
	if len(keep) != 1 {
		return it, nar
	}
	it.Missing = slices.DeleteFunc(slices.Clone(it.Missing), func(m string) bool { return m == slot })
	slots := make(map[string]contracts.Slot, len(it.Slots)+1)
	maps.Copy(slots, it.Slots)
	return assignNarrowedSlot(it, slots, slot, keep[0], nar)
}

func assignNarrowedSlot(it contracts.Intent, slots map[string]contracts.Slot, slot string, ref contracts.EntityRef, nar contracts.Narrowing) (contracts.Intent, contracts.Narrowing) {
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
