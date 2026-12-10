package commands

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func New(d Deps) (*Pipeline, error) {
	var missing []string
	add := func(bad bool, name string) {
		if bad {
			missing = append(missing, name)
		}
	}
	add(d.Tenant == "", "Tenant")
	add(d.Location == nil, "Location")
	add(d.Tool.Capability == "", "Tool.Capability")
	add(len(d.Tool.Metrics) == 0, "Tool.Metrics")
	add(d.Catalog == nil, "Catalog")
	add(d.Facts == nil, "Facts")
	add(d.Directory == nil, "Directory")
	add(d.Store == nil, "Store")
	if len(missing) > 0 {
		return nil, fmt.Errorf("commands.New: thiếu %s", strings.Join(missing, ", "))
	}
	if d.Tool.MinAbsDiff == "" {
		d.Tool.MinAbsDiff = "0"
	}
	if msg := minAbsDiffProblem(d.Tool.MinAbsDiff); msg != "" {
		return nil, fmt.Errorf("commands.New: Tool.MinAbsDiff %s", msg)
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.NewID == nil {
		d.NewID = uuid.NewString
	}
	return &Pipeline{d: d}, nil
}

func (p *Pipeline) Run(ctx context.Context, pr contracts.Principal, req Request) (out Outcome) {
	var r *run
	defer func() {
		if rec := recover(); rec != nil {
			out = p.recovered(r, pr, req, rec)
		}
	}()
	if p.d.Tool.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.d.Tool.Timeout)
		defer cancel()
	}
	r = p.newRun(pr, req)
	ctx = r.exec(ctx)
	r.conclude(ctx)
	return r.outcome()
}

func (p *Pipeline) recovered(r *run, pr contracts.Principal, req Request, rec any) Outcome {
	if r == nil {
		r = &run{p: p, pr: pr, req: req, traceID: uuid.NewString(), question: question(req), stop: -1}
	}
	r.panicked(rec)
	return r.outcome()
}

func (r *run) panicked(rec any) {
	err := fmt.Errorf("panic: %v", rec)
	if e, ok := rec.(error); ok {
		err = fmt.Errorf("panic: %w", e)
	}
	res, noRead := internalResult(StatusFailed), "lỗi mã (panic) trước khi ghi"
	if r.unit != nil || r.replay != nil {
		res, noRead = internalResult(StatusUnknown), "lỗi mã (panic) sau khi ghi hoặc phát lại, chưa xác nhận được"
	}
	st := r.at
	r.setStep(st, Step{Status: StepError, Fault: res.Fault, Error: err.Error(), Decision: "lỗi mã", Reason: "panic không lường trước"})
	r.res, r.noRead = res, noRead
	r.cause = fmt.Errorf("%w\n%s", err, debug.Stack())
	if st != stVerify {
		r.stop = st
		r.setStep(stVerify, Step{Status: StepOK, Output: []string{"không đọc lại: " + noRead}, Decision: "trả kết quả", Reason: "không đọc lại: " + noRead})
	}
}

func (p *Pipeline) Malformed(fields ...string) Outcome {
	r := p.newRun(contracts.Principal{}, Request{})
	r.question = ""
	var known []string
	for _, f := range fields {
		if slices.Contains(requestFields, f) {
			known = append(known, f)
		}
	}
	r.stopStep(stAccept, StepDeviant, resultFor(ReasonInvalidRequest).withFields(fields), Step{
		Output:   []string{"invalid_fields=" + strings.Join(known, ","), "unknown_fields=" + strconv.Itoa(len(fields)-len(known))},
		Decision: "từ chối", Reason: "thân yêu cầu không giải mã được hoặc có trường lạ",
	})
	r.noRead = "lượt dừng ở C0"
	r.conclude(context.Background())
	return r.outcome()
}

type run struct {
	p        *Pipeline
	pr       contracts.Principal
	req      Request
	caller   Caller
	traceID  string
	fp       string
	today    string
	question string

	steps [numStages]Step
	done  [numStages]bool
	stop  int

	res    Result
	cause  error
	noRead string

	ent       entityresolution.Entity
	entFound  bool
	draft     *TicketRecord
	evidence  []string
	unit      *WriteUnit
	committed bool
	replay    *LedgerRecord
	audit     *Audit
	at        int
}

func (p *Pipeline) newRun(pr contracts.Principal, req Request) *run {
	return &run{
		p: p, pr: pr, req: req,
		caller:   Caller{ID: pr.ID, Roles: slices.Clone(pr.Roles), EntityScope: pr.Attributes["entity_scope"]},
		traceID:  p.d.NewID(),
		fp:       fingerprint(req),
		today:    p.d.Now().In(p.d.Location).Format(time.DateOnly),
		question: question(req),
		stop:     -1,
	}
}

func (r *run) exec(ctx context.Context) context.Context {
	if !r.enter(stAccept).accept() || !r.enter(stTenant).tenant() {
		return ctx
	}
	ctx = contracts.WithTenant(ctx, r.pr.TenantID)
	r.setStep(stUnderstand, Step{Status: StepSkipped, Reason: "Phase 1 không dùng C2: đầu vào đã có cấu trúc, không cần hiểu lệnh"})
	if r.enter(stParams).params() && r.enter(stPermission).permission(ctx) && r.enter(stLedger).ledger(ctx) && r.enter(stRules).rules(ctx) {
		r.enter(stWrite).write(ctx)
	}
	return ctx
}

func (r *run) enter(st int) *run {
	r.at = st
	return r
}

func (r *run) accept() bool {
	in := []string{
		"command_id=" + echo(r.req.CommandID), "subject_key=" + echo(r.req.SubjectKey),
		"metric=" + echo(r.req.Metric), "day=" + echo(r.req.Day),
	}
	if bad := shapeProblems(r.req); len(bad) > 0 {
		r.stopStep(stAccept, StepDeviant, resultFor(ReasonInvalidRequest).withFields(bad), Step{
			Input: in, Output: []string{"invalid_fields=" + strings.Join(bad, ",")},
			Decision: "từ chối", Reason: "trường thiếu, sai dạng, quá dài, có ký tự NUL hoặc chuỗi UTF-8 hỏng",
		})
		r.noRead = "lượt dừng ở C0"
		return false
	}
	r.req.CommandID = strings.ToLower(r.req.CommandID)
	r.setStep(stAccept, Step{Status: StepOK, Input: in, Output: []string{"accepted"},
		Decision: "chấp nhận", Reason: "đủ bốn trường, command_id đúng dạng UUID, không có ký tự NUL"})
	return true
}

const maxSubjectKeyBytes = 128

var requestFields = []string{"command_id", "subject_key", "metric", "day"}

func shapeProblems(req Request) []string {
	var bad []string
	if !validUUID(req.CommandID) {
		bad = append(bad, "command_id")
	}
	for _, f := range []struct{ name, value string }{{"subject_key", req.SubjectKey}, {"metric", req.Metric}, {"day", req.Day}} {
		if f.value == "" || strings.ContainsRune(f.value, 0) || !utf8.ValidString(f.value) ||
			(f.name == "subject_key" && len(f.value) > maxSubjectKeyBytes) {
			bad = append(bad, f.name)
		}
	}
	return bad
}

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return false
			}
		case !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'):
			return false
		}
	}
	return true
}

func (r *run) tenant() bool {
	in := []string{
		"principal id=" + clean(r.pr.ID) + " kind=" + string(r.pr.Kind) + " roles=" + clean(strings.Join(r.pr.Roles, ",")) +
			" entity_scope=" + clean(r.caller.EntityScope),
	}
	if r.pr.ID == "" || string(r.pr.TenantID) != r.p.d.Tenant {
		r.stopStep(stTenant, StepDeviant, resultFor(ReasonPermissionDenied), Step{
			Input: in, Output: []string{"tenant của người gọi không khớp runtime"},
			Decision: "từ chối", Reason: "tenant lấy từ Principal và phải khớp tenant của runtime",
		})
		r.noRead = "lượt dừng ở C1"
		return false
	}
	r.setStep(stTenant, Step{Status: StepOK, Input: in, Output: []string{"tenant=" + r.p.d.Tenant},
		Decision: "cho qua", Reason: "tenant lấy từ Principal, khớp tenant của runtime"})
	return true
}

func (r *run) params() bool {

	in := []string{"metric=" + echo(r.req.Metric), "day=" + echo(r.req.Day), "today=" + r.today, "metrics_allowed=" + strings.Join(r.p.d.Tool.Metrics, ",")}
	var bad []string
	if !slices.Contains(r.p.d.Tool.Metrics, r.req.Metric) {
		bad = append(bad, "metric")
	}
	if !pastDay(r.req.Day, r.today) {
		bad = append(bad, "day")
	}
	if len(bad) > 0 {
		r.stopStep(stParams, StepDeviant, resultFor(ReasonInvalidRequest).withFields(bad), Step{
			Input: in, Output: []string{"invalid_fields=" + strings.Join(bad, ",")},
			Decision: "từ chối", Reason: "chỉ số ngoài danh sách của tool, hoặc ngày sai dạng hay không phải ngày đã qua",
		})
		r.noRead = "lượt dừng ở C3"
		return false
	}
	r.setStep(stParams, Step{Status: StepOK, Input: in, Output: []string{"valid"},
		Decision: "hợp lệ", Reason: "chỉ số thuộc danh sách của tool, ngày là ngày đã qua"})
	return true
}

func pastDay(day, today string) bool {
	t, err := time.Parse(time.DateOnly, day)
	return err == nil && t.Year() >= 1 && t.Format(time.DateOnly) == day && day < today
}

func (r *run) permission(ctx context.Context) bool {
	d := r.p.d
	in := []string{
		"cần: " + d.Tool.Capability + ", " + CapMetricsRead + " (hai vế), phạm vi thực thể của người gọi",
		"subject_key=" + r.req.SubjectKey,
	}
	deny := func(real string) bool {
		r.refuse(stPermission, resultFor(ReasonPermissionDenied), Step{
			Input: in, Output: []string{"denied"},
			Decision: "từ chối", Reason: "không có quyền thực hiện yêu cầu này",
		}, real)
		return false
	}
	if !d.Policy.Allows(r.pr, d.Tool.Capability) {
		return deny("thiếu capability " + d.Tool.Capability)
	}

	holders := d.Policy.Holding(d.Policy.Holding(r.pr, d.Tool.Capability), CapMetricsRead)
	if len(holders.Roles) == 0 {
		return deny("thiếu capability " + CapMetricsRead + " trên cùng vai có " + d.Tool.Capability)
	}

	ents, err := d.Directory.Entities(ctx)
	if err != nil {
		r.infra(stPermission, err, in, "không đọc được danh mục thực thể nên không kết luận được quyền")
		return false
	}
	i := slices.IndexFunc(ents, func(e entityresolution.Entity) bool { return e.Key == r.req.SubjectKey })
	if i < 0 {
		return deny("khoá thực thể không có trong danh mục")
	}
	lineage, err := entityresolution.Lineage(ctx, entityresolution.MemoryDirectory(ents), ents[i].ID)
	if err != nil {
		r.infra(stPermission, err, in, "không đọc được danh mục thực thể nên không kết luận được quyền")
		return false
	}
	if !d.Policy.InScope(holders, lineage) {
		return deny("thực thể ngoài phạm vi của người gọi")
	}
	r.ent, r.entFound = ents[i], true
	r.setStep(stPermission, Step{Status: StepOK, Input: in,
		Output:   []string{"allowed", "entity=" + r.ent.Key + " type=" + r.ent.Type},
		Decision: "cho phép", Reason: "đủ capability và thực thể nằm trong phạm vi"})
	return true
}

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
