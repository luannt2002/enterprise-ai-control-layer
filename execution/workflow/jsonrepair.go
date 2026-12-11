package workflow

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var (
	ErrNoJSONFound   = errors.New("workflow: no valid json block found")
	blockCommentRe   = regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineCommentRe    = regexp.MustCompile(`(?m)^\s*//.*$`)
	trailingCommaRe  = regexp.MustCompile(`,\s*([}\]])`)
	smartQuoteRepl   = strings.NewReplacer("“", `"`, "”", `"`, "‘", "'", "’", "'")
)

func ExtractBalancedJSON(text string, maxBlocks int) []string {
	if maxBlocks <= 0 {
		maxBlocks = 5
	}
	var blocks []string
	n := len(text)
	for i := 0; i < n && len(blocks) < maxBlocks; i++ {
		open := text[i]
		if open != '{' && open != '[' {
			continue
		}
		closeCh := byte('}')
		if open == '[' {
			closeCh = ']'
		}
		depth := 0
		inStr := false
		escaped := false
		for j := i; j < n; j++ {
			ch := text[j]
			if inStr {
				if escaped {
					escaped = false
				} else if ch == '\\' {
					escaped = true
				} else if ch == '"' {
					inStr = false
				}
				continue
			}
			if ch == '"' {
				inStr = true
				continue
			}
			if ch == open {
				depth++
			} else if ch == closeCh {
				depth--
				if depth == 0 {
					blocks = append(blocks, text[i:j+1])
					i = j
					break
				}
			}
		}
	}
	return blocks
}

func RepairJSON(raw string) string {
	s := smartQuoteRepl.Replace(strings.TrimSpace(raw))
	s = blockCommentRe.ReplaceAllString(s, "")
	s = lineCommentRe.ReplaceAllString(s, "")
	s = trailingCommaRe.ReplaceAllString(s, "$1")
	return strings.TrimSpace(s)
}

func RepairAndUnmarshal(text string, dst any) error {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ErrNoJSONFound
	}
	if json.Unmarshal([]byte(trimmed), dst) == nil {
		return nil
	}
	if repaired := RepairJSON(trimmed); json.Unmarshal([]byte(repaired), dst) == nil {
		return nil
	}
	for _, block := range ExtractBalancedJSON(trimmed, 5) {
		if json.Unmarshal([]byte(block), dst) == nil {
			return nil
		}
		if repaired := RepairJSON(block); json.Unmarshal([]byte(repaired), dst) == nil {
			return nil
		}
	}
	return ErrNoJSONFound
}
