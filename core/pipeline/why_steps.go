package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

func noteRetrieved(why *traces.Why, prefix string, ev []contracts.Evidence, k int) {
	n := &why.Context
	if len(ev) == 0 {
		n.Reason("%struy xuất trả 0 đoạn người hỏi được đọc (không có đoạn khớp, hoặc người hỏi không có quyền đọc đoạn nào — chặng truy xuất không phân biệt hai trường hợp)", prefix)
	} else {
		ids := make([]string, len(ev))
		for i, e := range ev {
			ids[i] = e.ID + " (" + e.Source.Name + ")"
		}
		n.Reason("%sđã truy xuất %d đoạn người hỏi được đọc (tối đa %d): %s", prefix, len(ev), k, strings.Join(ids, ", "))
	}
	n.Reason("%squyền: ACL tài liệu do chặng truy xuất kiểm, chỉ đoạn người hỏi được đọc được trả về (số đoạn bị loại vì quyền không xuất khỏi chặng truy xuất)", prefix)
}

func noteExecute(why *traces.Why, prefix string, rep contracts.RetrievalReport, ev []contracts.Evidence, k int) {
	n := &why.Execute
	if rep.Path == "" {
		n.Reason("%schỉ mục tri thức không ghi vết truy xuất", prefix)
		return
	}
	n.Reason("%sđường truy xuất: %s; xét %d bản tài liệu / %d đoạn người hỏi thấy, %d bản trong đó không làm căn cứ được ở ngày hỏi",
		prefix, rep.Path, rep.Docs, rep.Chunks, rep.NotServable)
	if rep.Restored != "" {
		n.Reason("%scâu hỏi không dấu: đường lai dùng câu đã khôi phục dấu theo cặp từ của tài liệu người hỏi thấy, đổi %s", prefix, contracts.Quote(rep.Restored))
	}
	for i, e := range ev {
		n.Reason("%s%s (%s): hạng %d, điểm %.3f", prefix, e.ID, e.Source.Name, i+1, e.Confidence)
	}
	if rep.Tables != "" {
		for _, l := range strings.Split(rep.Tables, "\n") {
			n.Reason("%s%s", prefix, l)
		}
	}
	if rep.Added != "" {
		for _, l := range strings.Split(rep.Added, "\n") {
			n.Reason("%s%s", prefix, l)
		}
	}
	if rep.Silence != "" {
		n.Reason("%skhông trả đoạn nào: %s", prefix, rep.Silence)
	}
	if rep.Floored != "" {
		n.Reject("%s%s", prefix, rep.Floored)
	}
	if rep.Beyond > 0 {
		n.Reject("%s%d đoạn khớp khác xếp sau hạng %d: không đưa vào ngữ cảnh (tối đa %d đoạn mỗi lượt)", prefix, rep.Beyond, k, k)
	}
}

func noteCited(why *traces.Why, prefix string, ev []contracts.Evidence, cited []contracts.Citation) {
	n := &why.Context
	ids := make([]string, len(cited))
	for i, c := range cited {
		ids[i] = c.EvidenceID
	}
	n.Reason("%sdẫn nguồn: %d đoạn được claim của bản nháp dẫn: %s", prefix, len(cited), strings.Join(ids, ", "))
	for _, e := range ev {
		if !slices.Contains(ids, e.ID) {
			n.Reject("%s%s: đã truy xuất nhưng không được claim nào dẫn nên không trích dẫn", prefix, e.ID)
		}
	}
}

var gapMeaning = map[string]string{
	"metric":   "chỉ số không do người hỏi nêu rõ (ý định chung theo quy ước của pack), hay có cụm chỉ số / lượng khác ở ngữ cảnh có thể là chỉ số của con số",
	"period":   "mốc thời gian: câu không nêu mốc (kỳ mặc định của pack) hoặc nêu nhiều mốc",
	"accent":   "câu không dấu: bộ chuẩn hoá khớp bỏ dấu nên nhiều chữ trùng nhau",
	"marker":   "nhiều cụm xác nhận là nhiều claim, một phán quyết không trả lời đủ",
	"subject":  "chủ thể của con số chưa giải: có tên khác chủ thể, bí danh mơ hồ chưa có bằng chứng dương, hay con số chưa gắn vào chủ thể",
	"value":    "con số xác nhận chưa đọc chắc: có số khác, thiếu đơn vị, ngoài miền của chỉ số, đọc bằng chữ mơ hồ hay nhắc lại sau mệnh đề khác",
	"source":   "nguồn: tên nguồn trong câu không khớp nguồn đã tạo nên con số trả lời, hay có cụm nguồn khác ở ngữ cảnh",
	"residual": "phần chữ hay ký hiệu chưa được giải thích (từ lạ, '~', '>', '%', '/')",
}

type gate struct {
	in         contracts.NormalizedInput
	metric     string
	base       bool
	confirming bool
	confirm    bool
	compare    bool
	withheld   string
	tmpl       string
	claimed    contracts.Value
	total      *contracts.Value
	subject    string
	used       []string
}

func (a *Ask) noteGate(why *traces.Why, g gate) {
	n := &why.Validate
	word := func(tmpl string) string {
		first, _, _ := strings.Cut(a.RT.Templates[tmpl], " ")
		return fmt.Sprintf("%q (%s)", first, tmpl)
	}
	switch {
	case !g.confirming:
		n.Reason("cổng phán quyết: không áp dụng — câu không có cụm xác nhận của pack, nên chỉ trả số")
	case !g.base:
		n.Reason("cổng phán quyết: không áp dụng — %s là chỉ số dẫn xuất (phép tính), không có miền và đơn vị chuẩn để xác nhận một con số, nên chỉ trả số", g.metric)
	case !g.confirm:
		n.Reason("cổng phán quyết: không áp dụng — câu có cụm xác nhận nhưng không có đúng một con số đổi được về đơn vị của chỉ số, nên chỉ trả số")
	case g.compare:
		n.Reason("cổng phán quyết: không áp dụng — câu so sánh hai nghĩa số liệu, nên không có một con số để xác nhận")
	default:
		inputs := fmt.Sprintf("đầu vào của cổng: chủ thể %s · kỳ đọc được %d · cụm xác nhận %d · câu có dấu %v · nguồn đã tạo nên con số %s · con số xác nhận %s %s",
			g.subject, len(readPeriods(g.in)), markerCount(g.in.Raw, a.RT.ConfirmMarkers), normalization.HasDiacritic(g.in.Raw),
			strings.Join(g.used, "|"), contracts.Quote(displayNumber(g.claimed.Number)), a.unitLabel(g.claimed.Unit))
		if g.withheld != "" {
			n.Reason("cổng phán quyết: không phán quyết — chiều %q chưa giải được: %s", g.withheld, gapMeaning[g.withheld])
			n.Reason("%s", inputs)
			n.Reason("chỉ trả số kèm câu giữ phán quyết (confirm_withheld)")
			n.Reject("phán quyết %s: bị loại — chiều %q chưa giải", word("confirm_yes"), g.withheld)
			n.Reject("phán quyết %s: bị loại — chiều %q chưa giải", word("confirm_no"), g.withheld)
			return
		}
		n.Reason("cổng phán quyết: được phán quyết — mọi chiều của claim (chủ thể, chỉ số, kỳ, giá trị và đơn vị, nguồn) đã giải bằng bằng chứng dương trong câu và mọi chữ của câu được giải thích")
		n.Reason("%s", inputs)
		other := "confirm_no"
		if g.tmpl == "confirm_no" {
			other = "confirm_yes"
		}
		n.Reason("so sánh bằng tuyệt đối số người hỏi %s với số có thẩm quyền %s → %s", contracts.Quote(displayNumber(g.claimed.Number)), displayNumber(g.total.Number), word(g.tmpl))
		n.Reject("phán quyết %s: bị loại — kết quả so sánh bằng tuyệt đối chọn %s", word(other), g.tmpl)
		n.Reject("không phán quyết (confirm_withheld): bị loại — cổng không thiếu chiều nào")
	}
}

const draftHeadRunes = 80

func textDigest(s string) (runes int, hash string) {
	clean := strings.TrimSpace(traces.Sanitize(s))
	sum := sha256.Sum256([]byte(clean))
	return utf8.RuneCountInString(clean), hex.EncodeToString(sum[:])[:12]
}

func draftHead(s string) string {
	clean := strings.TrimSpace(traces.Sanitize(s))
	return cutHead(clean)
}

func cutHead(clean string) string {
	if r := []rune(clean); len(r) > draftHeadRunes {
		return string(r[:draftHeadRunes]) + "…"
	}
	return clean
}

func draftLine(prefix, how string, runes int, hash, head string) string {
	return fmt.Sprintf("%sbản nháp %s: %d ký tự · băm %s · đầu %s", prefix, how, runes, hash, contracts.Quote(head))
}

func (a *Ask) noteDraft(ctx context.Context, why *traces.Why, prefix, how, text string) {
	if a.noWhy {
		return
	}
	n := &why.Generate
	runes, hash := textDigest(text)
	line := len(n.Reasons)
	n.Reason("%s", draftLine(prefix, how, runes, hash, draftHead(text)))
	ledgerOf(ctx).addDraft(prefix, how, text, line)
}

func (a *Ask) noteTemplateDraft(ctx context.Context, why *traces.Why, prefix, tmpl, text string) {
	a.noteDraft(ctx, why, prefix, traces.TemplateDraftOpen+tmpl+traces.TemplateDraftClose, text)
}

func (a *Ask) noteModelDraft(ctx context.Context, why *traces.Why, prefix, model, text string) {
	if model == "" {
		model = "(không khai tên)"
	}
	a.noteDraft(ctx, why, prefix, "do model "+model+" diễn đạt", text)
}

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
