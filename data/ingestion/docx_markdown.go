package ingestion

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

func ParseDOCXFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return ParseDOCX(b)
}

type docxDocument struct {
	Body docxBody `xml:"body"`
}

type docxBody struct {
	Nodes []docxBodyNode `xml:",any"`
}

type docxBodyNode struct {
	XMLName xml.Name
	Raw     []byte `xml:",innerxml"`
}

type docxParagraph struct {
	Props docxPPr `xml:"pPr"`
	Runs  []byte  `xml:",innerxml"`
}

type docxPPr struct {
	Style docxVal `xml:"pStyle"`
}

type docxVal struct {
	Val string `xml:"val,attr"`
}

type docxTable struct {
	Rows []docxRow `xml:"tr"`
}

type docxRow struct {
	Cells []docxCell `xml:"tc"`
}

type docxCell struct {
	Raw []byte `xml:",innerxml"`
}

func ParseDOCX(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("docx: empty input")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("docx: invalid zip archive: %w", err)
	}
	docBytes, err := readZipEntry(zr, "word/document.xml")
	if err != nil {
		return "", err
	}
	var doc docxDocument
	if err := xml.Unmarshal(docBytes, &doc); err != nil {
		return "", fmt.Errorf("docx: invalid document.xml: %w", err)
	}
	var blocks []string
	blocks = append(blocks, extractDOCXParts(zr, "word/header")...)
	for _, node := range doc.Body.Nodes {
		switch node.XMLName.Local {
		case "p":
			if block := renderDOCXParagraph(node.Raw); block != "" {
				blocks = append(blocks, block)
			}
		case "tbl":
			if tbl := renderDOCXTable(node.Raw); tbl != "" {
				blocks = append(blocks, tbl)
			}
		}
	}
	blocks = append(blocks, extractDOCXParts(zr, "word/footer")...)
	return strings.Join(blocks, "\n\n"), nil
}

func extractDOCXParts(zr *zip.Reader, prefix string) []string {
	var names []string
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, prefix) && strings.HasSuffix(f.Name, ".xml") {
			names = append(names, f.Name)
		}
	}
	slices.Sort(names)
	var out []string
	seen := make(map[string]struct{})
	for _, name := range names {
		raw, err := readZipEntry(zr, name)
		if err != nil {
			continue
		}
		rawText := extractDOCXText(raw)
		var kept []string
		for _, line := range strings.Split(rawText, "\n") {
			t := strings.TrimSpace(line)
			if t == "" || pdfPageNumberRe.MatchString(t) {
				continue
			}
			kept = append(kept, t)
		}
		text := strings.Join(kept, "\n")
		if text == "" {
			continue
		}
		if _, dup := seen[text]; dup {
			continue
		}
		seen[text] = struct{}{}
		out = append(out, text)
	}
	return out
}

const maxDOCXEntryBytes = 32 << 20

func readZipEntry(zr *zip.Reader, name string) ([]byte, error) {
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("docx: open %s: %w", name, err)
		}
		defer rc.Close()
		data, err := io.ReadAll(io.LimitReader(rc, maxDOCXEntryBytes+1))
		if err != nil {
			return nil, fmt.Errorf("docx: read %s: %w", name, err)
		}
		if len(data) > maxDOCXEntryBytes {
			return nil, fmt.Errorf("docx: %s exceeds %d byte limit", name, maxDOCXEntryBytes)
		}
		return data, nil
	}
	return nil, fmt.Errorf("docx: missing %s", name)
}

func renderDOCXParagraph(raw []byte) string {
	var p docxParagraph
	wrapped := append(append([]byte("<p>"), raw...), []byte("</p>")...)
	if err := xml.Unmarshal(wrapped, &p); err != nil {
		return ""
	}
	text := extractDOCXText(raw)
	if text == "" {
		return ""
	}
	if level := headingLevelOf(p.Props.Style.Val); level > 0 {
		return strings.Repeat("#", level) + " " + text
	}
	return text
}

func headingLevelOf(style string) int {
	s := strings.ToLower(strings.TrimSpace(style))
	switch s {
	case "title":
		return 1
	case "subtitle":
		return 2
	}
	if !strings.HasPrefix(s, "heading") {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(s, "heading")))
	if err != nil || n < 1 {
		return 0
	}
	return min(n, 6)
}

func extractDOCXText(raw []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var b strings.Builder
	inText := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				b.WriteByte(' ')
			case "br":
				b.WriteByte('\n')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
					b.WriteByte('\n')
				}
			}
		case xml.CharData:
			if inText {
				b.Write(t)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

func parseDOCXCellMerge(raw []byte) (gridSpan int, vMerge string, hasVMerge bool) {
	gridSpan = 1
	dec := xml.NewDecoder(bytes.NewReader(raw))
	inTcPr := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tcPr":
				inTcPr = true
			case "gridSpan":
				if inTcPr {
					for _, a := range t.Attr {
						if a.Name.Local == "val" {
							if n, err := strconv.Atoi(strings.TrimSpace(a.Value)); err == nil && n > 1 {
								gridSpan = n
							}
						}
					}
				}
			case "vMerge":
				if inTcPr {
					hasVMerge = true
					for _, a := range t.Attr {
						if a.Name.Local == "val" {
							vMerge = strings.ToLower(strings.TrimSpace(a.Value))
						}
					}
				}
			}
		case xml.EndElement:
			if t.Name.Local == "tcPr" {
				return gridSpan, vMerge, hasVMerge
			}
		}
	}
	return gridSpan, vMerge, hasVMerge
}

func renderDOCXTable(raw []byte) string {
	var tbl docxTable
	wrapped := append(append([]byte("<tbl>"), raw...), []byte("</tbl>")...)
	if err := xml.Unmarshal(wrapped, &tbl); err != nil || len(tbl.Rows) == 0 {
		return ""
	}
	maxCols := 0
	rows := make([][]string, 0, len(tbl.Rows))
	for _, tr := range tbl.Rows {
		var row []string
		for _, tc := range tr.Cells {
			span, vMerge, hasVMerge := parseDOCXCellMerge(tc.Raw)
			val := sanitizeDOCXCell(extractDOCXText(tc.Raw))
			for s := 0; s < span; s++ {
				colIdx := len(row)
				cellVal := val
				if hasVMerge && vMerge != "restart" && cellVal == "" && len(rows) > 0 && colIdx < len(rows[len(rows)-1]) {
					cellVal = rows[len(rows)-1][colIdx]
				}
				row = append(row, cellVal)
			}
		}
		if !slices.ContainsFunc(row, func(c string) bool { return strings.TrimSpace(c) != "" }) {
			continue
		}
		if len(row) > maxCols {
			maxCols = len(row)
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 || maxCols == 0 {
		return ""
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
	var lines []string
	for i, row := range rows {
		for len(row) < maxCols {
			row = append(row, "")
		}
		lines = append(lines, "| "+strings.Join(row, " | ")+" |")
		if i == 0 {
			sep := make([]string, maxCols)
			for j := range sep {
				sep[j] = "---"
			}
			lines = append(lines, "| "+strings.Join(sep, " | ")+" |")
		}
	}
	return strings.Join(lines, "\n")
}

func sanitizeDOCXCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.Join(strings.Fields(s), " ")
}
