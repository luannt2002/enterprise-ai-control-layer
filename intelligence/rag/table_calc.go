package rag

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type TableOp string

const (
	TableOpSum    TableOp = "SUM"
	TableOpAvg    TableOp = "AVG"
	TableOpCount  TableOp = "COUNT"
	TableOpMin    TableOp = "MIN"
	TableOpMax    TableOp = "MAX"
	TableOpMedian TableOp = "MEDIAN"
)

type TableCalcResult struct {
	Value       *big.Rat
	Formatted   string
	MatchedRows int
	Column      string
}

type markdownTable struct {
	headers []string
	rows    [][]string
}

func CalculateMarkdownTable(markdown, column string, op TableOp, filterColumn, filterValue string) (TableCalcResult, error) {
	tables := extractMarkdownTables(markdown)
	if len(tables) == 0 {
		return TableCalcResult{}, fmt.Errorf("table_calc: no markdown tables found")
	}
	for _, tbl := range tables {
		colIdx := matchTableColumn(tbl.headers, column)
		if colIdx < 0 {
			continue
		}
		filterIdx := -1
		if strings.TrimSpace(filterColumn) != "" {
			filterIdx = matchTableColumn(tbl.headers, filterColumn)
			if filterIdx < 0 {
				continue
			}
		}
		var vals []*big.Rat
		matched := 0
		filterNeedle := foldCell(filterValue)
		for _, row := range tbl.rows {
			if filterIdx >= 0 && !strings.Contains(foldCell(row[filterIdx]), filterNeedle) {
				continue
			}
			matched++
			if op == TableOpCount {
				continue
			}
			if r, ok := parseTableNumber(row[colIdx]); ok {
				vals = append(vals, r)
			}
		}
		if op == TableOpCount {
			v := big.NewRat(int64(matched), 1)
			return TableCalcResult{Value: v, Formatted: decimal.Format(v), MatchedRows: matched, Column: tbl.headers[colIdx]}, nil
		}
		if len(vals) == 0 {
			return TableCalcResult{}, fmt.Errorf("table_calc: no numeric values in column %q", tbl.headers[colIdx])
		}
		val, err := aggregateRats(vals, op)
		if err != nil {
			return TableCalcResult{}, err
		}
		return TableCalcResult{
			Value:       val,
			Formatted:   decimal.Format(val),
			MatchedRows: len(vals),
			Column:      tbl.headers[colIdx],
		}, nil
	}
	return TableCalcResult{}, fmt.Errorf("table_calc: column %q not found", column)
}

func extractMarkdownTables(markdown string) []markdownTable {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var out []markdownTable
	for i := 0; i+1 < len(lines); i++ {
		h := strings.TrimSpace(lines[i])
		next := strings.TrimSpace(lines[i+1])
		if !strings.HasPrefix(h, "|") || isTableSeparator(h) {
			continue
		}
		headers := cells(h)
		if len(headers) == 0 {
			continue
		}
		switch {
		case isTableSeparator(next):
			i += 2
		case strings.HasPrefix(next, "|") && len(cells(next)) == len(headers):
			i++
		default:
			continue
		}
		var rows [][]string
		for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
			line := strings.TrimSpace(lines[i])
			if isTableSeparator(line) {
				i++
				continue
			}
			row := cells(line)
			for len(row) < len(headers) {
				row = append(row, "")
			}
			rows = append(rows, row[:len(headers)])
			i++
		}
		out = append(out, markdownTable{headers: headers, rows: rows})
		i--
	}
	return out
}

func matchTableColumn(headers []string, target string) int {
	normTarget := foldCell(target)
	if normTarget == "" {
		return -1
	}
	for i, h := range headers {
		if foldCell(h) == normTarget {
			return i
		}
	}
	for i, h := range headers {
		if strings.Contains(foldCell(h), normTarget) {
			return i
		}
	}
	return -1
}

func foldCell(s string) string {
	return strings.Join(strings.Fields(normalization.Fold(strings.ToLower(normalization.NFC(s)))), " ")
}

func parseTableNumber(raw string) (*big.Rat, bool) {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) || r == '.' || r == ',' || r == '+' || r == '-' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if s == "" {
		return nil, false
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if s == "" {
		return nil, false
	}
	hasDot := strings.Contains(s, ".")
	hasComma := strings.Contains(s, ",")
	switch {
	case hasDot && hasComma:
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case strings.Count(s, ".") > 1:
		s = strings.ReplaceAll(s, ".", "")
	case strings.Count(s, ",") > 1:
		s = strings.ReplaceAll(s, ",", "")
	case hasDot:
		l, r, _ := strings.Cut(s, ".")
		if len(r) == 3 && len(l) >= 1 && len(l) <= 3 && l[0] != '0' && allDigits(l) && allDigits(r) {
			s = l + r
		}
	case hasComma:
		l, r, _ := strings.Cut(s, ",")
		if len(r) == 3 && len(l) >= 1 && len(l) <= 3 && l[0] != '0' && allDigits(l) && allDigits(r) {
			s = l + r
		} else {
			s = l + "." + r
		}
	}
	rat, ok := decimal.Parse(sign + s)
	if !ok {
		return nil, false
	}
	return rat, true
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func aggregateRats(vals []*big.Rat, op TableOp) (*big.Rat, error) {
	switch op {
	case TableOpSum:
		sum := new(big.Rat)
		for _, v := range vals {
			sum.Add(sum, v)
		}
		return sum, nil
	case TableOpAvg:
		sum := new(big.Rat)
		for _, v := range vals {
			sum.Add(sum, v)
		}
		return new(big.Rat).Quo(sum, big.NewRat(int64(len(vals)), 1)), nil
	case TableOpMin:
		best := new(big.Rat).Set(vals[0])
		for _, v := range vals[1:] {
			if v.Cmp(best) < 0 {
				best.Set(v)
			}
		}
		return best, nil
	case TableOpMax:
		best := new(big.Rat).Set(vals[0])
		for _, v := range vals[1:] {
			if v.Cmp(best) > 0 {
				best.Set(v)
			}
		}
		return best, nil
	case TableOpMedian:
		sorted := slices.Clone(vals)
		slices.SortFunc(sorted, func(a, b *big.Rat) int { return a.Cmp(b) })
		mid := len(sorted) / 2
		if len(sorted)%2 == 1 {
			return new(big.Rat).Set(sorted[mid]), nil
		}
		sum := new(big.Rat).Add(sorted[mid-1], sorted[mid])
		return sum.Quo(sum, big.NewRat(2, 1)), nil
	default:
		return nil, fmt.Errorf("table_calc: unsupported operation %q", op)
	}
}
