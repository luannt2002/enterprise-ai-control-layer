package validation

import (
	"regexp"
	"strings"
)

var (
	closedThinkRe   = regexp.MustCompile(`(?is)<think(?:ing)?\b[^>]*>.*?</think(?:ing)?>`)
	unclosedThinkRe = regexp.MustCompile(`(?is)<think(?:ing)?\b[^>]*>.*$`)
	orphanCloseRe   = regexp.MustCompile(`(?is)</think(?:ing)?>`)
	openThinkTagRe  = regexp.MustCompile(`(?i)<think(?:ing)?\b`)
	harmonyBlockRe  = regexp.MustCompile(`(?is)<\|channel\|>analysis.*?<\|end\|>`)
	harmonyFinalRe  = regexp.MustCompile(`(?is)<\|channel\|>final<\|message\|>`)
	harmonyEndRe    = regexp.MustCompile(`(?i)<\|(?:end|return)\|>`)
)

func StripReasoning(text string) string {
	if text == "" {
		return ""
	}
	hadOpen := openThinkTagRe.MatchString(text)
	out := closedThinkRe.ReplaceAllString(text, "")
	out = unclosedThinkRe.ReplaceAllString(out, "")
	if !hadOpen {
		if loc := orphanCloseRe.FindStringIndex(out); loc != nil {
			out = out[loc[1]:]
		}
	}
	out = harmonyBlockRe.ReplaceAllString(out, "")
	out = harmonyFinalRe.ReplaceAllString(out, "")
	out = harmonyEndRe.ReplaceAllString(out, "")
	return strings.TrimSpace(out)
}

type StreamingReasoningStripper struct {
	buf     strings.Builder
	inThink bool
	endTag  string
}

func (s *StreamingReasoningStripper) Write(chunk string) string {
	if chunk == "" {
		return ""
	}
	s.buf.WriteString(chunk)
	return s.drain(false)
}

func (s *StreamingReasoningStripper) Flush() string {
	return s.drain(true)
}

func (s *StreamingReasoningStripper) drain(final bool) string {
	var emit strings.Builder
	for {
		cur := s.buf.String()
		if cur == "" {
			break
		}
		lower := asciiLowerString(cur)
		if s.inThink {
			idx := strings.Index(lower, s.endTag)
			if idx < 0 {
				if final {
					s.buf.Reset()
				} else if keep := len(s.endTag) - 1; len(cur) > keep {
					tail := cur[len(cur)-keep:]
					s.buf.Reset()
					s.buf.WriteString(tail)
				}
				break
			}
			rest := cur[idx+len(s.endTag):]
			s.buf.Reset()
			s.buf.WriteString(rest)
			s.inThink = false
			s.endTag = ""
			continue
		}
		start, tagLen, endTag := findNextThinkOpen(lower)
		if start < 0 {
			if final {
				emit.WriteString(cur)
				s.buf.Reset()
				break
			}
			safe := safeEmitPrefix(cur, lower)
			if safe > 0 {
				emit.WriteString(cur[:safe])
				rest := cur[safe:]
				s.buf.Reset()
				s.buf.WriteString(rest)
			}
			break
		}
		if start > 0 {
			emit.WriteString(cur[:start])
		}
		rest := cur[start+tagLen:]
		s.buf.Reset()
		s.buf.WriteString(rest)
		s.inThink = true
		s.endTag = endTag
	}
	return emit.String()
}

func findNextThinkOpen(lower string) (int, int, string) {
	candidates := []struct {
		open  string
		close string
	}{
		{"<thinking>", "</thinking>"},
		{"<think>", "</think>"},
	}
	bestIdx := -1
	bestLen := 0
	bestClose := ""
	for _, c := range candidates {
		if idx := strings.Index(lower, c.open); idx >= 0 && (bestIdx < 0 || idx < bestIdx) {
			bestIdx = idx
			bestLen = len(c.open)
			bestClose = c.close
		}
	}
	return bestIdx, bestLen, bestClose
}

func safeEmitPrefix(raw, lower string) int {
	lastLt := strings.LastIndexByte(lower, '<')
	if lastLt < 0 {
		return len(raw)
	}
	tail := lower[lastLt:]
	if strings.HasPrefix("<thinking>", tail) || strings.HasPrefix("<think>", tail) {
		return lastLt
	}
	return len(raw)
}

func asciiLowerString(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}
