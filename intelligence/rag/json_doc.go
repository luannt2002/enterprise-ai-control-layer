package rag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
)

const (
	nulScanLimit = 8192
	maxJSONDepth = 64
)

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
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	var root any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return "", fmt.Errorf("json: invalid syntax: %w", err)
	}
	var extra []any
	for {
		var next any
		if nErr := dec.Decode(&next); nErr != nil {
			break
		}
		extra = append(extra, next)
	}
	if len(extra) > 0 {
		root = append([]any{root}, extra...)
	}
	if obj, ok := root.(map[string]any); ok {
		if md := extractOCRPagesMarkdown(obj); md != "" {
			return md, nil
		}
		if md, ok := obj["markdown"].(string); ok && strings.TrimSpace(md) != "" {
			return strings.TrimSpace(md), nil
		}
	}
	if arr, ok := root.([]any); ok {
		if tbl := renderJSONObjectTable(arr); tbl != "" {
			return tbl, nil
		}
	}
	var lines []string
	if err := flattenJSONToMarkdown(root, "", 0, &lines); err != nil {
		return "", err
	}
	return strings.Join(lines, "\n"), nil
}

func renderJSONObjectTable(arr []any) string {
	if len(arr) < 2 {
		return ""
	}
	colSet := make(map[string]struct{})
	rows := make([]map[string]any, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok || len(m) == 0 {
			return ""
		}
		for k, v := range m {
			switch v.(type) {
			case map[string]any, []any:
				return ""
			}
			colSet[k] = struct{}{}
		}
		rows = append(rows, m)
	}
	if len(colSet) == 0 || len(colSet) > 16 {
		return ""
	}
	cols := make([]string, 0, len(colSet))
	for k := range colSet {
		cols = append(cols, k)
	}
	slices.Sort(cols)
	var b strings.Builder
	b.WriteString("| " + strings.Join(cols, " | ") + " |\n")
	b.WriteString(strings.Repeat("|---", len(cols)) + "|\n")
	for _, m := range rows {
		vals := make([]string, len(cols))
		for i, c := range cols {
			if v, ok := m[c]; ok && v != nil {
				vals[i] = strings.TrimSpace(csvCellReplacer.Replace(fmt.Sprintf("%v", v)))
			}
		}
		b.WriteString("| " + strings.Join(vals, " | ") + " |\n")
	}
	return strings.TrimSpace(b.String())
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

func flattenJSONToMarkdown(v any, prefix string, depth int, out *[]string) error {
	if depth > maxJSONDepth {
		return fmt.Errorf("json: nesting depth exceeds %d", maxJSONDepth)
	}
	switch cur := v.(type) {
	case nil:
		return nil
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
			if err := flattenJSONToMarkdown(cur[k], label, depth+1, out); err != nil {
				return err
			}
		}
	case []any:
		for i, item := range cur {
			label := fmt.Sprintf("item[%d]", i+1)
			if prefix != "" {
				label = fmt.Sprintf("%s[%d]", prefix, i+1)
			}
			if err := flattenJSONToMarkdown(item, label, depth+1, out); err != nil {
				return err
			}
		}
	default:
		val := strings.TrimSpace(fmt.Sprintf("%v", cur))
		if val == "" || isHighEntropyBlob(val) {
			return nil
		}
		if prefix != "" {
			*out = append(*out, fmt.Sprintf("- **%s:** %s", prefix, val))
		} else {
			*out = append(*out, val)
		}
	}
	return nil
}

func isHighEntropyBlob(s string) bool {
	if strings.HasPrefix(s, "data:") && strings.Contains(s, ";base64,") {
		return true
	}
	if len(s) < 256 || strings.ContainsAny(s, " \t\n\r") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isB64 := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '+' || c == '/' || c == '=' || c == '-' || c == '_'
		if !isB64 {
			return false
		}
	}
	return true
}
