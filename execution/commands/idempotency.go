package commands

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"slices"
	"strings"
	"time"
)

func (r *run) ledger(ctx context.Context) bool { return r.consultLedger(ctx, false) }

func (r *run) consultLedger(ctx context.Context, late bool) bool {
	in := []string{"caller=" + r.caller.ID, "command_id=" + r.req.CommandID, "fingerprint=" + r.fp}
	led, found, err := r.p.d.Store.FindLedger(ctx, r.caller.ID, r.req.CommandID)
	switch {
	case err != nil:
		r.infra(stLedger, err, in, "không đọc được sổ lệnh")
		return false
	case !found:
		if !late {
			r.setStep(stLedger, Step{Status: StepOK, Input: in, Output: []string{"new"},
				Decision: "mới", Reason: "chưa có trong sổ lệnh"})
		}
		return true
	case led.Fingerprint != r.fp:
		r.refuse(stLedger, resultFor(ReasonIdempotencyKeyReused), Step{
			Input: in, Output: []string{"key_reused"}, Decision: "từ chối", Reason: "cùng command_id, khác nội dung",
		}, "cùng (người gọi, command_id) nhưng khác fingerprint")
		return false
	}
	r.replay = &led
	reason := "cùng command_id, cùng nội dung: không tính lại, không ghi"
	if late {
		reason += " (thấy ở lần tra lại của R5: lượt gửi trước cùng khoá đã ghi xong sau lần tra đầu)"
	}
	r.setStep(stLedger, Step{Status: StepOK, Input: in, Output: []string{"replay ticket=" + led.TicketID},
		Decision: "phát lại", Reason: reason})
	r.stop = stLedger
	return false
}

func fingerprint(req Request) string {
	sum := sha256.Sum256([]byte(req.SubjectKey + "\x00" + req.Metric + "\x00" + req.Day))
	return hex.EncodeToString(sum[:])
}

func (r *run) rules(ctx context.Context) bool {
	d := r.p.d
	in := []string{"subject_key=" + r.ent.Key, "metric=" + r.req.Metric, "day=" + r.req.Day}
	internal := func(err error, why string) bool {
		r.fail(stRules, internalResult(StatusFailed), err, Step{Input: in, Decision: "lỗi mã", Reason: why}, "chưa mở giao dịch ghi")
		return false
	}
	def, ok := d.Catalog.Derived(r.req.Metric)
	if !ok {
		return internal(fmt.Errorf("chỉ số %q không phải chỉ số dẫn xuất đã khai", r.req.Metric), "chỉ số không có trong danh mục dẫn xuất")
	}
	for _, side := range []string{def.Left, def.Right} {
		m, ok := d.Catalog.Metric(side)
		if !ok {
			return internal(fmt.Errorf("vế %q của %q chưa khai", side, def.ID), "vế của chỉ số dẫn xuất không có trong danh mục")
		}
		if !slices.Contains(m.EntityTypes, r.ent.Type) {
			r.refuse(stRules, resultFor(ReasonInvalidRequest).withFields([]string{"subject_key"}), Step{
				Input: in, Output: []string{"entity_type=" + r.ent.Type},
				Decision: "từ chối", Reason: "loại thực thể không hợp lệ cho chỉ số",
			}, fmt.Sprintf("loại thực thể %s không nằm trong entity_types của %s", r.ent.Type, side))
			return false
		}
	}
	day, err := time.ParseInLocation(time.DateOnly, r.req.Day, d.Location)
	if err != nil {
		return internal(err, "ngày đã qua C3 mà không đọc được")
	}
	res, err := d.Catalog.Derive(ctx, d.Facts, r.req.Metric, []string{r.ent.ID}, day, day)
	if err != nil {
		if strings.HasPrefix(contracts.FaultOf(err), "infra:") {
			r.infra(stRules, err, in, "không đọc được số liệu")
			return false
		}
		return internal(err, "số liệu hỏng hoặc chỉ số khai sai, không tính được chênh lệch")
	}
	switch {
	case res.NeedsReview:
		var rejected []string
		for _, c := range res.Conflicts {
			if c.NeedsReview {
				rejected = append(rejected, c.Reason)
			}
		}
		r.refuse(stRules, resultFor(ReasonHumanReviewRequired), Step{
			Input: in, Output: []string{"không chọn số nào"}, Rejected: rejected,
			Decision: "từ chối", Reason: "hai nguồn ngang thẩm quyền lệch quá dung sai ở một vế",
		}, "xung đột ngang thẩm quyền: "+strings.Join(rejected, "; "))
		return false
	case res.Total == nil:
		r.refuse(stRules, resultFor(ReasonInsufficientEvidence), Step{
			Input: in, Output: []string{"thiếu ít nhất một vế"}, Decision: "từ chối", Reason: "không có đủ số liệu có thẩm quyền cho hai vế",
		}, "thiếu số liệu có thẩm quyền ở ít nhất một vế")
		return false
	}

	diff := res.Total.Number
	cmp, err := decimal.Cmp(strings.TrimPrefix(diff, "-"), d.Tool.MinAbsDiff)
	if err != nil {
		return internal(err, "so sánh với ngưỡng không được")
	}
	if cmp <= 0 {
		r.refuse(stRules, resultFor(ReasonNoDiscrepancy), Step{
			Input: in, Output: []string{"diff=" + diff, "min_abs_diff=" + d.Tool.MinAbsDiff},
			Decision: "từ chối", Reason: "|chênh lệch| không vượt ngưỡng",
		}, "|chênh lệch| = "+strings.TrimPrefix(diff, "-")+" không vượt ngưỡng "+d.Tool.MinAbsDiff)
		return false
	}
	ref, found, err := d.Store.FindOpenTicket(ctx, r.ent.Key, r.req.Metric, r.req.Day)
	if err != nil {
		r.infra(stRules, err, in, "không tìm được phiếu đang mở")
		return false
	}
	if found {

		if !r.consultLedger(ctx, true) {
			if r.replay != nil {
				r.setStep(stRules, Step{Status: StepOK, Input: in,
					Output:   []string{"diff=" + diff, fmt.Sprintf("approx=%t", res.Approx), "open_ticket=" + ref.ID},
					Decision: "phát lại",
					Reason: "Derive đã chạy, chênh lệch vượt ngưỡng; R5 thấy phiếu OPEN của chính khoá lệnh này (lượt gửi trước cùng khoá ghi xong " +
						"sau C4b) nên phát lại, không ghi"})
			}
			return false
		}
		r.refuse(stRules, duplicateResult(ref), Step{
			Input: in, Output: []string{"open_ticket=" + ref.ID}, Decision: "từ chối", Reason: "đã có phiếu OPEN cùng khoá nghiệp vụ",
		}, "đã có phiếu OPEN "+ref.ID)
		return false
	}
	left, okL := calcValue(res.Evidence, def.Left)
	right, okR := calcValue(res.Evidence, def.Right)
	if !okL || !okR {
		return internal(fmt.Errorf("kết quả Derive thiếu bằng chứng phép tính của hai vế"), "không đọc được giá trị hai vế")
	}
	snap := snapshot(res.Evidence)
	for _, e := range snap {
		r.evidence = append(r.evidence, e.ID)
	}
	r.draft = &TicketRecord{
		Status: TicketOpen, EntityID: r.ent.ID, SubjectKey: r.ent.Key, Metric: r.req.Metric, Day: r.req.Day,
		Left:  Operand{Metric: def.Left, Value: left.Number, Unit: left.Unit},
		Right: Operand{Metric: def.Right, Value: right.Number, Unit: right.Unit},
		Diff:  diff, Approx: res.Approx, Formula: calcFormula(res.Evidence, def.ID), Evidence: snap,
		CreatedBy: r.caller.ID, PackVersion: d.PackVersion, CodeVersion: d.CodeVersion, CommandID: r.req.CommandID,
	}
	r.setStep(stRules, Step{Status: StepOK, Input: in,
		Output: []string{
			fmt.Sprintf("left %s=%s %s", def.Left, left.Number, left.Unit), fmt.Sprintf("right %s=%s %s", def.Right, right.Number, right.Unit),
			"diff=" + diff, fmt.Sprintf("approx=%t", res.Approx),
		},
		Evidence: r.evidence, Decision: "đủ điều kiện tạo phiếu",
		Reason: "hai vế có số liệu có thẩm quyền, chênh lệch vượt ngưỡng, chưa có phiếu mở cùng khoá nghiệp vụ"})
	return true
}

func duplicateResult(ref TicketRef) Result {
	res := resultFor(ReasonDuplicateOpenTicket)
	status := ref.Status
	if status == "" {
		status = TicketOpen
	}
	res.Ticket = &Ticket{ID: ref.ID, Status: status}
	return res
}

func calcValue(ev []contracts.Evidence, metric string) (contracts.Value, bool) {
	for _, e := range ev {
		if e.ID == "calc:"+metric && len(e.Values) == 1 {
			return e.Values[0], true
		}
	}
	return contracts.Value{}, false
}

func calcFormula(ev []contracts.Evidence, metric string) string {
	for _, e := range ev {
		if e.ID == "calc:"+metric {
			return e.Formula
		}
	}
	return ""
}

func snapshot(ev []contracts.Evidence) []EvidenceSnap {
	out := make([]EvidenceSnap, 0, len(ev))
	for _, e := range ev {
		s := EvidenceSnap{ID: e.ID, Kind: string(e.Kind), SourceType: e.Source.SourceType, SourceRef: e.Source.Name, Day: e.Period, Authority: e.Authority}
		if len(e.Values) > 0 {
			s.Value, s.Unit = e.Values[0].Number, e.Values[0].Unit
		}
		out = append(out, s)
	}
	return out
}
