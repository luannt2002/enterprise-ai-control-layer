package pipeline

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
)

// KnowledgeProbe là dự phòng S4 tất định (phương án B1, docs/ROADMAP-RAG.md §10.2b): luật không nhận ra ý định nào — không khớp, hoặc khớp
// từ khoá mà thiếu thuật ngữ ("Kế toán đối chiếu hoá đơn lúc nào?") — thì dò chỉ mục tri thức bằng đúng quyền và ngày hỏi của người hỏi;
// có đoạn qua ngưỡng "biết im" (hay chỉ mục báo thông báo phiên bản) thì coi là câu hỏi tri thức. KHÔNG đụng: ý định số liệu thiếu khe và
// câu hỏi lại nghĩa số liệu (thực thể + thuật ngữ) — soát độc lập 24/10 tái lập 9/9 câu số liệu không có "bao nhiêu" ("Hôm qua kho xuất
// mấy lít dầu?") bị trả lời bằng đoạn quy trình qua hai nhánh đó; nhiều ý định hoà nhau. Không gọi model khi chỉ mục chỉ dùng từ khoá.
type KnowledgeProbe struct {
	Knowledge KnowledgeRetriever
	Name      string // ý định tri thức (route RAG) của pack
	// MinCover > 0: chỉ đổi route khi MỘT đoạn dò được chứa ít nhất tỉ lệ này từ nội dung của chủ đề câu hỏi (0 = như cũ). Luật "biết im" của chỉ
	// mục xét chữ có ở ĐÂU ĐÓ trong kho — trên văn bản dài gần như chữ nào cũng có, nên câu ngoài kho lọt sang tài liệu (đo 26/10, bộ phát triển: 7/11
	// câu bẫy bị trả lời bằng điều khoản lạc). Ứng dụng dùng ProbeMinCover.
	MinCover float64
}

// ProbeMinCover là độ phủ tối thiểu mà ứng dụng đặt cho dự phòng S4. shortcut: chọn trên bộ phát triển 26/10, chưa đo trên bộ giữ lại.
const ProbeMinCover = 0.5

func (p KnowledgeProbe) Intent() string { return p.Name }

func (p KnowledgeProbe) Fallback(ctx context.Context, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result) (bool, float64, string, error) {
	if cls.Intent.Name != "" || len(cls.NeedMeaning) > 0 || len(cls.Ambiguous) > 0 || p.Knowledge == nil {
		return false, 0, "", nil
	}
	ev, err := p.Knowledge.Retrieve(ctx, pr, in.Raw, knowledgeK)
	if n := (*contracts.KnowledgeNotice)(nil); errors.As(err, &n) {
		return true, 1, "luật không nhận ra ý định; chỉ mục có tài liệu khớp nhưng phải báo phiên bản", nil // route tri thức hiện thông báo
	}
	if err != nil || len(ev) == 0 {
		return false, 0, "", err
	}
	if why := p.uncovered(ev, normalization.ContentWords(KnowledgeTopic(in))); why != "" {
		return false, 0, why, nil
	}
	return true, 1, fmt.Sprintf("luật không nhận ra ý định; chỉ mục tri thức có %d đoạn người hỏi được đọc qua ngưỡng", len(ev)), nil
}

// uncovered trả lý do khi MinCover > 0 và không đoạn nào của ev chứa đủ tỉ lệ từ nội dung words; "" = đủ (hay không xét).
func (p KnowledgeProbe) uncovered(ev []contracts.Evidence, words []string) string {
	if p.MinCover <= 0 || len(words) == 0 {
		return ""
	}
	best := 0
	for _, e := range ev {
		best = max(best, normalization.CoveredBy(words, e.Text))
	}
	if float64(best) < p.MinCover*float64(len(words)) {
		return fmt.Sprintf("đoạn dò tốt nhất chỉ chứa %d / %d từ nội dung của câu hỏi (cần ≥ %.0f%%)", best, len(words), p.MinCover*100)
	}
	return ""
}

// asksQuantity: câu hỏi lượng — mang chữ hỏi lượng của pack ("bao nhiêu", "định mức", "mấy"; gõ không dấu vẫn khớp), hoặc nêu một con số
// thuộc chiều đo nghiệp vụ ("đổ 4 khối dầu đúng không?" — câu xác nhận số, bộ độc lập S4 24/10, S4M-46). Tài liệu không phải nguồn của
// số (P4), nên dự phòng S4 thà bỏ sót câu quy trình hỏi thời hạn ("đối soát trong mấy tiếng?" — pack coi "mấy" là chữ hỏi lượng từ vòng
// sửa S4) còn hơn trả lời câu số liệu bằng đoạn quy trình. Đã thử 24/10 và bỏ: chỉ tính chữ hỏi lượng khi câu nhắc chiều đo nghiệp vụ —
// lọt "Hôm qua lượng xuất kho lệch bao nhiêu?"; tách "mấy tiếng" khỏi "bao nhiêu" cần danh sách từ thời lượng, không đặt trong lõi chung.
func (a *Ask) asksQuantity(in contracts.NormalizedInput) bool {
	if a.quantityMarker(in.Text) != "" {
		return true
	}
	// chỉ lượng CÓ SỐ (span lượng), không tính thuật ngữ có đơn vị mặc định — "dầu" một mình không phải câu hỏi lượng
	fact := a.factDimensions()
	return slices.ContainsFunc(in.Spans, func(sp contracts.Span) bool {
		u, ok := a.RT.Normalizer.Unit(sp.Value.Unit)
		return sp.Kind == contracts.ValueQuantity && ok && fact[u.Dimension]
	})
}

// fallbackIntent hỏi dự phòng S4. Câu hỏi lượng (asksQuantity), hay người hỏi thiếu capability của ý định tri thức thì không hỏi (không dò tài liệu hộ người không được
// đọc); dự phòng lỗi của BÊN THỨ BA (hết hạn mức, quá giờ…) thì giữ kết quả của luật và ghi vết — luật là đường mặc định; lỗi khác
// (hạ tầng, chính sách, mã) làm hỏng lượt như ở route tri thức. Ngữ cảnh mang
// đúng truy vấn tri thức của answerKnowledge (ngày hỏi, phạm vi, chủ đề) để dò chỉ mục thấy đúng những gì route RAG sẽ thấy.
func (a *Ask) fallbackIntent(ctx context.Context, now time.Time, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result, f IntentFallback) (intent.Result, error) {
	def, ok := a.RT.Intents.Def(f.Intent())
	if !ok || contracts.RouteKind(def.Route) != contracts.RouteRAG {
		return cls, contracts.Errorf(contracts.FaultCode, "dự phòng S4 khai ý định không phải ý định tri thức của pack: "+f.Intent())
	}
	if (def.Capability != "" && !a.RT.Policy.Allows(pr, def.Capability)) || a.asksQuantity(in) || a.RT.Intents.UnsupportedCue(in.Text) {
		return cls, nil
	}
	kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: now, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(in)})
	use, conf, why, err := f.Fallback(kctx, pr, in, cls)
	switch {
	case err != nil && !contracts.IsThirdParty(err):
		return cls, err // lỗi của mình / hạ tầng / chính sách: như route tri thức, không che thành "giữ luật"
	case err != nil:
		cls.Why.Reasons = append(slices.Clone(cls.Why.Reasons), "dự phòng S4 lỗi ("+contracts.FaultOf(err)+") — giữ kết quả của luật")
	case !use && why != "":
		cls.Why.Reasons = append(slices.Clone(cls.Why.Reasons), "dự phòng S4 không đổi route: "+why)
	case use:
		cls = intent.Result{
			Intent: contracts.Intent{Name: def.Name, Confidence: conf, Slots: map[string]contracts.Slot{}, Rule: "intent:fallback"},
			Why:    intent.Why{Reasons: append(slices.Clone(cls.Why.Reasons), "dự phòng S4 → "+def.Name+": "+why), Rejected: cls.Why.Rejected},
		}
	}
	return cls, nil
}
