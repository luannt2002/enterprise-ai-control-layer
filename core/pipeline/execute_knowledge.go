package pipeline

import (
	"context"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
	"slices"
	"strings"
	"time"
)

func (a *Ask) answerKnowledge(ctx context.Context, tr *traces.Trace, now time.Time, pr contracts.Principal,
	in, query contracts.NormalizedInput, tmpl string, resp *contracts.AskResponse, hybrid bool, part string, why *traces.Why) error {

	fail := func(name string, outcome contracts.Outcome, violations []contracts.Violation) {
		defer a.noteExit(ctx, why, hybrid, part, name, outcome, resp, len(violations) > 0)
		if hybrid {
			resp.Answer += a.fragment("hybrid_no_knowledge", nil)
			resp.Verdict.Violations = append(resp.Verdict.Violations, violations...)
			return
		}
		resp.Answer, resp.Outcome = a.render(name, nil), outcome
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		if len(violations) > 0 {
			resp.Verdict = contracts.Verdict{Pass: false, Violations: violations, Action: contracts.ActionFallback}
		}
	}

	if !hybrid && a.asksFactQuantity(in, now) {
		a.noteQuantityExit(why, in, now)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
		return nil
	}
	if a.Deps.Knowledge == nil || a.Deps.Model == nil {
		return contracts.Errorf(contracts.FaultCode, "route tri thức cần chỉ mục tài liệu và gateway model")
	}

	expert := a.RT.Meta.ExpertMode() && !hybrid

	if expert && (validation.AsksNumber(a.RT.Normalizer, askedText(ctx), now) || validation.AsksNumber(a.RT.Normalizer, in.Raw, now)) {
		expert = false
		if !a.noWhy {
			why.Generate.Reason("%scâu hỏi mang số: chế độ %s không áp — chỉ bằng chứng xác nhận được số, lượt này trả lời chỉ bằng chứng", part,
				a.RT.Meta.AnswerMode)
		}
	}

	if expert && a.Deps.History != nil {
		hist, err := a.Deps.History.Recent(ctx, pr.TenantID, pr.ID, conversationOf(ctx), rewriteHistoryTurns)
		if err != nil || slices.ContainsFunc(hist, func(t Turn) bool {
			return validation.AsksNumber(a.RT.Normalizer, t.Question, now) || validation.AsksNumber(a.RT.Normalizer, t.Answer, now)
		}) {
			expert = false
			if !a.noWhy {
				why.Generate.Reason("%slịch sử hội thoại mang số: chế độ %s không áp — lượt nối tiếp có thể trỏ tới số của lượt trước, lượt này trả lời chỉ bằng chứng",
					part, a.RT.Meta.AnswerMode)
			}
		}
	}

	asOf, mark := askedMark(in, now, askedText(ctx), hybrid)
	var rep contracts.RetrievalReport
	qin := a.expandAbbr(query, now)
	ev, err := traces.Measure(tr, "retrieve", func() ([]contracts.Evidence, error) {

		kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: asOf, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(qin), Report: &rep, WholeTables: a.RT.Meta.WholeTables,
			TableSlots: a.RT.Meta.TableSlots, AdjacentChunks: a.RT.Meta.AdjacentChunks, Answer: true})
		ev, err := a.Deps.Knowledge.Retrieve(kctx, pr, qin.Raw, a.contextK())
		return a.labelReferences(ev), err
	})
	prefix := part
	if hybrid {
		prefix = "tri thức: "
	}
	if qin.Raw != query.Raw {
		why.Execute.Reason("%struy xuất bằng câu đã mở viết tắt của pack: %s", prefix, contracts.Quote(qin.Raw))
	}
	if mark != "" {
		why.Execute.Reason("%sngày hỏi tài liệu: %s — cuối mốc %s của câu hỏi, không phải hôm nay", prefix, asOf.Format("02/01/2006"), contracts.Quote(mark))
	}
	if err != nil {
		var n *contracts.KnowledgeNotice
		switch {
		case errors.As(err, &n):
			noteExecute(why, prefix, rep, nil, a.contextK())
			why.Execute.Reason("%sdừng ở thông báo phiên bản của tài liệu %s: không trả đoạn nào (các bản ở S7)", prefix, n.DocumentID)
			noteNotice(why, hybrid, n)
			name, text, outcome := a.versionNotice(n, resp, hybrid)
			why.Generate.Reason("%sdừng ở thông báo phiên bản, model không được gọi: kết cục %s (mẫu câu %s)", prefix, outcome, name)
			a.noteTemplateDraft(ctx, why, prefix, name, text)
			return nil
		case hybrid:
			why.Execute.Reason("tri thức: truy xuất lỗi (%s): không trả đoạn nào", contracts.FaultOf(err))
			why.Context.Reason("tri thức: truy xuất lỗi (%s) — bỏ phần quy trình, giữ phần số liệu đã kiểm", contracts.FaultOf(err))
			a.hybridKnowledgeError(ctx, why, resp)
			return nil
		}
		return err
	}
	noteExecute(why, prefix, rep, ev, a.contextK())
	noteRetrieved(why, prefix, ev, a.contextK())
	if len(ev) == 0 && !expert {
		a.noteNoEvidence(why, prefix)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
		return nil
	}

	if need := normalization.AsksOf(in.Raw); !hybrid && !need.Empty() {
		kept := make([]contracts.Evidence, 0, len(ev))
		for _, e := range ev {
			if miss := need.Missing(e.Text); len(miss) > 0 {
				why.Context.Reject("%s%s: câu hỏi đòi %s mà đoạn không mang — không đưa vào ngữ cảnh", prefix, e.ID, strings.Join(miss, ", "))
				continue
			}
			kept = append(kept, e)
		}
		if len(kept) == 0 && !expert {
			if !a.noWhy {
				why.Generate.Reason("%sthoát sớm SAU truy xuất, model chưa được gọi: không đoạn nào đã truy xuất mang đủ điều câu hỏi đòi (đoạn bị loại ở S7)", prefix)
			}
			fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
			return nil
		}
		if len(kept) > 0 && need.HowLong && !normalization.Timed(kept[0].Text) {

			if i := slices.IndexFunc(kept, func(e contracts.Evidence) bool { return normalization.Timed(e.Text) }); i > 0 && kept[0].Confidence > 0 && kept[i].Confidence >= howLongTie*kept[0].Confidence {
				why.Context.Reason("%scâu hỏi bao lâu: %s nêu khoảng thời gian, điểm %.3f gần ngang %s (%.3f) nên xếp lên trước", prefix, kept[i].ID, kept[i].Confidence, kept[0].ID, kept[0].Confidence)
				kept = slices.Insert(slices.Delete(slices.Clone(kept), i, i+1), 0, kept[i])
			}
		}
		ev = kept
	}

	for i := range ev {
		ev[i].Values = a.knowledgeValues(ev[i], now)
	}

	typed := askedText(ctx)
	secret := traces.Sanitize(in.Raw) != in.Raw || traces.Sanitize(typed) != typed
	if expert && len(ev) == 0 && !a.noWhy {
		why.Generate.Reason("%skhông có bằng chứng đạt (S6 / S7): chế độ %s — gọi model không kèm bằng chứng, chỉ nhận ý kiến thức nghề có nhãn", prefix, a.RT.Meta.AnswerMode)
	}
	role := ""
	if p := a.RT.Meta.Prompt; p != nil {
		role = p.Role
		if !a.noWhy {
			why.Generate.Reason("%slời dặn S8 của pack: tệp %s, phiên bản %s, hiệu lực từ %s (tệp nằm trong băm pack_version)", prefix, a.RT.Meta.AnswerPrompt,
				p.Version, p.EffectiveFrom)
		}
	}
	draft, err := traces.Measure(tr, "generate", func() (contracts.Draft, error) {
		return a.Deps.Model.Generate(ctx, models.Request{Question: in.Raw, Evidence: ev, Hybrid: hybrid, Secret: secret, Expert: expert, Role: role})
	})
	if err != nil {
		if hybrid {
			why.Generate.Reason("tri thức: %s (%s) — bỏ phần quy trình, giữ phần số liệu đã kiểm", traces.ModelFailed, contracts.FaultOf(err))
			a.hybridKnowledgeError(ctx, why, resp)
			return nil
		}
		return err
	}

	if draft.Refused {
		why.Generate.Reason("%s%s (model %s) — không có bản nháp", prefix, traces.ModelRefused, draft.Model)
		why.Context.Reason("%smodel: bằng chứng đã truy hồi không trả lời được câu hỏi — không trích đoạn nào", prefix)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
		return nil
	}

	typedDraft, doc := expert && !draft.Verbatim, true
	if expert && len(ev) == 0 && !typedDraft {
		if !a.noWhy {
			why.Generate.Reason("%sbản nháp của %s không có ý có kiểu mà không có bằng chứng: không có gì để giao", prefix, draft.Model)
		}
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
		return nil
	}
	if typedDraft {
		draft.Text, doc = a.typedBody(draft)
		a.noteTyped(ctx, why, prefix, draft)
	} else {
		a.noteModelDraft(ctx, why, prefix, draft.Model, draft.Text)
	}

	opts := normalization.Options{Now: now}
	byKind := a.RT.Meta.NumberKinds
	question := a.RT.Normalizer.Normalize(askedText(ctx), opts)
	qrefs := sectionRefs(question, byKind)
	asked := map[string]bool{}
	for _, r := range qrefs {
		asked[r.key] = true
	}
	numbers := draft
	var masked []string
	if len(asked) > 0 {
		got := a.RT.Normalizer.Normalize(draft.Text, opts)
		b := []byte(got.Raw)
		for _, r := range sectionRefs(got, byKind) {
			if asked[r.key] {
				copy(b[r.num[0]:r.num[1]], strings.Repeat(" ", r.num[1]-r.num[0]))
				numbers.Text = string(b)
				masked = append(masked, r.key)
			}
		}
	}
	var lenient, calc []string
	var kinds []validation.NumberKind
	violations, _ := traces.Measure(tr, "validate", func() ([]contracts.Violation, error) {
		v := validation.Bound(draft, ev)
		if typedDraft {
			v = append(v, validation.TypedClaims(a.RT.Normalizer, draft.Claims, contracts.ContextPackage{Evidence: ev}, now)...)
		} else if byKind {
			skip := make([][2]int, len(qrefs))
			for i, r := range qrefs {
				skip[i] = r.num
			}
			asked := validation.AskedNumbers(question, skip)
			fv, k := validation.TypedFidelity(a.RT.Normalizer, numbers, contracts.ContextPackage{Evidence: ev}, asked, now)

			if len(fv) > 0 {
				if lenient, calc = lenientNumbers(a.RT.Normalizer.Normalize(numbers.Text, opts), question, ev); len(lenient) > 0 {
					fv, k = validation.TypedFidelity(a.RT.Normalizer, numbers, contracts.ContextPackage{Evidence: ev}, asked, now, lenient...)
				}
			}
			kinds = k
			v = append(v, fv...)
		} else {
			v = append(v, validation.Fidelity(a.RT.Normalizer, numbers, contracts.ContextPackage{Evidence: ev}, nil, now)...)
		}
		v = append(v, validation.ForbidDimensions(a.RT.Normalizer, draft, a.factDimensions(), now)...)
		return append(v, validation.ForbidUnitWords(draft.Text, a.factUnitWords())...), nil
	})
	if byKind {
		a.noteNumberKinds(why, prefix, masked, kinds)
	}
	if len(lenient) > 0 {
		why.Validate.Reason("%sS9 số: không đòi đoạn chứa %s — số tính ra = phần trăm của tài liệu × lượng người hỏi gõ, hoặc lượng người hỏi gõ làm toán hạng: %s",
			prefix, contracts.Quote(strings.Join(lenient, ", ")), strings.Join(calc, "; "))
	}
	if len(violations) > 0 {
		why.Context.Reject("%sbản nháp bị loại ở S9 nên không đoạn nào được trích dẫn", prefix)
		a.noteRejected(ctx, why, prefix, draft.Text)
		fail("fallback_unverified", contracts.OutcomeSystemFailure, violations)
		return nil
	}

	if subj := validation.Subjects(query.Raw, draft, ev, a.RT.ExclusiveSubjects); len(subj) > 0 {
		why.Context.Reject("%sbản nháp bị loại ở S9 nên không đoạn nào được trích dẫn", prefix)
		a.noteRejected(ctx, why, prefix, draft.Text)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, subj)
		return nil
	}
	src := draft
	if typedDraft {
		src.Claims = slices.DeleteFunc(slices.Clone(draft.Claims), func(c contracts.Claim) bool { return c.Kind != contracts.ClaimEvidence })
	}
	cited := citations(src, ev)
	noteCited(why, prefix, ev, cited)
	resp.Citations = append(resp.Citations, cited...)
	if !doc {
		resp.Answer, resp.Outcome = draft.Text, contracts.OutcomeResolved
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		return nil
	}
	vars := map[string]string{"title": cited[0].Source.Name, "procedure": draft.Text}
	if !draft.Verbatim {
		if _, ok := a.RT.Templates[tmpl+"_model"]; ok {
			tmpl += "_model"
			why.Respond.Reason("%smẫu câu %s: bản nháp do model %s viết lại, không phải trích nguyên văn", prefix, tmpl, draft.Model)
		}
	}
	if hybrid {
		text := a.fragment(tmpl, vars)
		if mark != "" {
			text = fmt.Sprintf(" Theo mốc %s trong câu hỏi (văn bản áp dụng tại %s, có thể không phải bản đang hiệu lực hôm nay): %s",
				contracts.Quote(mark), asOf.Format("02/01/2006"), strings.TrimLeft(text, " "))
		}
		resp.Answer += text
		return nil
	}
	resp.Answer, resp.Outcome = a.render(tmpl, vars), contracts.OutcomeResolved
	if mark != "" {
		resp.Answer = fmt.Sprintf("Theo mốc %s trong câu hỏi (văn bản áp dụng tại %s, có thể không phải bản đang hiệu lực hôm nay): %s",
			contracts.Quote(mark), asOf.Format("02/01/2006"), resp.Answer)
	}
	resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	return nil
}

func (a *Ask) answerParts(ctx context.Context, tr *traces.Trace, now time.Time, pr contracts.Principal, parts []string, from, tmpl string,
	resp *contracts.AskResponse, why *traces.Why) error {

	qs := make([]string, len(parts))
	for i, p := range parts {
		qs[i] = fmt.Sprintf("ý %d %s", i+1, contracts.Quote(p))
	}
	why.Execute.Reason("câu hỏi nhiều ý (%s): %s; truy xuất từng ý với cùng quyền và ngày hỏi", from, strings.Join(qs, ", "))
	var texts []string
	var lead *contracts.AskResponse
	resolved, seen := false, map[string]bool{}
	for i, p := range parts {
		r := contracts.AskResponse{Route: resp.Route, Intent: resp.Intent}
		in := a.RT.Normalizer.Normalize(p, normalization.Options{Now: now})
		if err := a.answerKnowledge(ctx, tr, now, pr, in, in, tmpl, &r, false, fmt.Sprintf("ý %d: ", i+1), why); err != nil {
			return err
		}
		for _, c := range r.Citations {
			if !seen[c.EvidenceID] {
				seen[c.EvidenceID] = true
				resp.Citations = append(resp.Citations, c)
			}
		}
		resp.Verdict.Violations = append(resp.Verdict.Violations, r.Verdict.Violations...)
		if r.Outcome == contracts.OutcomeResolved {
			resolved = true
			if !slices.Contains(texts, r.Answer) {
				texts = append(texts, r.Answer)
			}
			continue
		}
		texts = append(texts, "Về ý “"+strings.TrimRight(p, " ?")+"”: "+r.Answer)
		if lead == nil && r.Outcome != contracts.OutcomeInsufficientEvidence {
			lead = &r
		}
	}
	switch {
	case resolved:
		resp.Answer, resp.Outcome = strings.Join(texts, "\n"), contracts.OutcomeResolved
		resp.Verdict.Pass, resp.Verdict.Action = true, contracts.ActionAccept
	case lead != nil:
		v := lead.Verdict
		v.Violations = resp.Verdict.Violations
		resp.Answer, resp.Outcome, resp.Verdict = strings.Join(texts, "\n"), lead.Outcome, v
	default:
		resp.Answer, resp.Outcome = a.render("no_knowledge", nil), contracts.OutcomeInsufficientEvidence

		v := contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		if len(resp.Verdict.Violations) > 0 {
			v = contracts.Verdict{Pass: false, Violations: resp.Verdict.Violations, Action: contracts.ActionFallback}
		}
		resp.Verdict = v
	}
	return nil
}

func (a *Ask) sameLead(ctx context.Context, tr *traces.Trace, now time.Time, pr contracts.Principal, parts []string, why *traces.Why) bool {
	if a.Deps.Knowledge == nil {
		return false
	}
	lead := ""
	for _, p := range parts {
		in := a.RT.Normalizer.Normalize(p, normalization.Options{Now: now})
		if a.asksFactQuantity(in, now) {
			return false
		}
		asOf, _ := knowledgeAsOf(in, now, askedText(ctx))
		qin := a.expandAbbr(in, now)
		kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: asOf, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(qin)})
		ev, err := traces.Measure(tr, "retrieve", func() ([]contracts.Evidence, error) {
			return a.Deps.Knowledge.Retrieve(kctx, pr, qin.Raw, knowledgeK)
		})
		need := normalization.AsksOf(in.Raw)
		i := slices.IndexFunc(ev, func(e contracts.Evidence) bool { return len(need.Missing(e.Text)) == 0 })
		if err != nil || i < 0 || (need.HowLong && !normalization.Timed(ev[i].Text)) || (lead != "" && ev[i].ID != lead) {
			return false
		}
		lead = ev[i].ID
	}
	why.Execute.Reason("câu tách được %d ý nhưng mọi ý cùng đoạn dẫn đầu %s: không cần bằng chứng khác nhau, trả lời một lượt cho cả câu", len(parts), lead)
	return true
}

func knowledgeAsOf(in contracts.NormalizedInput, now time.Time, asked string) (time.Time, string) {
	return askedMark(in, now, asked, false)
}

func askedMark(in contracts.NormalizedInput, now time.Time, asked string, anywhere bool) (time.Time, string) {
	type mark struct {
		raw string
		end time.Time
	}
	var ms []mark
	add := func(raw string, _ int, end time.Time) { ms = append(ms, mark{raw, end}) }
	for _, sp := range in.SpansOf(contracts.ValuePeriod, contracts.ValueDate) {
		if _, end, err := parseBounds(sp.Value.Text, now.Location()); err == nil {
			add(sp.Raw, sp.Start, end)
		}
	}
	for _, sp := range in.SpansOf(contracts.ValueNumber) {
		if q, ok := normalization.PeriodQualifier(in.Raw, sp.Start, sp.End); ok && q.Kind == normalization.QualifierYear {
			add(q.Raw, strings.LastIndex(in.Raw[:sp.End], q.Raw), time.Date(q.Value, 12, 31, 0, 0, 0, 0, now.Location()))
		}
	}
	if today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()); len(ms) != 1 || !ms[0].end.Before(today) {
		return now, ""
	}

	fa, fm := normalization.Fold(strings.ToLower(asked)), normalization.Fold(strings.ToLower(ms[0].raw))
	if i := strings.Index(fa, fm); i < 0 || (!anywhere && !leadingMark(fa[:i])) {
		return now, ""
	}
	return ms[0].end, ms[0].raw
}

func leadingMark(prefix string) bool {
	switch normalization.Fold(strings.ToLower(strings.TrimSpace(prefix))) {
	case "", "hoi", "vao", "trong", "tu":
		return true
	}
	return false
}

type askedKey struct{}

func askedText(ctx context.Context) string { s, _ := ctx.Value(askedKey{}).(string); return s }

type conversationKey struct{}

func conversationOf(ctx context.Context) string {
	s, _ := ctx.Value(conversationKey{}).(string)
	return s
}

func noteNotice(why *traces.Why, hybrid bool, n *contracts.KnowledgeNotice) {
	prefix := ""
	if hybrid {
		prefix = "tri thức: "
	}
	vs := make([]string, len(n.Versions))
	for i, v := range n.Versions {
		vs[i] = fmt.Sprintf("v%d %s [%s, %s)", v.Version, v.Status, v.EffectiveFrom, v.EffectiveTo)
		if v.Hold != "" {
			vs[i] += " giữ lại: " + v.Hold
		}
	}
	why.Context.Reason("%s%s %q: thông báo %s — các bản người hỏi thấy: %s; không trích đoạn nào, không gọi model (BR-DOC-01)",
		prefix, n.DocumentID, n.Title, n.Kind, strings.Join(vs, "; "))
}

func (a *Ask) hybridKnowledgeError(ctx context.Context, why *traces.Why, resp *contracts.AskResponse) {
	text := a.fragment("hybrid_knowledge_error", nil)
	resp.Answer += text
	a.noteTemplateDraft(ctx, why, "tri thức: ", "hybrid_knowledge_error", text)
}

func (a *Ask) versionNotice(n *contracts.KnowledgeNotice, resp *contracts.AskResponse, hybrid bool) (string, string, contracts.Outcome) {
	vs := make([]string, len(n.Versions))
	for i, v := range n.Versions {
		vs[i] = fmt.Sprintf("v%d", v.Version)
	}
	vars := map[string]string{"title": n.Title, "reason": strings.Join(vs, ", ")}
	name, outcome := "knowledge_no_effective", contracts.OutcomeInsufficientEvidence
	if n.Kind == contracts.NoticeVersionConflict {
		name, outcome = "knowledge_version_conflict", contracts.OutcomeSourceConflict
	}
	if hybrid {
		text := a.fragment("hybrid_"+name, vars)
		resp.Answer += text
		return "hybrid_" + name, text, resp.Outcome
	}
	resp.Answer, resp.Outcome = a.render(name, vars), outcome
	resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	return name, resp.Answer, outcome
}

func (a *Ask) asksFactQuantity(in contracts.NormalizedInput, now time.Time) bool {
	if a.quantityMarker(in.Raw) == "" {
		return false
	}
	fact := a.factDimensions()
	for d := range validation.Dimensions(a.RT.Normalizer, in.Raw, now) {
		if fact[d] {
			return true
		}
	}
	return false
}

func (a *Ask) quantityMarker(text string) string {
	fact := a.factDimensions()
	var other []string
	for _, u := range a.RT.Normalizer.Units() {
		if !fact[u.Dimension] {
			other = append(other, u.Aliases...)
		}
	}
	for _, m := range a.RT.QuantityMarkers {
		for _, sp := range normalization.PhraseSpans(text, m) {
			rest := strings.TrimLeft(normalization.NFC(text)[sp[1]:], " ")
			if !slices.ContainsFunc(other, func(u string) bool { s := normalization.PhraseSpans(rest, u); return len(s) > 0 && s[0][0] == 0 }) {
				return m
			}
		}
	}
	return ""
}

func (a *Ask) factDimensions() map[string]bool {
	out := map[string]bool{}
	for _, id := range a.RT.Metrics.MetricIDs() {
		m, _ := a.RT.Metrics.Metric(id)
		if u, ok := a.RT.Normalizer.Unit(m.Unit); ok {
			out[u.Dimension] = true
		}
	}
	return out
}

func (a *Ask) factUnitWords() []string {
	var out []string
	for d := range a.factDimensions() {
		for _, u := range a.RT.Normalizer.UnitsOf(d) {
			out = append(out, u.Unit)
			out = append(out, u.Aliases...)
		}
	}
	slices.SortFunc(out, func(x, y string) int { return len(y) - len(x) })
	return out
}

func (a *Ask) valuesOf(text string, now time.Time) []contracts.Value {
	var out []contracts.Value
	for _, sp := range a.RT.Normalizer.Normalize(text, normalization.Options{Now: now}).Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			out = append(out, sp.Value)
		}
	}
	return out
}

func citations(d contracts.Draft, ev []contracts.Evidence) []contracts.Citation {
	byID := map[string]contracts.Evidence{}
	for _, e := range ev {
		byID[e.ID] = e
	}
	seen := map[string]bool{}
	var out []contracts.Citation
	for _, c := range d.Claims {
		for _, id := range c.EvidenceIDs {
			if !seen[id] {
				seen[id] = true
				out = append(out, contracts.Citation{EvidenceID: id, Source: byID[id].Source})
			}
		}
	}
	return out
}
