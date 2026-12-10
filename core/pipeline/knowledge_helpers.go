package pipeline

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"slices"
	"strings"
	"time"
)

func knowledgeAsOf(in contracts.NormalizedInput, now time.Time, asked string) (time.Time, string) {
	return askedMark(in, now, asked, false)
}

func askedMark(in contracts.NormalizedInput, now time.Time, asked string, anywhere bool) (time.Time, string) {
	type mark struct {
		raw string
		end time.Time
	}
	var ms []mark
	add := func(raw string, _ int, end time.Time) { ms = append(ms, mark{raw, end}) }
	for _, sp := range in.SpansOf(contracts.ValuePeriod, contracts.ValueDate) {
		if _, end, err := parseBounds(sp.Value.Text, now.Location()); err == nil {
			add(sp.Raw, sp.Start, end)
		}
	}
	for _, sp := range in.SpansOf(contracts.ValueNumber) {
		if q, ok := normalization.PeriodQualifier(in.Raw, sp.Start, sp.End); ok && q.Kind == normalization.QualifierYear {
			add(q.Raw, strings.LastIndex(in.Raw[:sp.End], q.Raw), time.Date(q.Value, 12, 31, 0, 0, 0, 0, now.Location()))
		}
	}
	if today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()); len(ms) != 1 || !ms[0].end.Before(today) {
		return now, ""
	}

	fa, fm := normalization.Fold(strings.ToLower(asked)), normalization.Fold(strings.ToLower(ms[0].raw))
	if i := strings.Index(fa, fm); i < 0 || (!anywhere && !leadingMark(fa[:i])) {
		return now, ""
	}
	return ms[0].end, ms[0].raw
}

func leadingMark(prefix string) bool {
	switch normalization.Fold(strings.ToLower(strings.TrimSpace(prefix))) {
	case "", "hoi", "vao", "trong", "tu":
		return true
	}
	return false
}

type askedKey struct{}

func askedText(ctx context.Context) string { s, _ := ctx.Value(askedKey{}).(string); return s }

type conversationKey struct{}

func conversationOf(ctx context.Context) string {
	s, _ := ctx.Value(conversationKey{}).(string)
	return s
}

func noteNotice(why *traces.Why, hybrid bool, n *contracts.KnowledgeNotice) {
	prefix := ""
	if hybrid {
		prefix = "tri thức: "
	}
	vs := make([]string, len(n.Versions))
	for i, v := range n.Versions {
		vs[i] = fmt.Sprintf("v%d %s [%s, %s)", v.Version, v.Status, v.EffectiveFrom, v.EffectiveTo)
		if v.Hold != "" {
			vs[i] += " giữ lại: " + v.Hold
		}
	}
	why.Context.Reason("%s%s %q: thông báo %s — các bản người hỏi thấy: %s; không trích đoạn nào, không gọi model (BR-DOC-01)",
		prefix, n.DocumentID, n.Title, n.Kind, strings.Join(vs, "; "))
}

func (a *Ask) hybridKnowledgeError(ctx context.Context, why *traces.Why, resp *contracts.AskResponse) {
	text := a.fragment("hybrid_knowledge_error", nil)
	resp.Answer += text
	a.noteTemplateDraft(ctx, why, "tri thức: ", "hybrid_knowledge_error", text)
}

func (a *Ask) versionNotice(n *contracts.KnowledgeNotice, resp *contracts.AskResponse, hybrid bool) (string, string, contracts.Outcome) {
	vs := make([]string, len(n.Versions))
	for i, v := range n.Versions {
		vs[i] = fmt.Sprintf("v%d", v.Version)
	}
	vars := map[string]string{"title": n.Title, "reason": strings.Join(vs, ", ")}
	name, outcome := "knowledge_no_effective", contracts.OutcomeInsufficientEvidence
	if n.Kind == contracts.NoticeVersionConflict {
		name, outcome = "knowledge_version_conflict", contracts.OutcomeSourceConflict
	}
	if hybrid {
		text := a.fragment("hybrid_"+name, vars)
		resp.Answer += text
		return "hybrid_" + name, text, resp.Outcome
	}
	resp.Answer, resp.Outcome = a.render(name, vars), outcome
	resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	return name, resp.Answer, outcome
}

func (a *Ask) asksFactQuantity(in contracts.NormalizedInput, now time.Time) bool {
	if a.quantityMarker(in.Raw) == "" {
		return false
	}
	fact := a.factDimensions()
	for d := range validation.Dimensions(a.RT.Normalizer, in.Raw, now) {
		if fact[d] {
			return true
		}
	}
	return false
}

func (a *Ask) quantityMarker(text string) string {
	fact := a.factDimensions()
	var other []string
	for _, u := range a.RT.Normalizer.Units() {
		if !fact[u.Dimension] {
			other = append(other, u.Aliases...)
		}
	}
	for _, m := range a.RT.QuantityMarkers {
		for _, sp := range normalization.PhraseSpans(text, m) {
			rest := strings.TrimLeft(normalization.NFC(text)[sp[1]:], " ")
			if !slices.ContainsFunc(other, func(u string) bool { s := normalization.PhraseSpans(rest, u); return len(s) > 0 && s[0][0] == 0 }) {
				return m
			}
		}
	}
	return ""
}

func (a *Ask) factDimensions() map[string]bool {
	out := map[string]bool{}
	for _, id := range a.RT.Metrics.MetricIDs() {
		m, _ := a.RT.Metrics.Metric(id)
		if u, ok := a.RT.Normalizer.Unit(m.Unit); ok {
			out[u.Dimension] = true
		}
	}
	return out
}

func (a *Ask) factUnitWords() []string {
	var out []string
	for d := range a.factDimensions() {
		for _, u := range a.RT.Normalizer.UnitsOf(d) {
			out = append(out, u.Unit)
			out = append(out, u.Aliases...)
		}
	}
	slices.SortFunc(out, func(x, y string) int { return len(y) - len(x) })
	return out
}

func (a *Ask) valuesOf(text string, now time.Time) []contracts.Value {
	var out []contracts.Value
	for _, sp := range a.RT.Normalizer.Normalize(text, normalization.Options{Now: now}).Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			out = append(out, sp.Value)
		}
	}
	return out
}

func citations(d contracts.Draft, ev []contracts.Evidence) []contracts.Citation {
	byID := contracts.ContextPackage{Evidence: ev}.Index()
	seen := map[string]bool{}
	var out []contracts.Citation
	for _, c := range d.Claims {
		for _, id := range c.EvidenceIDs {
			if !seen[id] {
				seen[id] = true
				out = append(out, contracts.Citation{EvidenceID: id, Source: byID[id].Source})
			}
		}
	}
	return out
}
