package normalization

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

type Lexicon struct {
	Units         []UnitDef       `yaml:"units"`
	Multipliers   []MultiplierDef `yaml:"multipliers"`
	ApproxMarkers []string        `yaml:"approx_markers"`
	Terms         []TermDef       `yaml:"terms"`
	Abbreviations []AbbrDef       `yaml:"abbreviations"`
	Codes         []CodeDef       `yaml:"codes"`
	LabelNouns    []string        `yaml:"label_nouns"`
	CountNouns    []string        `yaml:"count_nouns"`
}

type UnitDef struct {
	Unit          string   `yaml:"unit"`
	Kind          string   `yaml:"kind"`
	Dimension     string   `yaml:"dimension"`
	ToBase        string   `yaml:"to_base"`
	Aliases       []string `yaml:"aliases"`
	CaseSensitive bool     `yaml:"case_sensitive"`
}

type MultiplierDef struct {
	Factor  string   `yaml:"factor"`
	Aliases []string `yaml:"aliases"`
}

type TermDef struct {
	Term        string   `yaml:"term"`
	Label       string   `yaml:"label"`
	Aliases     []string `yaml:"aliases"`
	DefaultUnit string   `yaml:"default_unit"`
}

type AbbrDef struct {
	Abbr     string        `yaml:"abbr"`
	Meanings []AbbrMeaning `yaml:"meanings"`
}

type AbbrMeaning struct {
	Term              string   `yaml:"term"`
	WhenNextDimension string   `yaml:"when_next_dimension"`
	Scopes            []string `yaml:"scopes"`
	Default           bool     `yaml:"default"`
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
	alias     string
	factor    string
	factorRat *big.Rat
	factorInt *big.Int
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
	unitToBase  map[string]*big.Rat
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

type lexiconCompiler struct {
	e         *Engine
	dims      map[string]bool
	seenAlias map[string]string
	unitLower map[string]bool
	errs      []string
}

func (c *lexiconCompiler) fail(format string, a ...any) {
	c.errs = append(c.errs, fmt.Sprintf(format, a...))
}

func (c *lexiconCompiler) claim(alias, owner string) {
	k := strings.ToLower(alias)
	if prev, ok := c.seenAlias[k]; ok && prev != owner {
		c.fail("alias %q dùng cho cả %s và %s", alias, prev, owner)
	}
	c.seenAlias[k] = owner
}

func Compile(lex Lexicon) (*Engine, error) {
	c := &lexiconCompiler{
		e: &Engine{
			unitDefs:   make(map[string]UnitDef, len(lex.Units)),
			unitToBase: make(map[string]*big.Rat, len(lex.Units)),
			termDefs:   make(map[string]TermDef, len(lex.Terms)),
			abbrs:      make(map[string]AbbrDef, len(lex.Abbreviations)),
		},
		dims:      map[string]bool{},
		seenAlias: map[string]string{},
		unitLower: map[string]bool{},
	}

	c.compileUnits(lex.Units)
	c.compileMultipliers(lex.Multipliers)
	c.compileNounsAndMarkers(lex)
	c.compileTerms(lex.Terms)
	c.compileAbbreviations(lex.Abbreviations)
	c.compileCodes(lex.Codes)

	if len(c.errs) > 0 {
		return nil, fmt.Errorf("lexicon không hợp lệ:\n  - %s", strings.Join(c.errs, "\n  - "))
	}
	c.finalizeIndexes()
	return c.e, nil
}

func (c *lexiconCompiler) compileUnits(units []UnitDef) {
	for _, u := range units {
		if u.Unit == "" || u.Dimension == "" {
			c.fail("đơn vị thiếu unit/dimension: %+v", u)
			continue
		}
		if u.Kind != "quantity" && u.Kind != "money" {
			c.fail("đơn vị %s: kind phải là quantity hoặc money, đang là %q", u.Unit, u.Kind)
		}
		if _, dup := c.e.unitDefs[u.Unit]; dup {
			c.fail("đơn vị %s khai báo hai lần", u.Unit)
		}
		if u.ToBase == "" {
			u.ToBase = "1"
		}
		r, ok := decimal.Parse(u.ToBase)
		if !ok || r.Sign() <= 0 {
			c.fail("đơn vị %s: to_base %q không phải số dương", u.Unit, u.ToBase)
		}
		if len(u.Aliases) == 0 {
			c.fail("đơn vị %s không có alias nào", u.Unit)
		}
		c.e.unitDefs[u.Unit] = u
		c.e.unitToBase[u.Unit] = r
		c.dims[u.Dimension] = true
		for _, a := range u.Aliases {
			nfc := NFC(a)
			c.claim(a, "đơn vị "+u.Unit)
			c.unitLower[strings.ToLower(nfc)] = true
			c.e.units = append(c.e.units, unitAlias{alias: nfc, def: u})
		}
	}
}

func (c *lexiconCompiler) compileMultipliers(mults []MultiplierDef) {
	for _, m := range mults {
		r, ok := decimal.Parse(m.Factor)
		if !ok || r.Sign() <= 0 {
			c.fail("hậu tố nhân %v: factor %q không phải số dương", m.Aliases, m.Factor)
			continue
		}
		fi, _ := new(big.Int).SetString(m.Factor, 10)
		for _, a := range m.Aliases {
			c.claim(a, "hậu tố nhân "+m.Factor)
			c.e.mults = append(c.e.mults, multAlias{alias: NFC(a), factor: m.Factor, factorRat: r, factorInt: fi})
		}
	}
}

func (c *lexiconCompiler) compileNounsAndMarkers(lex Lexicon) {
	for _, a := range lex.ApproxMarkers {
		if strings.TrimSpace(a) == "" {
			c.fail("approx_markers có phần tử rỗng")
			continue
		}
		c.e.approx = append(c.e.approx, NFC(a))
	}
	for _, w := range lex.LabelNouns {
		if strings.TrimSpace(w) == "" {
			c.fail("label_nouns có danh từ rỗng")
			continue
		}
		nfc := NFC(w)
		c.e.labels = append(c.e.labels, nfc)
		if c.unitLower[strings.ToLower(nfc)] {
			c.e.unitLabels = append(c.e.unitLabels, nfc)
		}
	}
	for _, w := range lex.CountNouns {
		if strings.TrimSpace(w) == "" {
			c.fail("count_nouns có danh từ rỗng")
			continue
		}
		c.e.counts = append(c.e.counts, NFC(w))
	}
}

func (c *lexiconCompiler) compileTerms(terms []TermDef) {
	for _, t := range terms {
		if t.Term == "" || len(t.Aliases) == 0 {
			c.fail("thuật ngữ thiếu term/aliases: %+v", t)
			continue
		}
		if _, dup := c.e.termDefs[t.Term]; dup {
			c.fail("thuật ngữ %s khai báo hai lần", t.Term)
		}
		if t.DefaultUnit != "" {
			if _, ok := c.e.unitDefs[t.DefaultUnit]; !ok {
				c.fail("thuật ngữ %s: default_unit %q chưa khai báo trong units", t.Term, t.DefaultUnit)
			}
		}
		c.e.termDefs[t.Term] = t
		for _, a := range t.Aliases {
			c.claim(a, "thuật ngữ "+t.Term)
			c.e.terms = append(c.e.terms, termAlias{alias: NFC(a), def: t})
		}
	}
}

func (c *lexiconCompiler) compileAbbreviations(abbrs []AbbrDef) {
	for _, ab := range abbrs {
		if ab.Abbr == "" || len(ab.Meanings) == 0 {
			c.fail("viết tắt thiếu abbr/meanings: %+v", ab)
			continue
		}
		if _, dup := c.e.abbrs[ab.Abbr]; dup {
			c.fail("viết tắt %s khai báo hai lần", ab.Abbr)
		}
		defaults := 0
		for _, m := range ab.Meanings {
			if _, ok := c.e.termDefs[m.Term]; !ok {
				c.fail("viết tắt %s: nghĩa %q chưa khai báo trong terms", ab.Abbr, m.Term)
			}
			if m.WhenNextDimension != "" && !c.dims[m.WhenNextDimension] {
				c.fail("viết tắt %s: chiều %q không có đơn vị nào", ab.Abbr, m.WhenNextDimension)
			}
			if m.Default {
				defaults++
			}
		}
		if defaults > 1 {
			c.fail("viết tắt %s có %d nghĩa mặc định, tối đa 1", ab.Abbr, defaults)
		}
		c.e.abbrs[ab.Abbr] = ab
	}
}

func (c *lexiconCompiler) compileCodes(codes []CodeDef) {
	for _, cd := range codes {
		if cd.Type == "" || cd.Pattern == "" {
			c.fail("mã thiếu type/pattern: %+v", cd)
			continue
		}
		expr := `^(?i:` + cd.Pattern + `)`
		if cd.CaseSensitive {
			expr = `^(?:` + cd.Pattern + `)`
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			c.fail("mã %s: pattern không biên dịch được: %v", cd.Type, err)
			continue
		}
		var phs []compiledPlaceholder
		for _, name := range placeholders(cd.Format) {
			idx := re.SubexpIndex(name)
			if idx < 0 {
				c.fail("mã %s: format dùng {%s} nhưng pattern không có nhóm tên đó", cd.Type, name)
				continue
			}
			phs = append(phs, compiledPlaceholder{token: "{" + name + "}", idx: idx})
		}
		c.e.codes = append(c.e.codes, compiledCode{def: cd, re: re, placeholders: phs})
	}
}

func (c *lexiconCompiler) finalizeIndexes() {
	e := c.e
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
	e.unitsByDim = make(map[string][]UnitDef, len(c.dims))
	for _, u := range e.unitDefs {
		e.sortedUnits = append(e.sortedUnits, u)
		e.unitsByDim[u.Dimension] = append(e.unitsByDim[u.Dimension], u)
	}
	sort.Slice(e.sortedUnits, func(i, j int) bool { return e.sortedUnits[i].Unit < e.sortedUnits[j].Unit })
	for dim, list := range e.unitsByDim {
		sort.Slice(list, func(i, j int) bool { return list[i].Unit < list[j].Unit })
		e.unitsByDim[dim] = list
	}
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
