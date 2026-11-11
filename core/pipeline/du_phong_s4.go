package pipeline

import (
	"cmp"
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
	// MinCover > 0: chỉ đổi route khi MỘT đoạn dò được chứa ít nhất tỉ lệ này từ nội dung của chủ đề câu hỏi (0 = tắt luật phủ chữ; cổng "không đoạn nào qua ngưỡng" của câu viết lại vẫn chạy). Luật "biết im" của chỉ
	// mục xét chữ có ở ĐÂU ĐÓ trong kho — trên văn bản dài gần như chữ nào cũng có, nên câu ngoài kho lọt sang tài liệu (đo 26/10, bộ phát triển: 7/11
	// câu bẫy bị trả lời bằng điều khoản lạc). Ứng dụng dựng bằng KnowledgeProbeFor (giá trị của pack, không khai thì ProbeMinCover).
	MinCover float64
}

// ProbeMinCover là độ phủ MẶC ĐỊNH của dự phòng S4, dùng khi pack không khai knowledge_fallback_min_cover.
// shortcut: chọn trên bộ phát triển 26/10, chưa đo trên bộ giữ lại.
const ProbeMinCover = 0.5

// KnowledgeProbeFor dựng dự phòng S4 cho ý định tri thức name với độ phủ tối thiểu của pack (packMinCover): pack
// không khai (nil) thì dùng mặc định ProbeMinCover, khai được giá trị kể cả 0 (tắt luật phủ chữ khi đã có xếp lại).
// MỘT nguồn độ phủ: cả bước dò (Fallback) lẫn cổng độ phủ của câu viết lại (hoi_thoai.go) đều đọc KnowledgeProbe.MinCover.
func KnowledgeProbeFor(k KnowledgeRetriever, name string, packMinCover *float64) KnowledgeProbe {
	mc := ProbeMinCover
	if packMinCover != nil {
		mc = *packMinCover
	}
	return KnowledgeProbe{Knowledge: k, Name: name, MinCover: mc}
}

func (p KnowledgeProbe) Intent() string { return p.Name }

// transientThirdParty: lỗi TẠM của bên thứ ba (hết hạn mức, sập tạm, quá giờ…) — chỉ loại này được nuốt thành "giữ kết quả của luật".
// Lỗi kéo dài của bên thứ ba (402 / 403: hết số dư, không có quyền) phải làm hỏng lượt: nuốt nó thì bot trả "ngoài phạm vi" hàng giờ mà
// không ai biết nhà cung cấp đã chết (04/11). Lỗi hạ tầng cũng Retryable nhưng không phải bên thứ ba — vẫn làm hỏng lượt như cũ.
func transientThirdParty(err error) bool {
	return contracts.IsThirdParty(err) && contracts.Retryable(err)
}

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
// đọc); dự phòng lỗi TẠM của BÊN THỨ BA (hết hạn mức, quá giờ…) thì giữ kết quả của luật và ghi vết — luật là đường mặc định; lỗi khác
// (hạ tầng, chính sách, mã, và lỗi KÉO DÀI của bên thứ ba như tài khoản bị từ chối 402 / 403) làm hỏng lượt như ở route tri thức. Ngữ cảnh mang
// đúng truy vấn tri thức của answerKnowledge (ngày hỏi, phạm vi, chủ đề) để dò chỉ mục thấy đúng những gì route RAG sẽ thấy.
func (a *Ask) fallbackIntent(ctx context.Context, now time.Time, pr contracts.Principal, in contracts.NormalizedInput, cls intent.Result, f IntentFallback) (intent.Result, error) {
	def, ok := a.RT.Intents.Def(f.Intent())
	if !ok || contracts.RouteKind(def.Route) != contracts.RouteRAG {
		return cls, contracts.Errorf(contracts.FaultCode, "dự phòng S4 khai ý định không phải ý định tri thức của pack: "+f.Intent())
	}
	note := func(why string) intent.Result {
		cls.Why.Reasons = append(slices.Clone(cls.Why.Reasons), "dự phòng S4 "+why)
		return cls
	}
	// Dòng vết 0e (bỏ dò, im không lý do) chỉ ghi cho câu ỨNG VIÊN "không khớp": lượt luật đã nhận ra ý định / đang hỏi lại vẫn được hỏi dự phòng
	// như cũ (phương án đo B2–B4 hỏi cả lượt đó), nhưng KnowledgeProbe không dò nó — ghi "không đổi route" ở đó là vết sai (soát độc lập 04/11).
	cand := cls.Intent.Name == "" && len(cls.NeedMeaning) == 0 && len(cls.Ambiguous) == 0
	skip := func(why string) intent.Result {
		if !cand {
			return cls
		}
		return note(why)
	}
	// Bỏ dò nhưng GHI lý do (0e): không dò tài liệu hộ người không được đọc, không dò câu mà tài liệu không phải nguồn (P4), không dò câu mang nghĩa pack chưa hỗ trợ.
	switch {
	case def.Capability != "" && !a.RT.Policy.Allows(pr, def.Capability):
		return skip("bỏ dò: người hỏi thiếu capability " + def.Capability + " của ý định tri thức"), nil
	case a.asksQuantity(in):
		return skip("bỏ dò: câu hỏi lượng — tài liệu không phải nguồn của số (P4)"), nil
	case a.RT.Intents.UnsupportedCue(in.Text):
		return skip("bỏ dò: câu mang nghĩa pack chưa hỗ trợ"), nil
	}
	// Report nhận lý do "im" mà chặng truy xuất đã tính (semantic.go, rag.go) — trước đây bị vứt vì KnowledgeQuery không mang Report.
	var rep contracts.RetrievalReport
	kctx := contracts.WithKnowledgeQuery(ctx, contracts.KnowledgeQuery{AsOf: now, InScope: a.RT.Policy.InScope, Topic: KnowledgeTopic(in), Report: &rep})
	use, conf, why, err := f.Fallback(kctx, pr, in, cls)
	switch {
	case err != nil && !transientThirdParty(err):
		return cls, err // lỗi của mình / hạ tầng / chính sách / tài khoản nhà cung cấp: như route tri thức, không che thành "giữ luật"
	case err != nil:
		return note("lỗi (" + contracts.FaultOf(err) + ") — giữ kết quả của luật"), nil
	case !use && why != "":
		return note("không đổi route: " + why), nil
	case !use:
		// câu ứng viên mà dự phòng không nói lý do (KnowledgeProbe: dò ra 0 đoạn): lấy lý do "im" chặng truy xuất ghi, không có thì câu mặc định
		return skip("không đổi route: " + cmp.Or(rep.Silence, "chỉ mục không trả đoạn người hỏi được đọc")), nil
	default:
		return intent.Result{
			Intent: contracts.Intent{Name: def.Name, Confidence: conf, Slots: map[string]contracts.Slot{}, Rule: "intent:fallback"},
			Why:    intent.Why{Reasons: append(slices.Clone(cls.Why.Reasons), "dự phòng S4 → "+def.Name+": "+why), Rejected: cls.Why.Rejected},
		}, nil
	}
}
