package rag

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
)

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
	case ".md", ".markdown", ".txt":
		if err = RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		out = string(data)
	case ".csv":
		if err = RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		out = CSVToMarkdown(string(data), title, 0, 0)
	case ".docx":
		out, err = ingestion.ParseDOCX(data)
	case ".json":
		out, err = ParseJSON(data)
	case ".xlsx":
		out, err = convertTempFile(data, "*.xlsx", func(p string) (string, error) {
			return ingestion.ParseXLSXFile(p, nil)
		})
	case ".pdf":
		if pdfText == nil {
			return "", fmt.Errorf("upload: .pdf requires PDF text extractor")
		}
		out, err = convertTempFile(data, "*.pdf", func(p string) (string, error) {
			raw, pErr := pdfText(p)
			if pErr != nil {
				return "", pErr
			}
			cleaned, _ := pdfClean(raw, nil)
			return cleaned, nil
		})
	default:
		return "", fmt.Errorf("upload: unsupported extension %q (supported: .md, .txt, .csv, .docx, .xlsx, .json, .pdf)", ext)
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
