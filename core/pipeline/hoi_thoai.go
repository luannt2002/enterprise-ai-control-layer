package pipeline

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

// Lớp VIẾT LẠI CÂU HỎI (tuỳ chọn, mặc định tắt: Deps.Rewriter / Deps.History nil): model viết câu hỏi độc lập từ câu hỏi + các lượt trước của cùng hội
// thoại, để luật S4 nhận ra câu nói tự nhiên không có từ khoá, câu nối tiếp, câu nhiều ý. Câu viết lại là ĐỀ XUẤT: chỉ dùng khi qua rào (checkRewrite) và
// luật S4 nhận ra một ý định TRI THỨC trên nó — như dự phòng S4, model không đẩy được câu sang route số liệu. Model chỉ thấy câu hỏi và các lượt hỏi đáp
// trước của cùng hội thoại (không tài liệu, không vai, không tenant); câu trả lời vẫn do S8 trích từ bằng chứng đã lọc quyền, bản, hiệu lực.

type (
	Turn           = models.Turn
	RewriteRequest = models.RewriteRequest
	RewriteResult  = models.RewriteResult
)

// QueryRewriter viết lại câu hỏi thành các câu hỏi độc lập (models.NewRewriter là một cài đặt).
type QueryRewriter interface {
	Rewrite(ctx context.Context, req RewriteRequest) (RewriteResult, error)
}

// ConversationHistory giữ các lượt hỏi đáp theo khoá tenant + người hỏi + hội thoại: người này không đọc được hội thoại của người kia. Recent trả tối
// đa n lượt gần nhất, cũ trước mới sau.
type ConversationHistory interface {
	Recent(ctx context.Context, tenant contracts.TenantID, principalID, conversationID string, n int) ([]Turn, error)
	Append(ctx context.Context, tenant contracts.TenantID, principalID, conversationID string, t Turn) error
}

const (
	rewriteHistoryTurns = 3   // số lượt trước đưa cho lớp viết lại
	maxRewrites         = 3   // trần số câu viết lại
	maxRewriteRunes     = 300 // trần độ dài mỗi câu viết lại
)

// rewritten là S2–S4 dùng tiếp sau lớp viết lại: của câu viết lại khi được dùng, không thì của câu gốc.
type rewritten struct {
	in      contracts.NormalizedInput
	res     contracts.Resolution
	cls     intent.Result
	parts   []string // ≥ 2 câu viết lại qua rào: trả lời theo cơ chế nhiều ý (answerParts)
	dropped []string // ý của câu viết lại nhiều ý bị loại (không ý định tri thức / không qua độ phủ): câu giao nói chưa có
	used    bool
}

// rewrite gọi lớp viết lại TỐI ĐA một lần mỗi lượt: khi luật S4 không nhận ra ý định nào — trừ hỏi lại nghĩa số liệu, nhiều ý định hoà nhau, câu hỏi lượng
// (asksQuantity: tài liệu không phải nguồn của số, P4) và câu mang nghĩa chưa hỗ trợ, như dự phòng S4 — hoặc khi luật nhận ra một ý định tri thức mà hội thoại đã
// có lượt trước (câu nối tiếp). Ý định khác (số liệu…) không gọi model. Câu viết lại qua rào thì chạy lại S2–S4 trên từng câu; câu đầu tiên luật nhận ra là ý
// định tri thức mà người hỏi có capability quyết S2–S4 của lượt (không có capability thì không dùng: không đổi câu "ngoài phạm vi" thành câu "không có quyền"
// — lộ ý định, S4AS-08). Lỗi bên thứ ba và đầu ra không dùng được: giữ câu gốc, ghi vết S4; lỗi khác làm hỏng lượt (như dự phòng S4).
func (a *Ask) rewrite(ctx context.Context, now time.Time, pr contracts.Principal, conv string, in contracts.NormalizedInput, res contracts.Resolution, cls intent.Result) (rewritten, error) {
	out := rewritten{in: in, res: res, cls: cls}
	if a.Deps.Rewriter == nil {
		return out, nil
	}
	unknown := cls.Intent.Name == "" && len(cls.NeedMeaning) == 0 && len(cls.Ambiguous) == 0 && !a.asksQuantity(in) && !a.RT.Intents.UnsupportedCue(in.Text)
	if !unknown && !a.knowledgeIntent(pr, cls.Intent.Name) {
		return out, nil
	}
	var hist []Turn
	if h := a.Deps.History; h != nil {
		var err error
		if hist, err = h.Recent(ctx, pr.TenantID, pr.ID, conv, rewriteHistoryTurns); err != nil {
			return out, err
		}
	}
	if !unknown && len(hist) == 0 {
		return out, nil
	}
	line := fmt.Sprintf("viết lại câu hỏi bằng model (%d lượt trước): %s", len(hist), contracts.Quote(in.Raw))
	keep := func(why string) (rewritten, error) {
		out.cls.Why.Reasons = append(slices.Clone(cls.Why.Reasons), line+" → không dùng: "+why+" — giữ câu gốc")
		return out, nil
	}
	var vocab []string // từ khoá các ý định tri thức người hỏi được dùng: câu viết lại nói bằng chữ mà luật S4 nhận ra
	for _, n := range a.RT.Intents.Names() {
		if a.knowledgeIntent(pr, n) {
			d, _ := a.RT.Intents.Def(n)
			vocab = append(vocab, d.Keywords...)
		}
	}
	if len(vocab) == 0 { // không ý định tri thức nào người hỏi dùng được: câu viết lại không bao giờ được dùng — không gửi gì ra ngoài
		return out, nil
	}
	if asked := askedText(ctx); traces.Sanitize(in.Raw) != in.Raw || traces.Sanitize(asked) != asked || slices.ContainsFunc(hist, func(t Turn) bool { return traces.Sanitize(t.Question+"\n"+t.Answer) != t.Question+"\n"+t.Answer }) {
		return keep("câu hỏi / lịch sử mang chuỗi giống bí mật — không gửi ra dịch vụ ngoài")
	}
	r, err := a.Deps.Rewriter.Rewrite(ctx, RewriteRequest{Question: in.Raw, History: hist, Vocabulary: vocab})
	switch {
	case err != nil && !transientThirdParty(err):
		return out, err
	case err != nil:
		return keep("viết lại câu hỏi lỗi (" + contracts.FaultOf(err) + ")")
	}
	for _, q := range r.Questions {
		line += " → " + contracts.Quote(q)
	}
	qs, why := checkRewrite(in.Raw, hist, r.Questions)
	if why != "" {
		return keep(why)
	}
	// Mỗi câu viết lại xét RIÊNG: luật S4 phải nhận ra ý định tri thức người hỏi dùng được, và câu phải qua cổng độ phủ như dự phòng S4 (soát độc lập 26/10:
	// không thì câu ngoài kho bị dò chặn, model chèn từ khoá của pack, vào route tri thức mà không kiểm gì; câu nhiều ý — ý bị loại vẫn được trả lời).
	// Độ phủ đo bằng từ nội dung của câu viết lại TRỪ từ vựng của pack — model chèn từ khoá không làm tăng độ phủ.
	var good, dropped []string
	for _, q := range qs {
		nin := a.RT.Normalizer.Normalize(q, normalization.Options{Now: now})
		nres, err := entityresolution.Resolve(ctx, a.Deps.Directory, nin)
		if err != nil {
			return out, err
		}
		ncls := a.RT.Intents.Classify(nin, nres, now)
		if !a.knowledgeIntent(pr, ncls.Intent.Name) {
			line += " → bỏ " + contracts.Quote(q) + ": luật S4 không nhận ra ý định tri thức người hỏi dùng được"
			dropped = append(dropped, q)
			continue
		}
		// MinCover = 0 chỉ tắt luật phủ chữ (uncovered trả ""), KHÔNG tắt cổng "không đoạn nào qua ngưỡng" của câu viết lại
		if kp, ok := a.Deps.IntentFallback.(KnowledgeProbe); ok {
			def, _ := a.RT.Intents.Def(ncls.Intent.Name)
			kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: now, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(nin)})
			ev, err := kp.Knowledge.Retrieve(kctx, a.RT.Policy.Holding(pr, def.Capability), q, knowledgeK)
			if n := (*contracts.KnowledgeNotice)(nil); err != nil && !errors.As(err, &n) {
				if transientThirdParty(err) {
					return keep("dò độ phủ của câu viết lại lỗi (" + contracts.FaultOf(err) + ")")
				}
				return out, err
			}
			if err == nil {
				if why := kp.uncoveredText(ev, minusWords(normalization.ContentWords(q), vocab)); len(ev) == 0 || why != "" {
					line += " → bỏ " + contracts.Quote(q) + ": " + cmp.Or(why, "không đoạn nào qua ngưỡng")
					dropped = append(dropped, q)
					continue
				}
			}
		}
		if len(good) == 0 {
			line += " → dùng: luật S4 nhận ra ý định tri thức " + ncls.Intent.Name + " trên " + contracts.Quote(q)
			ncls.Why.Reasons = slices.Concat(cls.Why.Reasons, []string{line}, ncls.Why.Reasons)
			ncls.Why.Rejected = slices.Concat(cls.Why.Rejected, ncls.Why.Rejected)
			out = rewritten{in: nin, res: nres, cls: ncls, used: true}
		}
		good = append(good, q)
	}
	if len(good) > 0 {
		if r := out.cls.Why.Reasons; len(r) > len(cls.Why.Reasons) { // vết S4 kể cả các câu bị bỏ SAU câu được dùng (P8)
			r[len(cls.Why.Reasons)] = line
		}
		if len(good) > 1 {
			out.parts = good
		}
		if len(qs) > 1 {
			out.dropped = dropped // ý bị loại: câu giao nói rõ chưa có, không trả lời bằng tài liệu
		}
		return out, nil
	}
	return keep("luật S4 không nhận ra ý định tri thức nào người hỏi được dùng trên câu viết lại")
}

// hasHistory báo hội thoại conv của người hỏi đã có lượt trước (History nil = không).
func (a *Ask) hasHistory(ctx context.Context, pr contracts.Principal, conv string) (bool, error) {
	if a.Deps.History == nil {
		return false, nil
	}
	t, err := a.Deps.History.Recent(ctx, pr.TenantID, pr.ID, conv, 1)
	return len(t) > 0, err
}

// knowledgeIntent báo ý định name là ý định tri thức (route RAG) của pack mà người hỏi có capability.
func (a *Ask) knowledgeIntent(pr contracts.Principal, name string) bool {
	def, ok := a.RT.Intents.Def(name)
	return ok && contracts.RouteKind(def.Route) == contracts.RouteRAG && (def.Capability == "" || a.RT.Policy.Allows(pr, def.Capability))
}

var digitRun = regexp.MustCompile(`[0-9]+`)

// checkRewrite là rào của câu viết lại: 1–maxRewrites câu, mỗi câu không rỗng, tối đa maxRewriteRunes ký tự, và không mang dãy chữ số nào không có trong câu
// hỏi gốc hay các lượt trước — số là dữ kiện, model không được thêm. Trả các câu đã cắt khoảng trắng, hoặc lý do không dùng.
// shortcut: chỉ so dãy chữ số; số viết bằng chữ ("mười ngày") không bị chặn — nâng khi gặp ca thật.
func checkRewrite(raw string, hist []Turn, qs []string) ([]string, string) {
	switch {
	case len(qs) == 0:
		return nil, "model không đề xuất câu nào"
	case len(qs) > maxRewrites:
		return nil, fmt.Sprintf("%d câu, quá trần %d", len(qs), maxRewrites)
	}
	known := map[string]bool{}
	texts := []string{raw}
	for _, t := range hist {
		texts = append(texts, t.Question, t.Answer)
	}
	for _, s := range texts {
		for _, d := range digitRun.FindAllString(s, -1) {
			known[d] = true
		}
	}
	out := make([]string, len(qs))
	for i, q := range qs {
		q = strings.TrimSpace(q)
		if q == "" {
			return nil, fmt.Sprintf("câu %d rỗng", i+1)
		}
		if n := utf8.RuneCountInString(q); n > maxRewriteRunes {
			return nil, fmt.Sprintf("câu %d dài %d ký tự, quá trần %d", i+1, n, maxRewriteRunes)
		}
		if strings.ContainsFunc(q, func(r rune) bool { return unicode.IsDigit(r) && (r < '0' || r > '9') }) {
			return nil, fmt.Sprintf("câu %d mang chữ số ngoài 0–9 (chữ số toàn chiều rộng… lách được rào chữ số)", i+1)
		}
		for _, d := range digitRun.FindAllString(q, -1) {
			if !known[d] {
				return nil, fmt.Sprintf("câu %d mang chữ số %s không có trong câu hỏi hay các lượt trước", i+1, d)
			}
		}
		out[i] = q
	}
	return out, ""
}

// maxMemoryConversations là trần số hội thoại MemoryHistory giữ.
const maxMemoryConversations = 10000

// MemoryHistory là ConversationHistory trong bộ nhớ của tiến trình (mất khi khởi động lại, không chia sẻ giữa các bản chạy): khoá tenant + người hỏi + hội thoại,
// mỗi hội thoại giữ maxTurns lượt gần nhất, giữ tối đa maxMemoryConversations hội thoại — quá trần thì bỏ hội thoại lâu nhất không có lượt mới.
// shortcut: bỏ hội thoại bằng cách quét cả bảng (O(số hội thoại)) mỗi lần thêm hội thoại mới khi đầy — nâng lên danh sách LRU khi đo thấy chậm.
type MemoryHistory struct {
	mu       sync.Mutex
	maxTurns int
	maxConvs int
	clock    uint64
	convs    map[historyKey]*memoryConv
}

type historyKey struct {
	tenant                  contracts.TenantID
	principal, conversation string
}

type memoryConv struct {
	turns   []Turn
	touched uint64 // lần ghi gần nhất (đồng hồ đếm của MemoryHistory)
}

// NewMemoryHistory dựng lịch sử trong bộ nhớ giữ maxTurns lượt gần nhất mỗi hội thoại (tối thiểu 1).
func NewMemoryHistory(maxTurns int) *MemoryHistory {
	return &MemoryHistory{maxTurns: max(maxTurns, 1), maxConvs: maxMemoryConversations, convs: map[historyKey]*memoryConv{}}
}

func (h *MemoryHistory) Recent(_ context.Context, tenant contracts.TenantID, principalID, conversationID string, n int) ([]Turn, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.convs[historyKey{tenant, principalID, conversationID}]
	if c == nil || n <= 0 {
		return nil, nil
	}
	return slices.Clone(c.turns[max(0, len(c.turns)-n):]), nil
}

func (h *MemoryHistory) Append(_ context.Context, tenant contracts.TenantID, principalID, conversationID string, t Turn) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	k := historyKey{tenant, principalID, conversationID}
	c := h.convs[k]
	if c == nil {
		if len(h.convs) >= h.maxConvs {
			old, at := historyKey{}, uint64(math.MaxUint64)
			for key, x := range h.convs {
				if x.touched < at {
					old, at = key, x.touched
				}
			}
			delete(h.convs, old)
		}
		c = &memoryConv{}
		h.convs[k] = c
	}
	h.clock++
	c.touched = h.clock
	c.turns = append(c.turns, Turn{Question: clip(t.Question), Answer: clip(t.Answer)})
	if len(c.turns) > h.maxTurns {
		c.turns = slices.Clone(c.turns[len(c.turns)-h.maxTurns:])
	}
	return nil
}

// maxStoredRunes là trần độ dài mỗi câu hỏi / câu trả lời giữ trong lịch sử (bộ nhớ + chữ gửi ra lớp viết lại).
const maxStoredRunes = 1000

func clip(s string) string {
	if r := []rune(s); len(r) > maxStoredRunes {
		return string(r[:maxStoredRunes])
	}
	return s
}

// minusWords bỏ khỏi words các từ của các cụm vocab (so cùng luật dấu: đúng dấu, hoặc dạng bỏ dấu khi từ không dấu).
func minusWords(words, vocab []string) []string {
	drop := map[string]bool{}
	for _, w := range normalization.ContentWords(strings.Join(vocab, " ")) {
		drop[w], drop[normalization.Fold(w)] = true, true
	}
	var out []string
	for _, w := range words {
		if !drop[w] {
			out = append(out, w)
		}
	}
	return out
}
