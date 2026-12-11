package traces

import (
	"encoding/json"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type FailureRecord struct {
	Timestamp   string                `json:"timestamp"`
	TraceID     string                `json:"trace_id"`
	TenantID    contracts.TenantID    `json:"tenant_id"`
	WorkspaceID contracts.WorkspaceID `json:"workspace_id,omitempty"`
	PackVersion string                `json:"pack_version,omitempty"`
	Route       contracts.RouteKind   `json:"route"`
	Outcome     contracts.Outcome     `json:"outcome"`
	Question    string                `json:"question"`
	Violations  []string              `json:"violations,omitempty"`
}

type FailureRecorder struct {
	Out      io.Writer
	Scrubber func(string) (string, bool)
	Now      func() time.Time

	mu sync.Mutex
}

func NewFailureRecorder(out io.Writer, scrubber func(string) (string, bool)) *FailureRecorder {
	return &FailureRecorder{Out: out, Scrubber: scrubber}
}

func (r *FailureRecorder) RecordFromResponse(traceID string, pr contracts.Principal, packVersion, question string, resp contracts.AskResponse) bool {
	if r == nil || r.Out == nil {
		return false
	}
	isFailure := resp.Outcome == contracts.OutcomeInsufficientEvidence ||
		resp.Outcome == contracts.OutcomeSourceConflict ||
		resp.Outcome == contracts.OutcomeSystemFailure ||
		!resp.Verdict.Pass ||
		len(resp.Verdict.Violations) > 0
	if !isFailure {
		return false
	}

	q := strings.TrimSpace(question)
	if r.Scrubber != nil && q != "" {
		if scrubbed, changed := r.Scrubber(q); changed {
			q = scrubbed
		}
	}
	var viols []string
	for _, v := range resp.Verdict.Violations {
		if code := strings.TrimSpace(v.Code); code != "" {
			viols = append(viols, code)
		}
	}
	now := time.Now().UTC()
	if r.Now != nil {
		now = r.Now().UTC()
	}
	rec := FailureRecord{
		Timestamp:   now.Format(time.RFC3339),
		TraceID:     strings.TrimSpace(traceID),
		TenantID:    pr.TenantID,
		WorkspaceID: pr.WorkspaceID,
		PackVersion: strings.TrimSpace(packVersion),
		Route:       resp.Route,
		Outcome:     resp.Outcome,
		Question:    q,
		Violations:  viols,
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	_, err = r.Out.Write(append(line, '\n'))
	return err == nil
}
