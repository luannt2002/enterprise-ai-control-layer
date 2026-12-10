package pipeline

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"maps"
	"slices"
	"strings"
)

type hiddenCandidate struct {
	ref contracts.EntityRef
	why string
}

type clarifyInfo struct {
	used       bool
	before     []contracts.EntityRef
	shown      []contracts.EntityRef
	hidden     []hiddenCandidate
	suppressed string
}

func rawSpan(raw string, start, end int) string {
	if start < 0 || end > len(raw) || start >= end {
		return ""
	}
	return raw[start:end]
}

func refKeys(refs []contracts.EntityRef) []string {
	var out []string
	for _, r := range refs {
		if !slices.Contains(out, r.Key) {
			out = append(out, r.Key)
		}
	}
	return out
}

const (
	maxListed       = 6
	maxWhyLines     = 40
	maxWhyLineRunes = 1500
)

func distinct(keys []string) []string {
	var out []string
	for _, k := range keys {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

func distinctRefs(refs []contracts.EntityRef) []contracts.EntityRef {
	var out []contracts.EntityRef
	for _, r := range refs {
		if !slices.ContainsFunc(out, func(x contracts.EntityRef) bool { return x.ID == r.ID }) {
			out = append(out, r)
		}
	}
	return out
}

func candidateCount(keys []string) string {
	if d := distinct(keys); len(d) != len(keys) {
		return fmt.Sprintf("%d ứng viên (%d khoá khác nhau)", len(keys), len(d))
	}
	return fmt.Sprintf("%d ứng viên", len(keys))
}

func afterText(keys []string) string {
	if len(keys) == 0 {
		return "không còn ứng viên nào"
	}
	return fmt.Sprintf("%s [%s]", candidateCount(keys), contracts.Brief(distinct(keys), maxListed, "ứng viên"))
}

type checkGroup struct {
	check contracts.RouteCheck
	n     int
}

func groupChecks(checks []contracts.RouteCheck) []checkGroup {
	var out []checkGroup
	for _, c := range checks {
		if i := slices.IndexFunc(out, func(g checkGroup) bool { return g.check == c }); i >= 0 {
			out[i].n++
			continue
		}
		out = append(out, checkGroup{c, 1})
	}
	return out
}

func ladderOf(groups []checkGroup) []checkGroup {
	var out []checkGroup
	for _, g := range groups {
		if last := len(out) - 1; last >= 0 && !g.check.Fired && !out[last].check.Fired && out[last].check.Rule == g.check.Rule && out[last].check.Route == g.check.Route {
			out[last].n += g.n
			continue
		}
		out = append(out, g)
	}
	return out
}

func explainNormalize(in contracts.NormalizedInput) traces.Notes {
	var n traces.Notes
	if len(in.Spans) == 0 {
		n.Reason("không có đoạn số, ngày, mã hay thuật ngữ nào được nhận ra")
	}
	for _, sp := range in.Spans {
		line := fmt.Sprintf("%s %s ← %s", sp.Kind, contracts.Quote(sp.Raw), sp.Rule)
		if sp.Confidence > 0 && sp.Confidence < 1 {
			line += fmt.Sprintf(" (độ tin cậy %.2f)", sp.Confidence)
		}
		n.Reasons = append(n.Reasons, line)
	}
	for _, amb := range in.Ambiguities {
		var readings []string
		for _, c := range amb.Candidates {
			readings = append(readings, valueText(c))
		}
		n.Reject("chỗ mơ hồ %s không được tự quyết (%s): các cách đọc %s", contracts.Quote(amb.Raw), amb.Reason, strings.Join(readings, " | "))
	}
	for _, raw := range in.InvalidDates {
		n.Reject("ngày %s không đọc được thành ngày trên lịch: bỏ, không đoán và không rơi về ngày mặc định", contracts.Quote(raw))
	}
	return n
}

func explainResolve(in contracts.NormalizedInput, res contracts.Resolution, nar contracts.Narrowing, ci clarifyInfo, fullScope bool) traces.Notes {
	var n traces.Notes
	if len(res.Entities)+len(res.Ambiguous) == 0 {
		n.Reason("không nhận ra thực thể nào trong câu")
	}
	for _, e := range res.Entities {
		line := fmt.Sprintf("cụm %s (khoá so khớp %s) khớp %s", contracts.Quote(rawSpan(in.Raw, e.Start, e.End)), contracts.Quote(e.Mention), e.Key)
		if fullScope {
			line += fmt.Sprintf(" (%s, loại %s)", e.Name, e.Type)
		}
		n.Reasons = append(n.Reasons, line)
	}
	for _, m := range res.Ambiguous {
		keys := refKeys(m.Candidates)
		n.Reason("cụm %s (khoá so khớp %s) khớp %d thực thể: %s — không chọn bừa", contracts.Quote(rawSpan(in.Raw, m.Start, m.End)), contracts.Quote(m.Mention),
			len(keys), contracts.Brief(keys, maxListed, "ứng viên"))
	}
	if nar.Slot != "" {
		by, dropWhy := "phạm vi dữ liệu của người hỏi", "ngoài phạm vi dữ liệu của người hỏi"
		if nar.By != contracts.NarrowByScope {
			by, dropWhy = nar.ByLabel+" đã nêu trong câu", "không thuộc "+nar.ByLabel+" đã nêu trong câu"
		}
		result := "giữ nguyên mơ hồ"
		if nar.Chosen != "" {
			result = "chọn " + nar.Chosen
		}
		n.Reason("gỡ mơ hồ cho khe %s bằng %s: trước lọc %s → sau lọc %s → %s", nar.Slot, by, candidateCount(nar.Before), afterText(nar.After), result)
		if dropped := len(nar.Before) - len(nar.After); dropped > 0 {
			n.Reject("%d ứng viên bị loại khi gỡ mơ hồ: %s (vết không nêu trạng thái phạm vi của từng ứng viên)", dropped, dropWhy)
		}
	}
	if ci.used {
		if len(ci.before) > 0 {
			n.Reason("ứng viên của câu hỏi lại: trước lọc phạm vi %d ứng viên → sau lọc %s", len(refKeys(ci.before)), afterText(refKeys(ci.shown)))
		}
		var reasons []string
		byWhy := map[string][]string{}
		for _, h := range ci.hidden {
			if _, ok := byWhy[h.why]; !ok {
				reasons = append(reasons, h.why)
			}
			if !slices.Contains(byWhy[h.why], h.ref.Key) {
				byWhy[h.why] = append(byWhy[h.why], h.ref.Key)
			}
		}
		for _, why := range reasons {
			n.Reject("%d ứng viên bị loại khỏi câu hỏi lại: %s (vết không nêu trạng thái phạm vi của từng ứng viên)", len(byWhy[why]), why)
		}
		if ci.suppressed != "" {
			n.Reason("không kể ứng viên thực thể trong câu hỏi lại: %s", ci.suppressed)
		}
	}
	return n
}

func explainIntent(cls intent.Result, ci clarifyInfo) traces.Notes {
	n := traces.Notes{Reasons: slices.Clone(cls.Why.Reasons), Rejected: slices.Clone(cls.Why.Rejected)}
	if !ci.used {
		return n
	}
	shown := distinctRefs(ci.shown)
	for i, c := range shown {
		if i == maxListed {
			n.Reason("và %d ứng viên hỏi lại khác, nguồn xác định theo cùng cách", len(shown)-maxListed)
			break
		}
		for _, o := range cls.Why.Origins {
			if o.ID != c.ID {
				continue
			}
			from := "S3"
			if o.From == intent.OriginS4 {
				from = "do S4 gộp thêm"
			}
			n.Reason("ứng viên hỏi lại %s ← %s: %s", c.Key, from, o.Note)
			break
		}
	}
	return n
}

func (a *Ask) explainRoute(routed, plan contracts.RoutePlan) traces.Notes {
	var n traces.Notes
	n.Reason("%s", routed.Reason)
	if len(routed.Checked) > 0 {
		groups := groupChecks(routed.Checked)
		ladder := ladderOf(groups)
		steps := make([]string, 0, len(ladder))
		for i, g := range ladder {

			step := fmt.Sprintf("%d) %s: qua", i+1, g.check.Rule)
			if g.check.Fired {
				step = fmt.Sprintf("%d) %s — %s → chọn %s", i+1, g.check.Rule, g.check.Detail, g.check.Route)
			}
			if g.n > 1 {
				step += fmt.Sprintf(" (×%d)", g.n)
			}
			steps = append(steps, step)
		}
		n.Reason("đã kiểm theo thứ tự: %s", strings.Join(steps, " · "))
		for _, g := range groups {
			if !g.check.Fired {
				line := fmt.Sprintf("%s (%s): không áp dụng — %s", g.check.Route, g.check.Rule, g.check.Detail)
				if g.n > 1 {
					line += fmt.Sprintf(" (×%d)", g.n)
				}
				n.Rejected = append(n.Rejected, line)
			}
		}
	}

	if def, ok := a.RT.Intents.Def(routed.Intent.Name); ok && def.Route != "" && contracts.RouteKind(def.Route) != routed.Route {
		n.Reject("%s (route khai của ý định %s): không đi — %s", def.Route, def.Name, routed.Reason)
	}
	if plan.Route != routed.Route {
		n.Reason("luồng hỏi ghi đè route %s thành %s: %s", routed.Route, plan.Route, plan.Reason)
		n.Reject("%s (route của router): bị ghi đè — %s", routed.Route, plan.Reason)
	}
	return n
}

func (a *Ask) noteMetricContext(why *traces.Why, prefix string, result sourceoftruth.Result, pkg contracts.ContextPackage, subject string, entities int) {
	n := &why.Context
	nMain := min(len(result.Evidence), len(pkg.Evidence))
	main, extra := pkg.Evidence[:nMain], pkg.Evidence[nMain:]
	type source struct{ authority, count int }
	groups := map[string]*source{}
	facts := 0
	for _, e := range main {
		if e.Kind != contracts.EvidenceFact {
			continue
		}
		facts++
		g := groups[e.Source.SourceType]
		if g == nil {
			g = &source{authority: e.Authority}
			groups[e.Source.SourceType] = g
		}
		g.count++
	}
	n.Reason("%sgói ngữ cảnh: %d bằng chứng (%d dữ liệu nguồn, %d bằng chứng khác của truy vấn, %d bằng chứng đi kèm thêm sau truy vấn)",
		prefix, len(pkg.Evidence), facts, len(main)-facts, len(extra))
	for _, src := range slices.SortedFunc(maps.Keys(groups), func(x, y string) int {
		if c := groups[x].authority - groups[y].authority; c != 0 {
			return c
		}
		return strings.Compare(x, y)
	}) {
		role := "không tạo nên con số chính (nguồn thẩm quyền thấp hơn, hoặc lệch)"
		switch {
		case slices.Contains(result.UsedSources, src):
			role = "tạo nên con số chính"
		case result.NeedsReview:
			role = "chưa được chọn: các nguồn ngang thẩm quyền nói khác nhau, chờ người duyệt"
		}
		n.Reason("%snguồn %s (thẩm quyền %d): %d bằng chứng — %s", prefix, src, groups[src].authority, groups[src].count, role)
	}
	for _, e := range main {
		if e.Kind == contracts.EvidenceCalculation {
			n.Reason("%s%s: phép tính của con số chính (%s)", prefix, e.ID, e.Formula)
		}
	}
	for _, e := range extra {
		switch {
		case e.Kind == contracts.EvidenceQuestion:
			vals := make([]string, len(e.Values))
			for i, v := range e.Values {
				vals[i] = contracts.Quote(valueText(v))
			}
			n.Reason("%s%s: con số do người hỏi nêu (%s) — nguồn là chính câu hỏi, không phải số liệu", prefix, e.ID, strings.Join(vals, ", "))
		case e.ID == "count:conflicts":
			n.Reason("%s%s: đếm số chỗ lệch không kê ra trong câu", prefix, e.ID)
		case e.Kind == contracts.EvidenceCalculation:
			n.Reason("%s%s: chỉ số khác cùng kỳ, kê thêm (không phải chỉ số được hỏi)", prefix, e.ID)
		}
	}
	n.Reason("%squyền: phạm vi dữ liệu đã kiểm ở S5 cho thực thể gốc %s; truy vấn chạy trên %d thực thể (gốc và con cháu), không lọc bằng chứng theo quyền sau truy vấn", prefix, subject, entities)
	for _, c := range result.Conflicts {
		for _, o := range c.Others {
			why := "thẩm quyền thấp hơn nguồn được chọn " + c.ChosenID
			if c.NeedsReview {
				why = "ngang thẩm quyền với nguồn còn lại — không chọn được, chờ người duyệt"
			}
			n.Reject("%snguồn %s = %s %s không được chọn làm con số chính (xung đột %s, chính sách %s): %s", prefix, o.SourceType, o.Number, o.Unit, c.Key, c.Policy, why)
		}
	}
}
