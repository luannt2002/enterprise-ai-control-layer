package pipeline

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// knowledgePart trả phần TRI THỨC của câu HYBRID: các vế mang từ khoá của ý định tri thức, nối lại theo thứ tự; "" khi không tách được (không vế nào,
// hay mọi vế đều mang từ khoá) — khi đó dùng cả câu như cũ. Vế cắt ở dấu , ; . ? ! có khoảng trắng hay hết câu theo sau ("1,5 lít" không bị cắt). Vế
// số liệu (máy nào, hôm nào, bao nhiêu lít) không phải điều tài liệu được hỏi: để nó trong chủ đề thì chữ của nửa số liệu bị chỉ mục đếm là "từ
// ngoài kho" và phần quy trình bị im oan. Chỉ đổi câu TRUY XUẤT và phía câu hỏi của S9 kiểm đối tượng; ngày hỏi tài liệu, câu đưa model và S9 kiểm số
// vẫn theo câu gốc (answerKnowledge) — vì vậy model sinh câu của ứng dụng KHÔNG nhận phần tri thức của HYBRID (models.Request.Hybrid, D-RAG-08): tách vế
// không chắc (câu một vế, nối bằng "và") thì câu gốc còn vế số liệu.
func knowledgePart(raw string, keywords []string) string {
	var clauses []string
	start := 0
	for i := 0; i < len(raw); i++ {
		if strings.IndexByte(",;.?!", raw[i]) >= 0 && (i+1 == len(raw) || raw[i+1] == ' ' || raw[i+1] == '\n') {
			clauses = append(clauses, raw[start:i+1])
			start = i + 1
		}
	}
	clauses = append(clauses, raw[start:])
	var kept []string
	n := 0
	for _, c := range clauses {
		if c = strings.TrimSpace(c); c == "" {
			continue
		}
		n++
		if slices.ContainsFunc(keywords, func(k string) bool { return normalization.ContainsPhrase(c, k) }) {
			kept = append(kept, c)
		}
	}
	if len(kept) == 0 || len(kept) == n {
		return ""
	}
	return strings.Join(kept, " ")
}

// KnowledgeTopic là phần câu hỏi nói về CHỦ ĐỀ, đưa cho chỉ mục tri thức (contracts.KnowledgeQuery.Topic): câu gốc bỏ các span con
// số, lượng, tiền, ngày, kỳ, giờ, mã mà S2 đã chuẩn hoá — đó là đối tượng của câu (máy nào, hôm nào, bao nhiêu), không phải điều tài
// liệu nói tới. Thuật ngữ của pack ở lại: chính nó là điều được hỏi.
func KnowledgeTopic(in contracts.NormalizedInput) string {
	b := []byte(in.Raw)
	for _, s := range in.Spans {
		if s.Kind == contracts.ValueTerm || s.Start < 0 || s.End > len(b) || s.Start >= s.End {
			continue
		}
		for i := s.Start; i < s.End; i++ {
			b[i] = ' ' // span nằm trọn trên ranh ký tự (vị trí byte của S2) nên thay cả dải không làm hỏng UTF-8
		}
	}
	return string(b)
}

// expandAbbr trả câu hỏi với mỗi viết tắt S2 đã phân định (span luật "abbr:…") thay bằng nhãn thuật ngữ của pack ("Đ 5 K 1" → "Điều 5 khoản 1"), đã
// chuẩn hoá lại; không có viết tắt nào thì trả nguyên in. Chỉ mục tri thức so chữ của TÀI LIỆU, không biết viết tắt của tenant: "Đ", "K" là từ ngoài kho, câu
// bị im oan ("chủ đề ngoài kho"). Bí danh của thuật ngữ không bị đổi: "nhiên liệu" vẫn là "nhiên liệu" — chữ tài liệu dùng.
// Giới hạn đã biết: mở viết tắt KHÔNG chọn được điều / khoản — số hiệu điều, khoản không tham gia xếp hạng của chỉ mục (việc của capability tri thức),
// nên "Điều 5 khoản 1 quy định gì?" có thể trích điều khác nhiều chữ "quy định" hơn, viết đủ hay viết tắt như nhau.
func (a *Ask) expandAbbr(in contracts.NormalizedInput, now time.Time) contracts.NormalizedInput {
	in = a.canonCodes(in, now)
	var b strings.Builder
	last := 0
	for _, sp := range in.Spans {
		def, ok := a.RT.Normalizer.Term(sp.Value.Text)
		if sp.Kind != contracts.ValueTerm || !strings.HasPrefix(sp.Rule, "abbr:") || !ok || def.Label == "" || sp.Start < last || sp.End > len(in.Raw) {
			continue
		}
		b.WriteString(in.Raw[last:sp.Start] + def.Label)
		last = sp.End
	}
	if last == 0 {
		return in
	}
	return a.RT.Normalizer.Normalize(b.String()+in.Raw[last:], normalization.Options{Now: now})
}

// canonCodes trả câu hỏi với mỗi mã S2 nhận ra (mẫu mã của pack, span luật "code:…") viết lại ở DẠNG CHUẨN, đã chuẩn hoá lại; không mã nào đổi thì trả
// nguyên in. Tài liệu viết "MT-024" (chỉ mục tách "mt" + "024") còn người hỏi gõ "mt024" (một từ): không viết lại thì từ khoá không khớp, câu bị
// coi là ngoài kho (cs100 CS092, CS094).
func (a *Ask) canonCodes(in contracts.NormalizedInput, now time.Time) contracts.NormalizedInput {
	var b strings.Builder
	last := 0
	for _, sp := range in.Spans {
		if sp.Kind != contracts.ValueCode || !strings.HasPrefix(sp.Rule, "code:") || sp.Value.Text == "" || sp.Value.Text == sp.Raw ||
			sp.Start < last || sp.End > len(in.Raw) {
			continue
		}
		b.WriteString(in.Raw[last:sp.Start] + sp.Value.Text)
		last = sp.End
	}
	if last == 0 {
		return in
	}
	return a.RT.Normalizer.Normalize(b.String()+in.Raw[last:], normalization.Options{Now: now})
}

// refLabels là nhãn đánh mục / số hiệu văn bản quy phạm tiếng Việt: lớp từ đóng của ngôn ngữ, không của một tenant (như chữ hỏi ở normalization/hoi_vi.go).
var refLabels = []string{"điều", "khoản", "điểm", "mục", "chương", "phụ lục", "thông tư", "nghị định", "quyết định"}

// docLabels là nhãn đánh số bảng / hình của tài liệu ("bảng 3.3", "hình 2.4"): số hiệu theo sau là TÊN chỗ được nhắc như số hiệu văn bản. Chỉ khi pack
// bật number_kinds (S9 có loại số); pack khác giữ đúng refLabels.
var docLabels = []string{"bảng", "hình", "biểu đồ", "sơ đồ"}

// refPattern: "<nhãn> [số] <số hiệu>" — nhãn có dấu hay gõ không dấu, không phân biệt hoa thường; số hiệu là chữ số, có thể nối bằng "." / "/" ("09/2020").
// refNext: chữ mở đầu phần theo sau số hiệu mà vẫn kết thúc cụm — một nhãn số hiệu khác ("khoản 2 Điều 11") hay "của". docRefPattern / docRefNext: như
// trên, thêm docLabels.
var refPattern, refNext = refRegexps(refLabels)
var docRefPattern, docRefNext = refRegexps(append(slices.Clone(refLabels), docLabels...))

func refRegexps(names []string) (*regexp.Regexp, *regexp.Regexp) {
	var alt []string
	for _, l := range names {
		alt = append(alt, regexp.QuoteMeta(l), regexp.QuoteMeta(normalization.Fold(l)))
	}
	labels := strings.Join(alt, "|")
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])((` + labels + `)(?:\s+(?:số|so))?\s+(\d+(?:[./]\d+)*))`),
		regexp.MustCompile(`(?i)^(?:` + labels + `|của|cua)(?:[^\p{L}\p{N}]|$)`)
}

// sectionRef là một số hiệu trong câu đã chuẩn hoá: key = nhãn bỏ dấu viết thường + số hiệu ("dieu 11") để so câu hỏi với câu trả lời; num = vị trí byte
// của số hiệu trong Raw.
type sectionRef struct {
	key string
	num [2]int
}

// sectionRefs trả các số hiệu "<nhãn> [số] <số hiệu>" của in mà chắc là TÊN của chỗ được nhắc, không phải lượng: số hiệu chỉ gồm span số / mã nằm trọn trong
// cụm, không chạm span lượng, tiền, ngày, kỳ nào S2 đọc ("khoản 5 triệu" là món tiền), và cụm dừng ở hết câu, dấu câu, một nhãn khác hay "của" (refNext).
// Nhãn đồng âm với danh từ mang lượng ("khoản" = món tiền, "điểm" = điểm số) mà có chữ theo sau ("khoản 12 ngày", "Điều 30 ngày", "điểm 8 trở lên") thì
// không phải số hiệu — số được kiểm như mọi số. Đánh đổi theo hướng an toàn: "Điều 11 quy định …" cũng bị kiểm, chặn oan khi đoạn trích không mang số 11.
// docs (pack bật number_kinds): nhận thêm docLabels; số hiệu NHIỀU CẤP ("3.3", "2.4") sau nhãn bảng / hình là tên dù có chữ theo sau ("bảng 3.3 mẫu lần 2"
// — số đếm không viết nhiều cấp; lượng nhiều cấp có đơn vị S2 đọc thì đã bị loại ở luật span dưới).
func sectionRefs(in contracts.NormalizedInput, docs bool) []sectionRef {
	pattern, next := refPattern, refNext
	if docs {
		pattern, next = docRefPattern, docRefNext
	}
	var out []sectionRef
	for _, m := range pattern.FindAllStringSubmatchIndex(in.Raw, -1) {
		ns, ne := m[6], m[7]
		rest := strings.TrimLeft(in.Raw[ne:], " ")
		label := normalization.Fold(strings.ToLower(in.Raw[m[4]:m[5]]))
		named := docs && slices.ContainsFunc(docLabels, func(l string) bool { return normalization.Fold(l) == label }) && strings.ContainsAny(in.Raw[ns:ne], "./")
		if r, _ := utf8.DecodeRuneInString(rest); rest != "" && (unicode.IsLetter(r) || unicode.IsDigit(r)) && !next.MatchString(rest) && !named {
			continue
		}
		num := false
		for _, sp := range in.Spans {
			if sp.End <= ns || sp.Start >= ne {
				continue
			}
			if num = (sp.Kind == contracts.ValueNumber || sp.Kind == contracts.ValueCode) && sp.Start >= ns && sp.End <= ne; !num {
				break
			}
		}
		if num {
			out = append(out, sectionRef{key: label + " " + in.Raw[ns:ne], num: [2]int{ns, ne}})
		}
	}
	return out
}
