package rag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
)

const nulScanLimit = 8192

func RejectBinaryText(data []byte, ext string) error {
	head := data
	if len(head) > nulScanLimit {
		head = head[:nulScanLimit]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return fmt.Errorf("%s: binary content (NUL bytes) rejected", ext)
	}
	return nil
}

func ParseJSONFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return ParseJSON(b)
}

func ParseJSON(data []byte) (string, error) {
	if err := RejectBinaryText(data, ".json"); err != nil {
		return "", err
	}
	var root any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return "", fmt.Errorf("json: invalid syntax: %w", err)
	}
	if obj, ok := root.(map[string]any); ok {
		if md := extractOCRPagesMarkdown(obj); md != "" {
			return md, nil
		}
		if md, ok := obj["markdown"].(string); ok && strings.TrimSpace(md) != "" {
			return strings.TrimSpace(md), nil
		}
	}
	var lines []string
	flattenJSONToMarkdown(root, "", &lines)
	return strings.Join(lines, "\n"), nil
}

func extractOCRPagesMarkdown(obj map[string]any) string {
	rawPages, ok := obj["pages"].([]any)
	if !ok || len(rawPages) == 0 {
		return ""
	}
	var parts []string
	for _, p := range rawPages {
		pm, ok := p.(map[string]any)
		if !ok {
			continue
		}
		if md, ok := pm["markdown"].(string); ok && strings.TrimSpace(md) != "" {
			parts = append(parts, strings.TrimSpace(md))
		}
	}
	return strings.Join(parts, "\n\n")
}

func flattenJSONToMarkdown(v any, prefix string, out *[]string) {
	switch cur := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(cur))
		for k := range cur {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			label := k
			if prefix != "" {
				label = prefix + "." + k
			}
			flattenJSONToMarkdown(cur[k], label, out)
		}
	case []any:
		for i, item := range cur {
			label := fmt.Sprintf("item[%d]", i+1)
			if prefix != "" {
				label = fmt.Sprintf("%s[%d]", prefix, i+1)
			}
			flattenJSONToMarkdown(item, label, out)
		}
	default:
		if prefix != "" {
			*out = append(*out, fmt.Sprintf("- **%s:** %v", prefix, cur))
		} else {
			*out = append(*out, fmt.Sprintf("%v", cur))
		}
	}
}
