package pipeline

import (
	"context"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func dashTail(raw string, labelEnd, start int) bool {
	if labelEnd < 0 || start <= labelEnd || start > len(raw) {
		return false
	}
	gap := raw[labelEnd:start]
	return gap == "-" || gap == "–"
}

var (
	bracketSpaceReplacer = strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ")
	claimConnectorSet    = func() map[string]struct{} {
		raw := []string{"-", "–", "—", "/", "đến", "tới", "hay", "hoặc", "hay là", "hoặc là", "và", "chứ không phải", "không phải", "chứ không", "so với", "thay vì"}
		m := make(map[string]struct{}, len(raw))
		for _, c := range raw {
			m[normalization.Fold(c)] = struct{}{}
		}
		return m
	}()
)

func claimConnector(gap string) bool {
	g := normalization.Fold(normalization.CollapseSpaces(bracketSpaceReplacer.Replace(gap)))
	if g == "" {
		return false
	}
	_, ok := claimConnectorSet[g]
	return ok
}

var contrastLeads = []string{"hay", "hoặc", "chứ không", "không phải"}

func contrastLeading(clause string) bool {
	clause = strings.TrimLeft(clause, " \t\n")
	return slices.ContainsFunc(contrastLeads, func(c string) bool {
		return slices.ContainsFunc(normalization.PhraseSpans(clause, c), func(sp [2]int) bool { return sp[0] == 0 })
	})
}

func prevClauseStart(text string, lo int) int {
	for i := lo - 2; i >= 0; i-- {
		if strings.IndexByte(",;.?!", text[i]) >= 0 && (text[i+1] == ' ' || text[i+1] == '\n') && !ellipsisAt(text, i) {
			return i + 1
		}
	}
	return 0
}

func (a *Ask) joinClaims(in contracts.NormalizedInput, def sourceoftruth.MetricDef, cands []claimCand) {
	plain := func(c claimCand) bool { return !c.explicit && !c.formatted }
	gap := func(from, to claimCand) string {
		if from.end > to.start {
			return ""
		}
		return in.Raw[from.end:to.start]
	}
	join := func(k, n int) {
		c := &cands[k]
		c.formatted = true
		if u := cands[n].orig.Unit; u != "" && c.orig.Unit == "" {
			if v, ok := a.inMetricUnit(contracts.Value{Kind: contracts.ValueQuantity, Number: c.orig.Number, Unit: u}, def); ok {
				c.v = v
			}
		}
	}
	for k := len(cands) - 2; k >= 0; k-- {
		if !cands[k].explicit && !plain(cands[k+1]) && claimConnector(gap(cands[k], cands[k+1])) {
			join(k, k+1)
		}
	}
	for k := 1; k < len(cands); k++ {
		if !cands[k].explicit && !plain(cands[k-1]) && claimConnector(gap(cands[k-1], cands[k])) && !a.wordFollows(in.Raw, cands[k].end) {
			join(k, k-1)
		}
	}
}

func (a *Ask) wordFollows(text string, pos int) bool {
	rest := strings.TrimLeft(text[pos:], " \t\n")
	r, _ := utf8.DecodeRuneInString(rest)
	if rest == "" || !unicode.IsLetter(r) {
		return false
	}
	for _, m := range a.RT.ConfirmMarkers {
		for _, sp := range normalization.PhraseSpans(rest, m) {
			if sp[0] == 0 {
				return false
			}
		}
	}
	return true
}

func rateAfter(text string, end int) bool {
	if end < 0 || end+1 >= len(text) || text[end] != '/' {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[end+1:])
	return unicode.IsLetter(r)
}

func inReadPeriod(in contracts.NormalizedInput, word [2]int) bool {
	return slices.ContainsFunc(in.SpansOf(contracts.ValuePeriod, contracts.ValueDate), func(sp contracts.Span) bool { return sp.Start <= word[0] && word[1] <= sp.End })
}

func readPeriods(in contracts.NormalizedInput) [][2]time.Time {
	var out [][2]time.Time
	for _, sp := range in.SpansOf(contracts.ValuePeriod, contracts.ValueDate) {
		if from, to, err := parseBounds(sp.Value.Text, time.UTC); err == nil {
			out = append(out, [2]time.Time{from, to})
		}
	}
	return out
}

func qualifierHolds(q normalization.Qualifier, periods [][2]time.Time) bool {
	if len(periods) == 0 {
		return false
	}
	quarter := func(t time.Time) int { return (int(t.Month())-1)/3 + 1 }
	for _, p := range periods {
		from, to := p[0], p[1]
		var ok bool
		switch q.Kind {
		case normalization.QualifierDay:
			ok = from.Equal(to) && from.Day() == q.Value
		case normalization.QualifierWeek:
			y1, w1 := from.ISOWeek()
			y2, w2 := to.ISOWeek()
			ok = y1 == y2 && w1 == w2 && w1 == q.Value
		case normalization.QualifierMonth:
			ok = from.Year() == to.Year() && from.Month() == to.Month() && int(from.Month()) == q.Value
		case normalization.QualifierQuarter:
			ok = from.Year() == to.Year() && quarter(from) == quarter(to) && quarter(from) == q.Value
		case normalization.QualifierYear:
			ok = from.Year() == q.Value && to.Year() == q.Value
		default:
		}
		if !ok {
			return false
		}
	}
	return true
}

func sentenceStart(text string, at int) int {
	start := 0
	for i := 0; i < at && i < len(text); i++ {
		if strings.IndexByte(".?!", text[i]) >= 0 && i+1 < len(text) && (text[i+1] == ' ' || text[i+1] == '\n') && !ellipsisAt(text, i) {
			start = i + 1
		}
	}
	return start
}

func ellipsisAt(text string, i int) bool {
	return text[i] == '.' && ((i > 0 && text[i-1] == '.') || (i+1 < len(text) && text[i+1] == '.'))
}

func (a *Ask) otherMetrics(ctx context.Context, metric string, ids []string, from, to time.Time, subject string) (string, []contracts.Evidence, []contracts.Claim) {
	var parts []string
	var ev []contracts.Evidence
	var claims []contracts.Claim
	for _, id := range a.RT.Metrics.MetricIDs() {
		if id == metric {
			continue
		}
		r, err := a.RT.Metrics.Query(ctx, a.Deps.Facts, sourceoftruth.MetricQuery{Metric: id, EntityIDs: ids, From: from, To: to})
		if err != nil || r.Total == nil || r.NeedsReview {
			continue
		}
		p := lowerFirst(a.metricLabel(id)) + " " + displayNumber(r.Total.Number) + " " + a.unitLabel(r.Total.Unit)
		if r.Approx {
			p += a.RT.Templates["approx_mark"]
		}
		parts = append(parts, p)
		stampSubject(r.Evidence, subject)
		ev = append(ev, r.Evidence...)
		claims = append(claims, contracts.Claim{Subject: subject, Metric: id, Period: sourceoftruth.PeriodKey(from, to),
			Value: r.Total, Source: "calculation", EvidenceIDs: []string{"calc:" + id}})
	}
	return strings.Join(parts, "; "), ev, claims
}

func stampSubject(ev []contracts.Evidence, subject string) {
	for i := range ev {
		if ev[i].Kind == contracts.EvidenceCalculation && ev[i].Subject == "" {
			ev[i].Subject = subject
		}
	}
}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return strings.ToLower(string(r)) + s[n:]
}
