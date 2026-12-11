package workflow

import (
	"encoding/json"
	"errors"
	"strings"
)

var (
	ErrNoJSONFound = errors.New("workflow: no valid json block found")
	smartQuoteRepl = strings.NewReplacer("“", `"`, "”", `"`, "‘", "'", "’", "'")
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
	noComments := stripJSONComments(s)
	return strings.TrimSpace(stripTrailingCommas(noComments))
}

func stripJSONComments(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	n := len(s)
	inStr := false
	escaped := false
	for i := 0; i < n; i++ {
		ch := s[i]
		if inStr {
			b.WriteByte(ch)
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
			b.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < n && s[i+1] == '/' {
			for i += 2; i < n && s[i] != '\n'; i++ {
			}
			if i < n && s[i] == '\n' {
				b.WriteByte('\n')
			}
			continue
		}
		if ch == '/' && i+1 < n && s[i+1] == '*' {
			i += 2
			for i+1 < n && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func stripTrailingCommas(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	n := len(s)
	inStr := false
	escaped := false
	for i := 0; i < n; i++ {
		ch := s[i]
		if inStr {
			b.WriteByte(ch)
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
			b.WriteByte(ch)
			continue
		}
		if ch == ',' {
			j := i + 1
			for j < n && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
				j++
			}
			if j < n && (s[j] == '}' || s[j] == ']') {
				continue
			}
		}
		b.WriteByte(ch)
	}
	return b.String()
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
