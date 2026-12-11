package sqlguard

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	sentinelRe = regexp.MustCompile(`\x{E000}(\d+)\x{E001}`)
	identRe    = regexp.MustCompile(`[a-zA-Z_][a-zA-Z0-9_]*`)
)

func tokenize(s string) ([]token, error) {
	var out []token
	var code strings.Builder
	flushCode := func() {
		if code.Len() > 0 {
			out = append(out, token{kind: tokCode, raw: code.String()})
			code.Reset()
		}
	}

	n := len(s)
	for i := 0; i < n; {
		ch := s[i]
		if ch == '-' && i+1 < n && s[i+1] == '-' {
			flushCode()
			i += 2
			for i < n && s[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '/' && i+1 < n && s[i+1] == '*' {
			flushCode()
			i += 2
			depth := 1
			for i < n && depth > 0 {
				if s[i] == '/' && i+1 < n && s[i+1] == '*' {
					depth++
					i += 2
				} else if s[i] == '*' && i+1 < n && s[i+1] == '/' {
					depth--
					i += 2
				} else {
					i++
				}
			}
			if depth != 0 {
				return nil, ErrUnclosedToken
			}
			continue
		}
		if (ch == 'E' || ch == 'e') && i+1 < n && s[i+1] == '\'' && (i == 0 || !isIdentChar(s[i-1])) {
			flushCode()
			start := i
			i += 2
			closed := false
			for i < n {
				if s[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if s[i] == '\'' {
					if i+1 < n && s[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, ErrUnclosedToken
			}
			out = append(out, token{kind: tokEscapeString, raw: s[start:i]})
			continue
		}
		if ch == '\'' {
			flushCode()
			start := i
			i++
			closed := false
			for i < n {
				if s[i] == '\'' {
					if i+1 < n && s[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, ErrUnclosedToken
			}
			out = append(out, token{kind: tokString, raw: s[start:i]})
			continue
		}
		if ch == '"' {
			flushCode()
			start := i
			i++
			closed := false
			for i < n {
				if s[i] == '"' {
					if i+1 < n && s[i+1] == '"' {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, ErrUnclosedToken
			}
			out = append(out, token{kind: tokIdent, raw: s[start:i]})
			continue
		}
		if ch == '$' {
			if tag, ok := matchDollarTag(s[i:]); ok {
				flushCode()
				start := i
				i += len(tag)
				end := strings.Index(s[i:], tag)
				if end < 0 {
					return nil, ErrUnclosedToken
				}
				i += end + len(tag)
				out = append(out, token{kind: tokDollar, raw: s[start:i]})
				continue
			}
		}
		code.WriteByte(ch)
		i++
	}
	flushCode()
	return out, nil
}

func matchDollarTag(s string) (string, bool) {
	if len(s) < 2 || s[0] != '$' {
		return "", false
	}
	if s[1] == '$' {
		return "$$", true
	}
	if !isIdentStart(s[1]) {
		return "", false
	}
	for i := 2; i < len(s); i++ {
		if s[i] == '$' {
			return s[:i+1], true
		}
		if !isIdentChar(s[i]) {
			return "", false
		}
	}
	return "", false
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentChar(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}

func replaceSentinelsInCode(raw string, startIdx int, exprs []string) (string, int, []string) {
	idx := startIdx
	var used []string
	out := sentinelRe.ReplaceAllStringFunc(raw, func(m string) string {
		sub := sentinelRe.FindStringSubmatch(m)
		n, err := strconv.Atoi(sub[1])
		if err != nil || n < 0 || n >= len(exprs) {
			return m
		}
		idx++
		used = append(used, exprs[n])
		return fmt.Sprintf("$%d", idx)
	})
	return out, idx, used
}

func replaceSentinelsInString(raw string, startIdx int, exprs []string) (string, int, []string) {
	if !strings.ContainsRune(raw, '\uE000') {
		return raw, startIdx, nil
	}
	inner := raw[1 : len(raw)-1]
	locs := sentinelRe.FindAllStringSubmatchIndex(inner, -1)
	idx := startIdx
	var used []string
	var parts []string
	prev := 0
	for _, loc := range locs {
		if loc[0] > prev {
			parts = append(parts, "'"+inner[prev:loc[0]]+"'")
		}
		n, err := strconv.Atoi(inner[loc[2]:loc[3]])
		if err != nil || n < 0 || n >= len(exprs) {
			parts = append(parts, "'"+inner[loc[0]:loc[1]]+"'")
			prev = loc[1]
			continue
		}
		idx++
		used = append(used, exprs[n])
		parts = append(parts, fmt.Sprintf("$%d::text", idx))
		prev = loc[1]
	}
	if prev < len(inner) {
		parts = append(parts, "'"+inner[prev:]+"'")
	}
	if len(parts) == 1 {
		return parts[0], idx, used
	}
	return "(" + strings.Join(parts, " || ") + ")", idx, used
}

func firstIdentifier(code string) string {
	return strings.ToLower(identRe.FindString(code))
}

func inspectCodeIdentifiers(code string, blockedTables map[string]struct{}) error {
	for _, loc := range identRe.FindAllStringIndex(code, -1) {
		word := strings.ToLower(code[loc[0]:loc[1]])
		if _, ok := forbiddenKeywords[word]; ok {
			return fmt.Errorf("%w: %s", ErrForbiddenKeyword, word)
		}
		if _, ok := forbiddenCatalogs[word]; ok {
			return fmt.Errorf("%w: %s", ErrForbiddenTable, word)
		}
		if _, ok := blockedTables[word]; ok {
			return fmt.Errorf("%w: %s", ErrForbiddenTable, word)
		}
		if IsSensitiveColumn(word) {
			return fmt.Errorf("%w: %s", ErrSensitiveColumn, word)
		}
		if _, ok := forbiddenFuncs[word]; ok {
			return fmt.Errorf("%w: %s", ErrForbiddenFunc, word)
		}
	}
	return nil
}

func extractTables(code string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, m := range tableRefRe.FindAllStringSubmatch(code, -1) {
		if len(m) < 2 || m[1] == "" {
			continue
		}
		for _, item := range strings.Split(m[1], ",") {
			fields := strings.Fields(item)
			if len(fields) == 0 {
				continue
			}
			parts := strings.Split(fields[0], ".")
			name := strings.ToLower(strings.Trim(parts[len(parts)-1], `"`))
			if name == "" {
				continue
			}
			if _, ok := seen[name]; !ok {
				seen[name] = struct{}{}
				out = append(out, name)
			}
		}
	}
	return out
}
