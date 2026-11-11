package normalization

import (
	"slices"
	"strings"
	"unicode"
)

// Chữ HỎI của tiếng Việt: tri thức NGÔN NGỮ dùng chung mọi tenant tiếng Việt (như numwords_vi.go), không phải của một ngành. Luồng hỏi dùng
// nó để biết câu hỏi đòi gì mà đoạn trả lời phải mang (AsksOf) và để tách câu hỏi nhiều ý (SplitQuestions).

// timeUnits: từ đơn vị thời gian → đơn vị chuẩn ("hôm" là ngày, "tiếng" là giờ). Năm từ đầu cũng là từ chỉ KỲ của một tần suất.
var timeUnits = []struct{ word, unit string }{
	{"ngày", "ngày"}, {"hôm", "ngày"}, {"tuần", "tuần"}, {"tháng", "tháng"}, {"quý", "quý"}, {"năm", "năm"},
	{"giờ", "giờ"}, {"tiếng", "giờ"}, {"phút", "phút"},
}

// periodUnits là các đơn vị chuẩn làm được kỳ của một tần suất ("mỗi năm"); giờ / phút thì không.
var periodUnits = []string{"ngày", "tuần", "tháng", "quý", "năm"}

// periodRateWords: từ đứng NGAY TRƯỚC từ chỉ kỳ làm nó thành kỳ của một tần suất ("mỗi năm", "hằng tháng"). Không có "một": "nghỉ một tuần" là thời
// lượng — "một <kỳ>" chỉ là tần suất khi đứng sau một đơn vị đếm ("bao nhiêu ngày một năm", "mấy lần một tháng").
var periodRateWords = []string{"mỗi", "hằng", "hàng", "mọi", "từng"}

// perCountWords: đơn vị đếm đứng trước "một <kỳ>" (ngoài các từ đơn vị thời gian).
var perCountWords = []string{"lần", "buổi", "đợt", "lượt"}

// Asks là điều câu hỏi đòi mà đoạn trả lời phải mang.
type Asks struct {
	// Periods: kỳ của các tần suất câu hỏi nêu ("một năm" sau đơn vị đếm, "mỗi tháng", "hằng năm", "/tuần" → năm, tháng, tuần).
	Periods []string
	// Duration: câu hỏi đếm một đơn vị thời gian ("bao nhiêu ngày", "mấy giờ"): đoạn trả lời phải có một con số kèm đơn vị thời gian (đơn vị nào
	// cũng được: "2 ngày làm việc" trả lời được "mấy giờ"). "bao lâu" không tính: câu trả lời có thể không có số ("trước ca làm thêm").
	Duration bool
	// HowLong: câu hỏi "bao lâu" — đoạn có số kèm đơn vị thời gian (Timed) nên đứng trước, đoạn không có KHÔNG bị loại.
	HowLong bool
}

// Empty báo câu hỏi không đòi gì để kiểm.
func (a Asks) Empty() bool { return len(a.Periods) == 0 && !a.Duration && !a.HowLong }

// Timed báo đoạn có số kèm đơn vị thời gian ("5 ngày", "hai ngày", "24h").
func Timed(text string) bool {
	s := NFC(text)
	return countsTime(s, wordToks(s))
}

// AsksOf đọc điều câu hỏi đòi mà đoạn trả lời phải mang. Danh sách đóng, ngắn: thiếu một cách nói thì câu không đòi gì (hướng an toàn — không
// chặn đoạn nào).
func AsksOf(question string) Asks {
	s := NFC(question)
	toks := wordToks(s)
	var a Asks
	for i, t := range toks {
		if p, ok := ratePeriodAt(s, toks, i); ok && !slices.Contains(a.Periods, p) {
			a.Periods = append(a.Periods, p)
		}
		if _, ok := timeUnitAt(s, t); ok && i > 0 && (isWordAt(s, toks[i-1], "mấy") || (i > 1 && isWordAt(s, toks[i-2], "bao") && isWordAt(s, toks[i-1], "nhiêu"))) {
			a.Duration = true
		}
		if i > 0 && isWordAt(s, toks[i-1], "bao") && isWordAt(s, t, "lâu") {
			a.HowLong = true
		}
	}
	return a
}

// Missing trả các điều câu hỏi đòi mà đoạn text không mang (rỗng = mang đủ; HowLong không loại đoạn nào). Đoạn mang kỳ P khi có tần suất cùng kỳ, "trong (một / mỗi) P", hay một
// chữ số đứng TRƯỚC từ chỉ kỳ P trong cùng mệnh đề ("12 ngày nghỉ phép năm"); "nghỉ phép năm … 5 ngày làm việc" không mang (năm đứng trước số).
// Đoạn mang số kèm đơn vị thời gian khi chữ số hay số bằng chữ đứng ngay trước một từ đơn vị thời gian ("5 ngày", "hai ngày", "24h").
func (a Asks) Missing(text string) []string {
	s := NFC(text)
	toks := wordToks(s)
	var out []string
	for _, p := range a.Periods {
		if !carriesPeriod(s, toks, p) && !labelledPeriod(s, toks, p) {
			out = append(out, "kỳ "+p)
		}
	}
	if a.Duration && !countsTime(s, toks) && !hasRate(s, toks) {
		out = append(out, "số kèm đơn vị thời gian")
	}
	return out
}

// wordToks là các token không phải khoảng trắng; khoảng trắng có xuống dòng thành một ký hiệu "\n" (ranh giới mệnh đề).
func wordToks(s string) []token {
	var out []token
	for _, t := range tokenize(s) {
		if t.kind != tokSpace {
			out = append(out, t)
		} else if strings.Contains(t.text, "\n") {
			out = append(out, token{tokSym, "\n", t.start, t.end})
		}
	}
	return out
}

// timeUnitAt trả đơn vị chuẩn khi token t là một từ đơn vị thời gian.
func timeUnitAt(s string, t token) (string, bool) {
	if t.kind != tokWord {
		return "", false
	}
	for _, u := range timeUnits {
		if isWordAt(s, t, u.word) {
			return u.unit, true
		}
	}
	return "", false
}

// ratePeriodAt trả kỳ P khi toks[i] là từ chỉ kỳ của một tần suất: sau từ tần suất ("mỗi năm"), sau "/" ("ngày/năm"), hay "<đơn vị đếm> một P".
func ratePeriodAt(s string, toks []token, i int) (string, bool) {
	p, ok := timeUnitAt(s, toks[i])
	if !ok || !slices.Contains(periodUnits, p) || i == 0 {
		return "", false
	}
	prev := toks[i-1]
	switch {
	case slices.ContainsFunc(periodRateWords, func(w string) bool { return isWordAt(s, prev, w) }):
	case prev.kind == tokSym && prev.text == "/":
	case isWordAt(s, prev, "một") && i > 1 && (slices.ContainsFunc(perCountWords, func(w string) bool { return isWordAt(s, toks[i-2], w) }) || isTimeUnit(s, toks[i-2])):
	default:
		return "", false
	}
	return p, true
}

func isTimeUnit(s string, t token) bool { _, ok := timeUnitAt(s, t); return ok }

// clauseBreak báo token là ranh giới mệnh đề (dấu câu, xuống dòng, vạch cột bảng).
func clauseBreak(t token) bool { return t.kind == tokSym && strings.Contains(",;.!?:|\n", t.text) }

func carriesPeriod(s string, toks []token, p string) bool {
	digit := false // đã gặp một chữ số trong mệnh đề hiện tại
	for i, t := range toks {
		if clauseBreak(t) {
			digit = false
			continue
		}
		if t.kind == tokNum {
			digit = true
			continue
		}
		if u, ok := timeUnitAt(s, t); !ok || u != p {
			continue
		}
		if q, ok := ratePeriodAt(s, toks, i); (ok && q == p) || digit {
			return true
		}
		for k := i - 1; k >= 0 && k >= i-2; k-- { // "trong năm", "trong một năm", "trong mỗi năm"
			if isWordAt(s, toks[k], "trong") {
				return true
			}
			if !isWordAt(s, toks[k], "một") && !isWordAt(s, toks[k], "mỗi") {
				break
			}
		}
	}
	return false
}

// hasRate báo đoạn có một tần suất ("mỗi quý", "ngày/năm") — trả lời được câu hỏi thời lượng bằng kỳ.
func hasRate(s string, toks []token) bool {
	for i := range toks {
		if _, ok := ratePeriodAt(s, toks, i); ok {
			return true
		}
	}
	return false
}

// deadlineWords dẫn một thời hạn ("trước 5 ngày", "sau 3 ngày", "trong vòng 2 ngày"), không phải lượng của kỳ.
var deadlineWords = []string{"trước", "sau", "vòng", "hạn", "trong"}

// labelledPeriod: từ chỉ kỳ P ĐỨNG TRƯỚC một số kèm đơn vị thời gian trong cùng câu, qua dấu ":" / "|" của nhãn / bảng ("Nghỉ phép năm: 12 ngày",
// "| Phép năm | 12 ngày |"), và số đó không do từ thời hạn dẫn (1–3 từ trước nó, bỏ qua "ít nhất / tối đa…").
func labelledPeriod(s string, toks []token, p string) bool {
	for i, t := range toks {
		if u, ok := timeUnitAt(s, t); !ok || u != p {
			continue
		}
		for j := i + 1; j+1 < len(toks); j++ {
			if t := toks[j]; t.kind == tokSym && strings.Contains(".!?\n", t.text) {
				break
			}
			_, word := lookupNumberWord(toks[j].text)
			if (toks[j].kind != tokNum && !(word && toks[j].kind == tokWord)) || !isTimeUnit(s, toks[j+1]) { // số hay số bằng chữ ("mười hai ngày")
				continue
			}
			lead := false
			for k := j - 1; k >= 0 && k >= j-3; k-- {
				lead = lead || slices.ContainsFunc(deadlineWords, func(w string) bool { return isWordAt(s, toks[k], w) })
			}
			if !lead {
				return true
			}
		}
	}
	return false
}

func countsTime(s string, toks []token) bool {
	for i := 1; i < len(toks); i++ {
		t, prev := toks[i], toks[i-1]
		glued := prev.kind == tokNum && t.kind == tokWord && t.start == prev.end && strings.EqualFold(t.text, "h") // "24h"
		if !glued && !isTimeUnit(s, t) {
			continue
		}
		if prev.kind == tokNum {
			return true
		}
		if _, ok := lookupNumberWord(prev.text); ok && prev.kind == tokWord {
			return true
		}
	}
	return false
}

// questionWords là chữ hỏi của một vế câu. "mấy", "gì", "nào" chỉ tính khi viết có dấu: gõ không dấu "may", "gi", "nao" trùng chữ thường
// ("may xuc"). "có … không" xét riêng (askingClause).
var questionWords = []string{"bao lâu", "bao nhiêu", "bao giờ", "khi nào", "lúc nào", "thế nào", "ra sao", "tại sao", "vì sao", "ở đâu", "ai", "mấy", "gì", "nào"}

var accentedOnly = []string{"mấy", "gì", "nào"}

// minAskTokens: vế hỏi ngắn hơn số token này thường đã lược chủ ngữ ("ai duyệt?", "cần những gì?") — đứng riêng thì truy xuất không biết hỏi về gì.
const minAskTokens = 4

// minTopicWords: vế hỏi đứng sau một vế hỏi MỘT THỨ tự nêu đối tượng khi có ít nhất chừng này từ nội dung ngoài lượng đang hỏi (topicWords) — xem
// lacksSubject.
const minTopicWords = 3

// maxQuestions là trần số ý của một câu hỏi.
const maxQuestions = 3

// topicWords là từ nội dung của vế hỏi đứng trước "bao nhiêu" / "mấy": phần sau đó là lượng đang hỏi ("phần trăm", "ngày"), không phải đối tượng.
// shortcut: vế mở đầu bằng "bao nhiêu" ("bao nhiêu ngày phải đổi mật khẩu") ra rỗng nên không tách — thà bỏ sót; nâng khi gặp ca thật.
func topicWords(seg string) []string {
	end := len(seg)
	for _, q := range []string{"bao nhiêu", "mấy"} {
		for _, sp := range PhraseSpans(seg, q) {
			if !slices.Contains(accentedOnly, q) || hasDiacritic(seg[sp[0]:sp[1]]) {
				end = min(end, sp[0])
			}
		}
	}
	return ContentWords(seg[:end])
}

// lacksSubject: vế hỏi seg lược chủ ngữ — chủ ngữ của nó là ĐÁP ÁN của vế hỏi trước prev: prev hỏi một thứ (asksWhich: "dùng chất thấm ướt nào"), seg
// hỏi điều khác về thứ đó (không hỏi "nào" / "gì") mà không tự nêu đối tượng (dưới minTopicWords từ: "liều bao nhiêu phần trăm" — liều của chất nào?).
// Tách riêng thì truy xuất trả số của đối tượng khác (audit KO 02/11, A02). Vế song song với vế trước có chủ ngữ riêng dù ngắn ("Nghỉ phép năm được
// mấy ngày và nghỉ ốm được mấy ngày?", "Định mức xi măng là bao nhiêu, cát là bao nhiêu?"): vế trước không hỏi một thứ thì không có đáp án nào để lược.
func lacksSubject(prev, seg string) bool {
	return asksWhich(prev) && !asksWhich(seg) && len(topicWords(seg)) < minTopicWords
}

// asksWhich báo vế hỏi MỘT THỨ — "nào" / "gì" viết có dấu ("chất nào", "công thức gì"); "khi nào", "lúc nào", "thế nào" hỏi thời điểm / cách thức.
// shortcut: vế ngắn lược chủ ngữ sau "khi nào" ("… bắt đầu khi nào, kéo dài mấy ngày?") vẫn tách như 7d45aa6 — không phân biệt được với "nghỉ ốm mấy
// ngày" nếu không có từ điển; nâng khi gặp ca thật.
func asksWhich(seg string) bool {
	for _, w := range []string{"nào", "gì"} {
		for _, sp := range PhraseSpans(seg, w) {
			ws, we := wordBefore(seg, sp[0])
			if hasDiacritic(seg[sp[0]:sp[1]]) && !slices.Contains([]string{"khi", "lúc", "thế"}, strings.ToLower(seg[ws:we])) {
				return true
			}
		}
	}
	return false
}

// askingClause báo vế câu có chữ hỏi.
func askingClause(seg string) bool {
	for _, w := range questionWords {
		for _, sp := range PhraseSpans(seg, w) {
			if !slices.Contains(accentedOnly, w) || hasDiacritic(seg[sp[0]:sp[1]]) {
				return true
			}
		}
	}
	toks := wordToks(seg)
	n := len(toks)
	for n > 0 && toks[n-1].kind == tokSym {
		n--
	}
	if n < 2 || !isWordAt(seg, toks[n-1], "không") {
		return false
	}
	return slices.ContainsFunc(toks[:n-1], func(t token) bool { return isWordAt(seg, t, "có") })
}

// SplitQuestions tách câu hỏi NHIỀU Ý thành các ý (2–3), nil khi không tách. Vế nối bằng "và", ",", ";" hay "?"; các vế đầu câu không có chữ hỏi là
// ngữ cảnh chung ("Theo quy trình mua sắm, …") và được ghép vào đầu từng ý. Chỉ tách khi MỌI vế sau phần ngữ cảnh đều có chữ hỏi và đủ dài
// (minAskTokens), và không ý nào lược chủ ngữ là đáp án của ý trước (lacksSubject): vế không có chữ hỏi đứng sau ("…, theo quy định mới") hay vế lược
// chủ ngữ thì giữ nguyên câu — thà bỏ sót còn hơn tách sai.
func SplitQuestions(text string) []string {
	s := NFC(text)
	var segs []string
	start := 0
	cut := func(end int) {
		if seg := strings.TrimSpace(s[start:end]); seg != "" {
			segs = append(segs, seg)
		}
	}
	for _, t := range wordToks(s) {
		switch {
		case t.kind == tokSym && (t.text == "," || t.text == ";"):
			cut(t.start)
			start = t.end
		case t.kind == tokSym && t.text == "?":
			cut(t.end) // giữ "?" ở cuối ý
			start = t.end
		case isWordAt(s, t, "và"):
			cut(t.start)
			start = t.end
		}
	}
	cut(len(s))
	var ctx, asks []string
	for _, seg := range segs {
		switch {
		case askingClause(seg):
			if len(wordToks(strings.TrimRightFunc(seg, unicode.IsPunct))) < minAskTokens || len(asks) > 0 && lacksSubject(asks[len(asks)-1], seg) {
				return nil
			}
			asks = append(asks, seg)
		case len(asks) > 0:
			return nil // vế không có chữ hỏi đứng sau một ý
		default:
			ctx = append(ctx, seg)
		}
	}
	if len(asks) < 2 || len(asks) > maxQuestions {
		return nil
	}
	if len(ctx) > 0 {
		head := strings.Join(ctx, ", ") + ", "
		for i := range asks {
			asks[i] = head + asks[i]
		}
	}
	return asks
}

// functionWords là hư từ / từ hỏi / xưng hô — không mang nội dung chủ đề của câu hỏi; functionFolded là dạng bỏ dấu của chúng.
var functionWords, functionFolded = map[string]bool{}, map[string]bool{}

func init() {
	for _, w := range strings.Fields("là gì nào bao nhiêu mấy thế sao có không được của cho các những và với thì theo về trong khi nếu ai ở đâu này đó " +
		"phải cần làm như một để từ đến tôi em anh chị ạ vậy nhé hay hoặc bị đã sẽ đang rồi ra lại muốn hỏi xin biết tại hiện " +
		// gõ tắt của tin chat ("mn" mọi người, "bn" bao nhiêu, "z" vậy, "ko"/"hok" không, "e" em): không mang chủ đề — để lại thì câu chat
		// như "mt024 lieu dung bn z a" thiếu độ phủ ở dự phòng S4 (cs100 CS092, CS093, CS095, CS097). Không thêm gõ tắt trùng thuật ngữ miền:
		// "bt" (biết) cũng là "bê tông" ("đổ bt mác 300").
		"mn bn ko hok huhu z vs ok e") {
		functionWords[w], functionFolded[Fold(w)] = true, true
	}
	// Chữ đệm chat CÓ DẤU chỉ là hư từ khi gõ đúng dấu: dạng bỏ dấu của chúng là từ nội dung ("son ban mo" = sơn bán mờ, "bi hong" = bị hỏng) —
	// không vào functionFolded. "nha" không dấu cũng là "nhà" nên không thêm. "mình" không thêm: S9 loại số coi nó là từ của cụm quanh số
	// ("phòng mình tầm 30 độ" — validation TestAskedNumbers, gộp wp-b 11/11).
	for _, w := range strings.Fields("ơi nhỉ bạn hông") {
		functionWords[w] = true
	}
}

// isFunctionWord: từ có dấu so đúng dấu ("lãi" không phải "lại"); từ gõ không dấu so dạng bỏ dấu.
func isFunctionWord(w string) bool {
	if f := Fold(w); f == w {
		return functionFolded[f]
	}
	return functionWords[w]
}

// ContentWords trả các từ NỘI DUNG của s (bỏ hư từ, từ hỏi, xưng hô): viết thường, NFC, giữ dấu, giữ thứ tự, không lặp.
// shortcut: tách theo chữ cái / chữ số, không tách từ ghép; đủ cho phép đo độ phủ thô — nâng khi có bộ tách từ.
func ContentWords(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(NFC(s)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if !isFunctionWord(w) && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// CoveredBy đếm số từ của words có trong text theo luật dấu của chỉ mục: từ có dấu khớp đúng dấu, từ gõ không dấu khớp mọi dạng có dấu
// ("kiệm" không khớp "kiểm"; "kiem" khớp cả hai).
func CoveredBy(words []string, text string) int {
	exact, folded := map[string]bool{}, map[string]bool{}
	for _, w := range ContentWords(text) {
		exact[w], folded[Fold(w)] = true, true
	}
	n := 0
	for _, w := range words {
		if exact[w] || (Fold(w) == w && folded[w]) {
			n++
		}
	}
	return n
}
