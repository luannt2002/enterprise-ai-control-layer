package pipeline

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type scopeRedactor struct {
	tokens []string
}

func (a *Ask) newScopeRedactor(ctx context.Context, pr contracts.Principal, question string, refs ...[]contracts.EntityRef) scopeRedactor {
	if a.RT.Policy.InScope(pr, nil) {
		return scopeRedactor{}
	}
	typed := " " + entityresolution.Key(question) + " "
	isTyped := func(s string) bool {
		k := entityresolution.Key(s)
		return k != "" && strings.Contains(typed, " "+k+" ")
	}
	lineage := lineageIndex(ctx, a.Deps.Directory)
	seen := map[string]bool{}
	var tokens []string
	for _, list := range refs {
		for _, r := range list {
			if r.ID == "" || seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			if keys, ok := lineage(r.ID); ok && a.RT.Policy.InScope(pr, keys) {
				continue
			}

			for _, t := range []string{r.Key, r.ID, r.Name} {
				if t != "" && !isTyped(t) && !slices.Contains(tokens, t) {
					tokens = append(tokens, t)
				}
			}
		}
	}
	slices.SortStableFunc(tokens, func(x, y string) int { return len(y) - len(x) })
	return scopeRedactor{tokens: tokens}
}

func lineageIndex(ctx context.Context, dir entityresolution.Directory) func(id string) ([]string, bool) {
	if dir == nil {
		return func(string) ([]string, bool) { return nil, false }
	}
	all, err := dir.Entities(ctx)
	if err != nil {
		return func(string) ([]string, bool) { return nil, false }
	}
	byID := make(map[string]entityresolution.Entity, len(all))
	for _, e := range all {
		byID[e.ID] = e
	}
	return func(id string) ([]string, bool) {
		if _, ok := byID[id]; !ok {
			return nil, false
		}
		var keys []string
		seen := map[string]bool{}
		for cur, ok := byID[id]; ok && !seen[cur.ID]; cur, ok = byID[cur.Parent] {
			seen[cur.ID] = true
			keys = append(keys, cur.Key)
		}
		return keys, true
	}
}

func finalWhy(w traces.Why, red scopeRedactor) traces.Why {
	return red.why(w).Compact(maxWhyLines, maxWhyLineRunes)
}

func entityRefs(res contracts.Resolution, cls intent.Result, ci clarifyInfo, plans ...contracts.RoutePlan) [][]contracts.EntityRef {
	out := [][]contracts.EntityRef{res.Entities, cls.Candidates, cls.Unclear.Entities, cls.Mentioned, ci.before, ci.shown}
	for _, m := range res.Ambiguous {
		out = append(out, m.Candidates)
	}
	for _, h := range ci.hidden {
		out = append(out, []contracts.EntityRef{h.ref})
	}
	for _, p := range plans {
		for _, s := range p.Intent.Slots {
			if s.Entity != nil {
				out = append(out, []contracts.EntityRef{*s.Entity})
			}
		}
	}
	return out
}

func (r scopeRedactor) line(s string) string {
	for _, t := range r.tokens {
		s = replaceToken(s, t, traces.OutOfScope)
	}
	return s
}

func (r scopeRedactor) why(w traces.Why) traces.Why {
	if len(r.tokens) == 0 {
		return w
	}
	return w.Map(r.line)
}

func (r scopeRedactor) decision(d *traces.Decision) {
	if len(r.tokens) == 0 {
		return
	}
	for i, e := range d.Entities {
		if !strings.HasPrefix(e, "?") {
			d.Entities[i] = r.line(e)
			continue
		}
		var keep, hidden []string
		for _, c := range strings.Split(e[1:], "|") {
			if c2 := r.line(c); c2 != c {
				hidden = append(hidden, c2)
			} else {
				keep = append(keep, c)
			}
		}
		d.Entities[i] = "?" + strings.Join(append(keep, hidden...), "|")
	}
	for i, s := range d.Slots {
		d.Slots[i] = r.line(s)
	}
}

func replaceToken(s, token, repl string) string {
	if token == "" || !strings.Contains(s, token) {
		return s
	}
	var b strings.Builder
	i := 0
	for {
		j := strings.Index(s[i:], token)
		if j < 0 {
			break
		}
		j += i
		end := j + len(token)
		if boundaryBefore(s, j) && boundaryAfter(s, end) {
			b.WriteString(s[i:j])
			b.WriteString(repl)
			i = end
			continue
		}
		_, n := utf8.DecodeRuneInString(s[j:])
		b.WriteString(s[i : j+n])
		i = j + n
	}
	b.WriteString(s[i:])
	return b.String()
}

func keyRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' }

func boundaryBefore(s string, i int) bool {
	if i == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return !keyRune(r)
}

func boundaryAfter(s string, i int) bool {
	if i >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return !keyRune(r)
}
