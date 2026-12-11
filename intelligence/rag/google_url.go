package rag

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const (
	GoogleKindSheet = "gsheet"
	GoogleKindDoc   = "gdoc"
	GoogleKindSlide = "gslide"
	GoogleKindDrive = "gdrive"

	defaultTableMaxRows  = 25
	defaultTableMaxWords = 550
)

var (
	googleSheetRe = regexp.MustCompile(`(?i)docs\.google\.com/spreadsheets/d/([a-zA-Z0-9_-]+)`)
	googleDocRe   = regexp.MustCompile(`(?i)docs\.google\.com/document/d/([a-zA-Z0-9_-]+)`)
	googleSlideRe = regexp.MustCompile(`(?i)docs\.google\.com/presentation/d/([a-zA-Z0-9_-]+)`)
	googleDriveRe = regexp.MustCompile(`(?i)drive\.google\.com/file/d/([a-zA-Z0-9_-]+)`)
	googleGIDRe   = regexp.MustCompile(`(?i)[?&#]gid=(\d+)`)
)

func BuildGoogleExportURL(rawURL string) (exportURL, kind string, err error) {
	if m := googleSheetRe.FindStringSubmatch(rawURL); m != nil {
		gid := ""
		if gm := googleGIDRe.FindStringSubmatch(rawURL); gm != nil {
			gid = "&gid=" + gm[1]
		}
		return fmt.Sprintf("https://docs.google.com/spreadsheets/d/%s/export?format=csv%s", m[1], gid), GoogleKindSheet, nil
	}
	if m := googleDocRe.FindStringSubmatch(rawURL); m != nil {
		return fmt.Sprintf("https://docs.google.com/document/d/%s/export?format=docx", m[1]), GoogleKindDoc, nil
	}
	if m := googleSlideRe.FindStringSubmatch(rawURL); m != nil {
		return fmt.Sprintf("https://docs.google.com/presentation/d/%s/export/pptx", m[1]), GoogleKindSlide, nil
	}
	if m := googleDriveRe.FindStringSubmatch(rawURL); m != nil {
		return fmt.Sprintf("https://drive.google.com/uc?export=download&id=%s", m[1]), GoogleKindDrive, nil
	}
	return "", "", fmt.Errorf("google_url: unsupported url (expected Google Sheets, Docs, Slides, or Drive file)")
}

func CSVToMarkdown(csvText, title string, maxRows, maxWords int) string {
	csvText = strings.TrimPrefix(csvText, "\ufeff")
	if strings.TrimSpace(title) == "" {
		title = "Sheet"
	}
	if maxRows <= 0 {
		maxRows = defaultTableMaxRows
	}
	if maxWords <= 0 {
		maxWords = defaultTableMaxWords
	}
	r := csv.NewReader(strings.NewReader(csvText))
	r.Comma = detectCSVDelimiter(csvText)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var rows [][]string
	maxCols := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		nonEmpty := false
		for i, c := range rec {
			clean := csvCellReplacer.Replace(c)
			if zeroWidthStripRe.MatchString(clean) {
				clean = zeroWidthStripRe.ReplaceAllString(clean, "")
			}
			if !norm.NFC.IsNormalString(clean) {
				clean = norm.NFC.String(clean)
			}
			clean = strings.TrimSpace(clean)
			rec[i] = clean
			if clean != "" {
				nonEmpty = true
			}
		}
		if !nonEmpty {
			continue
		}
		rows = append(rows, rec)
		maxCols = max(maxCols, len(rec))
	}
	if len(rows) == 0 || maxCols == 0 {
		return "# " + title + "\n"
	}
	for i := range rows {
		for len(rows[i]) < maxCols {
			rows[i] = append(rows[i], "")
		}
	}
	rows = pruneEmptyColumns(rows, maxCols)
	if len(rows) == 0 || len(rows[0]) == 0 {
		return "# " + title + "\n"
	}
	if hdrIdx := pickCSVHeaderRow(rows); hdrIdx > 0 {
		rows = rows[hdrIdx:]
	}
	for i, h := range rows[0] {
		if strings.TrimSpace(h) == "" {
			rows[0][i] = fmt.Sprintf("Col%d", i+1)
		}
	}
	return partitionMarkdownTable(title, rows[0], rows[1:], maxRows, maxWords)
}

func detectCSVDelimiter(csvText string) rune {
	candidates := []rune{',', ';', '\t'}
	var sample []string
	for _, line := range strings.Split(csvText, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			sample = append(sample, t)
			if len(sample) >= 10 {
				break
			}
		}
	}
	if len(sample) == 0 {
		return ','
	}
	best := ','
	bestScore := -1
	for _, delim := range candidates {
		total := 0
		for _, line := range sample {
			total += strings.Count(line, string(delim))
		}
		if total > bestScore {
			bestScore = total
			best = delim
		}
	}
	if bestScore <= 0 {
		return ','
	}
	return best
}

func pickCSVHeaderRow(rows [][]string) int {
	limit := min(len(rows), 5)
	if limit < 2 {
		return 0
	}
	nonEmptyCount := func(r []string) int {
		n := 0
		for _, c := range r {
			if strings.TrimSpace(c) != "" {
				n++
			}
		}
		return n
	}
	if nonEmptyCount(rows[0]) > 1 {
		return 0
	}
	for i := 1; i < limit; i++ {
		if nonEmptyCount(rows[i]) >= 2 {
			return i
		}
	}
	return 0
}

func pruneEmptyColumns(rows [][]string, maxCols int) [][]string {
	keep := make([]int, 0, maxCols)
	for c := 0; c < maxCols; c++ {
		for _, row := range rows {
			if c < len(row) && strings.TrimSpace(row[c]) != "" {
				keep = append(keep, c)
				break
			}
		}
	}
	if len(keep) == maxCols {
		return rows
	}
	out := make([][]string, len(rows))
	for i, row := range rows {
		compacted := make([]string, len(keep))
		for j, c := range keep {
			compacted[j] = row[c]
		}
		out[i] = compacted
	}
	return out
}

func partitionMarkdownTable(title string, header []string, data [][]string, maxRows, maxWords int) string {
	type batch struct {
		start int
		rows  [][]string
	}
	var batches []batch
	var cur [][]string
	curStart, curWords := 1, 0
	for idx, row := range data {
		w := 0
		for _, c := range row {
			w += len(strings.Fields(c))
		}
		if len(cur) > 0 && (len(cur) >= maxRows || curWords+w > maxWords) {
			batches = append(batches, batch{start: curStart, rows: cur})
			cur, curStart, curWords = nil, idx+1, 0
		}
		cur = append(cur, row)
		curWords += w
	}
	if len(cur) > 0 {
		batches = append(batches, batch{start: curStart, rows: cur})
	}
	sep := strings.Repeat("|---", len(header)) + "|"
	hdr := "| " + strings.Join(header, " | ") + " |"
	var b strings.Builder
	b.WriteString("# " + title + "\n")
	if len(batches) <= 1 {
		b.WriteString(hdr + "\n" + sep + "\n")
		for _, row := range data {
			b.WriteString("| " + strings.Join(row, " | ") + " |\n")
		}
		return b.String()
	}
	for i, bt := range batches {
		end := bt.start + len(bt.rows) - 1
		fmt.Fprintf(&b, "\n## %s — %d..%d (%d/%d)\n", title, bt.start, end, i+1, len(batches))
		b.WriteString(hdr + "\n" + sep + "\n")
		for _, row := range bt.rows {
			b.WriteString("| " + strings.Join(row, " | ") + " |\n")
		}
	}
	return b.String()
}
