package commands

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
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
