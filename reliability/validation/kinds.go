package validation

import (
	"cmp"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// S9 có LOẠI SỐ (Gốc 4 mục 3; pack bật number_kinds, mặc định tắt). Số của bản nháp không có trong bằng chứng vẫn được giao khi nó là:
//   - số NGƯỜI HỎI ĐƯA (AskedNumbers): số người hỏi gõ ở lượt này làm TIỀN ĐỀ cho một câu hỏi nội dung ("lab mình tầm 30 độ sao vẫn đạt?"; câu có
//     dấu hiệu có / không ở bất kỳ đâu thì không — premiseSentences), bản nháp nhắc lại cùng giá trị, cùng khoá đơn vị (unitKey) và trong đúng cụm của
//     câu hỏi ở CẢ HAI phía của số (before, after), và bằng chứng không gán giá trị khác cho cụm đó (contradicted); hoặc là toán hạng của một phép
//     tính đã tự tính lại khớp;
//   - số TÍNH RA: kết quả của một phép tính viết tường minh trong bản nháp ("2 kg × 2 % = 40 g") mà mọi toán hạng có nguồn cùng đơn vị, kết quả không
//     trùng một toán hạng ("30 độ × 1 = 30 độ" không suy ra gì) và S9 tự tính lại khớp ("=" đúng bằng; "≈" trong làm tròn).
//
// Số tham chiếu (số hiệu bảng / mục người hỏi gõ) không qua đây: luồng hỏi che đúng vị trí của nó trước khi kiểm (core/pipeline sectionRefs). Mọi số
// khác vẫn phải có trong bằng chứng như Fidelity. Loại số chỉ để ghi vết: câu giao CHƯA mang nhãn cho người đọc ("số bạn đưa", "số tính ra") — bước 10.
const (
	KindAsked    = "người hỏi đưa"
	KindComputed = "tính ra"
)

// NumberKind là một số của bản nháp không có trong bằng chứng mà vẫn được nhận: loại và căn cứ, để ghi vết.
type NumberKind struct {
	Raw    string // nguyên văn trong bản nháp
	Kind   string // KindAsked | KindComputed
	Detail string // số nào của câu hỏi, hay phép tính nào (chữ người hỏi bọc contracts.Quote: vết che được khi câu mang bí mật)
}

// AskedNumber là một số người hỏi gõ (hay một số của bằng chứng): giá trị chuẩn, khoá đơn vị (unitKey) và các từ nội dung đứng trước / sau nó trong
// cùng vế (before, after) — cụm mà số đó thuộc về.
type AskedNumber struct {
	Raw, Number, Unit string
	Before, After     []string
	PercentColumn     bool // số của bằng chứng là ô bảng không chữ đơn vị mà PercentCell đọc là phần trăm
}

// numberAt dựng AskedNumber của span sp trong raw.
func numberAt(raw string, sp contracts.Span) AskedNumber {
	key, end := unitKey(raw, sp)
	return AskedNumber{Raw: sp.Raw, Number: sp.Value.Number, Unit: key, Before: before(raw, sp.Start), After: after(raw, end)}
}

// TypedFidelity là Fidelity của S9 có loại số: số không có trong bằng chứng được nhận khi là số người hỏi đưa (asked) hay số tính ra, và trả về kèm
// loại. Số khác — kể cả số người hỏi đưa nhưng khác giá trị / đơn vị, kết quả phép tính sai, toán hạng không nguồn — vẫn vi phạm như Fidelity.
// ignore: chữ của bản nháp bên gọi đã tự kiểm, bỏ qua như tham số cùng tên của Fidelity (số tính ra theo phần trăm của core/pipeline lenientNumbers).
func TypedFidelity(norm *normalization.Engine, draft contracts.Draft, pkg contracts.ContextPackage, asked []AskedNumber,
	now time.Time, ignore ...string) ([]contracts.Violation, []NumberKind) {

	return fidelity(norm, draft, pkg, ignore, &numberKinds{asked: asked}, now)
}

// numberKinds giữ đầu vào và kết quả phân loại của một lần TypedFidelity. Con trỏ nil (Fidelity) = không phân loại.
type numberKinds struct {
	asked    []AskedNumber
	evidence []AskedNumber // số của bằng chứng kèm khoá đơn vị và cụm: nguồn của toán hạng, và căn cứ của contradicted
	raw      string
	results  map[int]string // chỉ số span → phép tính đã tự tính lại khớp
	operands map[int]string // chỉ số span → toán hạng là số người hỏi đưa của một phép tính đã khớp
}

// kind trả loại của span thứ i (đã biết là không có trong bằng chứng).
func (k *numberKinds) kind(got contracts.NormalizedInput, i int) (NumberKind, bool) {
	if k == nil {
		return NumberKind{}, false
	}
	sp := got.Spans[i]
	if expr, ok := k.results[i]; ok {
		return NumberKind{Raw: sp.Raw, Kind: KindComputed, Detail: expr}, true
	}
	if d, ok := k.operands[i]; ok {
		return NumberKind{Raw: sp.Raw, Kind: KindAsked, Detail: d}, true
	}
	// nhắc lại số người hỏi đưa: vế của bản nháp quanh số phải nhắc lại cụm của số đó ở câu hỏi — phía trước có từ nội dung đầu của cụm và mọi từ nội
	// dung đều thuộc phần trước của cụm, phía sau mọi từ nội dung đều thuộc phần sau của cụm. Số của người hỏi không được gán cho điều khác ("phòng mình
	// tầm 30 độ thì ngưỡng là bao nhiêu?" → "Ngưỡng là 30 độ", "Ngưỡng thì tầm 30 độ", "Phòng mình tầm 30 độ là ngưỡng" bị chặn); vế không có từ nội
	// dung nào phía trước thì không gắn được
	key, end := unitKey(got.Raw, sp)
	pre, post := before(got.Raw, sp.Start), after(got.Raw, end)
	within := func(ws, phrase []string) bool {
		return !slices.ContainsFunc(ws, func(w string) bool { return !slices.Contains(phrase, w) })
	}
	for _, a := range k.asked {
		if a.Unit == key && decimal.Equal(a.Number, sp.Value.Number) && len(a.Before) > 0 && slices.Contains(pre, a.Before[0]) &&
			within(pre, a.Before) && within(post, a.After) && !k.contradicted(sp.Value.Number, key, pre) {
			return NumberKind{Raw: sp.Raw, Kind: KindAsked, Detail: "khớp " + contracts.Quote(a.Raw) + " của câu hỏi"}, true
		}
	}
	return NumberKind{}, false
}

// contradicted: bằng chứng gán một giá trị KHÁC, cùng khoá đơn vị, cho cùng từ đứng ngay trước (bằng chứng "trước 5 ngày", bản nháp "trước 30 ngày"):
// số người hỏi đưa trái với tài liệu, nhắc lại nó là khẳng định sai. pre không rỗng.
func (k *numberKinds) contradicted(number, key string, pre []string) bool {
	return slices.ContainsFunc(k.evidence, func(e AskedNumber) bool {
		return e.Unit == key && len(e.Before) > 0 && e.Before[len(e.Before)-1] == pre[len(pre)-1] && !decimal.Equal(e.Number, number)
	})
}

// match tìm trong ns số cùng giá trị VÀ cùng khoá đơn vị.
func match(ns []AskedNumber, number, unit string) (AskedNumber, bool) {
	for _, a := range ns {
		if a.Unit == unit && decimal.Equal(a.Number, number) {
			return a, true
		}
	}
	return AskedNumber{}, false
}

// unitKey là khoá đơn vị để so hai lần nhắc một số: đơn vị S2 đọc ra, kèm phần đuôi dính liền S2 bỏ lại ("0,1 kg/m2" → "kg/m2"); S2 không đọc ra
// (pack không khai đơn vị đó) thì chữ đơn vị đứng ngay sau số (wordAfter: "30 độ" → "do", "30 m2" → "m2", "30 độ C" → "do c", "2 %" → "%");
// không có chữ nào ngay sau (hết câu, dấu câu) hay chữ đó là hư từ ("10 và 3", "15 triệu thì") → "". Trả kèm vị trí byte ngay sau chữ đơn vị.
func unitKey(raw string, sp contracts.Span) (string, int) {
	if sp.Value.Unit != "" {
		n := unitRest(raw[sp.End:])
		return sp.Value.Unit + normalization.Fold(strings.ToLower(raw[sp.End:sp.End+n])), sp.End + n
	}
	w, n := wordAfter(raw[sp.End:])
	return w, sp.End + n
}

// wordAfter trả chữ đơn vị đứng ngay sau s (bỏ dấu cách đầu) ở dạng khoá — "%", "‰", hay một từ bắt đầu bằng chữ cái / ký hiệu ("°C", "℃") kèm
// phần đuôi (unitRest), viết thường bỏ dấu, trừ hư từ (normalization.ContentWords) — và số byte đã đọc.
func wordAfter(s string) (string, int) {
	t := strings.TrimLeft(s, " ")
	r, w := utf8.DecodeRuneInString(t)
	switch {
	case r == '%' || r == '‰':
		return string(r), len(s) - len(t) + w
	case unicode.Is(unicode.So, r) || unicode.IsLetter(r):
		n := w + unitRest(t[w:])
		if len(normalization.ContentWords(t[:n])) == 0 && !unicode.Is(unicode.So, r) {
			return "", 0
		}
		return normalization.Fold(strings.ToLower(t[:n])), len(s) - len(t) + n
	}
	return "", 0
}

// unitRest: số byte phần đuôi của chữ đơn vị ở đầu s — chữ cái, dấu, chữ số / số mũ và ký hiệu dính liền ("m2", "m²", "°C"), "/" trước một chữ cái
// ("kg/m2"; "/" trước chữ số là dấu chia), rồi một chữ cái hoa đứng riêng ("độ C", "độ F"; trừ "X" — dấu nhân). Đơn vị khác đuôi là đơn vị khác.
func unitRest(s string) int {
	n := 0
	for n < len(s) {
		r, w := utf8.DecodeRuneInString(s[n:])
		if next, _ := utf8.DecodeRuneInString(s[n+w:]); r == '/' && unicode.IsLetter(next) ||
			unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || unicode.Is(unicode.So, r) {
			n += w
			continue
		}
		break
	}
	if c, w := utf8.DecodeRuneInString(s[min(n+1, len(s)):]); strings.HasPrefix(s[n:], " ") && unicode.IsUpper(c) && c != 'X' {
		if d, _ := utf8.DecodeRuneInString(s[n+1+w:]); !isWordRune(d) {
			n += 1 + w
		}
	}
	return n
}

// gluedUnit: số dính liền chữ thường ("500g") — S2 coi cả cụm là một từ nên không đọc ra span. Chỉ chữ thường để không nhận tên dạng "3D", "5G";
// số chỉ dạng nguyên hay thập phân dấu phẩy ("1.5kg" mơ hồ giữa dấu nghìn và dấu thập phân: không nhận, số đó vẫn phải có bằng chứng).
var gluedUnit = regexp.MustCompile(`(\d+(?:,\d+)?)(\p{Ll}+)`)

// yesNoMarks: dấu hiệu câu hỏi có / không hay câu hỏi lựa chọn — tiểu từ ("… đúng không?", "… chứ gì?", "… đúng không thì …", "… đạt chưa", "… à",
// "hả", "nhỉ", "chăng"), "có phải", "hay" / "hoặc" ("30 ngày hay bao nhiêu?"). Có một dấu hiệu ở BẤT KỲ chỗ nào trong câu là câu đòi bot xác nhận (hay
// chọn) con số người hỏi đưa: nhắc lại số đó ("Đúng, 30 ngày") là KHẲNG ĐỊNH, phải có bằng chứng như mọi số. Đóng khi lỗi: "không" / "chưa" phủ định
// ("30 độ sao không đạt?") cũng bị tính — số đó vẫn kiểm bằng bằng chứng như cũ. Lớp từ đóng của tiếng Việt (như nhãn số hiệu refLabels của luồng
// hỏi), không của một tenant.
var yesNoMarks = []string{"không", "ko", "k", "hông", "hok", "hem", "chưa", "chứ", "à", "ư", "hả", "nhỉ", "chăng", "có phải", "hay", "hoặc"}

// questionWords: chữ hỏi NỘI DUNG — câu hỏi một điều khác con số đã cho ("… 30 độ sao vẫn đạt", "pha 500g thì cân bao nhiêu"). "mấy", "gì", "nào" chỉ
// tính khi viết có dấu (gõ không dấu trùng chữ thường "may", "gi", "nao"), như normalization.SplitQuestions. Không có "ai", "đâu" ("AI", "đâu có").
var questionWords = []string{"bao nhiêu", "bao lâu", "bao giờ", "sao", "mấy", "gì", "nào"}

// accentedOnly: chữ chỉ tính khi viết có dấu — dạng không dấu trùng chữ thường hay tên ("may", "gi", "nao"; "a", "u" của "chất A", "mẫu U").
var accentedOnly = []string{"mấy", "gì", "nào", "à", "ư"}

// connectives: từ nối hai vế ("… 47 độ MÀ lab mình tầm 30 độ", "… 30 độ THÌ ngưỡng …") — số ở vế sau không thuộc chủ thể của vế trước.
var connectives = []string{"mà", "thì", "nhưng", "còn", "nên", "vì", "nếu", "khi", "và", "hay", "hoặc"}

// AskedNumbers trả các số người hỏi gõ trong q (câu đã chuẩn hoá) được phép nhắc lại: span số / lượng / tiền của S2 và số dính chữ đơn vị viết
// thường ("500g") nằm trong một câu TIỀN ĐỀ (premiseSentences), TRỪ số chạm một khoảng của skip (số hiệu tham chiếu — tên, không phải lượng).
func AskedNumbers(q contracts.NormalizedInput, skip [][2]int) []AskedNumber {
	premise := premiseSentences(q.Raw)
	touches := func(s, e int, rs [][2]int) bool {
		return slices.ContainsFunc(rs, func(r [2]int) bool { return s < r[1] && e > r[0] })
	}
	inPremise := func(s, e int) bool {
		return slices.ContainsFunc(premise, func(r [2]int) bool { return s >= r[0] && e <= r[1] })
	}
	var out []AskedNumber
	var taken [][2]int
	for _, sp := range q.Spans {
		taken = append(taken, [2]int{sp.Start, sp.End})
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			if !touches(sp.Start, sp.End, skip) && inPremise(sp.Start, sp.End) {
				out = append(out, numberAt(q.Raw, sp))
			}
		}
	}
	for _, m := range gluedUnit.FindAllStringSubmatchIndex(q.Raw, -1) {
		s, e := m[0], m[1]+unitRest(q.Raw[m[1]:]) // "30m2", "100g/m2": đuôi đơn vị
		prev, _ := utf8.DecodeLastRuneInString(q.Raw[:s])
		next, _ := utf8.DecodeRuneInString(q.Raw[e:])
		if s > 0 && (isWordRune(prev) || prev == '.' || prev == ',') || e < len(q.Raw) && isWordRune(next) ||
			touches(s, e, taken) || touches(s, e, skip) || !inPremise(s, e) {
			continue
		}
		if n, ok := decimal.Canonical(strings.Replace(q.Raw[m[2]:m[3]], ",", ".", 1)); ok {
			out = append(out, AskedNumber{Raw: q.Raw[s:e], Number: n, Unit: normalization.Fold(strings.ToLower(q.Raw[m[4]:e])), Before: before(q.Raw, s),
				After: after(q.Raw, e)})
		}
	}
	return out
}

// premiseSentences trả vị trí byte các câu mà số trong đó là TIỀN ĐỀ người hỏi đưa: câu có chữ hỏi nội dung (asksContent) và không có dấu hiệu có /
// không hay lựa chọn nào (yesNoMarks) ở bất kỳ chỗ nào trong câu. Câu ngắt ở ? ! ; xuống dòng hay dấu chấm (trừ dấu chấm giữa hai chữ số).
// Danh sách DƯƠNG, đóng khi lỗi: câu kể và câu hỏi có / không ở mọi dạng ("… à?", "Có phải … ?", "… . Đúng không?", "… chứ gì?", "… đúng không thì …
// bao lâu?") không được nhận, nên số trong đó vẫn phải có bằng chứng — nhắc lại nó là xác nhận.
func premiseSentences(raw string) [][2]int {
	var out [][2]int
	start := 0
	for i, r := range raw + "\n" {
		if r == '?' || r == '!' || r == ';' || r == '\n' || r == '.' && !betweenDigits(raw, i) {
			end := min(i, len(raw))
			if s := raw[start:end]; asksContent(s) && !echoSao(s) && !slices.ContainsFunc(yesNoMarks, func(w string) bool { return hasWord(s, w) }) {
				out = append(out, [2]int{start, end})
			}
			start = i + 1
		}
	}
	return out
}

// asksContent: s có một chữ hỏi nội dung (questionWords).
func asksContent(s string) bool {
	return slices.ContainsFunc(questionWords, func(w string) bool { return hasWord(s, w) })
}

// echoSao: s có "sao" đứng cuối vế mà không trong "thì / vì / tại / làm sao" — "… 30 ngày sao?", "… 30 ngày sao, vậy …" là hỏi lại để xác nhận, không
// phải hỏi nội dung ("… 30 độ sao vẫn đạt?", "… 5 ngày thì sao?").
func echoSao(s string) bool {
	s = normalization.NFC(s)
	return slices.ContainsFunc(normalization.PhraseSpans(s, "sao"), func(sp [2]int) bool {
		prev := strings.FieldsFunc(s[:sp[0]], func(r rune) bool { return !isWordRune(r) })
		next, _ := utf8.DecodeRuneInString(strings.TrimLeft(s[sp[1]:], " "))
		return !isWordRune(next) && (len(prev) == 0 || !slices.ContainsFunc([]string{"thì", "vì", "tại", "làm"}, func(w string) bool {
			return normalization.ContainsPhrase(prev[len(prev)-1], w)
		}))
	})
}

// hasWord: s có w ở ranh giới từ, theo luật dấu của normalization.ContainsPhrase (gõ không dấu cũng khớp); chữ của accentedOnly phải viết có dấu.
func hasWord(s, w string) bool {
	s = normalization.NFC(s)
	return slices.ContainsFunc(normalization.PhraseSpans(s, w), func(sp [2]int) bool {
		return !slices.Contains(accentedOnly, w) || strings.ToLower(s[sp[0]:sp[1]]) == w
	})
}

// betweenDigits: s[i] là dấu chấm / phẩy nằm giữa hai chữ số ("3.3", "1,5").
func betweenDigits(s string, i int) bool {
	p, _ := utf8.DecodeLastRuneInString(s[:i])
	n, _ := utf8.DecodeRuneInString(s[min(i+1, len(s)):])
	return unicode.IsDigit(p) && unicode.IsDigit(n)
}

// before trả các từ nội dung (normalization.ContentWords: bỏ hư từ, từ hỏi, xưng hô; dạng bỏ dấu) đứng trước byte i của raw trong cùng vế — cụm mà
// số ở i thuộc về. Vế ngắt ở , ; . ? ! xuống dòng (trừ dấu chấm / phẩy giữa hai chữ số) và ở từ nối (connectives, theo luật dấu của
// normalization.ContainsPhrase: gõ không dấu cũng khớp). Không ngắt ở ":" — "Ngưỡng tối thiểu: 30 độ" gán 30 cho "ngưỡng tối thiểu".
func before(raw string, i int) []string {
	s := raw[:i]
	for j := len(s) - 1; j >= 0; j-- {
		if strings.IndexByte(",;.?!\n", s[j]) >= 0 && !betweenDigits(s, j) {
			s = s[j+1:]
			break
		}
	}
	words := strings.FieldsFunc(s, func(r rune) bool { return !isWordRune(r) })
	for j := len(words) - 1; j >= 0; j-- {
		if slices.ContainsFunc(connectives, func(c string) bool { return normalization.ContainsPhrase(words[j], c) }) {
			words = words[j+1:]
			break
		}
	}
	return foldedContent(words)
}

// after trả các từ nội dung đứng sau byte i của raw (đã qua chữ đơn vị) trong cùng vế — phần sau của cụm. Vế ngắt như before, thêm ":" (sau ":" là ý
// mới: "Pha 500 g mẫu: chất A …").
func after(raw string, i int) []string {
	s := raw[i:]
	for j := 0; j < len(s); j++ {
		if strings.IndexByte(",;.?!:\n", s[j]) >= 0 && !betweenDigits(s, j) {
			s = s[:j]
			break
		}
	}
	words := strings.FieldsFunc(s, func(r rune) bool { return !isWordRune(r) })
	for j, w := range words {
		if slices.ContainsFunc(connectives, func(c string) bool { return normalization.ContainsPhrase(w, c) }) {
			words = words[:j]
			break
		}
	}
	return foldedContent(words)
}

// columnHeader: byte i của raw có nằm trong một dòng bảng markdown ("| … |") không (cell), và chữ ô tiêu đề cùng cột khi bảng có dòng tiêu đề (dòng
// đầu khối bảng, dòng kế là dòng kẻ "|---|"; không có → ""). Bảng ghi đơn vị ở tiêu đề cột, ô chỉ có số: "| STT | … | % |" … "| 2 | … | 87 |" — 87
// là %, số 2 của cột STT là số thứ tự.
// shortcut: prepare chỉ đọc "%" (ở tiêu đề hay ô đầu hàng, PercentCell); cột mang đơn vị khác ("Khối lượng (kg)") bị coi như cột không đơn vị — ô của nó không là nguồn của toán
// hạng (đóng khi lỗi); nâng khi có ca.
func columnHeader(raw string, i int) (head string, cell bool) {
	start := strings.LastIndexByte(raw[:i], '\n') + 1
	if !strings.HasPrefix(strings.TrimSpace(raw[start:i]), "|") {
		return "", false
	}
	rows := strings.Split(raw[:start], "\n")
	rows = rows[:len(rows)-1] // các dòng trước dòng của ô
	h := len(rows)
	for h > 0 && strings.HasPrefix(strings.TrimSpace(rows[h-1]), "|") {
		h--
	}
	if len(rows)-h < 2 || !strings.Contains(rows[h+1], "-") || strings.Trim(strings.TrimSpace(rows[h+1]), "|-: ") != "" {
		return "", true
	}
	cells, col := strings.Split(rows[h], "|"), strings.Count(raw[start:i], "|")
	if col >= len(cells) {
		return "", true
	}
	return cells[col], true
}

// PercentCell: byte i của raw có nằm trong một ô bảng markdown không (cell), và ô đó có là PHẦN TRĂM không: tiêu đề cùng cột (columnHeader) hay ô ĐẦU
// của hàng ghi "%" ("| … | % |" … "| 87 |"; "| Nhựa (%) | 87 |"). MỘT cách đọc cho S9 có loại số (prepare) và số tính ra ngầm của core/pipeline
// (percentsOf): cùng câu "500 g × 87 % = 435 g" cho cùng kết quả dù bảng ghi "%" ở tiêu đề cột hay ở ô đầu hàng.
func PercentCell(raw string, i int) (cell, percent bool) {
	head, cell := columnHeader(raw, i)
	if !cell {
		return false, false
	}
	start := strings.LastIndexByte(raw[:i], '\n') + 1
	row, _, _ := strings.Cut(raw[start:], "\n")
	cells := strings.Split(row, "|") // cells[1] là ô đầu của hàng
	return true, strings.Contains(head, "%") || strings.Count(raw[start:i], "|") > 1 && strings.Contains(cells[1], "%")
}

// foldedContent: từ nội dung (normalization.ContentWords) của words, dạng bỏ dấu.
func foldedContent(words []string) []string {
	var out []string
	for _, w := range normalization.ContentWords(strings.Join(words, " ")) {
		out = append(out, normalization.Fold(w))
	}
	return out
}

// prepare tìm các phép tính viết tường minh trong bản nháp đã chuẩn hoá got — "a op b … = c" (ít nhất một op: × x * · / ÷ + − -; "=" hay "≈"; mọi op
// cùng nhóm nhân / chia hay cùng nhóm cộng / trừ) — và giữ các kết quả S9 TỰ TÍNH LẠI khớp. Mỗi toán hạng phải có nguồn CÙNG giá trị và CÙNG khoá đơn
// vị (unitKey): một số người hỏi đưa, hay một số của bằng chứng; riêng "%" còn lấy nguồn từ ô bảng không chữ đơn vị là phần trăm
// (PercentCell: dưới cột tiêu đề "%" — "| … | % |" … "| 87 |" — hay cùng hàng với ô đầu ghi "%"); ô bảng trần khác (cột STT, mã…; bảng không dòng tiêu đề) không là nguồn nào. "12 kg" không lấy nguồn từ
// "12 tháng" hay "| 12 |", "2 %" hay "× 2" không lấy nguồn từ ô cột STT, "10" không lấy nguồn từ "10 phần". Phép tính trộn hai nhóm dấu, không trọn (dấu phép tính đứng trước toán hạng đầu), đơn vị không khớp, toán hạng không nguồn, kết quả
// trùng một toán hạng (không suy ra gì: "30 độ × 1 = 30 độ"), kết quả lệch (compute), hay chỉ là "a = b": kết quả không được nhận — bị kiểm như số
// khẳng định. Kết quả không làm nguồn cho phép tính sau và không được nhắc lại ở chỗ khác.
func (k *numberKinds) prepare(norm *normalization.Engine, got contracts.NormalizedInput, pkg contracts.ContextPackage, now time.Time) {
	if k == nil {
		return
	}
	k.raw, k.results, k.operands = got.Raw, map[int]string{}, map[int]string{}
	for _, e := range pkg.Evidence {
		ev := norm.Normalize(e.Text, normalization.Options{Now: now})
		for _, sp := range ev.Spans {
			switch sp.Kind {
			case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
				key, _ := unitKey(ev.Raw, sp) // số bằng chứng không cần After: không dựng (đo vòng 3: after chiếm ~1/5 thời gian prepare)
				cell, percent := PercentCell(ev.Raw, sp.Start)
				if key == "" && cell && !percent {
					continue // ô bảng trần không phải phần trăm (cột STT, mã…; bảng không dòng tiêu đề): không là nguồn của toán hạng
				}
				k.evidence = append(k.evidence, AskedNumber{Raw: sp.Raw, Number: sp.Value.Number, Unit: key, Before: before(ev.Raw, sp.Start),
					PercentColumn: key == "" && percent})
			}
		}
	}
	var idx []int // span số / lượng / tiền, theo thứ tự trong câu
	for i, sp := range got.Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			idx = append(idx, i)
		}
	}
	for n := 1; n < len(idx); n++ {
		res := got.Spans[idx[n]]
		op, ok := k.gap(got.Spans[idx[n-1]], res.Start)
		if !ok || op != '=' && op != '~' {
			continue
		}
		terms := []calcTerm{k.term(got, idx[n-1])}
		var ops []byte
		for j := n - 1; j > 0; j-- {
			o, ok := k.gap(got.Spans[idx[j-1]], got.Spans[idx[j]].Start)
			if !ok || o == '=' || o == '~' {
				break
			}
			terms = slices.Insert(terms, 0, k.term(got, idx[j-1]))
			ops = slices.Insert(ops, 0, o)
		}
		if len(ops) == 0 {
			continue // "a = b": không có phép tính nào để tự tính lại
		}
		if last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(got.Raw[:terms[0].sp.Start], " ")); strings.ContainsRune("×*·/÷+-−()", last) {
			continue // phép tính không trọn: phần bên trái không đọc được ("(2 + 3) × 4 = 20")
		}
		r := k.term(got, idx[n])
		if slices.ContainsFunc(terms, func(t calcTerm) bool { return t.key == r.key && decimal.Equal(t.sp.Value.Number, r.sp.Value.Number) }) {
			continue // kết quả trùng một toán hạng: phép tính không suy ra gì, chỉ gán lại số đó ("Ngưỡng = 30 độ × 1 = 30 độ")
		}
		asked := map[int]string{} // toán hạng lấy nguồn từ câu hỏi
		sourced := true
		for _, t := range terms {
			if slices.ContainsFunc(k.evidence, func(e AskedNumber) bool {
				return (e.Unit == t.key || e.PercentColumn && t.key == "%") && decimal.Equal(e.Number, t.sp.Value.Number)
			}) {
				continue
			}
			a, ok := match(k.asked, t.sp.Value.Number, t.key)
			sourced = sourced && ok
			asked[t.i] = a.Raw
		}
		if !sourced {
			continue
		}
		if v, ok := compute(norm, terms, ops, r, op == '~'); ok {
			expr := strings.TrimSpace(got.Raw[terms[0].sp.Start:res.End])
			k.results[idx[n]] = fmt.Sprintf("phép tính %s, S9 tính lại ra %s", contracts.Quote(expr), decimal.Format(v))
			for i, raw := range asked {
				k.operands[i] = "khớp " + contracts.Quote(raw) + " của câu hỏi, toán hạng của phép tính " + contracts.Quote(expr)
			}
		}
	}
}

// calcTerm là một số trong phép tính: chỉ số span trong bản nháp, span của S2 và khoá đơn vị (unitKey).
type calcTerm struct {
	i   int
	sp  contracts.Span
	key string
}

func (k *numberKinds) term(got contracts.NormalizedInput, i int) calcTerm {
	key, _ := unitKey(got.Raw, got.Spans[i])
	return calcTerm{i: i, sp: got.Spans[i], key: key}
}

// gap đọc đoạn chữ giữa số a và vị trí end (số kế tiếp): [chữ đơn vị của a, khi S2 không đọc ra] + MỘT dấu (op của phép tính, '=' cho "=", '~' cho "≈"),
// không gì khác. "x" đứng riêng là dấu nhân, không phải chữ đơn vị.
func (k *numberKinds) gap(a contracts.Span, end int) (byte, bool) {
	g := k.raw[a.End:end]
	if op, ok := calcOp(g); ok {
		return op, true
	}
	if a.Value.Unit != "" {
		return 0, false
	}
	tok, n := wordAfter(g)
	if tok == "" {
		return 0, false
	}
	return calcOp(g[n:])
}

// calcOp: s (bỏ dấu cách hai đầu) là đúng một dấu phép tính.
func calcOp(s string) (byte, bool) {
	switch strings.TrimSpace(s) {
	case "×", "x", "X", "*", "·":
		return '*', true
	case "/", "÷":
		return '/', true
	case "+":
		return '+', true
	case "-", "−":
		return '-', true
	case "=":
		return '=', true
	case "≈":
		return '~', true
	}
	return 0, false
}

// calcQty là một số trong phép tính đã quy về đơn vị cơ sở: dim = "chiều:<dimension>" (đơn vị S2 đã khai, giá trị × to_base), "chữ:<từ>" (chữ đơn
// vị S2 không biết — chỉ so bằng nhau, không đổi được), "%" hay "" (không đơn vị).
type calcQty struct {
	v   *big.Rat
	dim string
}

func quantity(norm *normalization.Engine, t calcTerm) (calcQty, bool) {
	v, ok := decimal.Parse(t.sp.Value.Number)
	if !ok {
		return calcQty{}, false
	}
	switch key := t.key; {
	case key == "" || key == "%":
		return calcQty{v, key}, true
	case t.sp.Value.Unit == "":
		return calcQty{v, "chữ:" + key}, true
	default:
		def, ok := norm.Unit(key)
		if !ok {
			return calcQty{}, false
		}
		f, ok := decimal.Parse(cmp.Or(def.ToBase, "1"))
		return calcQty{v.Mul(v, f), "chiều:" + def.Dimension}, ok
	}
}

// compute tự tính lại terms nối bằng ops và so với kết quả r, trả giá trị tính được (theo đơn vị của r) khi khớp.
//   - Nhóm cộng / trừ: mọi toán hạng cùng đơn vị với r; không đơn vị chỉ khi r là "%" ("70 + 20 + 10 = 100 %") — không cộng ô bảng trần ra đơn vị
//     bịa ("= 100 kg").
//   - Nhóm nhân / chia: "%" là hệ số / 100; đơn vị ở số chia phải triệt tiêu với một đơn vị ở số bị chia; còn lại đúng một đơn vị thì r cùng đơn vị đó
//     (cùng chiều đo nếu đơn vị S2 đã khai: "2 kg × 2 % = 40 g" khi pack khai g, kg), không còn đơn vị nào thì r không đơn vị hay "%".
//   - Khớp: "=" thì tính lại ĐÚNG BẰNG r ("1,5 × 1 = 2" không khớp); approx ("≈") thì lệch không quá nửa đơn vị ở chữ số cuối của r VÀ không quá 1 %
//     giá trị tính lại ("10 / 3 ≈ 3,33" khớp; "2 kg × 2 % ≈ 0 kg" không khớp).
func compute(norm *normalization.Engine, terms []calcTerm, ops []byte, r calcTerm, approx bool) (*big.Rat, bool) {
	res, ok := quantity(norm, r)
	if !ok {
		return nil, false
	}
	qs := make([]calcQty, len(terms))
	for i, t := range terms {
		if qs[i], ok = quantity(norm, t); !ok {
			return nil, false
		}
	}
	additive := len(ops) > 0 && (ops[0] == '+' || ops[0] == '-')
	for _, o := range ops {
		if (o == '+' || o == '-') != additive {
			return nil, false // trộn nhóm cộng với nhóm nhân: thứ tự tính mơ hồ
		}
	}
	unitOf := func(dim string) *big.Rat { // hệ số đổi từ đơn vị cơ sở về đơn vị của r
		if !strings.HasPrefix(dim, "chiều:") {
			return big.NewRat(1, 1)
		}
		def, _ := norm.Unit(r.key)
		f, _ := decimal.Parse(cmp.Or(def.ToBase, "1"))
		return f
	}
	acc := new(big.Rat)
	if additive {
		for i, q := range qs {
			v := q.v
			if q.dim != res.dim && (q.dim != "" || res.dim != "%") {
				return nil, false
			}
			if i > 0 && ops[i-1] == '-' {
				v = new(big.Rat).Neg(v)
			}
			acc.Add(acc, v)
		}
	} else {
		var num, den []string
		acc.Set(big.NewRat(1, 1))
		for i, q := range qs {
			v, dim := q.v, q.dim
			if dim == "%" {
				v, dim = new(big.Rat).Quo(v, big.NewRat(100, 1)), ""
			}
			switch {
			case i > 0 && ops[i-1] == '/':
				if v.Sign() == 0 {
					return nil, false
				}
				acc.Quo(acc, v)
				if dim != "" {
					den = append(den, dim)
				}
			default:
				acc.Mul(acc, v)
				if dim != "" {
					num = append(num, dim)
				}
			}
		}
		for _, d := range den {
			i := slices.Index(num, d)
			if i < 0 {
				return nil, false
			}
			num = slices.Delete(num, i, i+1)
		}
		switch {
		case len(num) == 0 && res.dim == "%":
			acc.Mul(acc, big.NewRat(100, 1))
		case len(num) == 0 && res.dim == "":
		case len(num) == 1 && num[0] == res.dim:
		default:
			return nil, false
		}
	}
	acc.Quo(acc, unitOf(res.dim))
	if approx {
		return acc, RoundsTo(acc, r.sp.Value.Number)
	}
	want, _ := decimal.Parse(r.sp.Value.Number)
	return acc, acc.Cmp(want) == 0
}

// RoundsTo: luật "≈" của S9 — v (giá trị tính lại) làm tròn ra số viết s: lệch không quá nửa đơn vị ở chữ số cuối của s VÀ không quá 1 % của v
// ("10 / 3 ≈ 3,33" khớp; "2 kg × 2 % ≈ 0 kg" không). MỘT cài đặt cho phép tính viết ra (compute) và số tính ra ngầm của core/pipeline (derived).
func RoundsTo(v *big.Rat, s string) bool {
	want, ok := decimal.Parse(s)
	if !ok {
		return false
	}
	d := new(big.Rat).Sub(v, want)
	d.Abs(d)
	return d.Cmp(halfULP(s)) <= 0 && new(big.Rat).Mul(d, big.NewRat(100, 1)).Cmp(new(big.Rat).Abs(v)) <= 0
}

// halfULP là nửa đơn vị ở chữ số cuối của số chuẩn s: "40" → 0,5; "0.33" → 0,005.
func halfULP(s string) *big.Rat {
	_, frac, _ := strings.Cut(s, ".")
	return new(big.Rat).SetFrac(big.NewInt(5), new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(frac)+1)), nil))
}
