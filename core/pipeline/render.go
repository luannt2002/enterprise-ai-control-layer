package pipeline

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

func (a *Ask) now() time.Time {
	if a.Deps.Now != nil {
		return a.Deps.Now().In(a.RT.Location)
	}
	return a.RT.Now()
}

func validateRequest(req contracts.AskRequest) error {
	switch {
	case strings.TrimSpace(req.Text) == "":
		return contracts.Errorf(contracts.FaultInput, "text rỗng")
	case utf8.RuneCountInString(req.Text) > MaxTextRunes:
		return contracts.Errorf(contracts.FaultInput, fmt.Sprintf("text dài quá %d ký tự", MaxTextRunes))
	case strings.ContainsRune(req.Text+req.ConversationID+req.MessageID, 0):
		return contracts.Errorf(contracts.FaultInput, "đầu vào chứa ký tự NUL")
	case req.ConversationID == "" || req.MessageID == "":
		return contracts.Errorf(contracts.FaultInput, "thiếu conversation_id hoặc message_id")
	}
	return nil
}

func firstEntitySlot(it contracts.Intent) contracts.Slot {
	for _, n := range slices.Sorted(maps.Keys(it.Slots)) {
		if s := it.Slots[n]; s.Entity != nil {
			return s
		}
	}
	return contracts.Slot{Entity: &contracts.EntityRef{}}
}

func periodBounds(it contracts.Intent, now time.Time) (time.Time, time.Time, error) {
	text := now.Format("2006-01-02")
	for _, n := range slices.Sorted(maps.Keys(it.Slots)) {
		if s := it.Slots[n]; s.Value != nil && (s.Value.Kind == contracts.ValueDate || s.Value.Kind == contracts.ValuePeriod) {
			text = s.Value.Text
			break
		}
	}
	return parseBounds(text, now.Location())
}

func parseBounds(text string, loc *time.Location) (time.Time, time.Time, error) {
	fromS, toS, found := strings.Cut(text, "/")
	if !found {
		toS = fromS
	}
	from, err1 := time.ParseInLocation("2006-01-02", fromS, loc)
	to, err2 := time.ParseInLocation("2006-01-02", toS, loc)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, contracts.Errorf(contracts.FaultCode, "khoảng ngày không đọc được: "+text)
	}
	return from, to, nil
}

func displayPeriod(from, to time.Time) string {
	if from.Equal(to) {
		return "ngày " + from.Format("02/01/2006")
	}
	return "từ " + from.Format("02/01/2006") + " đến " + to.Format("02/01/2006")
}

func displayNumber(n string) string {
	intPart, frac, _ := strings.Cut(n, ".")
	neg := strings.HasPrefix(intPart, "-")
	intPart = strings.TrimPrefix(intPart, "-")
	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	out := b.String()
	if frac != "" {
		out += "," + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

func (a *Ask) metricLabel(id string) string {
	if m, ok := a.RT.Metrics.Metric(id); ok && m.Label != "" {
		return m.Label
	}
	if d, ok := a.RT.Metrics.Derived(id); ok && d.Label != "" {
		return d.Label
	}
	return id
}

func (a *Ask) unitLabel(code string) string {
	if u, ok := a.RT.Normalizer.Unit(code); ok && len(u.Aliases) > 0 {
		return u.Aliases[0]
	}
	return code
}

func (a *Ask) conflictItems(conflicts []contracts.Conflict) ([]string, []contracts.Claim) {
	var out []string
	var claims []contracts.Claim
	for _, c := range conflicts {
		if c.NeedsReview {
			continue
		}
		parts := strings.SplitN(c.Key, "|", 3)
		for _, o := range c.Others {
			out = append(out, a.RT.Metrics.SourceLabel(parts[0], o.SourceType)+" "+displayNumber(o.Number)+" "+a.unitLabel(o.Unit))
			if len(parts) == 3 {
				claims = append(claims, contracts.Claim{Subject: parts[1], Metric: parts[0], Period: parts[2],
					Value: &contracts.Value{Kind: contracts.ValueQuantity, Number: o.Number, Unit: o.Unit}, Source: o.SourceType, EvidenceIDs: o.EvidenceIDs})
			}
		}
	}
	return out, claims
}

func (a *Ask) visibleCandidates(ctx context.Context, pr contracts.Principal, cands []contracts.EntityRef) ([]contracts.EntityRef, []hiddenCandidate) {
	var out []contracts.EntityRef
	var hidden []hiddenCandidate
	for _, c := range cands {
		keys, err := entityresolution.Lineage(ctx, a.Deps.Directory, c.ID)
		switch {
		case err != nil:
			hidden = append(hidden, hiddenCandidate{c, "không tra được tổ tiên trong danh mục (đóng mặc định)"})
		case !a.RT.Policy.InScope(pr, keys):
			hidden = append(hidden, hiddenCandidate{c, "ngoài phạm vi dữ liệu của người hỏi"})
		default:
			out = append(out, c)
		}
	}
	return out, hidden
}

func (a *Ask) clarificationDetails(it contracts.Intent, candidates []contracts.EntityRef, notes []string) (string, string) {
	def, _ := a.RT.Intents.Def(it.Name)

	labels := map[string]string{"metric": "chỉ số cần hỏi", "claimed": "con số cần xác nhận"}
	for _, s := range def.Slots {
		if s.Label != "" {
			labels[s.Name] = s.Label
		}
	}
	var missing []string
	for _, m := range it.Missing {
		if l, ok := labels[m]; ok {
			missing = append(missing, l)
		} else {
			missing = append(missing, m)
		}
	}
	var cands []string
	for _, c := range candidates {
		cands = append(cands, c.Name+" ("+c.Key+")")
	}
	candText := ""
	if len(cands) > 0 {
		candText = "Có thể là: " + strings.Join(cands, ", ") + "."
	}
	for _, n := range notes {
		candText = strings.TrimSpace(candText + " " + n)
	}
	return strings.Join(missing, ", "), candText
}

func (a *Ask) unclearNotes(u intent.Unclear, loc *time.Location) []string {
	var notes []string
	if len(u.Periods) > 0 {
		shown := make([]string, 0, len(u.Periods))
		for _, sp := range u.Periods {
			d := sp.Value.Text
			if from, to, err := parseBounds(d, loc); err == nil {
				d = displayPeriod(from, to)
			}
			if !strings.Contains(d, sp.Raw) {
				d = sp.Raw + " (" + d + ")"
			}
			shown = append(shown, d)
		}
		notes = append(notes, "Câu hỏi nêu nhiều mốc thời gian: "+strings.Join(shown, ", ")+".")
	}
	if len(u.Invalid) > 0 {
		notes = append(notes, "Ngày "+strings.Join(u.Invalid, ", ")+" không hợp lệ.")
	}
	return notes
}

func (a *Ask) intentOptions(names []string) string {
	var out []string
	for _, n := range names {
		if d, ok := a.RT.Intents.Def(n); ok && d.Label != "" {
			out = append(out, d.Label)
		} else {
			out = append(out, n)
		}
	}
	return strings.Join(out, " hay ")
}

func (a *Ask) render(name string, vars map[string]string) string {
	return strings.TrimSpace(a.fragment(name, vars))
}

func (a *Ask) fragment(name string, vars map[string]string) string {
	allowed := tenant.AllowedPlaceholderNames()
	pairs := make([]string, 0, 2*(len(vars)+len(allowed)))
	for k, v := range vars {
		pairs = append(pairs, "{"+k+"}", v)
	}
	for _, p := range allowed {
		if _, set := vars[p]; !set {
			pairs = append(pairs, "{"+p+"}", "")
		}
	}
	return strings.NewReplacer(pairs...).Replace(a.RT.Templates[name])
}
