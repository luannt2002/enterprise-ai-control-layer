package pipeline

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"slices"
	"strings"
	"time"
)

type draftLedger struct{ drafts []ledgerDraft }

type ledgerDraft struct {
	prefix   string
	how      string
	line     int
	text     string
	rejected bool
}

type ledgerKey struct{}

func withLedger(ctx context.Context) (context.Context, *draftLedger) {
	l := &draftLedger{}
	return context.WithValue(ctx, ledgerKey{}, l), l
}

func ledgerOf(ctx context.Context) *draftLedger {
	l, _ := ctx.Value(ledgerKey{}).(*draftLedger)
	return l
}

func (l *draftLedger) add(prefix, text string) { l.addDraft(prefix, "", text, -1) }

func (l *draftLedger) addDraft(prefix, how, text string, line int) {
	if l != nil {
		l.drafts = append(l.drafts, ledgerDraft{prefix: prefix, how: how, line: line, text: text})
	}
}

func rejectedDraftLine(prefix, how string, runes int, hash string) string {
	return fmt.Sprintf("%sbản nháp %s: %d ký tự · băm %s · %s", prefix, how, runes, hash, draftWithheld)
}

const draftWithheld = "chữ không in: S9 đã loại bản nháp này"

func (l *draftLedger) settle(why *traces.Why, red scopeRedactor) {
	if l == nil {
		return
	}
	for _, d := range l.drafts {
		if d.how == "" || d.line < 0 || d.line >= len(why.Generate.Reasons) {
			continue
		}
		runes, hash := textDigest(d.text)
		if d.rejected {
			why.Generate.Reasons[d.line] = rejectedDraftLine(d.prefix, d.how, runes, hash)
			continue
		}
		head := cutHead(red.line(strings.TrimSpace(traces.Sanitize(d.text))))
		why.Generate.Reasons[d.line] = draftLine(d.prefix, d.how, runes, hash, head)
	}
}

func (l *draftLedger) reject(prefix, text string) {
	if l == nil {
		return
	}
	for i := len(l.drafts) - 1; i >= 0; i-- {
		if d := &l.drafts[i]; !d.rejected && d.prefix == prefix && d.text == text {
			d.rejected = true
			return
		}
	}
}

func (a *Ask) noteRejected(ctx context.Context, why *traces.Why, prefix, text string) {
	if a.noWhy {
		return
	}
	n := &why.Validate
	runes, hash := textDigest(text)
	n.Reject("%s%s: %d ký tự · băm %s (bản nháp ở S8; lý do loại: các vi phạm nêu ở lý do)", prefix, traces.RejectedDraft, runes, hash)
	ledgerOf(ctx).reject(prefix, text)
}

func (a *Ask) noteNumberKinds(why *traces.Why, prefix string, refs []string, kinds []validation.NumberKind) {
	if a.noWhy {
		return
	}
	for _, r := range refs {
		why.Validate.Reason("%sloại số: số hiệu %s người hỏi gõ — số tham chiếu, không phải lượng, không cần bằng chứng", prefix, contracts.Quote(r))
	}
	for _, k := range kinds {
		why.Validate.Reason("%sloại số: %s là số %s (%s) — không có trong bằng chứng; câu giao chưa gắn nhãn loại", prefix, contracts.Quote(k.Raw), k.Kind, k.Detail)
	}
}

func (a *Ask) noteDelivered(why *traces.Why, answer string, l *draftLedger) {
	if a.noWhy {
		return
	}
	n := &why.Respond
	runes, hash := textDigest(answer)
	n.Reason("câu giao: %d ký tự · băm %s", runes, hash)
	if l == nil {
		return
	}
	given := strings.TrimSpace(answer)
	for _, d := range l.drafts {
		dr, dh := textDigest(d.text)
		draft := strings.TrimSpace(d.text)
		switch {
		case d.rejected:
			n.Reason("%sbản nháp ở S8 (%d ký tự · băm %s) đã bị S9 loại nên không vào câu giao; câu giao là mẫu thay thế của tenant", d.prefix, dr, dh)
		case given == draft:
			n.Reason("%scâu giao trùng bản nháp ở S8 (băm %s): không bước nào sau S8 đổi chữ", d.prefix, dh)
		case strings.Contains(given, draft):
			n.Reason("%scâu giao chứa nguyên văn bản nháp ở S8 (%d ký tự · băm %s), phần còn lại do mẫu câu của tenant dựng", d.prefix, dr, dh)
		default:
			n.Reason("%scâu giao "+traces.DeliveredMismatch+" ở S8 (%d ký tự · băm %s) dù S9 không loại nó", d.prefix, dr, dh)
		}
	}
}

func (a *Ask) quantityTrigger(in contracts.NormalizedInput, now time.Time) (marker string, dims []string) {
	if marker = a.quantityMarker(in.Raw); marker == "" {
		return "", nil
	}
	fact := a.factDimensions()
	for d := range validation.Dimensions(a.RT.Normalizer, in.Raw, now) {
		if fact[d] {
			dims = append(dims, d)
		}
	}
	slices.Sort(dims)
	return marker, dims
}

func (a *Ask) noteQuantityExit(why *traces.Why, in contracts.NormalizedInput, now time.Time) {
	if a.noWhy {
		return
	}
	n := &why.Generate
	marker, dims := a.quantityTrigger(in, now)
	n.Reason("thoát sớm TRƯỚC truy xuất, model chưa được gọi: câu đòi lượng nghiệp vụ (cụm hỏi lượng %s của pack, chiều đo %s) mà route RAG chỉ có tài liệu — tài liệu không phải nguồn của số liệu (P4), nên báo thiếu bằng chứng", contracts.Quote(marker), strings.Join(dims, ", "))
}

func (a *Ask) noteNoEvidence(why *traces.Why, prefix string) {
	if a.noWhy {
		return
	}
	n := &why.Generate
	n.Reason("%sthoát sớm SAU truy xuất, model chưa được gọi: truy xuất trả 0 đoạn người hỏi được đọc", prefix)
}

func (a *Ask) noteHybridSkipped(why *traces.Why, outcome contracts.Outcome) {
	if a.noWhy {
		return
	}
	n := &why.Generate
	n.Reason("tri thức: không truy xuất, model chưa được gọi: phần số liệu không ra câu trả lời (outcome %s) nên không nối tài liệu vào", outcome)
}

func (a *Ask) noteExit(ctx context.Context, why *traces.Why, hybrid bool, part, name string, outcome contracts.Outcome, resp *contracts.AskResponse, rejected bool) {
	if a.noWhy || rejected {
		return
	}
	n := &why.Generate
	if hybrid {
		n.Reason("tri thức: phần quy trình bỏ, kết cục giữ nguyên %s: mẫu câu hybrid_no_knowledge nối vào cuối câu số liệu", resp.Outcome)
		a.noteTemplateDraft(ctx, why, "tri thức: ", "hybrid_no_knowledge", a.fragment("hybrid_no_knowledge", nil))
		return
	}
	n.Reason("%skết cục nhánh đã chọn: %s (mẫu câu %s)", part, outcome, name)
	a.noteTemplateDraft(ctx, why, part, name, resp.Answer)
}
