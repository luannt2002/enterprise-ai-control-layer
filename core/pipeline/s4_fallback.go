package pipeline

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

type KnowledgeProbe struct {
	Knowledge KnowledgeRetriever
	Name      string

	MinCover float64
}

const ProbeMinCover = 0.5

func KnowledgeProbeFor(k KnowledgeRetriever, name string, packMinCover *float64) KnowledgeProbe {
	mc := ProbeMinCover
	if packMinCover != nil {
		mc = *packMinCover
	}
	return KnowledgeProbe{Knowledge: k, Name: name, MinCover: mc}
}

func (p KnowledgeProbe) Intent() string { return p.Name }

func transientThirdParty(err error) bool {
	return contracts.IsThirdParty(err) && contracts.Retryable(err)
}

func (p KnowledgeProbe) Fallback(ctx context.Context, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result) (bool, float64, string, error) {
	if cls.Intent.Name != "" || len(cls.NeedMeaning) > 0 || len(cls.Ambiguous) > 0 || p.Knowledge == nil {
		return false, 0, "", nil
	}
	ev, err := p.Knowledge.Retrieve(ctx, pr, in.Raw, knowledgeK)
	if n := (*contracts.KnowledgeNotice)(nil); errors.As(err, &n) {
		return true, 1, "luật không nhận ra ý định; chỉ mục có tài liệu khớp nhưng phải báo phiên bản", nil
	}
	if err != nil || len(ev) == 0 {
		return false, 0, "", err
	}

	var codes []string
	for _, sp := range in.Spans {
		if sp.Kind == contracts.ValueCode && sp.Value.Text != "" && !slices.Contains(codes, sp.Value.Text) {
			codes = append(codes, sp.Value.Text)
		}
	}
	for _, r := range sectionRefs(in, true) {
		if !slices.Contains(codes, r.key) {
			codes = append(codes, r.key)
		}
	}
	why, via := p.cover(ev, normalization.ContentWords(KnowledgeTopic(in)), codes...)
	if why != "" {
		return false, 0, why, nil
	}
	return true, 1, fmt.Sprintf("luật không nhận ra ý định; chỉ mục tri thức có %d đoạn người hỏi được đọc qua ngưỡng%s", len(ev), via), nil
}

func (p KnowledgeProbe) uncovered(ev []contracts.Evidence, words []string, codes ...string) string {
	why, _ := p.cover(ev, words, codes...)
	return why
}

func (p KnowledgeProbe) uncoveredText(ev []contracts.Evidence, words []string) string {
	bare := slices.Clone(ev)
	for i := range bare {
		bare[i].Source.Name = ""
	}
	return p.uncovered(bare, words)
}

func (p KnowledgeProbe) cover(ev []contracts.Evidence, words []string, codes ...string) (why, via string) {
	n := len(words) + len(codes)
	if p.MinCover <= 0 || n == 0 {
		return "", ""
	}
	best, bestID := 0, ""
	for _, e := range ev {
		text := e.Source.Name + "\n" + e.Text
		w, c := normalization.CoveredBy(words, text), 0
		var hit []string
		for _, code := range codes {
			if strings.Contains(code, " ") && refIn(text, code) || !strings.Contains(code, " ") && codeIn(text, code) {
				c, hit = c+1, append(hit, code)
			}
		}

		if c > 0 && (w > 0 || len(words) == 0) {
			return "", fmt.Sprintf("; qua mã / số hiệu %s + %d từ nội dung ở %s", contracts.Quote(strings.Join(hit, ", ")), w, e.ID)
		}
		if w+c > best {
			best, bestID = w+c, e.ID
		}
	}
	if float64(best) < p.MinCover*float64(n) {
		return fmt.Sprintf("đoạn dò tốt nhất chỉ chứa %d / %d từ nội dung của câu hỏi (cần ≥ %.0f%%)", best, n, p.MinCover*100), ""
	}
	return "", fmt.Sprintf("; độ phủ %d / %d ở %s", best, n, bestID)
}

func refIn(text, key string) bool {
	t := normalization.Fold(strings.ToLower(text))
	for i := strings.Index(t, key); i >= 0; {
		before, _ := utf8.DecodeLastRuneInString(t[:i])
		rest := t[i+len(key):]
		after, w := utf8.DecodeRuneInString(rest)
		next, _ := utf8.DecodeRuneInString(rest[min(w, len(rest)):])
		if (i == 0 || !unicode.IsLetter(before) && !unicode.IsDigit(before)) &&
			(rest == "" || !unicode.IsLetter(after) && !unicode.IsDigit(after) && !(after == '.' && unicode.IsDigit(next))) {
			return true
		}
		j := strings.Index(t[i+1:], key)
		if j < 0 {
			break
		}
		i += 1 + j
	}
	return false
}

func codeIn(text, code string) bool {
	want := alnumUpper(code)
	runs := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i := range runs {
		got := ""
		for _, r := range runs[i:] {
			if got += alnumUpper(r); !strings.HasPrefix(want, got) {
				break
			}
			if got == want {
				return true
			}
		}
	}
	return false
}

func alnumUpper(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}
		return -1
	}, s)
}

func (a *Ask) asksQuantity(in contracts.NormalizedInput) bool {
	if a.quantityMarker(in.Text) != "" {
		return true
	}

	fact := a.factDimensions()
	return slices.ContainsFunc(in.Spans, func(sp contracts.Span) bool {
		u, ok := a.RT.Normalizer.Unit(sp.Value.Unit)
		return sp.Kind == contracts.ValueQuantity && ok && fact[u.Dimension]
	})
}

func (a *Ask) fallbackIntent(ctx context.Context, now time.Time, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result, f IntentFallback) (intent.Result, error) {
	def, ok := a.RT.Intents.Def(f.Intent())
	if !ok || contracts.RouteKind(def.Route) != contracts.RouteRAG {
		return cls, contracts.Errorf(contracts.FaultCode, "dự phòng S4 khai ý định không phải ý định tri thức của pack: "+f.Intent())
	}
	note := func(why string) intent.Result {
		cls.Why.Reasons = append(slices.Clone(cls.Why.Reasons), "dự phòng S4 "+why)
		return cls
	}

	cand := cls.Intent.Name == "" && len(cls.NeedMeaning) == 0 && len(cls.Ambiguous) == 0
	skip := func(why string) intent.Result {
		if !cand {
			return cls
		}
		return note(why)
	}

	switch {
	case def.Capability != "" && !a.RT.Policy.Allows(pr, def.Capability):
		return skip("bỏ dò: người hỏi thiếu capability " + def.Capability + " của ý định tri thức"), nil
	case a.asksQuantity(in):
		return skip("bỏ dò: câu hỏi lượng — tài liệu không phải nguồn của số (P4)"), nil
	case a.RT.Intents.UnsupportedCue(in.Text):
		return skip("bỏ dò: câu mang nghĩa pack chưa hỗ trợ"), nil
	}

	var rep contracts.RetrievalReport
	in = a.canonCodes(in, now)
	kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: now, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(in), EpochSignature: a.RT.PackVersion, Report: &rep})
	use, conf, why, err := f.Fallback(kctx, pr, in, cls)
	switch {
	case err != nil && !transientThirdParty(err):
		return cls, err
	case err != nil:
		return note("lỗi (" + contracts.FaultOf(err) + ") — giữ kết quả của luật"), nil
	case !use && why != "":
		return note("không đổi route: " + why), nil
	case !use:

		return skip("không đổi route: " + cmp.Or(rep.Silence, "chỉ mục không trả đoạn người hỏi được đọc")), nil
	default:
		return intent.Result{
			Intent: contracts.Intent{Name: def.Name, Confidence: conf, Slots: map[string]contracts.Slot{}, Rule: "intent:fallback"},
			Why:    intent.Why{Reasons: append(slices.Clone(cls.Why.Reasons), "dự phòng S4 → "+def.Name+": "+why), Rejected: cls.Why.Rejected},
		}, nil
	}
}
