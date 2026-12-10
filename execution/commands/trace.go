package commands

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func NewRecord(req Request, out Outcome, pr contracts.Principal, now time.Time, v traces.Versions, totalMs int64) traces.Record {
	res := out.Result
	d := traces.Decision{
		TraceID: res.TraceID, Tenant: string(pr.TenantID), Principal: pr.ID, Kind: string(pr.Kind), Roles: slices.Clone(pr.Roles),
		Attributes: maps.Clone(pr.Attributes), Now: now, PackVersion: v.Pack, CodeVersion: v.Code, DataVersion: v.Data,
		Question: out.Question, Normalized: []string{}, Entities: []string{}, Slots: []string{}, Evidence: slices.Clone(out.Evidence),
		Intent: CommandOpenDiscrepancyTicket, Route: string(contracts.RouteTool), Outcome: outcomeText(res), Answer: answerText(res),
	}
	if d.Evidence == nil {
		d.Evidence = []string{}
	}
	if out.Question != "" {
		d.Slots = []string{"metric=" + echo(req.Metric), "day=" + echo(req.Day)}
	}
	if out.Entity != "" {
		d.Entities = []string{out.Entity}
	}
	rec := traces.Record{Decision: d, Steps: make([]traces.Step, 0, len(out.Steps)), Spans: []traces.Span{}, TotalMs: totalMs, UnaccountedMs: totalMs}
	for i, s := range out.Steps {
		ts := traces.Step{
			TraceID: res.TraceID, Seq: i, Stage: s.Code, Name: s.Name, Status: s.Status, Input: s.Input, Output: s.Output, Decision: s.Decision,
			Reason: s.Reason, Rejected: s.Rejected, PackVersion: v.Pack, CodeVersion: v.Code, DataVersion: v.Data, Fault: s.Fault,
			Error: traces.Sanitize(s.Error),
		}
		if ts.Decision == "" && s.Status == StepSkipped {
			ts.Decision = "không chạy ở lượt này"
		}
		for _, id := range s.Evidence {
			ts.Evidence = append(ts.Evidence, traces.EvidenceRef{ID: id})
		}
		rec.Steps = append(rec.Steps, ts)
		if rec.Fault == "" && s.Status == StepError {
			rec.Fault, rec.Error = ts.Fault, ts.Error
		}
	}
	return rec
}

func outcomeText(r Result) string {
	if r.Status == StatusDone {
		return string(StatusDone)
	}
	return string(r.ReasonCode)
}

func answerText(r Result) string {
	ticket := ""
	if r.Ticket != nil {
		ticket = r.Ticket.ID
	}
	return fmt.Sprintf("status=%s reason_code=%s replayed=%t ticket=%s", r.Status, r.ReasonCode, r.Replayed, ticket)
}
