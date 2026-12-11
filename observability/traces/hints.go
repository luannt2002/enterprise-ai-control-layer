package traces

import (
	"fmt"
	"slices"
)

type HintSeverity string

const (
	HintError HintSeverity = "error"
	HintWarn  HintSeverity = "warn"
	HintInfo  HintSeverity = "info"
)

type HintCode string

const (
	HintKBNotFound        HintCode = "kb_not_found"
	HintKBLowMatch        HintCode = "kb_low_match"
	HintNoKBTool          HintCode = "no_kb_tool"
	HintNoSourceAnswer    HintCode = "no_source_answer"
	HintToolFailed        HintCode = "tool_failed"
	HintToolInvalidArgs   HintCode = "tool_invalid_args"
	HintToolQuotaExceeded HintCode = "tool_quota_exceeded"
	HintIterationCap      HintCode = "iteration_cap"
	HintLongReply         HintCode = "long_reply"
	HintSlowTurn          HintCode = "slow_turn"
)

type DiagnosticHint struct {
	Code     HintCode     `json:"code"`
	Severity HintSeverity `json:"severity"`
	Action   string       `json:"action,omitempty"`
	Detail   string       `json:"detail,omitempty"`
}

type TurnSummary struct {
	HasKBTool         bool
	RetrievedCount    int
	TopScore          float64
	LowScoreThreshold float64
	GroundedAnswer    bool
	ToolFailed        bool
	ToolInvalidArgs   bool
	ToolQuotaExceeded bool
	IterationCapped   bool
	ReplyLen          int
	MaxReplyLen       int
	TotalMs           int64
	SlowThresholdMs   int64
}

const maxDiagnosticHints = 8

var severityRank = map[HintSeverity]int{
	HintError: 0,
	HintWarn:  1,
	HintInfo:  2,
}

func ComputeHints(s TurnSummary) []DiagnosticHint {
	lowScore := s.LowScoreThreshold
	if lowScore <= 0 {
		lowScore = 0.45
	}
	slowMs := s.SlowThresholdMs
	if slowMs <= 0 {
		slowMs = 20000
	}
	maxReply := s.MaxReplyLen
	if maxReply <= 0 {
		maxReply = 2500
	}

	var out []DiagnosticHint
	if s.ToolQuotaExceeded {
		out = append(out, DiagnosticHint{Code: HintToolQuotaExceeded, Severity: HintError, Action: "check_quota"})
	}
	if s.ToolFailed {
		out = append(out, DiagnosticHint{Code: HintToolFailed, Severity: HintError, Action: "inspect_tool"})
	}
	if s.ToolInvalidArgs {
		out = append(out, DiagnosticHint{Code: HintToolInvalidArgs, Severity: HintWarn, Action: "check_tool_schema"})
	}
	if s.IterationCapped {
		out = append(out, DiagnosticHint{Code: HintIterationCap, Severity: HintWarn, Action: "review_agent_loop"})
	}
	if !s.HasKBTool {
		out = append(out, DiagnosticHint{Code: HintNoKBTool, Severity: HintInfo, Action: "open_documents"})
	} else if s.RetrievedCount == 0 {
		out = append(out, DiagnosticHint{Code: HintKBNotFound, Severity: HintWarn, Action: "open_documents"})
	} else if s.TopScore > 0 && s.TopScore < lowScore {
		out = append(out, DiagnosticHint{
			Code:     HintKBLowMatch,
			Severity: HintWarn,
			Action:   "open_documents",
			Detail:   fmt.Sprintf("top_score=%.3f", s.TopScore),
		})
	}
	if s.GroundedAnswer && s.RetrievedCount == 0 {
		out = append(out, DiagnosticHint{Code: HintNoSourceAnswer, Severity: HintWarn, Action: "open_prompt"})
	}
	if s.TotalMs >= slowMs {
		out = append(out, DiagnosticHint{
			Code:     HintSlowTurn,
			Severity: HintWarn,
			Action:   "inspect_latency",
			Detail:   fmt.Sprintf("total_ms=%d", s.TotalMs),
		})
	}
	if s.ReplyLen > maxReply {
		out = append(out, DiagnosticHint{
			Code:     HintLongReply,
			Severity: HintInfo,
			Action:   "open_prompt",
			Detail:   fmt.Sprintf("reply_len=%d", s.ReplyLen),
		})
	}

	slices.SortStableFunc(out, func(a, b DiagnosticHint) int {
		return severityRank[a.Severity] - severityRank[b.Severity]
	})
	if len(out) > maxDiagnosticHints {
		return out[:maxDiagnosticHints]
	}
	return out
}
