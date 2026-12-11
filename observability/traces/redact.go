package traces

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	TraceMaxBytes  = 65504
	maxRedactDepth = 8
	maxRedactSlice = 50
	maxRedactKeys  = 100
	maxRedactStr   = 1000
	maxJSONStrScan = 200000
)

var (
	sensitiveTraceKeyRe = regexp.MustCompile(`(?i)(?:^|_)(?:password|passwd|pwd|secret|token|api_?key|auth|authorization|cookie|session|credential|private_?key|signing|smtp|otp|cvv|cccd|passport|pin)(?:$|_)`)
	promptBlockRe       = regexp.MustCompile(`(?is)<(?:internal_guard|defense_reminder|luat_bat_bien|huong_dan_nghiep_vu)[^>]*>.*?</(?:internal_guard|defense_reminder|luat_bat_bien|huong_dan_nghiep_vu)>`)
	opaqueTokenRe       = regexp.MustCompile(`\b[A-Za-z0-9_\-+/=]{40,}\b`)
)

func IsSensitiveTraceKey(key string) bool {
	return sensitiveTraceKeyRe.MatchString(strings.TrimSpace(key))
}

func PrecutWhitespace(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	windowStart := cut - 128
	if windowStart < 0 {
		windowStart = 0
	}
	for i := cut; i > windowStart; i-- {
		if unicode.IsSpace(rune(s[i-1])) {
			return strings.TrimRightFunc(s[:i], unicode.IsSpace)
		}
	}
	return s[:cut]
}

func RedactValueSecrets(s string, secrets map[string]string) string {
	if s == "" || len(secrets) == 0 {
		return s
	}
	type pair struct {
		name string
		val  string
	}
	pairs := make([]pair, 0, len(secrets))
	for k, v := range secrets {
		if len(v) >= 6 {
			pairs = append(pairs, pair{name: k, val: v})
		}
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		if len(b.val) != len(a.val) {
			return len(b.val) - len(a.val)
		}
		return strings.Compare(a.name, b.name)
	})
	out := s
	for _, p := range pairs {
		out = strings.ReplaceAll(out, p.val, "{{secrets."+p.name+"}}")
	}
	return out
}

func RedactTraceText(s string, secrets map[string]string) string {
	if s == "" {
		return ""
	}
	trimmed := strings.TrimSpace(s)
	if len(trimmed) >= 2 && len(trimmed) <= maxJSONStrScan &&
		((trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}') || (trimmed[0] == '[' && trimmed[len(trimmed)-1] == ']')) {
		var parsed any
		if json.Unmarshal([]byte(trimmed), &parsed) == nil {
			redacted := RedactDeep(parsed, secrets)
			if b, err := json.Marshal(redacted); err == nil {
				return PrecutWhitespace(string(b), maxRedactStr)
			}
		}
	}
	out := promptBlockRe.ReplaceAllString(s, "[REDACTED_PROMPT]")
	out = PrecutWhitespace(out, maxRedactStr*4)
	out = RedactValueSecrets(out, secrets)
	out = Sanitize(out)
	out = opaqueTokenRe.ReplaceAllString(out, "[REDACTED_TOKEN]")
	return PrecutWhitespace(out, maxRedactStr)
}

func RedactDeep(v any, secrets map[string]string) any {
	return redactNode(v, secrets, 0)
}

func redactNode(v any, secrets map[string]string, depth int) any {
	if v == nil {
		return nil
	}
	if depth >= maxRedactDepth {
		return "[TRUNCATED_DEPTH]"
	}
	switch x := v.(type) {
	case string:
		return RedactTraceText(x, secrets)
	case map[string]any:
		out := make(map[string]any, min(len(x), maxRedactKeys))
		count := 0
		for k, val := range x {
			if count >= maxRedactKeys {
				out["_truncated_keys"] = len(x) - count
				break
			}
			count++
			if IsSensitiveTraceKey(k) {
				out[k] = "[REDACTED]"
				continue
			}
			out[k] = redactNode(val, secrets, depth+1)
		}
		return out
	case []any:
		limit := min(len(x), maxRedactSlice)
		out := make([]any, 0, limit+1)
		for i := 0; i < limit; i++ {
			out = append(out, redactNode(x[i], secrets, depth+1))
		}
		if len(x) > limit {
			out = append(out, "[TRUNCATED_ITEMS]")
		}
		return out
	default:
		return v
	}
}

func EnforceTraceBudget(payload map[string]any, maxBytes int) []byte {
	if maxBytes <= 0 {
		maxBytes = TraceMaxBytes
	}
	b, err := json.Marshal(payload)
	if err == nil && len(b) <= maxBytes {
		return b
	}
	dropOrder := []string{"output_preview", "excerpt", "input", "raw", "events", "sources", "tools_available"}
	cloned := make(map[string]any, len(payload))
	for k, v := range payload {
		cloned[k] = v
	}
	for _, field := range dropOrder {
		delete(cloned, field)
		cloned["_degraded"] = true
		if b, err := json.Marshal(cloned); err == nil && len(b) <= maxBytes {
			return b
		}
	}
	minimal := map[string]any{"_degraded": true, "_truncated": true}
	if id, ok := payload["trace_id"]; ok {
		minimal["trace_id"] = id
	}
	b, _ = json.Marshal(minimal)
	return b
}
