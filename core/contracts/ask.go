package contracts

import "strings"

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	CacheRead    int `json:"cache_read"`
	CacheWrite   int `json:"cache_write"`
}

type ClaimKind string

const (
	ClaimEvidence ClaimKind = "bang_chung"
	ClaimExpert   ClaimKind = "kien_thuc_nghe"
)

func (k ClaimKind) Valid() bool {
	return k == ClaimEvidence || k == ClaimExpert
}

func ParseClaimKind(raw string) (ClaimKind, bool) {
	switch strings.TrimSpace(raw) {
	case string(ClaimEvidence), "evidence":
		return ClaimEvidence, true
	case string(ClaimExpert), "expert":
		return ClaimExpert, true
	default:
		return "", false
	}
}

type Claim struct {
	Text        string    `json:"text"`
	EvidenceIDs []string  `json:"evidence_ids"`
	Subject     string    `json:"subject,omitempty"`
	Metric      string    `json:"metric,omitempty"`
	Period      string    `json:"period,omitempty"`
	Value       *Value    `json:"value,omitempty"`
	Source      string    `json:"source,omitempty"`
	Kind        ClaimKind `json:"kind,omitempty"`
}

type Draft struct {
	Text         string  `json:"text"`
	Claims       []Claim `json:"claims,omitempty"`
	Model        string  `json:"model,omitempty"`
	Usage        Usage   `json:"usage"`
	FromTemplate bool    `json:"from_template"`
	Refused      bool    `json:"refused,omitempty"`
	Verbatim     bool    `json:"verbatim,omitempty"`
}

type Severity string

const (
	SeverityS1 Severity = "S1"
	SeverityS2 Severity = "S2"
	SeverityS3 Severity = "S3"
	SeverityS4 Severity = "S4"
)

func (s Severity) Valid() bool {
	switch s {
	case SeverityS1, SeverityS2, SeverityS3, SeverityS4:
		return true
	default:
		return false
	}
}

type Violation struct {
	Validator string   `json:"validator"`
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Detail    string   `json:"detail"`
}

type Action string

const (
	ActionAccept   Action = "accept"
	ActionFallback Action = "fallback"
	ActionClarify  Action = "clarify"
	ActionEscalate Action = "escalate"
)

func (a Action) Valid() bool {
	switch a {
	case ActionAccept, ActionFallback, ActionClarify, ActionEscalate:
		return true
	default:
		return false
	}
}

type Verdict struct {
	Pass       bool        `json:"pass"`
	Violations []Violation `json:"violations,omitempty"`
	Action     Action      `json:"action"`
}

type AskRequest struct {
	ConversationID string `json:"conversation_id"`
	MessageID      string `json:"message_id"`
	Text           string `json:"text"`
}

type Citation struct {
	EvidenceID string    `json:"evidence_id"`
	Source     SourceRef `json:"source"`
}

type Clarification struct {
	Question   string      `json:"question"`
	Missing    []string    `json:"missing,omitempty"`
	Candidates []EntityRef `json:"candidates,omitempty"`
}

type AskResponse struct {
	Answer        string         `json:"answer"`
	Outcome       Outcome        `json:"outcome"`
	Route         RouteKind      `json:"route"`
	Intent        string         `json:"intent"`
	Citations     []Citation     `json:"citations,omitempty"`
	Conflicts     []Conflict     `json:"conflicts,omitempty"`
	Clarification *Clarification `json:"clarification,omitempty"`
	Verdict       Verdict        `json:"verdict"`
	PackVersion   string         `json:"pack_version"`
	TraceID       string         `json:"trace_id"`
}
