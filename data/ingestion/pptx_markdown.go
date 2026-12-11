package ingestion

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func ParsePPTXFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return ParsePPTX(b)
}

func ParsePPTX(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("pptx: empty input")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("pptx: invalid zip archive: %w", err)
	}
	type slideEntry struct {
		num  int
		name string
	}
	var slides []slideEntry
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "ppt/slides/slide") || !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		numStr := strings.TrimSuffix(strings.TrimPrefix(f.Name, "ppt/slides/slide"), ".xml")
		n, err := strconv.Atoi(numStr)
		if err != nil {
			continue
		}
		slides = append(slides, slideEntry{num: n, name: f.Name})
	}
	if len(slides) == 0 {
		return "", fmt.Errorf("pptx: no slides found")
	}
	slices.SortFunc(slides, func(a, b slideEntry) int { return a.num - b.num })

	var blocks []string
	for _, sl := range slides {
		raw, err := readZipEntry(zr, sl.name)
		if err != nil {
			continue
		}
		content := extractPPTXSlide(raw)
		if content == "" {
			continue
		}
		blocks = append(blocks, fmt.Sprintf("## Slide %d\n%s", sl.num, content))
	}
	if len(blocks) == 0 {
		return "", fmt.Errorf("pptx: no extractable text in slides")
	}
	return strings.Join(blocks, "\n\n"), nil
}

func extractPPTXSlide(raw []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var paragraphs []string
	var cur strings.Builder
	var tableRows [][]string
	var curRow []string
	inText, inTable, inCell := false, false, false

	flushPara := func() {
		if t := strings.Join(strings.Fields(cur.String()), " "); t != "" {
			paragraphs = append(paragraphs, t)
		}
		cur.Reset()
	}

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tbl":
				flushPara()
				inTable = true
				tableRows = nil
			case "tr":
				if inTable {
					curRow = nil
				}
			case "tc":
				if inTable {
					inCell = true
					cur.Reset()
				}
			case "t":
				inText = true
			case "br":
				cur.WriteByte(' ')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				if inCell {
					cur.WriteByte(' ')
				} else if !inTable {
					flushPara()
				}
			case "tc":
				if inCell {
					curRow = append(curRow, sanitizeDOCXCell(cur.String()))
					cur.Reset()
					inCell = false
				}
			case "tr":
				if inTable && slices.ContainsFunc(curRow, func(c string) bool { return c != "" }) {
					tableRows = append(tableRows, curRow)
				}
			case "tbl":
				if inTable && len(tableRows) > 0 {
					paragraphs = append(paragraphs, renderPPTXTable(tableRows))
				}
				inTable = false
				tableRows = nil
			}
		case xml.CharData:
			if inText {
				cur.Write(t)
			}
		}
	}
	flushPara()
	return strings.Join(paragraphs, "\n")
}

func renderPPTXTable(rows [][]string) string {
	maxCols := 0
	for _, r := range rows {
		maxCols = max(maxCols, len(r))
	}
	rows, maxCols = pruneEmptyXLSXColumns(rows, maxCols)
	if len(rows) == 0 || maxCols == 0 {
		return ""
	}
	for j := range rows[0] {
		if strings.TrimSpace(rows[0][j]) == "" {
			rows[0][j] = fmt.Sprintf("Col%d", j+1)
		}
	}
	var b strings.Builder
	for i, r := range rows {
		for len(r) < maxCols {
			r = append(r, "")
		}
		b.WriteString("| " + strings.Join(r, " | ") + " |\n")
		if i == 0 {
			b.WriteString(strings.Repeat("|---", maxCols) + "|\n")
		}
	}
	return strings.TrimSpace(b.String())
}
