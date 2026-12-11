package ingestion

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"
)

const maxXLSXMarkdownUnzipBytes = 32 << 20

func ParseXLSXFile(path string, excludeSheets []string) (string, error) {
	f, err := excelize.OpenFile(path, excelize.Options{
		UnzipSizeLimit:    maxXLSXMarkdownUnzipBytes,
		UnzipXMLSizeLimit: maxXLSXMarkdownUnzipBytes,
	})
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
		if visible, vErr := f.GetSheetVisible(sheet); vErr == nil && !visible {
			continue
		}
		rows, err := f.GetRows(sheet)
		if err != nil {
			return "", fmt.Errorf("xlsx: sheet %q: %w", sheet, err)
		}
		if len(rows) == 0 {
			continue
		}
		fillXLSXMerges(f, sheet, rows)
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

func fillXLSXMerges(f *excelize.File, sheet string, rows [][]string) {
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
		if err1 != nil || err2 != nil || (er <= sr && ec <= sc) {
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

var xlsxCellReplacer = strings.NewReplacer("|", "\\|", "\n", " ", "\r", " ")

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
	if hdrIdx := pickXLSXHeaderRow(clean); hdrIdx > 0 {
		clean = clean[hdrIdx:]
	}
	clean, width = pruneEmptyXLSXColumns(clean, width)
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
				cells[j] = strings.TrimSpace(xlsxCellReplacer.Replace(row[j]))
			}
			if i == 0 && cells[j] == "" {
				cells[j] = fmt.Sprintf("Col%d", j+1)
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

func pickXLSXHeaderRow(rows [][]string) int {
	limit := min(len(rows), 10)
	if limit < 2 {
		return 0
	}
	distinct := make([]int, limit)
	maxDistinct := 0
	for i := 0; i < limit; i++ {
		seen := make(map[string]struct{}, len(rows[i]))
		for _, c := range rows[i] {
			if v := strings.TrimSpace(c); v != "" {
				seen[v] = struct{}{}
			}
		}
		distinct[i] = len(seen)
		maxDistinct = max(maxDistinct, distinct[i])
	}
	if maxDistinct < 2 || (distinct[0] > 1 && distinct[0]*2 >= maxDistinct) {
		return 0
	}
	for i := 1; i < limit; i++ {
		if distinct[i] >= 2 && nonNumericCellCount(rows[i]) >= 2 {
			return i
		}
	}
	return 0
}

func pruneEmptyXLSXColumns(rows [][]string, width int) ([][]string, int) {
	keep := make([]int, 0, width)
	for c := 0; c < width; c++ {
		for _, row := range rows {
			if c < len(row) && strings.TrimSpace(row[c]) != "" {
				keep = append(keep, c)
				break
			}
		}
	}
	if len(keep) == width {
		return rows, width
	}
	out := make([][]string, len(rows))
	for i, row := range rows {
		compacted := make([]string, len(keep))
		for j, c := range keep {
			if c < len(row) {
				compacted[j] = row[c]
			}
		}
		out[i] = compacted
	}
	return out, len(keep)
}

func nonNumericCellCount(row []string) int {
	count := 0
	for _, c := range row {
		v := strings.TrimSpace(c)
		if v == "" {
			continue
		}
		if strings.Trim(v, "0123456789.,-+% ") != "" {
			count++
		}
	}
	return count
}
