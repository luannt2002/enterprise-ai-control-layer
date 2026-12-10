package traces

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type Record struct {
	Decision      Decision `json:"decision"`
	Steps         []Step   `json:"steps"`
	Spans         []Span   `json:"spans"`
	TotalMs       int64    `json:"total_ms"`
	UnaccountedMs int64    `json:"unaccounted_ms"`

	Fault string `json:"fault,omitempty"`
	Error string `json:"error,omitempty"`
}

func NewRecord(t Turn) Record {
	d := t.Decision
	steps := BuildSteps(t)
	d.Why = Why{}
	return Record{
		Decision: d, Steps: steps, Spans: append([]Span{}, t.Spans...),
		TotalMs: t.TotalMs, UnaccountedMs: t.UnaccountedMs,
	}
}

type Versions struct{ Pack, Code, Data string }

func NewErrorRecord(traceID string, pr contracts.Principal, question string, now time.Time, v Versions, err error) Record {
	fault, msg := SanitizeError(err)
	d := Decision{
		TraceID: traceID, Tenant: string(pr.TenantID), Principal: pr.ID, Kind: string(pr.Kind), Roles: pr.Roles,
		Attributes: pr.Attributes, Now: now, PackVersion: v.Pack, CodeVersion: v.Code, DataVersion: v.Data, Question: question,
	}
	step := Step{
		TraceID: traceID, Stage: StageUnknown, Name: "fault", Status: StatusError, Decision: "lỗi " + fault,
		Reason:      notRecorded("Handle trả Outcome rỗng khi lỗi nên chưa biết chặng nào lỗi"),
		PackVersion: v.Pack, CodeVersion: v.Code, DataVersion: v.Data, Fault: fault, Error: msg,
	}
	return Record{Decision: d, Steps: []Step{step}, Spans: []Span{}, Fault: fault, Error: msg}
}

func (r Record) Validate() error {
	if r.Decision.TraceID == "" {
		return errors.New("thiếu trace_id")
	}
	if r.Error != "" && r.Fault == "" {
		return errors.New("có thông điệp lỗi mà không có nhãn fault")
	}
	for i, s := range r.Steps {
		if !ValidStage(s.Stage) {
			return fmt.Errorf("bước %d: mã bước %q không hợp lệ", i, s.Stage)
		}
		if s.TraceID != "" && s.TraceID != r.Decision.TraceID {
			return fmt.Errorf("bước %d: trace_id %q khác trace_id của bản ghi %q", i, s.TraceID, r.Decision.TraceID)
		}
	}
	return nil
}

func (r Record) Digest() (string, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

type FirstDiff struct {
	Stage string
	Name  string
	A, B  string
}

var firstDiffOrder = []struct{ name, stage string }{
	{"normalize", StageNormalize}, {"resolve", StageResolve}, {"intent", StageIntent}, {"route", StageRoute},
	{"verdict", StageValidate},
	{"outcome", StageExecute}, {"evidence", StageContext}, {"answer", StageGenerate},
}

func FirstDifferentStep(a, b Record) (FirstDiff, bool) {
	if a.Fault != b.Fault {
		return FirstDiff{Stage: StageUnknown, Name: "fault", A: a.Fault, B: b.Fault}, true
	}
	changed := Diff(a.Decision, b.Decision)
	for _, c := range firstDiffOrder {
		if slices.Contains(changed, c.name) {
			return FirstDiff{Stage: c.stage, Name: c.name, A: fieldText(a.Decision, c.name), B: fieldText(b.Decision, c.name)}, true
		}
	}
	return FirstDiff{}, false
}

func fieldText(d Decision, name string) string {
	switch name {
	case "normalize":
		return strings.Join(d.Normalized, "; ")
	case "resolve":
		return strings.Join(d.Entities, "; ")
	case "intent":
		return d.Intent + " [" + strings.Join(d.Slots, "; ") + "]"
	case "route":
		return d.Route
	case "outcome":
		return d.Outcome
	case "evidence":
		return strings.Join(d.Evidence, "; ")
	case "verdict":
		return d.Verdict
	case "answer":
		return d.Answer
	}
	return ""
}
