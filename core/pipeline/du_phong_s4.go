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
	// mã S2 nhận ra và số hiệu "bảng 3.9" / "mục 2.4" (KnowledgeTopic bỏ số khỏi chủ đề) vẫn là điều được hỏi: đoạn mang đúng mã / số hiệu là đoạn đúng
	// chủ đề (cs100 CS013, CS026, CS100)
	var codes []string
	for _, sp := range in.Spans {
		if sp.Kind == contracts.ValueCode && sp.Value.Text != "" && !slices.Contains(codes, sp.Value.Text) {
			codes = append(codes, sp.Value.Text)
		}
	}
	for _, r := range sectionRefs(in, true) { // nhãn bảng / hình (docLabels) cũng tính: đây là độ phủ của bước dò, không phải S9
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

// uncovered trả lý do khi MinCover > 0 và không đoạn nào của ev chứa đủ tỉ lệ từ nội dung words cộng mã codes; "" = đủ (hay không xét). Mã (không có
// dấu cách, dạng chuẩn "U-6299") khớp khi đứng trọn, bỏ dấu nối (codeIn: "U6299" khớp, "U-62991" không); số hiệu ("bang 3.9", có dấu cách) khớp khi
// đứng trọn (refIn).
func (p KnowledgeProbe) uncovered(ev []contracts.Evidence, words []string, codes ...string) string {
	why, _ := p.cover(ev, words, codes...)
	return why
}

// uncoveredText như uncovered nhưng chỉ đo trên CHỮ đoạn, không tính tên nguồn — cổng độ phủ của câu VIẾT LẠI (hoi_thoai.go, soát 26/10): model chèn
// chữ tiêu đề tài liệu vào câu viết lại thì không được tăng độ phủ. Bước dò S4 (Fallback) vẫn tính tên nguồn như chỉ mục chấm.
func (p KnowledgeProbe) uncoveredText(ev []contracts.Evidence, words []string) string {
	bare := slices.Clone(ev)
	for i := range bare {
		bare[i].Source.Name = ""
	}
	return p.uncovered(bare, words)
}

// cover như uncovered, cộng via khi đủ: qua luật nào, ở đoạn nào ("; qua mã «MT-024» + 2 từ nội dung ở TDS-MT-024#3") — vết S4 phải nói vì sao một
// câu dính mã được trả lời (soát 02/11), không chỉ "luật không nhận ra ý định".
func (p KnowledgeProbe) cover(ev []contracts.Evidence, words []string, codes ...string) (why, via string) {
	n := len(words) + len(codes)
	if p.MinCover <= 0 || n == 0 {
		return "", ""
	}
	best, bestID := 0, ""
	for _, e := range ev { // tên tài liệu cùng chữ của đoạn, như chỉ mục chấm: hàng "Bảng 3.4" không lặp lại chữ của tiêu đề (cs100 CS022: 0 / 7)
		text := e.Source.Name + "\n" + e.Text
		w, c := normalization.CoveredBy(words, text), 0
		var hit []string
		for _, code := range codes {
			if strings.Contains(code, " ") && refIn(text, code) || !strings.Contains(code, " ") && codeIn(text, code) {
				c, hit = c+1, append(hit, code)
			}
		}
		// đoạn mang ĐÚNG mã câu hỏi nêu và ít nhất một từ nội dung: đủ — câu nêu hai mã ("so liều U-6299 với U-6920") mà mỗi TDS chỉ mang một mã,
		// cộng chữ đệm khẩu ngữ, không bao giờ đạt nửa số từ (cs100 CS013, CS098, CS100). Mã không có trong kho (U-7777) không khớp đoạn nào.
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

// refIn: text chứa số hiệu key ("bang 3.9", đã bỏ dấu) đứng trọn — so bỏ dấu, chữ thường; không khớp "bảng 3.91" hay "bảng 3.9.1".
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

// codeIn: text chứa mã code đứng trọn — so bỏ dấu nối, khoảng trắng, chữ hoa / thường ("MT- 024" = "MT-024" = "mt024"), nhưng mã phải bắt đầu và kết thúc
// ở biên của các cụm chữ / số của text: "MT-0241", "SMT-024", "MT 0245" không chứa "MT-024".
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

// alnumUpper: chỉ giữ chữ / số, viết hoa — so mã không phụ thuộc dấu nối, khoảng trắng ("MT- 024" = "MT-024" = "mt024").
func alnumUpper(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}
		return -1
	}, s)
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
	in = a.canonCodes(in, now) // dò bằng mã dạng chuẩn ("mt024" → "MT-024"), như câu truy xuất của route tri thức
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
