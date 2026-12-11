package validation

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	DLPProfileNone       = "none"
	DLPProfileVNStandard = "vn_standard"
)

type DLPRule struct {
	Name        string
	Regex       string
	Replacement string
}

type compiledDLPRule struct {
	re          *regexp.Regexp
	replacement string
}

var vnStandardDLPRules = []compiledDLPRule{
	{re: regexp.MustCompile(`(?:\+84|0)[35789]\d{8}\b`), replacement: "[SĐT ĐÃ CHE]"},
	{re: regexp.MustCompile(`(?i)(?:cccd|cmnd|căn\s*cước|chứng\s*minh(?:\s*nhân\s*dân)?)[:\s#-]*(?:\d{9}|\d{12})\b`), replacement: "CCCD [CCCD/ID ĐÃ CHE]"},
	{re: regexp.MustCompile(`\b0\d{11}\b`), replacement: "[CCCD/ID ĐÃ CHE]"},
	{re: regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`), replacement: "[EMAIL ĐÃ CHE]"},
	{re: regexp.MustCompile(`(?i)(?:stk|số tài khoản|tài khoản|acc|account|iban)[:\s]*([0-9]{8,16})`), replacement: "STK: [SỐ TK ĐÃ BẢO VỆ]"},
	{re: regexp.MustCompile(`\b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b`), replacement: "[THẺ ĐÃ CHE]"},
}

type DLPGuard struct {
	rules []compiledDLPRule
}

func NewDLPGuard(profile string, custom []DLPRule) (*DLPGuard, error) {
	var rules []compiledDLPRule
	switch strings.TrimSpace(profile) {
	case "", DLPProfileNone:
	case DLPProfileVNStandard:
		rules = append(rules, vnStandardDLPRules...)
	default:
		return nil, fmt.Errorf("unknown dlp_profile %q", profile)
	}
	for i, r := range custom {
		if strings.TrimSpace(r.Regex) == "" {
			return nil, fmt.Errorf("dlp rule %d (%q): regex is required", i, r.Name)
		}
		re, err := regexp.Compile(r.Regex)
		if err != nil {
			return nil, fmt.Errorf("dlp rule %d (%q): invalid regex: %w", i, r.Name, err)
		}
		rep := r.Replacement
		if rep == "" {
			rep = "[REDACTED]"
		}
		rules = append(rules, compiledDLPRule{re: re, replacement: rep})
	}
	return &DLPGuard{rules: rules}, nil
}

func (g *DLPGuard) HasPII(text string) bool {
	if g == nil || len(g.rules) == 0 || text == "" {
		return false
	}
	for _, r := range g.rules {
		if r.re.MatchString(text) {
			return true
		}
	}
	return false
}

func (g *DLPGuard) Scrub(text string) (string, bool) {
	if g == nil || len(g.rules) == 0 || text == "" {
		return text, false
	}
	out := text
	for _, r := range g.rules {
		out = r.re.ReplaceAllLiteralString(out, r.replacement)
	}
	return out, out != text
}
