package pipeline

import (
	"cmp"
	"container/list"
	"context"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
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

type (
	Turn           = models.Turn
	RewriteRequest = models.RewriteRequest
	RewriteResult  = models.RewriteResult
)

type QueryRewriter interface {
	Rewrite(ctx context.Context, req RewriteRequest) (RewriteResult, error)
}

type ConversationHistory interface {
	Recent(ctx context.Context, tenant contracts.TenantID, principalID, conversationID string, n int) ([]Turn, error)
	Append(ctx context.Context, tenant contracts.TenantID, principalID, conversationID string, t Turn) error
}

const (
	rewriteHistoryTurns = 3
	maxRewrites         = 3
	maxRewriteRunes     = 300
)

type rewritten struct {
	in      contracts.NormalizedInput
	res     contracts.Resolution
	cls     intent.Result
	parts   []string
	dropped []string
	used    bool
}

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
	var vocab []string
	for _, n := range a.RT.Intents.Names() {
		if a.knowledgeIntent(pr, n) {
			d, _ := a.RT.Intents.Def(n)
			vocab = append(vocab, d.Keywords...)
		}
	}
	if len(vocab) == 0 {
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

		if kp, ok := a.Deps.IntentFallback.(KnowledgeProbe); ok {
			def, _ := a.RT.Intents.Def(ncls.Intent.Name)
			kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: now, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(nin), EpochSignature: a.RT.PackVersion})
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
		if r := out.cls.Why.Reasons; len(r) > len(cls.Why.Reasons) {
			r[len(cls.Why.Reasons)] = line
		}
		if len(good) > 1 {
			out.parts = good
		}
		if len(qs) > 1 {
			out.dropped = dropped
		}
		return out, nil
	}
	return keep("luật S4 không nhận ra ý định tri thức nào người hỏi được dùng trên câu viết lại")
}

func (a *Ask) hasHistory(ctx context.Context, pr contracts.Principal, conv string) (bool, error) {
	if a.Deps.History == nil {
		return false, nil
	}
	t, err := a.Deps.History.Recent(ctx, pr.TenantID, pr.ID, conv, 1)
	return len(t) > 0, err
}

func (a *Ask) knowledgeIntent(pr contracts.Principal, name string) bool {
	def, ok := a.RT.Intents.Def(name)
	return ok && contracts.RouteKind(def.Route) == contracts.RouteRAG && (def.Capability == "" || a.RT.Policy.Allows(pr, def.Capability))
}

var digitRun = regexp.MustCompile(`[0-9]+`)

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

const maxMemoryConversations = 10000

type MemoryHistory struct {
	mu       sync.Mutex
	maxTurns int
	maxConvs int
	lru      *list.List
	convs    map[historyKey]*list.Element
}

type historyKey struct {
	tenant                  contracts.TenantID
	principal, conversation string
}

type memoryConv struct {
	key   historyKey
	turns []Turn
}

func NewMemoryHistory(maxTurns int) *MemoryHistory {
	return &MemoryHistory{maxTurns: max(maxTurns, 1), maxConvs: maxMemoryConversations, lru: list.New(), convs: map[historyKey]*list.Element{}}
}

func (h *MemoryHistory) Recent(_ context.Context, tenant contracts.TenantID, principalID, conversationID string, n int) ([]Turn, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	el := h.convs[historyKey{tenant, principalID, conversationID}]
	if el == nil || n <= 0 {
		return nil, nil
	}
	h.lru.MoveToFront(el)
	c := el.Value.(*memoryConv)
	return slices.Clone(c.turns[max(0, len(c.turns)-n):]), nil
}

func (h *MemoryHistory) Append(_ context.Context, tenant contracts.TenantID, principalID, conversationID string, t Turn) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	k := historyKey{tenant, principalID, conversationID}
	el := h.convs[k]
	var c *memoryConv
	if el == nil {
		if h.lru == nil {
			h.lru = list.New()
		}
		if len(h.convs) >= h.maxConvs {
			if back := h.lru.Back(); back != nil {
				old := back.Value.(*memoryConv)
				delete(h.convs, old.key)
				h.lru.Remove(back)
			}
		}
		c = &memoryConv{key: k}
		el = h.lru.PushFront(c)
		h.convs[k] = el
	} else {
		h.lru.MoveToFront(el)
		c = el.Value.(*memoryConv)
	}
	c.turns = append(c.turns, Turn{Question: clip(t.Question), Answer: clip(t.Answer)})
	if len(c.turns) > h.maxTurns {
		c.turns = slices.Clone(c.turns[len(c.turns)-h.maxTurns:])
	}
	return nil
}

const maxStoredRunes = 1000

func clip(s string) string {
	if r := []rune(s); len(r) > maxStoredRunes {
		return string(r[:maxStoredRunes])
	}
	return s
}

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
