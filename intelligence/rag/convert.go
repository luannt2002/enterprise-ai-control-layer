package rag

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
)

var (
	htmlBoilerplateRe = regexp.MustCompile(`(?is)<(?:script|style|nav|footer|noscript)[^>]*>.*?</(?:script|style|nav|footer|noscript)>`)
	htmlTableRe       = regexp.MustCompile(`(?is)<table[^>]*>(.*?)</table>`)
	htmlRowRe         = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	htmlCellRe        = regexp.MustCompile(`(?is)<t[hd][^>]*>(.*?)</t[hd]>`)
	htmlHeadingRe     = regexp.MustCompile(`(?is)<h([1-6])[^>]*>(.*?)</h[1-6]>`)
)

func htmlToMarkdown(raw string) string {
	s := htmlBoilerplateRe.ReplaceAllString(strings.TrimPrefix(raw, "\ufeff"), "\n")
	s = htmlTableRe.ReplaceAllStringFunc(s, func(tbl string) string {
		rowMatches := htmlRowRe.FindAllStringSubmatch(tbl, -1)
		if len(rowMatches) == 0 {
			return ""
		}
		var rows [][]string
		maxCols := 0
		for _, rm := range rowMatches {
			cellMatches := htmlCellRe.FindAllStringSubmatch(rm[1], -1)
			if len(cellMatches) == 0 {
				continue
			}
			row := make([]string, len(cellMatches))
			for i, cm := range cellMatches {
				txt := strings.TrimSpace(htmlTagStripRe.ReplaceAllString(cm[1], " "))
				row[i] = strings.Join(strings.Fields(csvCellReplacer.Replace(txt)), " ")
			}
			if slices.ContainsFunc(row, func(c string) bool { return c != "" }) {
				rows = append(rows, row)
				maxCols = max(maxCols, len(row))
			}
		}
		if len(rows) == 0 || maxCols == 0 {
			return ""
		}
		var b strings.Builder
		b.WriteString("\n")
		for i, r := range rows {
			for len(r) < maxCols {
				r = append(r, "")
			}
			b.WriteString("| " + strings.Join(r, " | ") + " |\n")
			if i == 0 {
				b.WriteString(strings.Repeat("|---", maxCols) + "|\n")
			}
		}
		return b.String()
	})
	s = htmlHeadingRe.ReplaceAllStringFunc(s, func(h string) string {
		m := htmlHeadingRe.FindStringSubmatch(h)
		if len(m) != 3 {
			return h
		}
		lvl := int(m[1][0] - '0')
		txt := strings.TrimSpace(htmlTagStripRe.ReplaceAllString(m[2], " "))
		if txt == "" {
			return ""
		}
		return "\n" + strings.Repeat("#", lvl) + " " + txt + "\n"
	})
	return s
}

func ConvertBytesToMarkdown(filename string, data []byte) (string, error) {
	return ConvertBytesToMarkdownWithPDF(filename, data, nil)
}

func ConvertBytesToMarkdownWithPDF(filename string, data []byte, pdfText func(path string) (string, error)) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("upload: empty file %q", filepath.Base(filename))
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	title := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	var out string
	var err error
	switch ext {
	case ".md", ".markdown", ".txt", ".yaml", ".yml", ".xml":
		if err = RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		out = strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n")
	case ".html", ".htm":
		if err = RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		out = htmlToMarkdown(string(data))
	case ".csv", ".tsv":
		if err = RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		out = CSVToMarkdown(string(data), title, 0, 0)
	case ".docx":
		out, err = ingestion.ParseDOCX(data)
	case ".pptx":
		out, err = ingestion.ParsePPTX(data)
	case ".json", ".jsonl", ".ndjson":
		out, err = ParseJSON(data)
	case ".xlsx":
		out, err = convertTempFile(data, "*.xlsx", func(p string) (string, error) {
			return ingestion.ParseXLSXFile(p, nil)
		})
	case ".pdf":
		if !bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("%PDF-")) {
			return "", fmt.Errorf("upload: .pdf invalid file signature (expected %%PDF-)")
		}
		if pdfText == nil {
			return "", fmt.Errorf("upload: .pdf requires PDF text extractor")
		}
		out, err = convertTempFile(data, "*.pdf", func(p string) (string, error) {
			raw, pErr := pdfText(p)
			if pErr != nil {
				return "", pErr
			}
			stripped := ingestion.StripRepeatingPDFNoise(raw)
			cleaned, _ := pdfClean(stripped, nil)
			if strings.TrimSpace(cleaned) == "" {
				return "", fmt.Errorf("upload: .pdf has no extractable text")
			}
			return cleaned, nil
		})
	default:
		return "", fmt.Errorf("upload: unsupported extension %q (supported: .md, .txt, .yaml, .xml, .html, .csv, .tsv, .docx, .pptx, .xlsx, .json, .jsonl, .pdf)", ext)
	}
	if err != nil {
		return "", err
	}
	sanitized, _ := SanitizeIngestText(out)
	return sanitized, nil
}

func convertTempFile(data []byte, pattern string, fn func(path string) (string, error)) (string, error) {
	tmp, err := os.CreateTemp("", "eais-upload-"+pattern)
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return fn(tmpPath)
}
