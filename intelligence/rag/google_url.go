package rag

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const (
	GoogleKindSheet = "gsheet"
	GoogleKindDoc   = "gdoc"

	defaultTableMaxRows  = 25
	defaultTableMaxWords = 550
)

var (
	googleSheetRe = regexp.MustCompile(`(?i)docs\.google\.com/spreadsheets/d/([a-zA-Z0-9_-]+)`)
	googleDocRe   = regexp.MustCompile(`(?i)docs\.google\.com/document/d/([a-zA-Z0-9_-]+)`)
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
		return fmt.Sprintf("https://docs.google.com/document/d/%s/export?format=txt", m[1]), GoogleKindDoc, nil
	}
	return "", "", fmt.Errorf("google_url: unsupported url (expected Google Sheets or Google Docs)")
}

func CSVToMarkdown(csvText, title string, maxRows, maxWords int) string {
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
	r.FieldsPerRecord = -1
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
			clean := strings.TrimSpace(csvCellReplacer.Replace(c))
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
	return partitionMarkdownTable(title, rows[0], rows[1:], maxRows, maxWords)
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
