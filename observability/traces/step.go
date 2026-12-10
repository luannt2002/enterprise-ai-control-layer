package traces

import (
	"strconv"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	StageAccept    = "S0"
	StageTenant    = "S1"
	StageNormalize = "S2"
	StageResolve   = "S3"
	StageIntent    = "S4"
	StageRoute     = "S5"
	StageExecute   = "S6"
	StageContext   = "S7"
	StageGenerate  = "S8"
	StageValidate  = "S9"
	StageRespond   = "S10"

	StageUnknown = "S?"
)

const (
	StageIngestRead       = "L1.read"
	StageIngestNormalize  = "L1.normalize"
	StageIngestEntity     = "L1.entity"
	StageIngestSemantic   = "L1.semantic"
	StageIngestTime       = "L1.time"
	StageIngestDomain     = "L1.domain"
	StageIngestQuarantine = "L1.quarantine"
	StageIngestReconcile  = "L1.reconcile"
)

const (
	StatusOK      = "ok"
	StatusSkipped = "skipped"
	StatusDeviant = "deviant"
	StatusError   = "error"
)

const NotRecorded = "chưa ghi — cần móc trong core/pipeline (làn 1)"

func notRecorded(what string) string { return NotRecorded + ": " + what }

func IsNotRecorded(s string) bool { return strings.HasPrefix(s, NotRecorded) }

const DeliveredMismatch = "KHÔNG chứa nguyên văn bản nháp"

const (
	TemplateDraftOpen  = "dựng bằng mẫu câu "
	TemplateDraftClose = " (không gọi model)"
)

const RejectedDraft = "bản nháp bị loại"

const (
	ModelRefused = "model từ chối: bằng chứng đã truy hồi không trả lời được câu hỏi"
	ModelFailed  = "model lỗi"
)

func ValidStage(s string) bool {
	if s == StageUnknown {
		return true
	}
	if rest, ok := strings.CutPrefix(s, "C"); ok {
		return s == "C4b" || (len(rest) == 1 && rest[0] >= '0' && rest[0] <= '7')
	}
	if rest, ok := strings.CutPrefix(s, "L1."); ok {
		return rest != ""
	}
	if rest, ok := strings.CutPrefix(s, "S"); ok {
		n, err := strconv.Atoi(rest)
		return err == nil && n >= 0 && n <= 10 && strconv.Itoa(n) == rest
	}
	return false
}

type EvidenceRef struct {
	ID     string              `json:"id"`
	Source contracts.SourceRef `json:"source"`
}

type Step struct {
	TraceID     string        `json:"trace_id"`
	Seq         int           `json:"seq"`
	Stage       string        `json:"stage"`
	Name        string        `json:"name"`
	Status      string        `json:"status"`
	Input       []string      `json:"input,omitempty"`
	Output      []string      `json:"output,omitempty"`
	Decision    string        `json:"decision"`
	Reason      string        `json:"reason"`
	Rejected    []string      `json:"rejected,omitempty"`
	Evidence    []EvidenceRef `json:"evidence,omitempty"`
	PackVersion string        `json:"pack_version"`
	CodeVersion string        `json:"code_version"`
	DataVersion string        `json:"data_version"`
	Ms          int64         `json:"ms"`
	Timed       bool          `json:"timed"`
	Fault       string        `json:"fault,omitempty"`
	Error       string        `json:"error,omitempty"`
}

type Turn struct {
	Decision      Decision
	Spans         []Span
	TotalMs       int64
	UnaccountedMs int64
	Plan          contracts.RoutePlan
	Response      contracts.AskResponse
}

var stageSpans = map[string][]string{
	StageNormalize: {"normalize"},
	StageResolve:   {"resolve"},
	StageIntent:    {"intent"},
	StageRoute:     {"route"},
	StageExecute:   {"execute", "retrieve"},
	StageGenerate:  {"generate"},
	StageValidate:  {"validate"},
}

var spanToStage = func() map[string]string {
	m := make(map[string]string, 8)
	for st, names := range stageSpans {
		for _, n := range names {
			m[n] = st
		}
	}
	return m
}()

func SpanStage(name string) (stage string, ok bool) {
	st, ok := spanToStage[name]
	return st, ok
}
