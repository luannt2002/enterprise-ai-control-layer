package commands

import (
	"context"
	"errors"
	"slices"
	"strings"
)

func (r *run) write(ctx context.Context) {
	rec := *r.draft
	rec.ID = r.p.d.NewID()
	u := WriteUnit{
		Ticket: rec,
		Ledger: LedgerRecord{Caller: r.caller.ID, CommandID: r.req.CommandID, Fingerprint: r.fp, TicketID: rec.ID},
		Audit:  r.auditRow(AuditExecuted, "", "", rec.ID),
	}
	r.unit = &u
	in := []string{"ticket=" + rec.ID, "command_id=" + r.req.CommandID}
	err := r.p.d.Store.WriteTicket(ctx, u)
	switch {
	case err == nil:
		r.committed = true
		r.setStep(stWrite, Step{Status: StepOK, Input: in, Output: []string{"commit"},
			Decision: "ghi phiếu", Reason: "một giao dịch: phiếu, sổ lệnh, audit EXECUTED"})
	case errors.Is(err, ErrCommitUnknown):

		r.fail(stWrite, resultFor(ReasonCommitUnknown), err, Step{
			Input: in, Output: []string{"commit_unknown"}, Decision: "không biết", Reason: "lỗi hoặc hết hạn từ lúc gửi COMMIT",
		}, "commit chưa xác nhận")
	case errors.Is(err, ErrUniqueViolation):
		r.reclassify(ctx, err, in)
	case errors.Is(err, ErrBeforeCommit):
		r.fail(stWrite, resultFor(ReasonStoreUnavailable), err, Step{
			Input: in, Output: []string{"rollback"}, Decision: "không ghi", Reason: "lỗi trước khi gửi COMMIT, chắc chắn chưa ghi",
		}, "đã xác nhận chưa ghi (lỗi trước COMMIT)")
	default:
		r.fail(stWrite, internalResult(StatusUnknown), err, Step{
			Input: in, Decision: "không biết", Reason: "lỗi của đơn vị ghi không thuộc loại nào đã biết",
		}, "không xác nhận được rollback")
	}
}

func (r *run) reclassify(ctx context.Context, cause error, in []string) {
	d := r.p.d
	readFailed := func(err error) {
		r.fail(stWrite, resultFor(ReasonStoreUnavailable), err, Step{
			Input: in, Decision: "lỗi hạ tầng", Reason: "vi phạm khoá duy nhất rồi không đọc lại để phân loại được",
		}, "đã xác nhận chưa ghi (giao dịch đã huỷ)")
	}
	led, found, err := d.Store.FindLedger(ctx, r.caller.ID, r.req.CommandID)
	if err != nil {
		readFailed(err)
		return
	}
	if found {
		if led.Fingerprint != r.fp {
			r.refuse(stWrite, resultFor(ReasonIdempotencyKeyReused), Step{
				Input: in, Output: []string{"phân loại lại: cùng khoá, khác nội dung"}, Decision: "từ chối",
				Reason: "vi phạm khoá duy nhất của sổ lệnh, đọc lại thấy cùng command_id khác nội dung",
			}, "vi phạm khoá duy nhất rồi phân loại lại: cùng (người gọi, command_id), khác fingerprint")
			return
		}

		r.replay = &led
		r.setStep(stWrite, Step{Status: StepOK, Input: in, Output: []string{"phân loại lại: phát lại ticket=" + led.TicketID},
			Decision: "phát lại", Reason: "phát lại sau vi phạm khoá duy nhất: đọc lại thấy cùng command_id cùng nội dung"})
		r.stop = stWrite
		return
	}
	ref, found, err := d.Store.FindOpenTicket(ctx, r.ent.Key, r.req.Metric, r.req.Day)
	if err != nil {
		readFailed(err)
		return
	}
	if found {
		r.refuse(stWrite, duplicateResult(ref), Step{
			Input: in, Output: []string{"phân loại lại: open_ticket=" + ref.ID}, Decision: "từ chối",
			Reason: "vi phạm chỉ mục duy nhất của phiếu mở, đọc lại thấy phiếu OPEN cùng khoá nghiệp vụ",
		}, "vi phạm khoá duy nhất rồi phân loại lại: đã có phiếu OPEN "+ref.ID)
		return
	}
	r.fail(stWrite, internalResult(StatusFailed), cause, Step{
		Input: in, Decision: "lỗi mã", Reason: "vi phạm khoá duy nhất nhưng đọc lại không thấy sổ lệnh hay phiếu mở nào",
	}, "đã xác nhận chưa ghi (giao dịch đã huỷ)")
}

func (r *run) conclude(ctx context.Context) {
	r.at = stVerify
	switch {
	case r.committed:
		r.verify(ctx, r.unit.Ticket.ID, false)
	case r.replay != nil:
		r.verify(ctx, r.replay.TicketID, true)
	default:
		out := []string{"không đọc lại: " + r.noRead}
		if r.audit != nil {
			out = append(out, r.writeAudit(ctx, *r.audit))
		}
		r.setStep(stVerify, Step{Status: StepOK, Output: out, Decision: "trả kết quả", Reason: "không đọc lại: " + r.noRead})
	}
}

func (r *run) verify(ctx context.Context, ticketID string, replayed bool) {
	in := []string{"ticket=" + ticketID, "command_id=" + r.req.CommandID}
	st, err := r.p.d.Store.ReadBack(ctx, r.caller.ID, r.req.CommandID, ticketID)
	if err != nil {
		r.cause, r.res = err, resultFor(ReasonReadbackUnavailable)
		r.setStep(stVerify, Step{Status: StepError, Fault: faultLabel(err, r.res.Fault), Error: err.Error(), Input: in,
			Decision: "chưa xác nhận", Reason: "đọc lại lỗi hoặc hết hạn"})
		return
	}
	var bad []string
	if replayed {
		bad = verifyReplay(st, *r.replay, r.req, r.caller.ID)
	} else {
		bad = verifyFresh(st, *r.unit)
	}
	if len(bad) > 0 {
		r.res = resultFor(ReasonVerifyMismatch)
		note := r.writeAudit(ctx, r.auditRow(AuditVerifyFailed, ReasonVerifyMismatch, "đọc lại không khớp: "+strings.Join(bad, ", "), ticketID))
		r.setStep(stVerify, Step{Status: StepError, Fault: r.res.Fault, Input: in, Output: []string{"mismatch=" + strings.Join(bad, ", "), note},
			Decision: "không xác nhận", Reason: "đọc lại không thấy hoặc lệch trường: cần người xem audit"})
		return
	}
	rec := st.Tickets[0]
	r.res = doneResult(rec, replayed)

	r.evidence = make([]string, 0, len(rec.Evidence))
	for _, e := range rec.Evidence {
		r.evidence = append(r.evidence, e.ID)
	}
	out := []string{"verified ticket=" + rec.ID}
	if replayed {
		out = append(out, r.writeAudit(ctx, r.auditRow(AuditReplayed, "", "phát lại: cùng khoá, cùng nội dung", rec.ID)))
	} else {
		out = append(out, "audit=EXECUTED nằm trong đơn vị ghi phiếu")
	}
	r.setStep(stVerify, Step{Status: StepOK, Input: in, Output: out, Evidence: slices.Clone(r.evidence),
		Decision: string(StatusDone), Reason: "đọc lại thấy đúng phiếu"})
}
