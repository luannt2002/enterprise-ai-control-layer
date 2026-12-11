package models

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
)

const CacheBreakMarker = "\n\n<<<EAIS_CACHE_BREAK>>>\n\n"

type PromptMessage struct {
	Role            string
	Content         string
	CacheBreakpoint bool
}

func ComposeSystemPrompt(staticPart, dynamicPart string) string {
	s := strings.TrimSpace(staticPart)
	d := strings.TrimSpace(dynamicPart)
	if d == "" {
		return s
	}
	if s == "" {
		return d
	}
	return s + CacheBreakMarker + d
}

func SplitSystemPrompt(system string) (string, string) {
	staticPart, dynamicPart, ok := strings.Cut(system, CacheBreakMarker)
	if !ok {
		return system, ""
	}
	return strings.TrimSpace(staticPart), strings.TrimSpace(dynamicPart)
}

func StripCacheMarker(system string) string {
	if !strings.Contains(system, CacheBreakMarker) {
		return system
	}
	return strings.ReplaceAll(system, CacheBreakMarker, "\n\n")
}

func SplitDynamicAfterHistory(msgs []PromptMessage, currentUserIdx int) []PromptMessage {
	if len(msgs) == 0 || msgs[0].Role != "system" {
		return slices.Clone(msgs)
	}
	staticPart, dynamicPart := SplitSystemPrompt(msgs[0].Content)
	if dynamicPart == "" {
		return slices.Clone(msgs)
	}
	if len(msgs) == 1 {
		first := msgs[0]
		first.Content = staticPart
		return []PromptMessage{first, {Role: "system", Content: dynamicPart}}
	}
	if currentUserIdx <= 0 || currentUserIdx > len(msgs) {
		currentUserIdx = len(msgs) - 1
	}
	out := make([]PromptMessage, 0, len(msgs)+1)
	first := msgs[0]
	first.Content = staticPart
	out = append(out, first)
	out = append(out, msgs[1:currentUserIdx]...)
	out = append(out, PromptMessage{Role: "system", Content: dynamicPart})
	out = append(out, msgs[currentUserIdx:]...)
	return out
}

func ExplicitCacheBreakpointIndices(msgCount, currentUserIdx int) []int {
	if msgCount <= 0 {
		return nil
	}
	seen := make(map[int]struct{}, 3)
	out := make([]int, 0, 3)
	add := func(idx int) {
		if idx < 0 || idx >= msgCount {
			return
		}
		if _, ok := seen[idx]; ok {
			return
		}
		seen[idx] = struct{}{}
		out = append(out, idx)
	}
	add(0)
	lastHist := currentUserIdx - 1
	if lastHist > 0 {
		add(lastHist)
	}
	if lastHist-2 > 0 {
		add(lastHist - 2)
	}
	slices.Sort(out)
	return out
}

func ApplyCacheBreakpoints(msgs []PromptMessage, currentUserIdx int) []PromptMessage {
	out := slices.Clone(msgs)
	for _, idx := range ExplicitCacheBreakpointIndices(len(out), currentUserIdx) {
		out[idx].CacheBreakpoint = true
	}
	return out
}

func CanonicalizeTools[T any](tools []T, keyFn func(T) string) []T {
	out := slices.Clone(tools)
	slices.SortStableFunc(out, func(a, b T) int {
		return strings.Compare(keyFn(a), keyFn(b))
	})
	return out
}

func CachePrefixHash(toolsJSON, staticSystem string) (string, string) {
	return shortSHA256(toolsJSON), shortSHA256(staticSystem)
}

func shortSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:8]
}

type ModelParamProfile struct {
	UseMaxCompletionTokens bool
	StripTemperature       bool
	DefaultReasoningEffort string
	MinReplyTokens         int
}

type AdaptedParams struct {
	MaxTokens           int
	MaxCompletionTokens int
	Temperature         *float64
	ReasoningEffort     string
}

func AdaptRequestParams(profile ModelParamProfile, maxTokens int, temp *float64, reasoning string) AdaptedParams {
	tokens := maxTokens
	if profile.MinReplyTokens > 0 && tokens < profile.MinReplyTokens {
		tokens = profile.MinReplyTokens
	}
	out := AdaptedParams{
		ReasoningEffort: strings.TrimSpace(reasoning),
	}
	if out.ReasoningEffort == "" && profile.DefaultReasoningEffort != "" {
		out.ReasoningEffort = profile.DefaultReasoningEffort
	}
	if !profile.StripTemperature && temp != nil {
		v := *temp
		out.Temperature = &v
	}
	if profile.UseMaxCompletionTokens {
		out.MaxCompletionTokens = tokens
	} else {
		out.MaxTokens = tokens
	}
	return out
}
