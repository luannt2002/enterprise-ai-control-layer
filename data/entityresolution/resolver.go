package entityresolution

import (
	"context"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type Alias struct {
	Text   string
	Source string
}

type Entity struct {
	ID      string
	Type    string
	Key     string
	Name    string
	Aliases []Alias

	Parent string
}

type Directory interface {
	Entities(ctx context.Context, types ...string) ([]Entity, error)
}

type CompiledIndex struct {
	index  map[string][]contracts.EntityRef
	maxLen int
}

func Compile(entities []Entity) *CompiledIndex {
	ci := &CompiledIndex{index: map[string][]contracts.EntityRef{}}
	add := func(alias string, e Entity) {
		k := Key(alias)
		if k == "" {
			return
		}
		for _, ex := range ci.index[k] {
			if ex.ID == e.ID {
				return
			}
		}
		ci.index[k] = append(ci.index[k], contracts.EntityRef{ID: e.ID, Type: e.Type, Key: e.Key, Name: e.Name, Confidence: 1})
		if n := len(strings.Fields(k)); n > ci.maxLen {
			ci.maxLen = n
		}
	}
	for _, e := range entities {
		add(e.Key, e)
		add(e.Name, e)
		for _, a := range e.Aliases {
			add(a.Text, e)
		}
	}
	return ci
}

func (ci *CompiledIndex) Resolve(in contracts.NormalizedInput) contracts.Resolution {
	if ci == nil || ci.maxLen == 0 {
		return contracts.Resolution{}
	}
	spans := keySpans(in.Raw)
	words := make([]string, len(spans))
	for i, s := range spans {
		words[i] = s.word
	}
	var res contracts.Resolution
	for i := 0; i < len(words); {
		matched := false

		for n := min(ci.maxLen, len(words)-i); n >= 1; n-- {
			mention := strings.Join(words[i:i+n], " ")
			cands, ok := ci.index[mention]
			if !ok {
				continue
			}
			if len(cands) == 1 {
				ref := cands[0]
				ref.Mention, ref.Start, ref.End = mention, spans[i].start, spans[i+n-1].end
				res.Entities = append(res.Entities, ref)
			} else {
				sorted := append([]contracts.EntityRef(nil), cands...)
				sort.Slice(sorted, func(a, b int) bool { return sorted[a].Key < sorted[b].Key })
				res.Ambiguous = append(res.Ambiguous, contracts.AmbiguousMention{
					Mention: mention, Type: commonType(sorted), Candidates: sorted,
					Start: spans[i].start, End: spans[i+n-1].end,
				})
			}
			i += n
			matched = true
			break
		}
		if !matched {
			i++
		}
	}
	return res
}

func Resolve(ctx context.Context, dir Directory, in contracts.NormalizedInput, types ...string) (contracts.Resolution, error) {
	entities, err := dir.Entities(ctx, types...)
	if err != nil {
		return contracts.Resolution{}, contracts.Label(contracts.Infra("directory"), err)
	}
	return Compile(entities).Resolve(in), nil
}

type keySpan struct {
	word       string
	start, end int
}

func keySpans(s string) []keySpan {
	s = normalization.NFC(s)
	var out []keySpan
	var cur strings.Builder
	curDigit, start, last := false, 0, 0
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		p := cur.String()
		if curDigit {
			p = strings.TrimLeft(p, "0")
			if p == "" {
				p = "0"
			}
		}
		out = append(out, keySpan{word: p, start: start, end: last})
		cur.Reset()
	}
	for i, r := range s {
		fr := []rune(normalization.Fold(string(r)))[0]
		digit, letter := unicode.IsDigit(fr), unicode.IsLetter(fr)
		if !digit && !letter {
			flush()
			continue
		}
		if cur.Len() > 0 && digit != curDigit {
			flush()
		}
		if cur.Len() == 0 {
			start = i
		}
		curDigit = digit
		cur.WriteRune(fr)
		last = i + utf8.RuneLen(r)
	}
	flush()
	return out
}

func Key(s string) string {
	s = normalization.Fold(normalization.NFC(s))
	var parts []string
	var cur strings.Builder
	curDigit := false
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		p := cur.String()
		if curDigit {
			p = strings.TrimLeft(p, "0")
			if p == "" {
				p = "0"
			}
		}
		parts = append(parts, p)
		cur.Reset()
	}
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			if !curDigit {
				flush()
			}
			curDigit = true
			cur.WriteRune(r)
		case unicode.IsLetter(r):
			if curDigit {
				flush()
			}
			curDigit = false
			cur.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return strings.Join(parts, " ")
}

func commonType(refs []contracts.EntityRef) string {
	if len(refs) == 0 {
		return ""
	}
	t := refs[0].Type
	for _, r := range refs[1:] {
		if r.Type != t {
			return ""
		}
	}
	return t
}

func Expand(ctx context.Context, dir Directory, id string) ([]string, error) {
	all, err := dir.Entities(ctx)
	if err != nil {
		return nil, contracts.Label(contracts.Infra("directory"), err)
	}
	children := map[string][]string{}
	for _, e := range all {
		if e.Parent != "" {
			children[e.Parent] = append(children[e.Parent], e.ID)
		}
	}
	out := []string{id}
	seen := map[string]bool{id: true}
	for i := 0; i < len(out); i++ {
		for _, c := range children[out[i]] {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out, nil
}

func Lineage(ctx context.Context, dir Directory, id string) ([]string, error) {
	all, err := dir.Entities(ctx)
	if err != nil {
		return nil, contracts.Label(contracts.Infra("directory"), err)
	}
	byID := map[string]Entity{}
	for _, e := range all {
		byID[e.ID] = e
	}
	var keys []string
	seen := map[string]bool{}
	for cur, ok := byID[id]; ok && !seen[cur.ID]; cur, ok = byID[cur.Parent] {
		seen[cur.ID] = true
		keys = append(keys, cur.Key)
	}
	return keys, nil
}

type MemoryDirectory []Entity

func (m MemoryDirectory) Entities(_ context.Context, types ...string) ([]Entity, error) {
	if len(types) == 0 {
		return m, nil
	}
	var out []Entity
	for _, e := range m {
		for _, t := range types {
			if e.Type == t {
				out = append(out, e)
				break
			}
		}
	}
	return out, nil
}
