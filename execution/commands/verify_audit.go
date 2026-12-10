package commands

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

func doneResult(rec TicketRecord, replayed bool) Result {
	left, right, approx := rec.Left, rec.Right, rec.Approx
	return Result{
		Status: StatusDone, Retry: RetryNone, Replayed: replayed,
		Ticket: &Ticket{ID: rec.ID, Status: rec.Status, SubjectKey: rec.SubjectKey, Metric: rec.Metric, Day: rec.Day,
			Left: &left, Right: &right, Diff: rec.Diff, Approx: &approx},
	}
}

func verifyFresh(st Stored, u WriteUnit) []string {
	var bad []string
	if len(st.Tickets) != 1 {
		bad = append(bad, fmt.Sprintf("phiếu: có %d dòng", len(st.Tickets)))
	} else {
		bad = append(bad, diffTicket(u.Ticket, st.Tickets[0])...)
	}
	if len(st.Ledger) != 1 {
		bad = append(bad, fmt.Sprintf("sổ lệnh: có %d dòng", len(st.Ledger)))
	} else if st.Ledger[0] != u.Ledger {
		bad = append(bad, "sổ lệnh: lệch trường")
	}
	if !slices.ContainsFunc(st.Executed, func(a Audit) bool { return executedMatches(a, u.Audit) }) {
		bad = append(bad, "audit EXECUTED: không thấy")
	}
	return bad
}

func verifyReplay(st Stored, led LedgerRecord, req Request, caller string) []string {
	var bad []string
	if len(st.Ledger) != 1 || st.Ledger[0] != led {
		bad = append(bad, "sổ lệnh: không còn như lúc tra")
	}
	if len(st.Tickets) != 1 {
		bad = append(bad, fmt.Sprintf("phiếu: có %d dòng", len(st.Tickets)))
	} else if t := st.Tickets[0]; t.ID != led.TicketID || t.Status != TicketOpen || t.SubjectKey != req.SubjectKey || t.Metric != req.Metric ||
		t.Day != req.Day || t.CommandID != req.CommandID || t.CreatedBy != caller {
		bad = append(bad, "phiếu: lệch so với yêu cầu đã phát lại")
	}

	want := Audit{Outcome: AuditExecuted, Caller: Caller{ID: led.Caller}, CommandID: led.CommandID, Action: CommandOpenDiscrepancyTicket,
		SubjectKey: req.SubjectKey, Metric: req.Metric, Day: req.Day, TicketID: led.TicketID, Fingerprint: led.Fingerprint}

	sameVersions := func(a Audit) bool {
		return len(st.Tickets) != 1 || a.PackVersion == st.Tickets[0].PackVersion && a.CodeVersion == st.Tickets[0].CodeVersion
	}
	if !slices.ContainsFunc(st.Executed, func(a Audit) bool { return replayedExecutedMatches(a, want) && sameVersions(a) }) {
		bad = append(bad, "audit EXECUTED: không thấy")
	}
	return bad
}

func executedMatches(a, want Audit) bool {
	return replayedExecutedMatches(a, want) && slices.Equal(a.Caller.Roles, want.Caller.Roles) &&
		a.Caller.EntityScope == want.Caller.EntityScope && a.PackVersion == want.PackVersion && a.CodeVersion == want.CodeVersion &&
		a.TraceID == want.TraceID
}

func replayedExecutedMatches(a, want Audit) bool {
	return a.Outcome == want.Outcome && a.ReasonCode == want.ReasonCode && a.Caller.ID == want.Caller.ID && a.CommandID == want.CommandID &&
		a.Action == want.Action && a.SubjectKey == want.SubjectKey && a.Metric == want.Metric && a.Day == want.Day &&
		a.TicketID == want.TicketID && a.Fingerprint == want.Fingerprint
}

func diffTicket(w, g TicketRecord) []string {
	var bad []string
	for _, c := range []struct {
		name string
		same bool
	}{
		{"id", w.ID == g.ID}, {"status", w.Status == g.Status}, {"entity_id", w.EntityID == g.EntityID},
		{"subject_key", w.SubjectKey == g.SubjectKey}, {"metric", w.Metric == g.Metric}, {"day", w.Day == g.Day},
		{"left", w.Left == g.Left}, {"right", w.Right == g.Right}, {"diff", w.Diff == g.Diff}, {"approx", w.Approx == g.Approx},
		{"formula", w.Formula == g.Formula}, {"evidence", slices.Equal(w.Evidence, g.Evidence)},
		{"created_by", w.CreatedBy == g.CreatedBy}, {"pack_version", w.PackVersion == g.PackVersion},
		{"code_version", w.CodeVersion == g.CodeVersion}, {"command_id", w.CommandID == g.CommandID},
	} {
		if !c.same {
			bad = append(bad, "phiếu."+c.name)
		}
	}
	return bad
}

func (r *run) setStep(st int, s Step) {
	s.Code, s.Name = stages[st].code, stages[st].name
	r.steps[st], r.done[st] = s, true
}

func (r *run) stopStep(st int, status string, res Result, s Step) {
	s.Status = status
	if s.Fault == "" {
		s.Fault = res.Fault
	}
	r.setStep(st, s)
	r.stop, r.res = st, res
}

func (r *run) refuse(st int, res Result, s Step, real string) {
	r.stopStep(st, StepDeviant, res, s)
	r.noRead = "lượt dừng ở " + stages[st].code
	if st >= stPermission {
		a := r.auditRow(AuditRefused, res.ReasonCode, real, "")
		r.audit = &a
	}
}

func (r *run) fail(st int, res Result, err error, s Step, noRead string) {
	s.Error = err.Error()
	s.Fault = faultLabel(err, res.Fault)
	r.cause = err
	r.stopStep(st, StepError, res, s)
	r.noRead = noRead
}

func faultLabel(err error, table string) string {
	if label := contracts.FaultOf(err); label != "" {
		return label
	}
	return table
}

func (r *run) infra(st int, err error, in []string, why string) {
	if f := contracts.FaultOf(err); f == contracts.FaultCode || f == contracts.FaultData {
		r.fail(st, internalResult(StatusFailed), err, Step{Input: in, Decision: "lỗi mã", Reason: why}, "chưa mở giao dịch ghi")
		return
	}
	r.fail(st, resultFor(ReasonStoreUnavailable), err, Step{Input: in, Decision: "lỗi hạ tầng", Reason: why}, "chưa mở giao dịch ghi")
}

func (r *run) auditRow(outcome AuditOutcome, code ReasonCode, detail string, ticketID ...string) Audit {
	a := Audit{
		Outcome: outcome, ReasonCode: code, ReasonDetail: detail, Caller: r.caller, CommandID: r.req.CommandID,
		Action: CommandOpenDiscrepancyTicket, SubjectKey: r.req.SubjectKey, Metric: r.req.Metric, Day: r.req.Day,
		Fingerprint: r.fp, PackVersion: r.p.d.PackVersion, CodeVersion: r.p.d.CodeVersion, TraceID: r.traceID,
	}
	if len(ticketID) > 0 {
		a.TicketID = ticketID[0]
	}
	return a
}

const auditTimeout = 5 * time.Second

func (r *run) writeAudit(ctx context.Context, a Audit) string {
	actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditTimeout)
	defer cancel()
	if err := r.p.d.Store.WriteAudit(actx, a); err != nil {
		if r.cause == nil {
			r.cause = err
		}
		return fmt.Sprintf("audit=%s không ghi được (%s)", a.Outcome, contracts.Infra("postgres"))
	}
	return fmt.Sprintf("audit=%s đã ghi", a.Outcome)
}

func (r *run) outcome() Outcome {

	rulesRan := r.done[stRules]
	for i := range r.steps {
		if r.done[i] {
			continue
		}
		reason := "lượt dừng ở " + stages[max(r.stop, 0)].code
		switch {
		case r.replay != nil && r.stop == stLedger && rulesRan:
			reason = "phát lại (R5 thấy phiếu của chính khoá lệnh này): không ghi"
		case r.replay != nil && r.stop == stLedger:
			reason = "phát lại ở C4b: không tính lại, không ghi"
		}
		r.setStep(i, Step{Status: StepSkipped, Reason: reason})
	}
	res := r.res
	res.TraceID = r.traceID
	out := Outcome{Result: res, Steps: r.steps[:], Question: r.question, Evidence: r.evidence, Cause: r.cause}
	if r.entFound {
		out.Entity = r.ent.Key
	}
	return out
}

func question(req Request) string {
	return CommandOpenDiscrepancyTicket + " subject_key=" + echo(req.SubjectKey) + " metric=" + echo(req.Metric) +
		" day=" + echo(req.Day) + " command_id=" + echo(req.CommandID)
}

func echo(s string) string {
	c := clean(s)
	if len(c) <= maxSubjectKeyBytes {
		return c
	}
	cut := maxSubjectKeyBytes
	for cut > 0 && !utf8.RuneStart(c[cut]) {
		cut--
	}
	return c[:cut] + fmt.Sprintf("…(%d byte)", len(s))
}

func clean(s string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", "<NUL>"), string(utf8.RuneError))
}
