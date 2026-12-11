package normalization

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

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
	byLen := func(a, b string) bool { return utf8.RuneCountInString(a) > utf8.RuneCountInString(b) }
	sort.SliceStable(e.units, func(i, j int) bool { return byLen(e.units[i].alias, e.units[j].alias) })
	sort.SliceStable(e.mults, func(i, j int) bool { return byLen(e.mults[i].alias, e.mults[j].alias) })

	e.allMults = make([]multAlias, 0, len(e.mults)+len(builtinMultipliers))
	e.allMults = append(e.allMults, e.mults...)
	e.allMults = append(e.allMults, builtinMultipliers...)
	sort.SliceStable(e.allMults, func(i, j int) bool { return byLen(e.allMults[i].alias, e.allMults[j].alias) })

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
