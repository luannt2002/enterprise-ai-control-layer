package normalization

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type Lexicon struct {
	Units         []UnitDef       `yaml:"units"`
	Multipliers   []MultiplierDef `yaml:"multipliers"`
	ApproxMarkers []string        `yaml:"approx_markers"`
	Terms         []TermDef       `yaml:"terms"`
	Abbreviations []AbbrDef       `yaml:"abbreviations"`
	Codes         []CodeDef       `yaml:"codes"`

	LabelNouns []string `yaml:"label_nouns"`
	CountNouns []string `yaml:"count_nouns"`
}

type UnitDef struct {
	Unit      string `yaml:"unit"`
	Kind      string `yaml:"kind"`
	Dimension string `yaml:"dimension"`

	ToBase        string   `yaml:"to_base"`
	Aliases       []string `yaml:"aliases"`
	CaseSensitive bool     `yaml:"case_sensitive"`
}

type MultiplierDef struct {
	Factor  string   `yaml:"factor"`
	Aliases []string `yaml:"aliases"`
}

type TermDef struct {
	Term    string   `yaml:"term"`
	Label   string   `yaml:"label"`
	Aliases []string `yaml:"aliases"`

	DefaultUnit string `yaml:"default_unit"`
}

type AbbrDef struct {
	Abbr     string        `yaml:"abbr"`
	Meanings []AbbrMeaning `yaml:"meanings"`
}

type AbbrMeaning struct {
	Term string `yaml:"term"`

	WhenNextDimension string `yaml:"when_next_dimension"`

	Scopes []string `yaml:"scopes"`

	Default bool `yaml:"default"`
}

type CodeDef struct {
	Type          string `yaml:"type"`
	Pattern       string `yaml:"pattern"`
	Format        string `yaml:"format"`
	Upper         bool   `yaml:"upper"`
	CaseSensitive bool   `yaml:"case_sensitive"`
}

type unitAlias struct {
	alias string
	def   UnitDef
}

type multAlias struct {
	alias  string
	factor string
}

type termAlias struct {
	alias string
	def   TermDef
}

type compiledPlaceholder struct {
	token string
	idx   int
}

type compiledCode struct {
	def          CodeDef
	re           *regexp.Regexp
	placeholders []compiledPlaceholder
}

type Engine struct {
	units       []unitAlias
	unitDefs    map[string]UnitDef
	sortedUnits []UnitDef
	unitsByDim  map[string][]UnitDef
	mults       []multAlias
	allMults    []multAlias
	approx      []string
	approxSym   map[string]bool
	terms       []termAlias
	termDefs    map[string]TermDef
	abbrs       map[string]AbbrDef
	codes       []compiledCode
	labels      []string
	unitLabels  []string
	counts      []string
}

func Compile(lex Lexicon) (*Engine, error) {
	var errs []string
	fail := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }

	e := &Engine{
		unitDefs: map[string]UnitDef{},
		termDefs: map[string]TermDef{},
		abbrs:    map[string]AbbrDef{},
	}
	dims := map[string]bool{}
	seenAlias := map[string]string{}
	claim := func(alias, owner string) {
		k := strings.ToLower(alias)
		if prev, ok := seenAlias[k]; ok && prev != owner {
			fail("alias %q dùng cho cả %s và %s", alias, prev, owner)
		}
		seenAlias[k] = owner
	}

	for _, u := range lex.Units {
		if u.Unit == "" || u.Dimension == "" {
			fail("đơn vị thiếu unit/dimension: %+v", u)
			continue
		}
		if u.Kind != "quantity" && u.Kind != "money" {
			fail("đơn vị %s: kind phải là quantity hoặc money, đang là %q", u.Unit, u.Kind)
		}
		if _, dup := e.unitDefs[u.Unit]; dup {
			fail("đơn vị %s khai báo hai lần", u.Unit)
		}
		if u.ToBase == "" {
			u.ToBase = "1"
		}
		if r, ok := parseDecimal(u.ToBase); !ok || r.Sign() <= 0 {
			fail("đơn vị %s: to_base %q không phải số dương", u.Unit, u.ToBase)
		}
		if len(u.Aliases) == 0 {
			fail("đơn vị %s không có alias nào", u.Unit)
		}
		e.unitDefs[u.Unit] = u
		dims[u.Dimension] = true
		for _, a := range u.Aliases {
			claim(a, "đơn vị "+u.Unit)
			e.units = append(e.units, unitAlias{alias: NFC(a), def: u})
		}
	}

	for _, m := range lex.Multipliers {
		if r, ok := parseDecimal(m.Factor); !ok || r.Sign() <= 0 {
			fail("hậu tố nhân %v: factor %q không phải số dương", m.Aliases, m.Factor)
			continue
		}
		for _, a := range m.Aliases {
			claim(a, "hậu tố nhân "+m.Factor)
			e.mults = append(e.mults, multAlias{alias: NFC(a), factor: m.Factor})
		}
	}

	for _, a := range lex.ApproxMarkers {
		if strings.TrimSpace(a) == "" {
			fail("approx_markers có phần tử rỗng")
			continue
		}
		e.approx = append(e.approx, NFC(a))
	}

	for _, w := range lex.LabelNouns {
		if strings.TrimSpace(w) == "" {
			fail("label_nouns có danh từ rỗng")
			continue
		}
		e.labels = append(e.labels, NFC(w))
		if slices.ContainsFunc(e.units, func(u unitAlias) bool { return strings.EqualFold(u.alias, NFC(w)) }) {
			e.unitLabels = append(e.unitLabels, NFC(w))
		}
	}
	for _, w := range lex.CountNouns {
		if strings.TrimSpace(w) == "" {
			fail("count_nouns có danh từ rỗng")
			continue
		}
		e.counts = append(e.counts, NFC(w))
	}

	for _, t := range lex.Terms {
		if t.Term == "" || len(t.Aliases) == 0 {
			fail("thuật ngữ thiếu term/aliases: %+v", t)
			continue
		}
		if _, dup := e.termDefs[t.Term]; dup {
			fail("thuật ngữ %s khai báo hai lần", t.Term)
		}
		if t.DefaultUnit != "" {
			if _, ok := e.unitDefs[t.DefaultUnit]; !ok {
				fail("thuật ngữ %s: default_unit %q chưa khai báo trong units", t.Term, t.DefaultUnit)
			}
		}
		e.termDefs[t.Term] = t
		for _, a := range t.Aliases {
			claim(a, "thuật ngữ "+t.Term)
			e.terms = append(e.terms, termAlias{alias: NFC(a), def: t})
		}
	}

	for _, ab := range lex.Abbreviations {
		if ab.Abbr == "" || len(ab.Meanings) == 0 {
			fail("viết tắt thiếu abbr/meanings: %+v", ab)
			continue
		}
		if _, dup := e.abbrs[ab.Abbr]; dup {
			fail("viết tắt %s khai báo hai lần", ab.Abbr)
		}
		defaults := 0
		for _, m := range ab.Meanings {
			if _, ok := e.termDefs[m.Term]; !ok {
				fail("viết tắt %s: nghĩa %q chưa khai báo trong terms", ab.Abbr, m.Term)
			}
			if m.WhenNextDimension != "" && !dims[m.WhenNextDimension] {
				fail("viết tắt %s: chiều %q không có đơn vị nào", ab.Abbr, m.WhenNextDimension)
			}
			if m.Default {
				defaults++
			}
		}
		if defaults > 1 {
			fail("viết tắt %s có %d nghĩa mặc định, tối đa 1", ab.Abbr, defaults)
		}
		e.abbrs[ab.Abbr] = ab
	}

	for _, c := range lex.Codes {
		if c.Type == "" || c.Pattern == "" {
			fail("mã thiếu type/pattern: %+v", c)
			continue
		}
		expr := `^(?i:` + c.Pattern + `)`
		if c.CaseSensitive {
			expr = `^(?:` + c.Pattern + `)`
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			fail("mã %s: pattern không biên dịch được: %v", c.Type, err)
			continue
		}
		var phs []compiledPlaceholder
		for _, name := range placeholders(c.Format) {
			idx := re.SubexpIndex(name)
			if idx < 0 {
				fail("mã %s: format dùng {%s} nhưng pattern không có nhóm tên đó", c.Type, name)
				continue
			}
			phs = append(phs, compiledPlaceholder{token: "{" + name + "}", idx: idx})
		}
		e.codes = append(e.codes, compiledCode{def: c, re: re, placeholders: phs})
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("lexicon không hợp lệ:\n  - %s", strings.Join(errs, "\n  - "))
	}

	byLen := func(a, b string) bool { return len([]rune(a)) > len([]rune(b)) }
	sort.SliceStable(e.units, func(i, j int) bool { return byLen(e.units[i].alias, e.units[j].alias) })
	sort.SliceStable(e.mults, func(i, j int) bool { return byLen(e.mults[i].alias, e.mults[j].alias) })
	e.allMults = make([]multAlias, 0, len(e.mults)+len(builtinMultipliers))
	e.allMults = append(e.allMults, e.mults...)
	e.allMults = append(e.allMults, builtinMultipliers...)
	sort.SliceStable(e.allMults, func(i, j int) bool { return len(e.allMults[i].alias) > len(e.allMults[j].alias) })
	sort.SliceStable(e.terms, func(i, j int) bool { return byLen(e.terms[i].alias, e.terms[j].alias) })
	sort.SliceStable(e.approx, func(i, j int) bool { return byLen(e.approx[i], e.approx[j]) })
	e.approxSym = make(map[string]bool, len(e.approx)+1)
	e.approxSym["~"] = true
	for _, a := range e.approx {
		e.approxSym[a] = true
	}
	e.sortedUnits = make([]UnitDef, 0, len(e.unitDefs))
	e.unitsByDim = make(map[string][]UnitDef, len(dims))
	for _, u := range e.unitDefs {
		e.sortedUnits = append(e.sortedUnits, u)
		e.unitsByDim[u.Dimension] = append(e.unitsByDim[u.Dimension], u)
	}
	sort.Slice(e.sortedUnits, func(i, j int) bool { return e.sortedUnits[i].Unit < e.sortedUnits[j].Unit })
	for dim, list := range e.unitsByDim {
		sort.Slice(list, func(i, j int) bool { return list[i].Unit < list[j].Unit })
		e.unitsByDim[dim] = list
	}
	return e, nil
}

var placeholderRe = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func placeholders(format string) []string {
	var out []string
	for _, m := range placeholderRe.FindAllStringSubmatch(format, -1) {
		out = append(out, m[1])
	}
	return out
}

func (e *Engine) Unit(code string) (UnitDef, bool) {
	u, ok := e.unitDefs[code]
	return u, ok
}

func (e *Engine) Units() []UnitDef {
	return slices.Clone(e.sortedUnits)
}

func (e *Engine) UnitsOf(dimension string) []UnitDef {
	return slices.Clone(e.unitsByDim[dimension])
}

func (e *Engine) Term(code string) (TermDef, bool) {
	t, ok := e.termDefs[code]
	return t, ok
}
