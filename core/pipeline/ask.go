// Package pipeline điều phối các lối vào của EAIS. File này là luồng HỎI (S0–S10).
//
// Ba luật cứng (docs/01-architecture.md §4):
//  1. Route không cần diễn đạt thì không gọi model — trả lời bằng mẫu câu của tenant.
//  2. Model không bao giờ là nguồn của con số — số đến từ nguồn sự thật, có bằng chứng.
//  3. Kiểm thất bại thì không giao câu đó.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/router"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

// MaxTextRunes là trần độ dài câu hỏi. Vượt trần là lỗi đầu vào, không phải lỗi hệ thống.
const MaxTextRunes = 2000

// knowledgeK là số đoạn tài liệu tối đa đưa cho model trong một lượt.
const knowledgeK = 3

// contextK: số đoạn tối đa của ngữ cảnh TRẢ LỜI — knowledge_k của pack khi đặt, không thì knowledgeK. Bước dò vẫn dùng knowledgeK.
// shortcut: chưa có trần TỔNG độ dài ngữ cảnh (whole_tables bật thì tệ nhất k × maxTableRunes ký tự); thêm khi đo thấy model vai ANSWER bị tràn.
func (a *Ask) contextK() int {
	if k := a.RT.Meta.KnowledgeK; k > 0 {
		return k
	}
	return knowledgeK
}

// howLongTie: câu "bao lâu" đổi đoạn đầu sang đoạn nêu khoảng thời gian chỉ khi điểm của nó ≥ howLongTie × điểm đoạn đầu.
// shortcut: ngưỡng chọn trên bộ phát triển 26/10 (đường từ khoá, ví dụ kho tri thức: đoạn đúng ở 0,87–0,96 điểm đoạn đầu tuỳ vai người hỏi; đoạn sai chủ đề ở
// 0,24–0,25) — đo lại trên bộ giữ lại và trên đường lai trước khi tin.
const howLongTie = 0.75

// KnowledgeRetriever là hợp đồng duy nhất luồng hỏi biết về RAG (CLAUDE.md §12): đưa câu hỏi, nhận
// bằng chứng người hỏi ĐƯỢC đọc. Bên trong dùng toàn văn, vector hay cách khác là việc của
// capability tri thức.
type KnowledgeRetriever interface {
	Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error)
}

// IntentFallback được hỏi SAU luật S4 và chỉ được đổi kết quả của luật sang ĐÚNG MỘT ý định tri thức (route RAG) mà nó khai; quyền,
// phạm vi, khe vẫn do router (S5) quyết. Dùng để đo các phương án S4 (docs/ROADMAP-RAG.md §10.2): dò chỉ mục tri thức (tất định) hay
// model phân loại. Fallback trả use = true để đổi, kèm độ tin cậy và lý do ghi vào vết; lỗi thì luồng giữ kết quả của luật.
type IntentFallback interface {
	Intent() string
	Fallback(ctx context.Context, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result) (use bool, conf float64, why string, err error)
}

// Deps là các nguồn dữ liệu của MỘT tenant mà luồng hỏi cần.
type Deps struct {
	Directory entityresolution.Directory
	Facts     sourceoftruth.Store
	// Knowledge, Model: chỉ mục tài liệu và gateway model cho route RAG / HYBRID. Thiếu thì route
	// đó là lỗi cấu hình, không âm thầm trả lời.
	Knowledge KnowledgeRetriever
	Model     models.Gateway
	// IntentFallback: dự phòng S4 (thử nghiệm, nil = tắt — hành vi như cũ). Xem fallbackIntent.
	IntentFallback IntentFallback
	// Rewriter: lớp viết lại câu hỏi bằng model (nil = tắt — hành vi như cũ); History: lịch sử hội thoại (nil = không đọc, không ghi). Xem hoi_thoai.go.
	Rewriter QueryRewriter
	History  ConversationHistory
	// DataVersion định danh bộ dữ liệu đang phục vụ (ví dụ băm manifest của lần nạp) — ghi vào
	// bản ghi quyết định; phát lại chỉ hợp lệ trên đúng bộ dữ liệu đó.
	DataVersion string
	// Now trả thời điểm hiện tại; nil = đồng hồ của tenant. Test truyền đồng hồ cố định.
	Now func() time.Time
}

// Ask là luồng hỏi của một tenant.
type Ask struct {
	RT   *tenant.Runtime
	Deps Deps
	// noWhy tắt phần GHI giải thích của vết (why.go) ở Handle, answerMetric và các hàm note* mà answerKnowledge gọi (S8, S9, S10) — chỉ test trong gói đặt, để so route / outcome / câu trả
	// lời giữa có vết và không có vết (C11, lệnh ca chiều 23/10). answerKnowledge vẫn tự ghi phần S7 (noteRetrieved và dòng "bản nháp bị loại ở S9 nên không đoạn nào được trích dẫn") ở cả
	// hai chế độ (nhánh RAG đang sửa hàm đó).
	noWhy bool
	// beforeDecision chạy ngay trước khi dựng Decision (nil = không làm gì) — chỉ test trong gói đặt, để GIEO lỗi vào câu giao ở đúng vị trí mà vết S10 phải bắt được
	// (V8AS-01): lỗi đặt ở đây là lỗi mà dấu vân tay ghi sớm hơn bị bỏ sót.
	beforeDecision func(resp *contracts.AskResponse)
	// afterDecision chạy ngay sau khi dựng Decision, trước bộ che (nil = không làm gì) — chỉ test trong gói đặt: gieo lỗi vào CÂU GHI TRONG BẢN GHI (Decision.Answer) mà không đổi câu trả về
	// (Response.Answer), như một lỗi nằm trong a.decision; dấu vân tay S10 lấy từ Decision.Answer nên phải thấy nó (V8AS-01).
	afterDecision func(d *traces.Decision)
}

// Outcome là kết quả một lượt kèm vết để ghi log và lưu `interactions`.
type Outcome struct {
	Response contracts.AskResponse
	Plan     contracts.RoutePlan
	// Decision là bản ghi quyết định của lượt (G6): đủ để phát lại bằng Replay.
	Decision traces.Decision
	Spans    []traces.Span
	TotalMs  int64
	// UnaccountedMs: thời gian không nằm trong chặng nào — lớn là đồng hồ đang nói dối.
	UnaccountedMs int64
}

// Handle chạy một lượt hỏi. Lỗi trả về luôn mang nhãn fault.
func (a *Ask) Handle(ctx context.Context, pr contracts.Principal, req contracts.AskRequest) (Outcome, error) {
	tr := traces.New(nil)
	now := a.now()
	var why traces.Why // giải thích từng chặng của vết (why.go): chỉ ghi lại đã quyết gì và vì sao, không điều khiển gì

	// S0 — kiểm đầu vào
	if err := validateRequest(req); err != nil {
		return Outcome{}, err
	}
	// S1 — danh tính & tenant lấy từ principal đã xác thực, không từ thân yêu cầu; dùng duy nhất Principal.Validate().
	if err := pr.Validate(); err != nil {
		return Outcome{}, err
	}
	if string(pr.TenantID) != a.RT.Meta.Tenant {
		return Outcome{}, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của runtime")
	}
	// Từ đây mọi truy vấn mang tenant (và workspace nếu có) của Principal: tầng lưu trữ đặt GUC cho RLS từ giá trị này.
	ctx = contracts.WithTenant(ctx, pr.TenantID)
	if pr.WorkspaceID != "" {
		ctx = contracts.WithWorkspace(ctx, pr.WorkspaceID)
	}
	ctx = context.WithValue(ctx, askedKey{}, req.Text)
	ctx = context.WithValue(ctx, conversationKey{}, req.ConversationID)
	var led *draftLedger // sổ bản nháp của lượt, chỉ để S10 đối chiếu với câu giao (why.go); noWhy thì không có sổ
	if !a.noWhy {
		ctx, led = withLedger(ctx)
	}
	// S2 — chuẩn hoá
	in, _ := traces.Measure(tr, "normalize", func() (contracts.NormalizedInput, error) {
		return a.RT.Normalizer.Normalize(req.Text, normalization.Options{Now: now}), nil
	})
	// S3 — nhận dạng thực thể
	res, err := traces.Measure(tr, "resolve", func() (contracts.Resolution, error) {
		return entityresolution.Resolve(ctx, a.Deps.Directory, in)
	})
	if err != nil {
		return Outcome{}, err
	}
	// S4 — ý định (lớp viết lại, nếu bật, chạy trong chặng này: nó đổi S2–S4 của lượt khi câu viết lại được dùng)
	var rw rewritten
	cls, err := traces.Measure(tr, "intent", func() (intent.Result, error) {
		r := a.RT.Intents.Classify(in, res, now)
		f := a.Deps.IntentFallback
		probe := func(r intent.Result) (intent.Result, error) {
			// dò chỉ mục chỉ bằng vai có capability của ý định tri thức, như lượt tri thức (Q11)
			def, _ := a.RT.Intents.Def(f.Intent())
			return a.fallbackIntent(ctx, now, a.RT.Policy.Holding(pr, def.Capability), in, r, f)
		}
		// Tất định trước (P2): câu mở hội thoại mà luật không nhận ra thì dò chỉ mục TRƯỚC; dò bắt được thì không gọi model. Câu nối tiếp (có lịch sử) thì
		// viết lại trước — câu gốc thiếu ngữ cảnh, dò bằng nó dễ trúng đoạn lạc. Đo 26/10 trên bộ phát triển: viết lại trước dò đổi 2 câu đã đúng thành sai.
		probed := false
		if f != nil && r.Intent.Name == "" && a.Deps.Rewriter != nil {
			hist, err := a.hasHistory(ctx, pr, req.ConversationID)
			if err != nil {
				return intent.Result{}, err
			}
			if !hist {
				if r, err = probe(r); err != nil || r.Intent.Name != "" {
					return r, err
				}
				probed = true
			}
		}
		var err error
		if rw, err = a.rewrite(ctx, now, pr, req.ConversationID, in, res, r); err != nil {
			return intent.Result{}, err
		}
		in, res = rw.in, rw.res
		if f != nil && !rw.used && !probed {
			return probe(rw.cls)
		}
		return rw.cls, nil
	})
	if err != nil {
		return Outcome{}, err
	}
	// Mọi đường hỏi lại về Ý ĐỊNH (hoà nhau, thiếu thuật ngữ, hỏi lại nghĩa số liệu) chỉ kể ý định người hỏi có quyền; không còn ý định nào thì như câu không khớp (từ chối như cũ) —
	// không lộ nhãn ý định cho người không có capability (CLAUDE.md §21, S4AS-08)
	unseen := func(n string) bool {
		d, _ := a.RT.Intents.Def(n)
		return d.Capability != "" && !a.RT.Policy.Allows(pr, d.Capability)
	}
	cls.Ambiguous = slices.DeleteFunc(slices.Clone(cls.Ambiguous), unseen)
	cls.NeedTerm = slices.DeleteFunc(slices.Clone(cls.NeedTerm), unseen)
	cls.NeedMeaning = slices.DeleteFunc(cls.NeedMeaning, unseen)
	// S5 — route
	var lineageErr error
	lineage := func(e contracts.EntityRef) []string {
		keys, err := entityresolution.Lineage(ctx, a.Deps.Directory, e.ID)
		if err != nil {
			lineageErr = err
		}
		return keys
	}
	plan, _ := traces.Measure(tr, "route", func() (contracts.RoutePlan, error) {
		return router.Route(a.RT.Intents, cls, in, pr, a.RT.Policy, a.RT.Router, lineage), nil
	})
	if lineageErr != nil {
		// Không đọc được danh mục thì không kết luận được quyền — lỗi hạ tầng, không mở toang.
		return Outcome{}, lineageErr
	}
	routed := plan // kế hoạch NGUYÊN VĂN của router, trước khi luồng hỏi có thể ghi đè (chỉ để giải thích vết)
	// Câu hỏi lại giải thích thêm khi câu nêu nhiều mốc thời gian / ngày hỏng, và khi câu xác nhận nêu nhiều con số
	// khác nhau: không xác nhận con số nào thay người hỏi (P5).
	notes := a.unclearNotes(cls.Unclear, now.Location())
	names := mentionsOf(res)
	claims := a.confirmClaims(plan, in, names)
	rival, doubt := len(claims.values) > 1, len(claims.doubts) > 0
	if rival || doubt {
		plan.Route, plan.Template, plan.Outcome, plan.Steps = contracts.RouteClarification, "clarify_missing", contracts.OutcomeClarificationRequired, nil
	}
	if rival {
		plan.Intent.Missing = append(slices.Clone(plan.Intent.Missing), "claimed")
		plan.Reason = "câu xác nhận nêu nhiều con số khác nhau"
		notes = append(notes, "Câu hỏi nêu nhiều con số khác nhau; mỗi lượt chỉ xác nhận được một con số.")
	}
	if doubt {
		// mốc thời gian người hỏi viết bằng chữ mà bộ chuẩn hoá không đọc được (hay không khớp kỳ đã đọc): kỳ của câu có thể KHÁC kỳ họ nói,
		// nên không phán quyết "Đúng." / "Không." cho một kỳ khác (P5)
		plan.Intent.Missing = append(slices.Clone(plan.Intent.Missing), "period")
		plan.Reason = "câu xác nhận nêu mốc thời gian không đọc được"
		notes = append(notes, "Chưa đọc được mốc thời gian: "+strings.Join(claims.doubts, ", ")+". Bạn cho biết ngày hoặc khoảng ngày cụ thể.")
	}
	group := len(claims.groups) > 0
	if group {
		// "bể 2 500 lít": 2.500 L, hay bể 2 với 500 L? "lu 2 850 lít": lu 2 với 850 L, hay lu với 2.850 L? Hệ không phán quyết theo một cách đọc
		// tự chọn, cũng không bỏ lượng im lặng (P5; D-OP-9)
		plan.Route, plan.Outcome = contracts.RouteClarification, contracts.OutcomeClarificationRequired
		plan.Template, plan.Steps = "clarify_missing", nil
		if !slices.Contains(plan.Intent.Missing, "claimed") { // câu nêu nhiều con số khác nhau đã khai khe này
			plan.Intent.Missing = slices.Concat(plan.Intent.Missing, []string{"claimed"})
		}
		plan.Reason = "câu xác nhận có nhóm số chưa phân định"
		notes = append(notes, "Chưa rõ cách đọc \""+strings.Join(claims.groups, "\", \"")+"\": một lượng, hay số hiệu đứng trước một lượng? Bạn viết lại con số liền (không dấu cách) hoặc có dấu chấm ngăn nghìn.")
	}

	resp := contracts.AskResponse{
		Route: plan.Route, Outcome: plan.Outcome, Intent: plan.Intent.Name, PackVersion: a.RT.PackVersion, TraceID: uuid.NewString(),
	}
	vars := map[string]string{"reason": plan.Reason}
	var ci clarifyInfo // cách dựng danh sách ứng viên của câu hỏi lại (chỉ để giải thích vết)
	// Phạm vi dữ liệu của câu hỏi lại và của vết chỉ do vai đọc được số liệu thoả (Q11): vai phạm vi rộng mà không có quyền đọc không cho mượn phạm vi
	reader := a.RT.Policy.Holding(pr, policy.CapMetricsRead)

	// Từ đây chỉ dùng plan.Intent: ý định SAU khi router đã kiểm quyền và gỡ mơ hồ.
	switch plan.Route {
	case contracts.RouteClarification:
		asked := append(slices.Clone(cls.Candidates), cls.Unclear.Entities...)
		visible, hidden := a.visibleCandidates(ctx, reader, asked)
		ci = clarifyInfo{used: true, before: asked, shown: visible, hidden: hidden}
		if rival || doubt {
			// hỏi lại về CON SỐ hay MỐC THỜI GIAN: thực thể đã rõ (router đã gỡ bí danh mơ hồ), nên không kể ra máy ứng viên nào
			visible = nil
			ci.shown, ci.suppressed = nil, "câu hỏi lại về con số hay mốc thời gian, thực thể đã rõ (router đã gỡ bí danh mơ hồ)"
		}
		if group {
			visible, ci.shown, ci.suppressed = nil, nil, "câu hỏi lại về cách đọc nhóm số, thực thể đã rõ (router đã gỡ bí danh mơ hồ)"
		}
		missing, cands := a.clarificationDetails(plan.Intent, visible, notes)
		resp.Clarification = &contracts.Clarification{Missing: plan.Intent.Missing, Candidates: visible}
		vars["missing"], vars["candidates"], vars["options"] = missing, cands, a.intentOptions(slices.Concat(cls.Ambiguous, cls.NeedTerm, cls.NeedMeaning))
		var unsupported []string // câu mang nghĩa hệ chưa hỗ trợ: mỗi nghĩa một câu do pack viết (D-OP-18 = c)
		for _, u := range cls.Unsupported {
			unsupported = append(unsupported, a.render(u.Template, nil))
		}
		vars["unsupported_note"] = strings.Join(unsupported, " ")
		resp.Answer = a.render(plan.Template, vars)
		a.noteTemplateDraft(ctx, &why, "", plan.Template, resp.Answer)
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionClarify}
		resp.Clarification.Question = resp.Answer
	case contracts.RouteReject, contracts.RouteHumanEscalation:
		resp.Answer = a.render(plan.Template, vars)
		a.noteTemplateDraft(ctx, &why, "", plan.Template, resp.Answer)
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	case contracts.RouteSQLQuery, contracts.RouteCalculation, contracts.RouteHybrid:
		if err := a.answerMetric(ctx, tr, now, &plan, in, names, plan.Intent, &resp, vars, &why); err != nil {
			return Outcome{}, err
		}
		// HYBRID: số liệu từ fact (đã kiểm) + phần quy trình từ tài liệu. Phần số liệu không ra
		// được câu trả lời thì không nối thêm tài liệu vào.
		if plan.Route == contracts.RouteHybrid && resp.Outcome == contracts.OutcomeResolved {
			kdef, _ := a.RT.Intents.Def(cls.Knowledge)
			// câu TRUY XUẤT của phần tri thức chỉ gồm vế mang ý định tri thức (knowledgePart; không tách được thì cả câu); ngày hỏi tài liệu, câu đưa model và S9
			// kiểm số vẫn theo câu gốc — riêng S9 kiểm đối tượng theo vế tri thức (kin). Model sinh câu của ứng dụng không nhận phần này (Request.Hybrid).
			kin := in
			if part := knowledgePart(in.Raw, kdef.Keywords); part != "" {
				kin = a.RT.Normalizer.Normalize(part, normalization.Options{Now: now})
				why.Execute.Reason("tri thức: chỉ vế mang từ khoá của ý định %s đi truy xuất: %s", kdef.Name, contracts.Quote(part))
			}
			if err := a.answerKnowledge(ctx, tr, now, a.RT.Policy.Holding(pr, kdef.Capability), in, kin, kdef.Template, &resp, true, "", &why); err != nil {
				return Outcome{}, err
			}
		} else if plan.Route == contracts.RouteHybrid {
			a.noteHybridSkipped(&why, resp.Outcome)
		}
	case contracts.RouteRAG:
		def, _ := a.RT.Intents.Def(plan.Intent.Name)
		kpr := a.RT.Policy.Holding(pr, def.Capability)
		if len(rw.parts) > 1 {
			err = a.answerParts(ctx, tr, now, kpr, rw.parts, "câu viết lại của model ở S4", plan.Template, &resp, &why)
		} else if parts := normalization.SplitQuestions(in.Raw); len(parts) > 1 && !a.sameLead(ctx, tr, now, kpr, parts, &why) {
			err = a.answerParts(ctx, tr, now, kpr, parts, "tách tất định: các vế nối bằng “và” / “,” / “?”, mỗi vế có chữ hỏi", plan.Template, &resp, &why)
		} else {
			err = a.answerKnowledge(ctx, tr, now, kpr, in, in, plan.Template, &resp, false, "", &why)
		}
		// ý của câu viết lại không qua rào: nói rõ còn ý chưa có tài liệu — KHÔNG chép chữ model viết ra câu giao (P3: chữ đó chưa được kiểm như câu trả lời)
		if err == nil && resp.Outcome == contracts.OutcomeResolved && len(rw.dropped) > 0 {
			resp.Answer += fmt.Sprintf("\nCòn %d ý khác trong câu hỏi: %s", len(rw.dropped), a.render("no_knowledge", nil))
		}
		if err != nil {
			return Outcome{}, err
		}
	default:
		// DIRECT_LLM, FULL_TEXT_SEARCH, TOOL, WORKFLOW, AGENT cần capability chưa nối vào luồng này. Báo đúng là
		// lỗi cấu hình/mã thay vì giả vờ trả lời.
		return Outcome{}, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("route %s chưa có capability trong luồng hỏi", plan.Route))
	}
	// Vết do chính người hỏi đọc lại: với người không toàn quyền, khoá / tên thực thể ngoài phạm vi của họ được che ở MỘT chỗ cho mọi bề mặt —
	// mọi dòng giải thích và Decision.Entities / Slots (C9, scope_redact.go). Che TRƯỚC Compact: cắt dòng có thể cắt dở một khoá. Dựng ngay sau switch (trước khối giải thích) vì draftLedger.settle cần nó.
	red := a.newScopeRedactor(ctx, reader, req.Text, entityRefs(res, cls, ci, routed, plan)...)
	if !a.noWhy {
		why.Normalize = explainNormalize(in)
		// tên và loại thực thể chỉ kể cho người có phạm vi dữ liệu không hạn chế (vai phạm vi "all"): vết do chính người hỏi đọc không được lộ
		// chúng cho thực thể ngoài phạm vi, và không tra danh mục thêm lần nào để biết thực thể nào ngoài phạm vi
		why.Resolve = explainResolve(in, res, routed.Narrowed, ci, a.RT.Policy.InScope(reader, nil))
		why.Intent = explainIntent(cls, ci)
		why.Route = a.explainRoute(routed, plan)
		led.settle(&why, red) // S8: dòng bản nháp ở dạng cuối — che phạm vi TRƯỚC rồi mới cắt đoạn đầu (V8AS-02)
	}
	// Câu mang bí mật mà bộ làm sạch nhận ra — ở câu gốc HOẶC ở câu đã gấp ký tự — thì không trích chữ nào của câu vào giải thích. Phải nhìn cả hai: mẫu che
	// neo bằng `\b` (Go chỉ coi chữ, số, gạch dưới ASCII là "chữ"), nên token đứng ngay sau một chữ x toàn chiều rộng (hay ký hiệu lít, số hay gạch dưới toàn chiều
	// rộng) có ranh giới từ ở câu gốc mà mất ranh giới ở in.Raw, nơi ký tự đó đã gấp thành chữ ASCII dính liền; ngược lại khoá viết bằng chữ toàn chiều rộng
	// chỉ nhận ra ở in.Raw. Chữ trích từ in.Raw đi vào vết bền, nơi SanitizeRecord chỉ thấy dạng đã gấp nên cũng không che được.
	if traces.Sanitize(in.Raw) != in.Raw || traces.Sanitize(req.Text) != req.Text || slices.ContainsFunc(cls.Why.Reasons, func(l string) bool { return traces.Sanitize(l) != l }) {
		why = why.WithholdQuoted()
	}
	if a.beforeDecision != nil {
		a.beforeDecision(&resp)
	}
	d := a.decision(pr, now, req.Text, in, res, plan.Intent, resp)
	if a.afterDecision != nil {
		a.afterDecision(&d)
	}
	red.decision(&d)
	var histErr error
	// chỉ lượt route TRI THỨC vào lịch sử: câu giao của lượt số liệu / HYBRID mang số nghiệp vụ, không được theo lớp viết lại ra dịch vụ ngoài
	if h := a.Deps.History; h != nil && plan.Route == contracts.RouteRAG { // ghi câu hỏi gốc + câu giao cho lớp viết lại của các lượt sau
		histErr = h.Append(ctx, pr.TenantID, pr.ID, req.ConversationID, Turn{Question: req.Text, Answer: resp.Answer})
	}
	if !a.noWhy {
		if histErr != nil { // câu trả lời vẫn giao: lịch sử chỉ phục vụ lớp viết lại, lỗi của nó ghi vết, không làm hỏng lượt
			why.Respond.Reason("không ghi được lượt vào lịch sử hội thoại (%s)", contracts.FaultOf(histErr))
		}
		// S10: dấu vân tay của CHÍNH câu giao đã chốt (Decision.Answer, chữ nằm trong bản ghi) — ghi SAU khi Decision dựng xong, không sớm hơn: một bước nào cắt hay đổi câu giao
		// giữa chừng (vd ngay trước a.decision) thì dấu vân tay ghi sớm vẫn là của câu CŨ, và bảng vết nói "câu giao trùng bản nháp" trong khi câu đã khác (V8AS-01)
		a.noteDelivered(&why, d.Answer, led)
		d.Why = finalWhy(why, red)
	}
	return Outcome{
		Response: resp, Plan: plan, Decision: d,
		Spans: tr.Spans(), TotalMs: tr.TotalMs(), UnaccountedMs: tr.Unaccounted(),
	}, nil
}

// codeVersion là phiên bản mã chạy lượt này: bản sửa VCS do `go build` ghi vào binary (kèm
// "+dirty" khi cây có sửa chưa commit); không có thì phiên bản module, thường là "(devel)".
var codeVersion = func() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "(unknown)"
	}
	rev, dirty := "", false
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return bi.Main.Version
	}
	if dirty {
		rev += "+dirty"
	}
	return rev
}()

// decision ghi lại quyết định của lượt ở dạng phẳng (traces.Decision).
func (a *Ask) decision(pr contracts.Principal, now time.Time, question string, in contracts.NormalizedInput,
	res contracts.Resolution, it contracts.Intent, resp contracts.AskResponse) traces.Decision {

	d := traces.Decision{
		TraceID: resp.TraceID, Tenant: string(pr.TenantID), Principal: pr.ID, Kind: string(pr.Kind), Roles: pr.Roles,
		Attributes: pr.Attributes, Now: now, PackVersion: a.RT.PackVersion, CodeVersion: codeVersion,
		DataVersion: a.Deps.DataVersion, Question: question,
		Intent: it.Name, Route: string(resp.Route), Outcome: string(resp.Outcome), Answer: resp.Answer,
	}
	for _, sp := range in.Spans {
		d.Normalized = append(d.Normalized, fmt.Sprintf("%s:%s=%s", sp.Kind, sp.Raw, valueText(sp.Value)))
	}
	for _, raw := range in.InvalidDates { // ngày hỏng không có span, nhưng là một phần của vết chuẩn hoá (P8)
		d.Normalized = append(d.Normalized, fmt.Sprintf("%s:%s=invalid", contracts.ValueDate, raw))
	}
	for _, e := range res.Entities {
		d.Entities = append(d.Entities, e.ID)
	}
	for _, m := range res.Ambiguous {
		ids := make([]string, 0, len(m.Candidates))
		for _, c := range m.Candidates {
			ids = append(ids, c.ID)
		}
		d.Entities = append(d.Entities, "?"+strings.Join(ids, "|"))
	}
	names := make([]string, 0, len(it.Slots))
	for n := range it.Slots {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		s, v := it.Slots[n], it.Slots[n].Text
		switch {
		case s.Entity != nil:
			v = s.Entity.ID
		case s.Value != nil:
			v = valueText(*s.Value)
		}
		d.Slots = append(d.Slots, n+"="+v)
	}
	for _, m := range it.Missing {
		d.Slots = append(d.Slots, m+"=?")
	}
	for _, c := range resp.Citations {
		d.Evidence = append(d.Evidence, c.EvidenceID)
	}
	d.Verdict = fmt.Sprintf("%t|%s", resp.Verdict.Pass, resp.Verdict.Action)
	for i, v := range resp.Verdict.Violations {
		sep := ","
		if i == 0 {
			sep = "|"
		}
		d.Verdict += sep + v.Code
	}
	return d
}

func valueText(v contracts.Value) string {
	s := v.Number + v.Unit + v.Text
	if v.Approx {
		s += "~"
	}
	return s
}

// Replay chạy lại một lượt từ bản ghi quyết định — cùng câu hỏi, cùng người hỏi, cùng đồng hồ —
// và trả tên các chặng ra khác bản ghi (rỗng = tái lập đúng). Khác phiên bản pack hoặc dữ liệu thì
// không phát lại (lỗi đầu vào): khác đầu vào mà ra khác là đúng, không phải lệch.
func (a *Ask) Replay(ctx context.Context, d traces.Decision) ([]string, error) {
	if d.PackVersion != a.RT.PackVersion || d.DataVersion != a.Deps.DataVersion {
		return nil, contracts.Errorf(contracts.FaultInput, "phát lại cần đúng phiên bản pack và dữ liệu đã ghi")
	}
	re := *a
	re.Deps.Now = func() time.Time { return d.Now }
	re.Deps.History = nil  // phát lại không ghi vào lịch sử hội thoại
	re.Deps.Rewriter = nil // phát lại không gọi model: lượt đã dùng câu viết lại sẽ lệch ở S2–S4 và Diff báo ra — không im lặng, không tốn tiền
	pr := contracts.Principal{ID: d.Principal, TenantID: contracts.TenantID(d.Tenant), Kind: contracts.PrincipalKind(d.Kind),
		Roles: d.Roles, Attributes: d.Attributes}
	out, err := re.Handle(ctx, pr, contracts.AskRequest{ConversationID: "replay", MessageID: d.TraceID, Text: d.Question})
	if err != nil {
		return nil, err
	}
	return traces.Diff(d, out.Decision), nil
}

// answerMetric chạy S6–S9 cho câu hỏi số liệu: truy vấn nguồn sự thật, dựng câu bằng mẫu,
// rồi kiểm số trong câu với bằng chứng.
func (a *Ask) answerMetric(ctx context.Context, tr *traces.Trace, now time.Time, plan *contracts.RoutePlan,
	in contracts.NormalizedInput, names []mention, it contracts.Intent, resp *contracts.AskResponse, vars map[string]string, why *traces.Why) error {

	entitySlot, metric := firstEntitySlot(it), it.Slots["metric"].Text
	ids, err := entityresolution.Expand(ctx, a.Deps.Directory, entitySlot.Entity.ID)
	if err != nil {
		return err
	}
	from, to, err := periodBounds(it, now)
	if err != nil {
		return err
	}

	// S6 — thực thi
	result, err := traces.Measure(tr, "execute", func() (sourceoftruth.Result, error) {
		if cm := it.Slots["compare_metric"].Text; cm != "" { // câu so sánh hai nghĩa
			return a.RT.Metrics.Compare(ctx, a.Deps.Facts, metric, cm, ids, from, to)
		}
		if _, derived := a.RT.Metrics.Derived(metric); derived { // CALCULATION, hoặc phần số liệu của HYBRID
			return a.RT.Metrics.Derive(ctx, a.Deps.Facts, metric, ids, from, to)
		}
		return a.RT.Metrics.Query(ctx, a.Deps.Facts, sourceoftruth.MetricQuery{Metric: metric, EntityIDs: ids, From: from, To: to})
	})
	if err != nil {
		return err
	}
	// S7 — gói bằng chứng
	pkg := contracts.ContextPackage{Evidence: result.Evidence, Conflicts: result.Conflicts}
	resp.Conflicts = result.Conflicts
	prefix := ""
	if plan.Route == contracts.RouteHybrid {
		prefix = "số liệu: "
	}
	// S7 ghi lúc trả về, khi gói ngữ cảnh đã là gói CUỐI (có thể đã thêm số của người hỏi và các chỉ số khác cùng kỳ)
	if !a.noWhy {
		defer func() { a.noteMetricContext(why, prefix, result, pkg, entitySlot.Entity.Key, len(ids)) }()
	}
	for _, e := range result.Evidence {
		resp.Citations = append(resp.Citations, contracts.Citation{EvidenceID: e.ID, Source: e.Source})
	}

	vars["metric_label"] = a.metricLabel(metric)
	vars["entity_name"], vars["entity_key"] = entitySlot.Entity.Name, entitySlot.Entity.Key
	vars["period"] = displayPeriod(from, to)
	if def, ok := a.RT.Intents.Def(it.Name); ok && def.Assumption != "" {
		// trả lời theo ý định chung: MỌI câu trả lời (có số, chưa có dữ liệu, chờ đối soát) nói rõ đã hiểu câu hỏi là gì (D-OP-15 (i))
		vars["assumption_note"] = " " + def.Assumption
	}

	switch {
	case result.NeedsReview:
		// Nguồn ngang thẩm quyền nói khác nhau: không đưa ra con số nào như thể là sự thật.
		plan.Route, plan.Template = contracts.RouteHumanEscalation, "needs_review"
		resp.Route = plan.Route
		var reasons []string
		for _, c := range result.Conflicts {
			if c.NeedsReview {
				reasons = append(reasons, c.Reason)
			}
		}
		vars["reason"] = strings.Join(reasons, "; ")
		// lý do THẬT của việc ghi đè route mà vết S5 kể (C8, lệnh ca chiều 23/10) — không giữ lý do của router ("ý định … khớp luật")
		plan.Reason = "nguồn ngang thẩm quyền lệch quá dung sai, cần người duyệt: " + vars["reason"]
		resp.Answer = a.render("needs_review", vars)
		a.noteTemplateDraft(ctx, why, prefix, "needs_review", resp.Answer)
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionEscalate}
		resp.Outcome = contracts.OutcomeHumanReviewRequired
		return nil
	case result.Total == nil:
		resp.Answer = a.render("no_data", vars)
		a.noteTemplateDraft(ctx, why, prefix, "no_data", resp.Answer)
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		resp.Outcome = contracts.OutcomeInsufficientEvidence
		return nil
	}

	vars["value"] = displayNumber(result.Total.Number)
	vars["unit"] = a.unitLabel(result.Total.Unit)
	if result.Approx {
		vars["approx_note"] = a.RT.Templates["approx_note"]
	}
	// Claim đủ bộ cho MỌI con số sẽ có trong câu (G5): số chính trỏ về bằng chứng phép tính của chính
	// truy vấn này — phép tính chạy trên tập thực thể của chủ thể được hỏi.
	subject, period := entitySlot.Entity.ID, sourceoftruth.PeriodKey(from, to)
	stampSubject(pkg.Evidence, subject)
	claims := []contracts.Claim{{Subject: subject, Metric: result.Metric, Period: period, Value: result.Total,
		Source: "calculation", EvidenceIDs: []string{"calc:" + result.Metric}}}
	compare := it.Slots["compare_metric"].Text
	if compare != "" {
		// hai vế hiện trong câu: mỗi vế một claim, trỏ về bằng chứng phép tính của chính vế đó
		vars["left_label"], vars["right_label"] = a.metricLabel(metric), lowerFirst(a.metricLabel(compare))
		for _, side := range []struct{ id, key string }{{metric, "left_value"}, {compare, "right_value"}} {
			for _, e := range result.Evidence {
				if e.ID == "calc:"+side.id && len(e.Values) == 1 {
					v := e.Values[0]
					vars[side.key] = displayNumber(v.Number)
					claims = append(claims, contracts.Claim{Subject: subject, Metric: side.id, Period: period, Value: &v,
						Source: "calculation", EvidenceIDs: []string{e.ID}})
				}
			}
		}
	}
	items, itemClaims := a.conflictItems(result.Conflicts)
	claims = append(claims, itemClaims...)
	if len(items) > 0 {
		// Kê giá trị của nguồn KHÔNG được chọn, kèm nhãn — người đọc thấy ERP nói gì, không chỉ
		// biết "có lệch". Nhiều chỗ lệch (tổng theo dự án) thì kê 3 rồi gộp phần còn lại.
		shown := items
		if len(shown) > 3 {
			shown = items[:3]
			vars["count"] = strconv.Itoa(len(items) - 3)
			vars["conflict_more"] = a.fragment("conflict_more", vars)
			count := contracts.Value{Number: vars["count"]}
			pkg.Evidence = append(pkg.Evidence, contracts.Evidence{ID: "count:conflicts", Kind: contracts.EvidenceCalculation,
				Text: "số chỗ lệch không kê ra", Values: []contracts.Value{count}, Source: contracts.SourceRef{SourceType: "calculation"},
				Subject: subject, Metric: "conflict_count", Period: period})
			claims = append(claims, contracts.Claim{Subject: subject, Metric: "conflict_count", Period: period, Value: &count,
				Source: "calculation", EvidenceIDs: []string{"count:conflicts"}})
		}
		vars["conflicts"] = strings.Join(shown, "; ")
		vars["conflict_note"] = a.fragment("conflict_note", vars)
	}
	ignore := []string{entitySlot.Entity.Name, entitySlot.Entity.Key}
	tmpl := plan.Template
	withheld := "" // chiều của claim chưa giải được: câu xác nhận chỉ được trả số, không phán quyết (ADR-0009)
	claimed, confirm := a.claimedValue(in, names, metric)
	if confirm && compare == "" {
		def, _ := a.RT.Metrics.Metric(metric)
		subj, err := a.subjectOf(ctx, entitySlot.Entity.ID)
		if err != nil {
			return err
		}
		if withheld = a.verdictGap(in, names, it, def, claimed, subj, result.UsedSources); withheld != "" {
			plan.Reason = "câu xác nhận chưa giải đủ chiều: " + withheld
		}
	}
	if confirm && compare == "" && withheld == "" {
		// Câu xác nhận: so BẰNG TUYỆT ĐỐI với số có thẩm quyền, rồi kê các nghĩa khác cùng kỳ
		// (mỗi số kèm nhãn của nó) — "4k" có thể là số báo cáo, không phải số xuất kho.
		tmpl = "confirm_no"
		if c, err := decimal.Cmp(claimed.Number, result.Total.Number); err == nil && c == 0 {
			tmpl = "confirm_yes"
		}
		vars["claimed"] = displayNumber(claimed.Number) + " " + a.unitLabel(claimed.Unit)
		ignore = append(ignore, vars["claimed"]) // số của người hỏi, không phải claim của hệ thống
		// Số của người hỏi vẫn có claim — nguồn là chính câu hỏi, không phải dữ liệu.
		pkg.Evidence = append(pkg.Evidence, contracts.Evidence{ID: "question", Kind: contracts.EvidenceQuestion, Text: in.Raw,
			Values: []contracts.Value{claimed}, Source: contracts.SourceRef{SourceType: "question"}, Subject: subject, Metric: metric, Period: period})
		claims = append(claims, contracts.Claim{Subject: subject, Metric: metric, Period: period, Value: &claimed,
			Source: "question", EvidenceIDs: []string{"question"}})
		others, ev, otherClaims := a.otherMetrics(ctx, metric, ids, from, to, subject)
		if others != "" {
			vars["others"] = others
			vars["others_note"] = a.fragment("others_note", vars)
		}
		pkg.Evidence = append(pkg.Evidence, ev...)
		claims = append(claims, otherClaims...)
	}
	_, base := a.RT.Metrics.Metric(metric)
	if !a.noWhy {
		a.noteGate(why, gate{in: in, metric: metric, base: base, confirming: a.confirming(in.Raw), confirm: confirm, compare: compare != "", withheld: withheld,
			tmpl: tmpl, claimed: claimed, total: result.Total, subject: entitySlot.Entity.Key, used: result.UsedSources})
	}
	// S8 — dựng câu bằng mẫu của tenant (route số liệu không gọi model)
	text := a.render(tmpl, vars)
	if withheld != "" {
		text += a.fragment("confirm_withheld", vars)
	}
	draft := contracts.Draft{Text: text, FromTemplate: true, Claims: claims}
	used := tmpl // mẫu THẬT đã dùng: câu xác nhận đổi tmpl, câu giữ phán quyết còn nối thêm mẩu confirm_withheld
	if withheld != "" {
		used += " + confirm_withheld"
	}
	a.noteTemplateDraft(ctx, why, prefix, used, draft.Text)

	// S9 — kiểm: số có trong bằng chứng (lớp lọc đầu), rồi mỗi số ràng buộc đủ sáu chiều.
	violations, _ := traces.Measure(tr, "validate", func() ([]contracts.Violation, error) {
		v := validation.Fidelity(a.RT.Normalizer, draft, pkg, ignore, now)
		return append(v, validation.BindClaims(draft.Text, ignore[:2], draft.Claims, pkg.Evidence)...), nil
	})
	if len(violations) > 0 {
		a.noteRejected(ctx, why, prefix, draft.Text)
		resp.Answer = a.render("fallback_unverified", vars)
		resp.Verdict = contracts.Verdict{Pass: false, Violations: violations, Action: contracts.ActionFallback}
		resp.Outcome = contracts.OutcomeSystemFailure // câu không kiểm được thì không giao như thành công
		return nil
	}
	resp.Answer = draft.Text
	resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	resp.Outcome = contracts.OutcomeResolved
	return nil
}

// answerKnowledge chạy S6–S9 cho câu hỏi tri thức: truy xuất đoạn tài liệu người hỏi được đọc (pr chỉ mang các vai có capability của
// ý định tri thức — Policy.Holding: ACL / phạm vi tài liệu không được thoả bằng vai không có quyền đọc, Q11), cho
// model diễn đạt, rồi kiểm — claim gắn bằng chứng, số có trong bằng chứng, không lượng nghiệp vụ
// nào lấy từ tài liệu. hybrid = phần quy trình nối sau câu số liệu đã RESOLVED: phần này hỏng thì
// chỉ bỏ phần này kèm ghi chú, không làm hỏng phần số liệu đã kiểm. part là nhãn ý trong vết khi đây là một ý của câu hỏi nhiều ý ("ý 2: "; xem answerParts).
// query là câu dùng để TRUY XUẤT (chủ đề + câu truy vấn): vế tri thức của câu HYBRID, còn lại chính là in.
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
	// Câu hỏi đòi LƯỢNG nghiệp vụ ("bao nhiêu lít dầu") mà chỉ có tài liệu: tài liệu không phải
	// nguồn của số liệu (P4) — không gọi model, báo thiếu bằng chứng.
	if !hybrid && a.asksFactQuantity(in, now) {
		a.noteQuantityExit(why, in, now)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
		return nil
	}
	if a.Deps.Knowledge == nil || a.Deps.Model == nil {
		return contracts.Errorf(contracts.FaultCode, "route tri thức cần chỉ mục tài liệu và gateway model")
	}
	// Chế độ trả lời của pack (answer_mode bang_chung_va_kien_thuc_nghe): model trả ý có kiểu; không có bằng chứng đạt thì trả lời bằng kiến thức nghề
	// có nhãn thay cho "không có". Phần tri thức của HYBRID giữ chế độ cũ (câu có vế số liệu nghiệp vụ không ra model — D-RAG-08).
	expert := a.RT.Meta.ExpertMode() && !hybrid
	// Câu hỏi mang số (validation.AsksNumber — luật của ý kiến thức nghề: chữ số, số / lượng / mã S2 đọc ra, ký hiệu, từ chỉ số mọi cách viết, "không" /
	// "tư" ở chỗ của số; thêm từng từ gõ không dấu) thì chỉ bằng
	// chứng xác nhận được số đó: ý kiến thức nghề không nguồn trỏ được tới số của câu hỏi mà không cần nhắc lại chữ số ("mức anh chị nêu là chuẩn", "nhiệt độ phòng như
	// anh chị nêu là ngưỡng") — S9 không kiểm được nghĩa (soát bước 10 vòng 1, CHẶN-4). Lượt đó đi chế độ chỉ bằng chứng. Xét cả câu người gõ lẫn câu
	// đưa model (câu viết lại có thể mang số của lượt trước).
	if expert && (validation.AsksNumber(a.RT.Normalizer, askedText(ctx), now) || validation.AsksNumber(a.RT.Normalizer, in.Raw, now)) {
		expert = false
		if !a.noWhy {
			why.Generate.Reason("%scâu hỏi mang số: chế độ %s không áp — chỉ bằng chứng xác nhận được số, lượt này trả lời chỉ bằng chứng", part,
				a.RT.Meta.AnswerMode)
		}
	}
	// Lượt nối tiếp: câu hỏi không mang số nhưng các lượt trước (cùng cửa sổ lớp viết lại đọc) mang số — lớp viết lại tắt hay bỏ mất số thì model không
	// thấy số mà vẫn "xác nhận" mù được ("Đúng vậy, mức đó là chuẩn"). Đọc lịch sử lỗi thì cũng không áp (đóng khi lỗi).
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
	// S6 — truy xuất (tenant + ACL tài liệu do capability tri thức kiểm)
	// Mốc người hỏi nêu quyết bản tài liệu. HYBRID: mốc thường là kỳ của phần số liệu ("EX-03 ngày 19/10 … rồi quy trình …"), quy trình áp dụng là bản hiệu
	// lực vào mốc đó — nên mốc ở đâu trong câu cũng tính; câu tri thức thuần chỉ tính mốc mở đầu câu (askedMark)
	asOf, mark := askedMark(in, now, askedText(ctx), hybrid)
	var rep contracts.RetrievalReport
	qin := a.expandAbbr(query, now) // truy xuất bằng câu đã mở viết tắt của pack
	ev, err := traces.Measure(tr, "retrieve", func() ([]contracts.Evidence, error) {
		// WholeTables (theo pack): hàng bảng trong ngữ cảnh trả lời thành cả bảng — câu liệt kê / cộng / so cột cần đủ hàng (bước dò không đặt cờ)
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
		case errors.As(err, &n): // không phải lỗi hệ thống: nói rõ cho người hỏi (BR-DOC-01)
			noteExecute(why, prefix, rep, nil, a.contextK())
			why.Execute.Reason("%sdừng ở thông báo phiên bản của tài liệu %s: không trả đoạn nào (các bản ở S7)", prefix, n.DocumentID)
			noteNotice(why, hybrid, n)
			name, text, outcome := a.versionNotice(n, resp, hybrid)
			why.Generate.Reason("%sdừng ở thông báo phiên bản, model không được gọi: kết cục %s (mẫu câu %s)", prefix, outcome, name)
			a.noteTemplateDraft(ctx, why, prefix, name, text)
			return nil
		case hybrid: // phần số liệu đã kiểm vẫn giao; lỗi ghi ở S6 (nguyên nhân), S7 và S8 (phần quy trình bị bỏ)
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
	// S7 — chỉ giữ đoạn mang đủ điều câu hỏi đòi (kỳ của tần suất "một năm", số kèm đơn vị thời gian — normalization.AsksOf): đoạn cùng chủ đề mà không
	// mang thì trả lời một câu KHÁC. Không đoạn nào còn lại thì "không có", không gọi model. Câu "bao lâu": đoạn nêu khoảng thời gian lên trước, không loại
	// đoạn nào. Phần tri thức của HYBRID không xét: kỳ / đơn vị thuộc phần số liệu.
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
			// chỉ khi hai đoạn gần ngang điểm: đoạn đầu bỏ xa thì nó mới là đoạn đúng chủ đề ("nghỉ ốm … bao lâu" không được đổi sang đoạn nghỉ phép có số)
			if i := slices.IndexFunc(kept, func(e contracts.Evidence) bool { return normalization.Timed(e.Text) }); i > 0 && kept[0].Confidence > 0 && kept[i].Confidence >= howLongTie*kept[0].Confidence {
				why.Context.Reason("%scâu hỏi bao lâu: %s nêu khoảng thời gian, điểm %.3f gần ngang %s (%.3f) nên xếp lên trước", prefix, kept[i].ID, kept[i].Confidence, kept[0].ID, kept[0].Confidence)
				kept = slices.Insert(slices.Delete(slices.Clone(kept), i, i+1), 0, kept[i])
			}
		}
		ev = kept
	}
	// S7 — giá trị có kiểu trong từng đoạn, để kiểm số của bản nháp
	for i := range ev {
		ev[i].Values = a.knowledgeValues(ev[i], now)
	}
	// S8 — model diễn đạt (đề xuất, chưa phải câu trả lời). Phần tri thức của HYBRID mang cờ Hybrid: model sinh câu của ứng dụng không nhận câu có vế
	// số liệu nghiệp vụ (D-RAG-08) — nó trích nguyên văn. Cờ Secret xét CẢ câu người gõ lẫn in.Raw, như lớp viết lại và vết (Handle): mẫu che neo `\b`,
	// nên token ngay sau một chữ toàn chiều rộng chỉ nhận ra ở câu gốc (in.Raw đã gấp chữ đó về ASCII dính liền), khoá viết toàn chiều rộng chỉ ở in.Raw.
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
	// Model nói rõ bằng chứng không trả lời được (Draft.Refused): "không có" như khi không đoạn nào khớp — không phải lỗi, không trích
	// dẫn (ROADMAP-RAG §6.5). Bản nháp rỗng / văn xuôi KHÔNG mang cờ là đầu ra hỏng: vẫn qua S9 và bị chặn. Bản nháp từ chối không có
	// chữ nên KHÔNG vào sổ bản nháp: S10 không được nói câu giao "chứa nguyên văn" một bản nháp rỗng.
	if draft.Refused {
		why.Generate.Reason("%s%s (model %s) — không có bản nháp", prefix, traces.ModelRefused, draft.Model)
		why.Context.Reason("%smodel: bằng chứng đã truy hồi không trả lời được câu hỏi — không trích đoạn nào", prefix)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, nil)
		return nil
	}
	// Ý có kiểu chỉ có ở bản nháp model viết; bản nháp trích nguyên văn (model tất định, dự phòng của ứng dụng khi model lỗi hay câu mang bí mật) đi
	// đường cũ — không bằng chứng thì nó không có gì để giao, như chế độ cũ.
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
	// S9 — kiểm. Số hiệu mục / văn bản mà câu trả lời nhắc lại ĐÚNG như người hỏi gõ ở lượt này ("Điều 11", "khoản 2" — sectionRefs) là tên chỗ được hỏi,
	// không phải dữ kiện: số hiệu đó được che ĐÚNG vị trí của nó trước khi kiểm số. Mọi số khác — lượng, tiền, ngày, kể cả số người hỏi gõ — vẫn kiểm: câu trả
	// lời tri thức là chữ tự do của model, model lặp lại số SAI của người hỏi ("báo trước 30 ngày đúng không?" → "Đúng, 30 ngày") phải bị chặn. Số hiệu lấy
	// từ câu người hỏi gõ, không từ câu viết lại.
	// Pack bật number_kinds (S9 có loại số, validation.TypedFidelity): thêm số hiệu bảng / hình, và số người hỏi đưa / số tính ra được nhận không cần
	// bằng chứng — số người hỏi đưa lấy từ câu người hỏi gõ, trừ số hiệu của nó, và CHỈ số làm tiền đề của một câu hỏi nội dung: câu có dấu hiệu có /
	// không ở bất kỳ đâu ("đúng không", "chứ gì", "… đúng không thì … bao lâu?") thì không, nên ca ở trên vẫn bị chặn (validation.AskedNumbers); bản
	// nháp phải nhắc nó trong đúng cụm của câu hỏi, cả phía trước lẫn phía sau số.
	// Bản nháp có kiểu (chế độ kiến thức nghề): S9 kiểm từng ý gốc theo kiểu (validation.TypedClaims).
	opts := normalization.Options{Now: now}
	byKind := a.RT.Meta.NumberKinds
	question := a.RT.Normalizer.Normalize(askedText(ctx), opts)
	qrefs := sectionRefs(question, byKind)
	asked := map[string]bool{}
	for _, r := range qrefs {
		asked[r.key] = true
	}
	numbers := draft // bản nháp đưa cho bước kiểm số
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
		if typedDraft { // câu hỏi không mang số (luồng chỉ vào chế độ này khi đó) nên không có số hiệu nào của người hỏi để che
			v = append(v, validation.TypedClaims(a.RT.Normalizer, draft.Claims, contracts.ContextPackage{Evidence: ev}, now)...)
		} else if byKind {
			skip := make([][2]int, len(qrefs))
			for i, r := range qrefs {
				skip[i] = r.num
			}
			asked := validation.AskedNumbers(question, skip)
			fv, k := validation.TypedFidelity(a.RT.Normalizer, numbers, contracts.ContextPackage{Evidence: ev}, asked, now)
			// Số TÍNH RA theo phần trăm của tài liệu × lượng người hỏi gõ, kể cả khi bản nháp không viết phép tính (lenientNumbers, so_tinh.go): chỉ chạy
			// khi TypedFidelity (phép tính viết tường minh, số người hỏi đưa) còn chặn — phép phần trăm ngầm ("Với 500 g sơn: cân 435 g") và ô bảng có "%"
			// ở ô đầu hàng ("| Nhựa (%) | 87 |").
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
	if len(lenient) > 0 { // kèm phép tính + toán hạng + đoạn chứa b: số bịa lọt nhờ trùng ngẫu nhiên thì người vận hành lần được vì sao
		why.Validate.Reason("%sS9 số: không đòi đoạn chứa %s — số tính ra = phần trăm của tài liệu × lượng người hỏi gõ, hoặc lượng người hỏi gõ làm toán hạng: %s",
			prefix, contracts.Quote(strings.Join(lenient, ", ")), strings.Join(calc, "; "))
	}
	if len(violations) > 0 {
		why.Context.Reject("%sbản nháp bị loại ở S9 nên không đoạn nào được trích dẫn", prefix)
		a.noteRejected(ctx, why, prefix, draft.Text)
		fail("fallback_unverified", contracts.OutcomeSystemFailure, violations)
		return nil
	}
	// S9 — đối tượng (nhóm loại trừ nhau của pack): câu trả lời mang dữ kiện của đối tượng khác cùng nhóm thì kho không có căn cứ cho đối tượng được
	// hỏi — "không có", không phải lỗi hệ thống. Phía câu hỏi là câu truy xuất (query): vế tri thức của câu HYBRID — đối tượng ở vế số liệu không thuộc phần này.
	if subj := validation.Subjects(query.Raw, draft, ev, a.RT.ExclusiveSubjects); len(subj) > 0 {
		why.Context.Reject("%sbản nháp bị loại ở S9 nên không đoạn nào được trích dẫn", prefix)
		a.noteRejected(ctx, why, prefix, draft.Text)
		fail("no_knowledge", contracts.OutcomeInsufficientEvidence, subj)
		return nil
	}
	src := draft
	if typedDraft { // chỉ ý từ tài liệu được trích dẫn: ý kiến thức nghề không trích đoạn nào, kể cả khi model có ghi id
		src.Claims = slices.DeleteFunc(slices.Clone(draft.Claims), func(c contracts.Claim) bool { return c.Kind != contracts.ClaimEvidence })
	}
	cited := citations(src, ev)
	noteCited(why, prefix, ev, cited)
	resp.Citations = append(resp.Citations, cited...)
	if !doc { // không ý nào từ tài liệu: câu giao là phần kiến thức nghề có nhãn (knowledge_expert_only), đã dựng ở typedBody
		resp.Answer, resp.Outcome = draft.Text, contracts.OutcomeResolved
		resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		return nil
	}
	vars := map[string]string{"title": cited[0].Source.Name, "procedure": draft.Text}
	if !draft.Verbatim { // model viết lại: mẫu chính có thể ghi "trích nguyên văn"; pack khai <mẫu>_model thì dùng mẫu đó
		if _, ok := a.RT.Templates[tmpl+"_model"]; ok {
			tmpl += "_model"
			why.Respond.Reason("%smẫu câu %s: bản nháp do model %s viết lại, không phải trích nguyên văn", prefix, tmpl, draft.Model)
		}
	}
	if hybrid {
		text := a.fragment(tmpl, vars)
		if mark != "" { // P5 như câu tri thức thuần dưới đây: trả theo mốc của câu hỏi thì NÓI RA
			text = fmt.Sprintf(" Theo mốc %s trong câu hỏi (văn bản áp dụng tại %s, có thể không phải bản đang hiệu lực hôm nay): %s",
				contracts.Quote(mark), asOf.Format("02/01/2006"), strings.TrimLeft(text, " "))
		}
		resp.Answer += text
		return nil
	}
	resp.Answer, resp.Outcome = a.render(tmpl, vars), contracts.OutcomeResolved
	if mark != "" { // P5: trả theo mốc của câu hỏi thì NÓI RA — bản lấy được có thể không phải bản đang hiệu lực hôm nay (soát độc lập 26/10)
		resp.Answer = fmt.Sprintf("Theo mốc %s trong câu hỏi (văn bản áp dụng tại %s, có thể không phải bản đang hiệu lực hôm nay): %s",
			contracts.Quote(mark), asOf.Format("02/01/2006"), resp.Answer)
	}
	resp.Verdict = contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
	return nil
}

// answerParts trả lời câu hỏi tri thức NHIỀU Ý: mỗi ý chạy S6–S9 riêng (answerKnowledge, cùng người hỏi, cùng ngày hỏi), câu giao ghép câu trả lời của từng ý
// theo thứ tự ý, trích dẫn gộp không trùng. Ý không trả lời được thì câu giao nói rõ ý đó và câu "không có" (hay thông báo phiên bản) của chính ý đó. Không ý
// nào trả lời được: ý đầu tiên có kết cục khác "không có" quyết kết cục; mọi ý đều "không có" thì như câu hỏi một ý không có bằng chứng.
func (a *Ask) answerParts(ctx context.Context, tr *traces.Trace, now time.Time, pr contracts.Principal, parts []string, from, tmpl string,
	resp *contracts.AskResponse, why *traces.Why) error {

	qs := make([]string, len(parts))
	for i, p := range parts {
		qs[i] = fmt.Sprintf("ý %d %s", i+1, contracts.Quote(p))
	}
	why.Execute.Reason("câu hỏi nhiều ý (%s): %s; truy xuất từng ý với cùng quyền và ngày hỏi", from, strings.Join(qs, ", "))
	var texts []string
	var lead *contracts.AskResponse // ý đầu tiên không trả lời được mà kết cục không phải "không có"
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
			if !slices.Contains(texts, r.Answer) { // hai ý cùng được một đoạn trả lời: không lặp câu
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
		// ý bị S9 chặn (sai đối tượng) cũng ra "không có": giữ vi phạm trên phán quyết, như câu một ý (answerKnowledge)
		v := contracts.Verdict{Pass: true, Action: contracts.ActionAccept}
		if len(resp.Verdict.Violations) > 0 {
			v = contracts.Verdict{Pass: false, Violations: resp.Verdict.Violations, Action: contracts.ActionFallback}
		}
		resp.Verdict = v
	}
	return nil
}

// sameLead báo mọi ý của câu nhiều ý có CÙNG đoạn dẫn đầu — đoạn đầu tiên mang đủ điều ý đó đòi (S7, normalization.AsksOf), truy xuất bằng đúng quyền, ngày
// hỏi, chủ đề mà answerKnowledge dùng cho ý đó — và ghi vết khi có. Cùng đoạn thì các ý không cần bằng chứng khác nhau: tách chỉ tốn thêm lời gọi model
// (hai ý cùng đoạn dẫn đầu → 2 lời gọi cho cùng bằng chứng), nên trả lời một lượt cho cả câu. Không gộp khi một ý hỏi lượng nghiệp vụ, không có đoạn, lỗi / thông báo
// phiên bản (đường từng ý nói rõ ý đó), hay ý "bao lâu" mà đoạn dẫn đầu không nêu thời gian (answerKnowledge có thể xếp đoạn khác lên trước).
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
		qin := a.expandAbbr(in, now) // như answerKnowledge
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

// knowledgeAsOf trả ngày hỏi tài liệu của câu tri thức: câu nêu ĐÚNG MỘT mốc thời gian đã qua — kỳ / ngày S2 đọc được ("tháng 3/2025", "hôm qua") hay
// "năm <số>" (normalization.PeriodQualifier) — thì là ngày cuối của mốc đó, kèm chữ của mốc; không mốc, nhiều mốc (không đoán mốc nào), mốc chưa qua: hôm nay.
// shortcut: lấy bản hiệu lực ở CUỐI mốc — tài liệu đổi bản giữa mốc thì bản đầu mốc không được nhắc; nâng thành thông báo nhiều bản khi gặp ca thật.
func knowledgeAsOf(in contracts.NormalizedInput, now time.Time, asked string) (time.Time, string) {
	return askedMark(in, now, asked, false)
}

// askedMark là knowledgeAsOf; anywhere = mốc ở đâu trong câu cũng tính, không chỉ mốc mở đầu câu (phần tri thức của câu HYBRID).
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
	// mốc làm NGỮ CẢNH của cả câu ("Năm 2025, …", "Hồi năm 2024 …"), không phải điều kiện bên trong câu ("nhân viên vào làm năm 2025 thì …" — soát
	// độc lập 26/10: lấy làm ngày hỏi thì trả bản đã thay thế mà không báo); và có trong câu NGƯỜI HỎI gõ (câu viết lại không thêm mốc được)
	fa, fm := normalization.Fold(strings.ToLower(asked)), normalization.Fold(strings.ToLower(ms[0].raw))
	if i := strings.Index(fa, fm); i < 0 || (!anywhere && !leadingMark(fa[:i])) { // xét trên câu NGƯỜI HỎI gõ, không trên câu model viết lại
		return now, ""
	}
	return ms[0].end, ms[0].raw
}

// leadingMark: chữ đứng trước mốc thời gian chỉ là chữ dẫn ngữ cảnh (rỗng, "hồi", "vào", "trong", "từ") — mốc mở đầu câu.
func leadingMark(prefix string) bool {
	switch normalization.Fold(strings.ToLower(strings.TrimSpace(prefix))) {
	case "", "hoi", "vao", "trong", "tu":
		return true
	}
	return false
}

type askedKey struct{}

// askedText là câu người hỏi gõ ở lượt này (Handle đặt) — mốc thời gian chỉ lấy từ đó, không từ câu model viết lại.
func askedText(ctx context.Context) string { s, _ := ctx.Value(askedKey{}).(string); return s }

type conversationKey struct{}

// conversationOf trả mã hội thoại của lượt (Handle đặt vào ctx) — để chế độ kiến thức nghề đọc lịch sử của đúng hội thoại.
func conversationOf(ctx context.Context) string {
	s, _ := ctx.Value(conversationKey{}).(string)
	return s
}

// noteNotice ghi S7 khi chỉ mục trả thông báo phiên bản thay cho đoạn: không đoạn nào được trích, kèm các bản người hỏi thấy.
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

// versionNotice nói rõ cho người hỏi khi tài liệu khớp nhất không có đúng một bản làm căn cứ: không chọn bản ngầm,
// không gọi model, không dùng bản cũ (BR-DOC-01, docs/viec/2-tra-quy-trinh/HOP-DONG.md §4).
// hybridKnowledgeError nối mẫu hybrid_knowledge_error vào câu số liệu đã kiểm và ghi nó là bản nháp S8 của phần tri thức.
func (a *Ask) hybridKnowledgeError(ctx context.Context, why *traces.Why, resp *contracts.AskResponse) {
	text := a.fragment("hybrid_knowledge_error", nil)
	resp.Answer += text
	a.noteTemplateDraft(ctx, why, "tri thức: ", "hybrid_knowledge_error", text)
}

// versionNotice dựng câu thông báo phiên bản (nối vào câu số liệu khi hybrid); trả tên mẫu THẬT đã dùng, chữ của nó và kết cục.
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

// asksFactQuantity báo câu hỏi đòi một LƯỢNG thuộc chiều đo của chỉ số nghiệp vụ ("bao nhiêu lít
// dầu"); cụm hỏi lượng do pack khai (quantity_markers).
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

// quantityMarker trả chữ hỏi lượng đầu tiên của pack có trong câu mà KHÔNG đứng ngay trước đơn vị của một chiều đo khác chiều nghiệp vụ
// ("mấy tiếng", "bao nhiêu giờ" hỏi THỜI HẠN của quy trình, không phải lượng nghiệp vụ — pack coi "mấy" là chữ hỏi lượng từ vòng sửa S4,
// S7D-01 "lệch dầu … mấy tiếng phải có biên bản?" bị chặn oan khi gộp 24/10); "" = không có. Đơn vị lấy từ lexicon của pack.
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

// factDimensions là các chiều đo có chỉ số nghiệp vụ (lượng dầu → volume): lượng thuộc các chiều
// này chỉ được đến từ fact, không từ tài liệu.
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

// factUnitWords là mọi cách viết đơn vị của các chiều đo nghiệp vụ (L, lít, m3, khối…) — đầu vào
// của lớp kiểm độc lập ForbidUnitWords, dài trước để "m3" thắng "m".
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

// valuesOf trả các giá trị số có kiểu trong một đoạn văn.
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

// citations trả trích dẫn theo đúng các bằng chứng mà claim của bản nháp trỏ tới (Bound đã bảo
// đảm chúng nằm trong ngữ cảnh), mỗi bằng chứng một lần.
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

// claimedValue trả con số người hỏi đưa ra khi câu là câu XÁC NHẬN (có cụm confirm_markers của pack và đúng MỘT con số
// ngoài tên thực thể — xem claimNumbers), đã đổi về đơn vị chuẩn của chỉ số.
func (a *Ask) claimedValue(in contracts.NormalizedInput, names []mention, metric string) (contracts.Value, bool) {
	def, ok := a.RT.Metrics.Metric(metric)
	if !a.confirming(in.Raw) || !ok {
		return contracts.Value{}, false
	}
	cs := a.claimNumbers(in, names, def)
	if vals := cs.values; len(vals) != 1 || len(cs.doubts) > 0 || len(cs.groups) > 0 {
		return contracts.Value{}, false
	}
	return cs.values[0], true
}

// confirming báo câu có cụm xác nhận của pack ("đúng không").
func (a *Ask) confirming(text string) bool {
	for _, m := range a.RT.ConfirmMarkers {
		if normalization.ContainsPhrase(text, m) {
			return true
		}
	}
	return false
}

// inMetricUnit đổi một con số người hỏi nêu về đơn vị chuẩn của chỉ số (số trần lấy đơn vị đó); false khi không đổi
// được ("7h" không phải lượng dầu).
func (a *Ask) inMetricUnit(v contracts.Value, def sourceoftruth.MetricDef) (contracts.Value, bool) {
	if v.Kind == contracts.ValueNumber || v.Unit == "" {
		v.Kind, v.Unit = contracts.ValueQuantity, def.Unit
	}
	if v.Unit != def.Unit {
		cv, err := a.RT.Normalizer.Convert(v, def.Unit)
		if err != nil {
			return contracts.Value{}, false
		}
		v = cv
	}
	return v, true
}

// confirmClaims trả các con số KHÁC NHAU (đã đổi về đơn vị chuẩn của chỉ số) mà một câu xác nhận nêu ("3850 L đúng không, 4000 L thì sao?",
// "3850 L và 4000 L, đúng không?"; từ hai con số trở lên là câu không xác nhận được con số nào thay người hỏi) và các mốc thời gian chưa đọc được
// (xem claimSet.doubts). Chỉ xét route số liệu có chỉ số gốc và không phải câu so sánh — đúng những câu mà answerMetric coi là câu xác nhận —
// và dùng CÙNG định nghĩa "con số xác nhận" (claimNumbers) với claimedValue, để hai nơi không bao giờ lệch nhau.
func (a *Ask) confirmClaims(plan contracts.RoutePlan, in contracts.NormalizedInput, names []mention) claimSet {
	switch plan.Route {
	case contracts.RouteSQLQuery, contracts.RouteCalculation, contracts.RouteHybrid:
	default:
		return claimSet{}
	}
	it := plan.Intent
	def, ok := a.RT.Metrics.Metric(it.Slots["metric"].Text)
	if !ok || it.Slots["compare_metric"].Text != "" || !a.confirming(in.Raw) {
		return claimSet{}
	}
	return a.claimNumbers(in, names, def)
}

// mention là một cụm tên thực thể (đã nhận ra, kể cả bí danh mơ hồ): khoảng byte [start, end) trong NormalizedInput.Raw và các thực
// thể nó có thể chỉ tới (một, hoặc mọi ứng viên của bí danh mơ hồ).
type mention struct {
	start, end int
	ids        []string
}

// mentionsOf trả vị trí của MỌI cụm tên thực thể trong câu — cả các lần nhắc thứ hai của cùng một thực thể và các bí danh mơ hồ mà
// router gỡ về một thực thể sau đó (thực thể ấy lấy từ danh sách ứng viên nên không mang vị trí, xem contracts.AmbiguousMention).
func mentionsOf(res contracts.Resolution) []mention {
	var out []mention
	for _, e := range res.Entities {
		out = append(out, mention{start: e.Start, end: e.End, ids: []string{e.ID}})
	}
	for _, m := range res.Ambiguous {
		ids := make([]string, 0, len(m.Candidates))
		for _, c := range m.Candidates {
			ids = append(ids, c.ID)
		}
		out = append(out, mention{start: m.Start, end: m.End, ids: ids})
	}
	return out
}

// claimCand là một con số ứng viên của câu xác nhận, đã đổi về đơn vị chuẩn của chỉ số.
type claimCand struct {
	start, end int
	orig       contracts.Value // giá trị người hỏi viết, CHƯA đổi đơn vị (số trần nối với một lượng lấy đơn vị của lượng đó)
	v          contracts.Value
	// explicit: lượng có đơn vị VIẾT RÕ cùng chiều đo ("3850 L", "4 m3"). Số trần và đơn vị suy từ thuật ngữ ("dầu 2" → 2 L) thì không — chúng
	// có thể chỉ là nhãn ("ca 2", "phiếu 912", "năm 2026", "2 lần"). Lượng viết kèm mẫu số ("5.000 L/ngày": tốc độ / định mức) cũng không: nó
	// không cho phép bỏ thầm số trần của câu.
	explicit bool
	// formatted: số trần viết có hậu tố nhân, dấu nghìn / thập phân hoặc chữ ("4k", "4.000", "bốn ngàn"), hay số trần NỐI với một lượng bằng từ nối
	// ("từ 3800 đến 3900 L", "3850 hay 4000 L" — xem joinClaims): joinClaims cho số trần nối tiếp với nó ("3800, 3850 hay 3900 L").
	formatted bool
}

// claimSet là kết quả của claimNumbers: các con số xác nhận và các mốc thời gian không kiểm được.
type claimSet struct {
	// values: các con số KHÁC NHAU (đã đổi về đơn vị chuẩn của chỉ số) mà câu xác nhận đưa ra.
	values []contracts.Value
	// doubts: chữ người hỏi viết cho các mốc thời gian mà bộ chuẩn hoá KHÔNG đọc được ("tuần 41", "năm 2025", "ngày 12", "7 ngày") và không khớp
	// kỳ nào đã đọc được — kỳ của câu có thể khác kỳ họ nói, nên câu phải hỏi lại, không phán quyết. Mốc nêu thêm KHỚP kỳ đã đọc
	// ("hôm nay tuần 43", khi hôm nay thuộc tuần 43) là bối cảnh vô hại.
	doubts []string
	// groups: chữ của các lượng viết nhóm nghìn CHƯA PHÂN ĐỊNH trong phạm vi hỏi — con số không đứng đầu câu ("bể 2 500 lít": 2.500 L hay bể 2 với
	// 500 L: normalization.UncertainGroup) hay chồng một phần lên tên thực thể ("lu 2 850 lít": normalization.GroupSplitsName) — câu phải hỏi lại,
	// không phán quyết theo một cách đọc.
	groups []string
}

// claimNumbers trả các con số KHÁC NHAU (đã đổi về đơn vị chuẩn của chỉ số) mà câu xác nhận đưa ra cho chỉ số def, kèm các mốc thời gian không kiểm
// được. Một con số là ứng viên khi: là lượng hay số trần, KHÔNG nằm trong tên một thực thể ("03" của "máy 03"), và đổi được về đơn vị chuẩn
// ("7h", "2 ca" khác chiều đo nên bỏ). Số trần đứng cạnh một từ chỉ kỳ ("tuần 43", "năm 2025", "ngày 12", "7 ngày qua") là mốc thời gian, không phải
// con số (xem normalization.PeriodQualifier); số trần là nhãn hay số đếm ("phiếu 912", "ca 2", "2 máy") cũng vậy (normalization.LabelContext).
// Phạm vi:
//   - mệnh đề chứa cụm xác nhận và MỌI mệnh đề sau nó ("3850 L đúng không, 4000 L thì sao?"); số ở mệnh đề đứng TRƯỚC là ngữ cảnh
//     ("đội báo 2k, vậy tổng báo 4k đúng không?");
//   - mệnh đề chứa cụm xác nhận mà không có con số nào ("3850 L và 4000 L, đúng không?") thì câu hỏi áp cho các con số đứng trước
//     trong CÙNG câu (tách bởi . ? !; "..." không phải hết câu), không phải cho câu trước đó.
//
// Số trần khác chỉ tính khi chính mệnh đề hỏi không có lượng nào viết rõ đơn vị — "3850 đúng không, 4000 thì sao?" có hai con số;
// còn "tháng 10 năm 2026 … 3850 L đúng không?" chỉ có MỘT (2026 là năm). Số trần có dạng một lượng ("4k", "4.000"), nối với một lượng bằng từ nối
// ("từ 3800 đến 3900 L", "3850 chứ không phải 4000 L") hoặc đứng đầu một mệnh đề ("3850 L đúng không, 4000 thì sao?") vẫn là con số cạnh tranh. Cùng một
// giá trị viết hai cách ("4k", "4000 L") chỉ tính một lần.
func (a *Ask) claimNumbers(in contracts.NormalizedInput, names []mention, def sourceoftruth.MetricDef) claimSet {
	var cs claimSet
	periods := readPeriods(in)
	var cands []claimCand
	skip := 0      // số span còn lại thuộc một cụm ngày dd-mm đã ghi là mốc chưa đọc được
	labelEnd := -1 // cuối số hiệu vừa bỏ ("phiếu 12-10": phần "-10" thuộc cùng số hiệu)
	// vị trí các nhóm nghìn chưa phân định (xem claimSet.groups); chỉ giữ cái nằm trong phạm vi hỏi
	var unsure [][2]int
	for i, sp := range in.Spans {
		if skip > 0 {
			skip--
			continue
		}
		if sp.Kind != contracts.ValueQuantity && sp.Kind != contracts.ValueNumber {
			continue
		}
		if slices.ContainsFunc(names, func(m mention) bool { return normalization.GroupSplitsName(sp, m.start, m.end) }) {
			// nhóm nghìn chồng MỘT PHẦN lên tên ("lu 2 850 lít"): không bỏ im lặng như số trong tên — hỏi lại (không là ứng viên: cách đọc chưa chắc)
			if _, ok := a.inMetricUnit(sp.Value, def); ok {
				unsure = append(unsure, [2]int{sp.Start, sp.End})
			}
			continue
		}
		if slices.ContainsFunc(names, func(m mention) bool { return sp.Start < m.end && sp.End > m.start }) {
			continue
		}
		if text, n := a.RT.Normalizer.DashDateAt(in.Raw, in.Spans, i); n > 1 {
			// "19-10", "19-10-26": ngày viết dd-mm mà bộ chuẩn hoá không đọc khi thiếu chữ "ngày" — kỳ của câu có thể khác kỳ họ nói
			if !slices.Contains(cs.doubts, text) {
				cs.doubts = append(cs.doubts, text)
			}
			skip = n - 1
			continue
		}
		v, ok := a.inMetricUnit(sp.Value, def)
		if !ok {
			continue
		}
		if normalization.UncertainGroup(sp) {
			unsure = append(unsure, [2]int{sp.Start, sp.End}) // vẫn là ứng viên: các luật đếm con số bên dưới giữ nguyên
		}
		explicit := sp.Kind == contracts.ValueQuantity && !strings.Contains(sp.Rule, "unit_from_term")
		if explicit && rateAfter(in.Raw, sp.End) {
			explicit = false // "5.000 L/ngày": tốc độ, không phải lượng đã cấp
		}
		formatted := !explicit && strings.ContainsFunc(sp.Raw, func(r rune) bool { return unicode.IsLetter(r) || r == '.' || r == ',' })
		if !explicit && !formatted {
			// số trần trơn: mốc thời gian viết bằng chữ, nhãn / số đếm, hay một con số? Mốc xét TRƯỚC: "Quý 3 dự án A", "Tuần 41 máy xúc"
			// là mốc dù ngay sau là danh từ đếm (soát R, R-A01 / B-01); "phiếu 912 tháng 9" vẫn là số phiếu vì "phiếu" không phải từ chỉ kỳ.
			if q, ok := normalization.PeriodQualifier(in.Raw, sp.Start, sp.End); ok && !(q.Kind == normalization.QualifierSpan && inReadPeriod(in, q.Word)) {
				if !qualifierHolds(q, periods) && !slices.Contains(cs.doubts, q.Raw) {
					cs.doubts = append(cs.doubts, q.Raw)
				}
				continue
			}
			if a.RT.Normalizer.LabelContext(in.Raw, sp.Start, sp.End) || dashTail(in.Raw, labelEnd, sp.Start) {
				labelEnd = sp.End
				continue
			}
		}
		cands = append(cands, claimCand{start: sp.Start, end: sp.End, orig: sp.Value, v: v, explicit: explicit, formatted: formatted})
	}
	a.joinClaims(in, def, cands)
	lo, hi := 0, len(in.Raw) // [lo, hi): mệnh đề hỏi; từ hi trở đi: các mệnh đề sau nó
	if fs, fe, focus := intent.FocusClause(in.Raw, a.RT.ConfirmMarkers); focus {
		lo, hi = fs, fe
		for lo > 0 && contrastLeading(in.Raw[lo:hi]) { // "…3850 L, hay 4000 L đúng không?": mệnh đề hỏi nối tiếp mệnh đề trước
			lo = prevClauseStart(in.Raw, lo)
		}
		if !slices.ContainsFunc(cands, func(c claimCand) bool { return c.start >= lo && c.start < hi }) {
			lo = sentenceStart(in.Raw, fs)
		}
	}
	for _, u := range unsure {
		if raw := in.Raw[u[0]:u[1]]; u[0] >= lo && !slices.Contains(cs.groups, raw) {
			cs.groups = append(cs.groups, raw)
		}
	}
	var primary, trailing []claimCand
	for _, c := range cands {
		switch {
		case c.start < lo: // ngữ cảnh
		case c.start < hi:
			primary = append(primary, c)
		default:
			trailing = append(trailing, c)
		}
	}
	// MỌI con số ứng viên của mệnh đề hỏi và các mệnh đề sau đều tính (trừ số trong tên thực thể, số thuộc kỳ đã đọc, số hiệu sau từ nhãn — đã
	// loại ở trên). Luật A-02 cũ bỏ số trần khi mệnh đề có lượng viết rõ đơn vị; nó đổi câu mơ hồ ("định mức 5.000 L nên … 3850", "3800 ~ 3900 L",
	// "4000 L hay 3850") thành phán quyết SAI, và vá bằng danh sách đóng vẫn rò (soát R: R-A06, R-A07, B-02, B-03). Hai con số trở lên thì hỏi lại,
	// như trước bản sửa A.
	var out []contracts.Value
	add := func(c claimCand) {
		if !slices.ContainsFunc(out, func(o contracts.Value) bool { n, err := decimal.Cmp(o.Number, c.v.Number); return err == nil && n == 0 }) {
			out = append(out, c.v)
		}
	}
	for _, c := range primary {
		add(c)
	}
	for _, c := range trailing {
		add(c)
	}
	cs.values = out
	return cs
}

// dashTail báo con số bắt đầu ở start là phần nối bằng "-" / "–" ngay sau số hiệu kết thúc ở labelEnd ("phiếu 12-10", "ca 2-3").
func dashTail(raw string, labelEnd, start int) bool {
	if labelEnd < 0 || start <= labelEnd || start > len(raw) {
		return false
	}
	gap := raw[labelEnd:start]
	return gap == "-" || gap == "–"
}

// claimConnectors là các từ / dấu nối hai con số của MỘT lời xác nhận: dải ("từ 3800 đến 3900 L", "3800-3900 L"), lựa chọn ("3850 hay 4000 L"),
// liệt kê ("3850 và 4000 L") và phủ định vế ("3850 chứ không phải 4000 L").
var claimConnectors = []string{"-", "–", "—", "/", "đến", "tới", "hay", "hoặc", "hay là", "hoặc là", "và", "chứ không phải", "không phải", "chứ không", "so với", "thay vì"}

// claimConnector báo đoạn chữ giữa hai con số CHỈ gồm một từ nối của claimConnectors (không phân biệt hoa thường, dấu; ngoặc quanh từ nối được bỏ:
// "3850 L (hoặc 4000)").
func claimConnector(gap string) bool {
	g := normalization.Fold(normalization.CollapseSpaces(strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ").Replace(gap)))
	return g != "" && slices.ContainsFunc(claimConnectors, func(c string) bool { return g == normalization.Fold(c) })
}

// contrastLeads là các từ nối LỰA CHỌN / PHỦ ĐỊNH vế: mệnh đề hỏi mở đầu bằng một trong chúng ("…3850 L, hay 4000 L đúng không?"; "hay là" thuộc "hay",
// "hoặc là" thuộc "hoặc", "chứ không phải" thuộc "chứ không") nối tiếp mệnh đề liền trước, nên con số của mệnh đề đó là một vế của câu hỏi chứ không phải
// ngữ cảnh. ("vậy", "và", "còn" mở đầu mệnh đề mới: ngữ cảnh vẫn là ngữ cảnh.)
var contrastLeads = []string{"hay", "hoặc", "chứ không", "không phải"}

// contrastLeading báo mệnh đề clause mở đầu bằng một từ nối của contrastLeads.
func contrastLeading(clause string) bool {
	clause = strings.TrimLeft(clause, " \t\n")
	return slices.ContainsFunc(contrastLeads, func(c string) bool {
		return slices.ContainsFunc(normalization.PhraseSpans(clause, c), func(sp [2]int) bool { return sp[0] == 0 })
	})
}

// prevClauseStart trả đầu mệnh đề liền trước vị trí lo — lo là đầu một mệnh đề, ngay sau một dấu , ; . ? ! (ranh giới như FocusClause; "..." không cắt).
func prevClauseStart(text string, lo int) int {
	for i := lo - 2; i >= 0; i-- {
		if strings.IndexByte(",;.?!", text[i]) >= 0 && (text[i+1] == ' ' || text[i+1] == '\n') && !ellipsisAt(text, i) {
			return i + 1
		}
	}
	return 0
}

// joinClaims cho số trần NỐI với một lượng (hay một số trần đã nối) bằng từ nối dùng chung đơn vị của lượng đó — "từ 3800 đến 3900 L", "3800-3900 L",
// "3850 hay 4000 L", "3850 chứ không phải 4000 L", "3850 L hay 4000": nó là một con số của câu, không phải nhãn ("năm 2026", "ca 2") nên không được bỏ
// thầm khi câu đã có một lượng viết rõ đơn vị. Số trần nối về phía SAU (đứng trước lượng) hay về phía TRƯỚC (đứng sau lượng; chỉ khi ngay sau nó
// không phải một chữ khác — "3850 L và 4 xe" là số đếm, "3850 L hay 4000 đúng không?" thì không). Số nối được đánh dấu formatted và lấy đơn vị của
// lượng nối với nó ("từ 3 đến 4 m3": 3 m3).
func (a *Ask) joinClaims(in contracts.NormalizedInput, def sourceoftruth.MetricDef, cands []claimCand) {
	plain := func(c claimCand) bool { return !c.explicit && !c.formatted }
	gap := func(from, to claimCand) string {
		if from.end > to.start {
			return "" // hai span chồng nhau: không có đoạn chữ giữa
		}
		return in.Raw[from.end:to.start]
	}
	join := func(k, n int) {
		c := &cands[k]
		c.formatted = true
		if u := cands[n].orig.Unit; u != "" && c.orig.Unit == "" {
			if v, ok := a.inMetricUnit(contracts.Value{Kind: contracts.ValueQuantity, Number: c.orig.Number, Unit: u}, def); ok {
				c.v = v
			}
		}
	}
	for k := len(cands) - 2; k >= 0; k-- { // đứng TRƯỚC lượng: "từ 3800 đến 3900 L"
		if !cands[k].explicit && !plain(cands[k+1]) && claimConnector(gap(cands[k], cands[k+1])) {
			join(k, k+1)
		}
	}
	for k := 1; k < len(cands); k++ { // đứng SAU lượng: "3850 L hay 4000"
		if !cands[k].explicit && !plain(cands[k-1]) && claimConnector(gap(cands[k-1], cands[k])) && !a.wordFollows(in.Raw, cands[k].end) {
			join(k, k-1)
		}
	}
}

// wordFollows báo ngay sau vị trí pos (chỉ cách khoảng trắng) là một CHỮ không thuộc cụm xác nhận: số đứng trước một danh từ ("4 xe") là số đếm.
func (a *Ask) wordFollows(text string, pos int) bool {
	rest := strings.TrimLeft(text[pos:], " \t\n")
	r, _ := utf8.DecodeRuneInString(rest)
	if rest == "" || !unicode.IsLetter(r) {
		return false
	}
	for _, m := range a.RT.ConfirmMarkers {
		for _, sp := range normalization.PhraseSpans(rest, m) {
			if sp[0] == 0 {
				return false
			}
		}
	}
	return true
}

// rateAfter báo lượng kết thúc ở end được viết kèm MẪU SỐ ("5.000 L/ngày", "5 m3/ca"): đó là tốc độ hay định mức, không phải số lượng đã cấp.
func rateAfter(text string, end int) bool {
	if end < 0 || end+1 >= len(text) || text[end] != '/' {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[end+1:])
	return unicode.IsLetter(r)
}

// inReadPeriod báo đoạn byte word nằm trong một mốc / khoảng thời gian bộ chuẩn hoá đã đọc: "tuần" của "tuần này" không phải từ chỉ kỳ mà con số đứng
// trước nó ("3850 tuần này") đếm. Chỉ dùng cho khoảng đếm ("N tuần"): "tháng" của "15 tháng 9" cũng nằm trong kỳ đã đọc (tháng 9) nhưng 15 là NGÀY
// của tháng đó — mốc chưa đọc được.
func inReadPeriod(in contracts.NormalizedInput, word [2]int) bool {
	return slices.ContainsFunc(in.SpansOf(contracts.ValuePeriod, contracts.ValueDate), func(sp contracts.Span) bool { return sp.Start <= word[0] && word[1] <= sp.End })
}

// readPeriods trả khoảng ngày [từ, đến] của mọi mốc / khoảng thời gian bộ chuẩn hoá đã ĐỌC được trong câu.
func readPeriods(in contracts.NormalizedInput) [][2]time.Time {
	var out [][2]time.Time
	for _, sp := range in.SpansOf(contracts.ValuePeriod, contracts.ValueDate) {
		if from, to, err := parseBounds(sp.Value.Text, time.UTC); err == nil {
			out = append(out, [2]time.Time{from, to})
		}
	}
	return out
}

// qualifierHolds báo mốc thời gian người hỏi viết bằng chữ mà bộ chuẩn hoá không đọc được ("tuần 43", "quý 4", "năm 2026", "ngày 19") KHỚP mọi kỳ đã
// đọc được trong câu — kỳ đã đọc nằm trọn trong mốc đó, nên mốc chỉ là bối cảnh rộng hơn của kỳ hẹp ("hôm nay tuần 43"). Không có kỳ nào đọc được,
// kỳ nằm ngoài hay RỘNG hơn mốc ("tháng 10 ngày 12": cả tháng không nằm trong ngày 12), hay mốc là một khoảng đếm ("7 ngày qua") thì không khớp.
// Tuần là tuần ISO 8601 (thứ Hai là đầu tuần, như "tuần này"), quý là quý dương lịch.
func qualifierHolds(q normalization.Qualifier, periods [][2]time.Time) bool {
	if len(periods) == 0 {
		return false
	}
	quarter := func(t time.Time) int { return (int(t.Month())-1)/3 + 1 }
	for _, p := range periods {
		from, to := p[0], p[1]
		var ok bool
		switch q.Kind {
		case normalization.QualifierDay:
			ok = from.Equal(to) && from.Day() == q.Value
		case normalization.QualifierWeek:
			y1, w1 := from.ISOWeek()
			y2, w2 := to.ISOWeek()
			ok = y1 == y2 && w1 == w2 && w1 == q.Value
		case normalization.QualifierMonth:
			ok = from.Year() == to.Year() && from.Month() == to.Month() && int(from.Month()) == q.Value
		case normalization.QualifierQuarter:
			ok = from.Year() == to.Year() && quarter(from) == quarter(to) && quarter(from) == q.Value
		case normalization.QualifierYear:
			ok = from.Year() == q.Value && to.Year() == q.Value
		default: // QualifierSpan ("7 ngày qua"): khoảng đếm bằng số, không kiểm được với kỳ nào
		}
		if !ok {
			return false
		}
	}
	return true
}

// sentenceStart trả vị trí đầu CÂU (tách bởi . ? ! theo sau là khoảng trắng — "3.850", "0,5" không cắt; dấu chấm lửng "..." giữa câu cũng không cắt)
// chứa vị trí at.
func sentenceStart(text string, at int) int {
	start := 0
	for i := 0; i < at && i < len(text); i++ {
		if strings.IndexByte(".?!", text[i]) >= 0 && i+1 < len(text) && (text[i+1] == ' ' || text[i+1] == '\n') && !ellipsisAt(text, i) {
			start = i + 1
		}
	}
	return start
}

// ellipsisAt báo dấu chấm ở vị trí i thuộc một dấu chấm lửng ("...", "....": liền sau hay liền trước nó là một dấu chấm khác).
func ellipsisAt(text string, i int) bool {
	return text[i] == '.' && ((i > 0 && text[i-1] == '.') || (i+1 < len(text) && text[i+1] == '.'))
}

// otherMetrics kê tổng các chỉ số GỐC khác của cùng thực thể, cùng kỳ (đã qua thẩm quyền), kèm
// bằng chứng để cổng S9 kiểm được các số đó.
func (a *Ask) otherMetrics(ctx context.Context, metric string, ids []string, from, to time.Time, subject string) (string, []contracts.Evidence, []contracts.Claim) {
	var parts []string
	var ev []contracts.Evidence
	var claims []contracts.Claim
	for _, id := range a.RT.Metrics.MetricIDs() {
		if id == metric {
			continue
		}
		r, err := a.RT.Metrics.Query(ctx, a.Deps.Facts, sourceoftruth.MetricQuery{Metric: id, EntityIDs: ids, From: from, To: to})
		if err != nil || r.Total == nil || r.NeedsReview {
			continue
		}
		p := lowerFirst(a.metricLabel(id)) + " " + displayNumber(r.Total.Number) + " " + a.unitLabel(r.Total.Unit)
		if r.Approx {
			p += a.RT.Templates["approx_mark"]
		}
		parts = append(parts, p)
		stampSubject(r.Evidence, subject)
		ev = append(ev, r.Evidence...)
		claims = append(claims, contracts.Claim{Subject: subject, Metric: id, Period: sourceoftruth.PeriodKey(from, to),
			Value: r.Total, Source: "calculation", EvidenceIDs: []string{"calc:" + id}})
	}
	return strings.Join(parts, "; "), ev, claims
}

// stampSubject ghi chủ thể được hỏi vào bằng chứng phép tính: nguồn sự thật tính trên TẬP thực thể
// đã mở rộng (máy con của dự án), chủ thể của phép tính là thực thể người hỏi nhắc tới.
func stampSubject(ev []contracts.Evidence, subject string) {
	for i := range ev {
		if ev[i].Kind == contracts.EvidenceCalculation && ev[i].Subject == "" {
			ev[i].Subject = subject
		}
	}
}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return strings.ToLower(string(r)) + s[n:]
}

func (a *Ask) now() time.Time {
	if a.Deps.Now != nil {
		return a.Deps.Now().In(a.RT.Location)
	}
	return a.RT.Now()
}

func validateRequest(req contracts.AskRequest) error {
	switch {
	case strings.TrimSpace(req.Text) == "":
		return contracts.Errorf(contracts.FaultInput, "text rỗng")
	case utf8.RuneCountInString(req.Text) > MaxTextRunes:
		return contracts.Errorf(contracts.FaultInput, fmt.Sprintf("text dài quá %d ký tự", MaxTextRunes))
	case strings.ContainsRune(req.Text+req.ConversationID+req.MessageID, 0):
		return contracts.Errorf(contracts.FaultInput, "đầu vào chứa ký tự NUL")
	case req.ConversationID == "" || req.MessageID == "":
		return contracts.Errorf(contracts.FaultInput, "thiếu conversation_id hoặc message_id")
	}
	return nil
}

// firstEntitySlot lấy khe thực thể đứng đầu theo TÊN khe — chủ thể truy vấn của S6. Duyệt theo tên đã sắp xếp như router (ADR-0002 D18; soát
// C8–C11 C10-S3): thứ tự lặp của map ngẫu nhiên mỗi lần chạy, nên với ý định có hai khe thực thể trở lên thì chủ thể (và câu trả lời) sẽ đổi
// giữa các lần chạy. Pack construction chỉ có một khe thực thể.
func firstEntitySlot(it contracts.Intent) contracts.Slot {
	for _, n := range slices.Sorted(maps.Keys(it.Slots)) {
		if s := it.Slots[n]; s.Entity != nil {
			return s
		}
	}
	return contracts.Slot{Entity: &contracts.EntityRef{}}
}

// periodBounds lấy khoảng ngày của khe period (ngày hoặc khoảng ngày) — khe kỳ đứng đầu theo TÊN khe, cùng lý do với firstEntitySlot.
func periodBounds(it contracts.Intent, now time.Time) (time.Time, time.Time, error) {
	text := now.Format("2006-01-02")
	for _, n := range slices.Sorted(maps.Keys(it.Slots)) {
		if s := it.Slots[n]; s.Value != nil && (s.Value.Kind == contracts.ValueDate || s.Value.Kind == contracts.ValuePeriod) {
			text = s.Value.Text
			break
		}
	}
	return parseBounds(text, now.Location())
}

// parseBounds đọc "YYYY-MM-DD" (một ngày) hoặc "YYYY-MM-DD/YYYY-MM-DD" (một khoảng) thành [từ, đến].
func parseBounds(text string, loc *time.Location) (time.Time, time.Time, error) {
	fromS, toS, found := strings.Cut(text, "/")
	if !found {
		toS = fromS
	}
	from, err1 := time.ParseInLocation("2006-01-02", fromS, loc)
	to, err2 := time.ParseInLocation("2006-01-02", toS, loc)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, contracts.Errorf(contracts.FaultCode, "khoảng ngày không đọc được: "+text)
	}
	return from, to, nil
}

func displayPeriod(from, to time.Time) string {
	if from.Equal(to) {
		return "ngày " + from.Format("02/01/2006")
	}
	return "từ " + from.Format("02/01/2006") + " đến " + to.Format("02/01/2006")
}

// displayNumber in số kiểu Việt: "3850" → "3.850", "0.35" → "0,35".
func displayNumber(n string) string {
	intPart, frac, _ := strings.Cut(n, ".")
	neg := strings.HasPrefix(intPart, "-")
	intPart = strings.TrimPrefix(intPart, "-")
	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	out := b.String()
	if frac != "" {
		out += "," + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

func (a *Ask) metricLabel(id string) string {
	if m, ok := a.RT.Metrics.Metric(id); ok && m.Label != "" {
		return m.Label
	}
	if d, ok := a.RT.Metrics.Derived(id); ok && d.Label != "" {
		return d.Label
	}
	return id
}

func (a *Ask) unitLabel(code string) string {
	if u, ok := a.RT.Normalizer.Unit(code); ok && len(u.Aliases) > 0 {
		return u.Aliases[0]
	}
	return code
}

// conflictItems dựng "<nhãn nguồn> <giá trị> <đơn vị>" cho mọi nguồn không được chọn trong các
// xung đột đã giải bằng thẩm quyền (xung đột chờ người duyệt không kê số).
func (a *Ask) conflictItems(conflicts []contracts.Conflict) ([]string, []contracts.Claim) {
	var out []string
	var claims []contracts.Claim
	for _, c := range conflicts {
		if c.NeedsReview {
			continue
		}
		parts := strings.SplitN(c.Key, "|", 3) // chỉ số | thực thể | ngày
		for _, o := range c.Others {
			out = append(out, a.RT.Metrics.SourceLabel(parts[0], o.SourceType)+" "+displayNumber(o.Number)+" "+a.unitLabel(o.Unit))
			if len(parts) == 3 {
				claims = append(claims, contracts.Claim{Subject: parts[1], Metric: parts[0], Period: parts[2],
					Value: &contracts.Value{Kind: contracts.ValueQuantity, Number: o.Number, Unit: o.Unit}, Source: o.SourceType, EvidenceIDs: o.EvidenceIDs})
			}
		}
	}
	return out, claims
}

// visibleCandidates chỉ giữ ứng viên nằm trong phạm vi dữ liệu của người hỏi — câu hỏi lại không
// được làm lộ tên thiết bị ngoài phạm vi. Không tra được tổ tiên thì bỏ ứng viên (đóng mặc định).
func (a *Ask) visibleCandidates(ctx context.Context, pr contracts.Principal, cands []contracts.EntityRef) ([]contracts.EntityRef, []hiddenCandidate) {
	var out []contracts.EntityRef
	var hidden []hiddenCandidate // ứng viên bị loại kèm lý do — chỉ để giải thích vết
	for _, c := range cands {
		keys, err := entityresolution.Lineage(ctx, a.Deps.Directory, c.ID)
		switch {
		case err != nil:
			hidden = append(hidden, hiddenCandidate{c, "không tra được tổ tiên trong danh mục (đóng mặc định)"})
		case !a.RT.Policy.InScope(pr, keys):
			hidden = append(hidden, hiddenCandidate{c, "ngoài phạm vi dữ liệu của người hỏi"})
		default:
			out = append(out, c)
		}
	}
	return out, hidden
}

// clarificationDetails dựng phần "thiếu gì" và "ứng viên" cho câu hỏi lại; notes là các câu giải thích thêm (nhiều mốc
// thời gian, ngày hỏng, nhiều con số) nối sau danh sách ứng viên.
func (a *Ask) clarificationDetails(it contracts.Intent, candidates []contracts.EntityRef, notes []string) (string, string) {
	def, _ := a.RT.Intents.Def(it.Name)
	// "claimed" không phải khe của pack: là con số cần xác nhận của câu xác nhận nêu nhiều con số
	labels := map[string]string{"metric": "chỉ số cần hỏi", "claimed": "con số cần xác nhận"}
	for _, s := range def.Slots {
		if s.Label != "" {
			labels[s.Name] = s.Label
		}
	}
	var missing []string
	for _, m := range it.Missing {
		if l, ok := labels[m]; ok {
			missing = append(missing, l)
		} else {
			missing = append(missing, m)
		}
	}
	var cands []string
	for _, c := range candidates {
		cands = append(cands, c.Name+" ("+c.Key+")")
	}
	candText := ""
	if len(cands) > 0 {
		candText = "Có thể là: " + strings.Join(cands, ", ") + "."
	}
	for _, n := range notes {
		candText = strings.TrimSpace(candText + " " + n)
	}
	return strings.Join(missing, ", "), candText
}

// unclearNotes dựng phần giải thích thêm của câu hỏi lại khi câu nêu nhiều mốc thời gian hoặc ngày hỏng (P5): các mốc
// đã nhận ra (chữ người hỏi viết, kèm ngày chuẩn) và các ngày không hợp lệ. Thực thể không ở đây — chúng là ứng viên có kiểu.
func (a *Ask) unclearNotes(u intent.Unclear, loc *time.Location) []string {
	var notes []string
	if len(u.Periods) > 0 {
		shown := make([]string, 0, len(u.Periods))
		for _, sp := range u.Periods {
			d := sp.Value.Text
			if from, to, err := parseBounds(d, loc); err == nil {
				d = displayPeriod(from, to)
			}
			if !strings.Contains(d, sp.Raw) {
				d = sp.Raw + " (" + d + ")"
			}
			shown = append(shown, d)
		}
		notes = append(notes, "Câu hỏi nêu nhiều mốc thời gian: "+strings.Join(shown, ", ")+".")
	}
	if len(u.Invalid) > 0 {
		notes = append(notes, "Ngày "+strings.Join(u.Invalid, ", ")+" không hợp lệ.")
	}
	return notes
}

func (a *Ask) intentOptions(names []string) string {
	var out []string
	for _, n := range names {
		if d, ok := a.RT.Intents.Def(n); ok && d.Label != "" {
			out = append(out, d.Label)
		} else {
			out = append(out, n)
		}
	}
	return strings.Join(out, " hay ")
}

// render thay biến trong mẫu câu. Biến không có giá trị thành chuỗi rỗng; tên biến đã
// được kiểm lúc nạp pack nên không có biến lạ.
func (a *Ask) render(name string, vars map[string]string) string {
	return strings.TrimSpace(a.fragment(name, vars))
}

// fragment dựng một MẨU câu (ghi chú ghép vào câu chính) — giữ nguyên khoảng trắng đầu/cuối của
// mẫu, vì mẩu bắt đầu bằng dấu cách để nối sau dấu chấm.
//
// Thay MỘT lượt trên mẫu (strings.Replacer): giá trị của biến không bao giờ bị quét lại. Văn bản do model
// viết ({procedure}) chứa "{title}" thì giữ nguyên từng chữ — thay lượt hai làm câu giao khác câu đã qua
// S9 (kết quả đổi theo thứ tự duyệt map; xoá "{reason}" giữa "3" và "850" ghép thành số mới "3850").
func (a *Ask) fragment(name string, vars map[string]string) string {
	pairs := make([]string, 0, 2*(len(vars)+len(tenant.AllowedPlaceholders)))
	for k, v := range vars {
		pairs = append(pairs, "{"+k+"}", v)
	}
	for p := range tenant.AllowedPlaceholders {
		if _, set := vars[p]; !set { // biến được phép mà chưa có giá trị thì thành chuỗi rỗng
			pairs = append(pairs, "{"+p+"}", "")
		}
	}
	return strings.NewReplacer(pairs...).Replace(a.RT.Templates[name])
}
