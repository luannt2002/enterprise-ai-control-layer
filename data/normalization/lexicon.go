package normalization

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"math/big"
	"regexp"
	"strings"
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
