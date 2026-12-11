package rag

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ConvertBytesToMarkdown(filename string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("upload: empty file %q", filepath.Base(filename))
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	title := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	switch ext {
	case ".md", ".markdown", ".txt":
		if err := RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		return string(data), nil
	case ".csv":
		if err := RejectBinaryText(data, ext); err != nil {
			return "", err
		}
		return CSVToMarkdown(string(data), title, 0, 0), nil
	case ".docx":
		return ParseDOCX(data)
	case ".json":
		return ParseJSON(data)
	case ".xlsx":
		tmp, err := os.CreateTemp("", "eais-upload-*.xlsx")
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
		return ParseXLSXFile(tmpPath, nil)
	default:
		return "", fmt.Errorf("upload: unsupported extension %q (supported: .md, .txt, .csv, .docx, .xlsx, .json)", ext)
	}
}
