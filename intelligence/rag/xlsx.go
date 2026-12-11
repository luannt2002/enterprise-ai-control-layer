package rag

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"
)

func ParseXLSXFile(path string, excludeSheets []string) (string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return "", fmt.Errorf("xlsx: open %s: %w", filepath.Base(path), err)
	}
	defer f.Close()

	excluded := make(map[string]struct{}, len(excludeSheets))
	for _, name := range excludeSheets {
		if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
			excluded[key] = struct{}{}
		}
	}

	var b strings.Builder
	b.WriteString("# " + strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + "\n")
	sheetsWritten := 0
	for _, sheet := range f.GetSheetList() {
		if _, skip := excluded[strings.ToLower(strings.TrimSpace(sheet))]; skip {
			continue
		}
		rows, err := f.GetRows(sheet)
		if err != nil {
			return "", fmt.Errorf("xlsx: sheet %q: %w", sheet, err)
		}
		if len(rows) == 0 {
			continue
		}
		fillXLSXVerticalMerges(f, sheet, rows)
		section := renderXLSXSheet(sheet, rows)
		if section == "" {
			continue
		}
		b.WriteString("\n")
		b.WriteString(section)
		sheetsWritten++
	}
	if sheetsWritten == 0 {
		return "", fmt.Errorf("xlsx: no non-empty sheets found")
	}
	return b.String(), nil
}

func fillXLSXVerticalMerges(f *excelize.File, sheet string, rows [][]string) {
	merges, err := f.GetMergeCells(sheet)
	if err != nil || len(merges) == 0 {
		return
	}
	for _, mc := range merges {
		val := strings.TrimSpace(mc.GetCellValue())
		if val == "" {
			continue
		}
		sc, sr, err1 := excelize.CellNameToCoordinates(mc.GetStartAxis())
		ec, er, err2 := excelize.CellNameToCoordinates(mc.GetEndAxis())
		if err1 != nil || err2 != nil || er <= sr {
			continue
		}
		for rIdx := sr - 1; rIdx <= er-1 && rIdx < len(rows); rIdx++ {
			for cIdx := sc - 1; cIdx <= ec-1; cIdx++ {
				for len(rows[rIdx]) <= cIdx {
					rows[rIdx] = append(rows[rIdx], "")
				}
				if strings.TrimSpace(rows[rIdx][cIdx]) == "" {
					rows[rIdx][cIdx] = val
				}
			}
		}
	}
}

const (
	xlsxPipeMaxCols      = 8
	xlsxPipeMaxCellWords = 80
)

func renderXLSXSheet(sheet string, rows [][]string) string {
	var clean [][]string
	width := 0
	maxCellWords := 0
	for _, row := range rows {
		if !slices.ContainsFunc(row, func(c string) bool { return strings.TrimSpace(c) != "" }) {
			continue
		}
		clean = append(clean, row)
		width = max(width, len(row))
		for _, cell := range row {
			maxCellWords = max(maxCellWords, len(strings.Fields(cell)))
		}
	}
	if len(clean) == 0 || width == 0 {
		return ""
	}
	if width > xlsxPipeMaxCols || maxCellWords > xlsxPipeMaxCellWords {
		return renderXLSXRowCards(sheet, clean, width)
	}
	var b strings.Builder
	b.WriteString("## " + strings.TrimSpace(sheet) + "\n")
	for i, row := range clean {
		cells := make([]string, width)
		for j := range cells {
			if j < len(row) {
				cells[j] = strings.TrimSpace(csvCellReplacer.Replace(row[j]))
			}
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
		if i == 0 {
			b.WriteString(strings.Repeat("|---", width) + "|\n")
		}
	}
	return b.String()
}

func renderXLSXRowCards(sheet string, clean [][]string, width int) string {
	headers := make([]string, width)
	for j := range headers {
		if j < len(clean[0]) && strings.TrimSpace(clean[0][j]) != "" {
			headers[j] = strings.TrimSpace(clean[0][j])
		} else {
			headers[j] = fmt.Sprintf("Col%d", j+1)
		}
	}
	var b strings.Builder
	b.WriteString("## " + strings.TrimSpace(sheet) + "\n")
	for rIdx, row := range clean[1:] {
		fmt.Fprintf(&b, "\n### Row %d\n", rIdx+1)
		for j := range width {
			if j >= len(row) {
				continue
			}
			val := strings.TrimSpace(row[j])
			if val == "" {
				continue
			}
			fmt.Fprintf(&b, "- %s: %s\n", headers[j], val)
		}
	}
	return b.String()
}
