package validation

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"golang.org/x/text/unicode/norm"
)

// TypedClaims là S9 của chế độ trả lời bang_chung_va_kien_thuc_nghe (Gốc 4 mục 2–3): kiểm từng ý theo KIỂU model khai (contracts.Claim.Kind). Mọi số
// trong câu giao chỉ có MỘT nguồn là bằng chứng:
//   - bang_chung: số / mã kiểm như Fidelity (có trong gói bằng chứng; số hiệu người hỏi gõ đã được luồng hỏi che trước).
//   - kien_thuc_nghe: không được mang số nào (HasNumber) — P4: số / mã / liều / ngưỡng luôn phải có nguồn. Vi phạm thì chặn CẢ câu như mọi vi phạm S9:
//     bỏ riêng ý đó sẽ đổi nghĩa các ý còn lại ("Vì vậy …") mà câu giao trông vẫn trọn.
//   - kiểu khác hay không khai kiểu: vi phạm. Không có kiểu "phép tính" hay loại "số người hỏi đưa" (soát bước 10 vòng 1, CHẶN-1 / CHẶN-2): công thức
//     do model chọn không có nguồn — S9 tính lại được số học nhưng không kiểm được công thức có áp dụng cho câu hỏi không, "hệ số có nguồn" chỉ là khớp
//     một số trần bất kỳ của đoạn ("Bước 2"), và kết quả đặt cạnh câu dẫn ở ý khác thành ngưỡng mà không luật từ vựng nào chặn được.
func TypedClaims(norm *normalization.Engine, claims []contracts.Claim, pkg contracts.ContextPackage, now time.Time) []contracts.Violation {
	var out []contracts.Violation
	bad := func(code, detail string) {
		out = append(out, contracts.Violation{Validator: "typed_claims", Code: code, Severity: contracts.SeverityS1, Detail: detail})
	}
	var docs []string
	for _, c := range claims {
		switch c.Kind {
		case contracts.ClaimEvidence:
			docs = append(docs, c.Text)
			out = append(out, Fidelity(norm, contracts.Draft{Text: c.Text}, pkg, nil, now)...)
		case contracts.ClaimExpert:
			if HasNumber(norm, c.Text, now) {
				bad("EXPERT_NUMBER", fmt.Sprintf("ý kiến thức nghề %s mang số / mã / từ chỉ số không có nguồn (P4)", contracts.Quote(c.Text)))
			}
		default:
			bad("CLAIM_KIND", fmt.Sprintf("ý %s không khai kiểu hợp lệ (%q)", contracts.Quote(c.Text), c.Kind))
		}
	}
	// Câu giao nối các ý bang_chung bằng " " (core/pipeline typedBody): kiểm cả chữ đã nối — một số mới có thể thành hình ở chỗ nối ("… 30" + "000 đồng").
	if len(docs) > 1 {
		for _, v := range Fidelity(norm, contracts.Draft{Text: strings.Join(docs, " ")}, pkg, nil, now) {
			if !slices.ContainsFunc(out, func(o contracts.Violation) bool { return o.Code == v.Code && o.Detail == v.Detail }) {
				out = append(out, v)
			}
		}
	}
	return out
}

// Ý kiến thức nghề không được mang số dưới BẤT KỲ cách viết nào (P4; soát bước 10 vòng 2: bảng từ đóng để lọt "rưởi", "không độ", "gấp tư", "loại II",
// "mã ABX-QZ"). Một bảng từ không bao giờ đủ; luật dưới đây đóng theo LỚP cách viết, mỗi lớp một luật:
//   1. chữ số Unicode, span số / lượng / tiền / mã S2 đọc ra (có sẵn);
//   2. ký hiệu (symbolAt): chữ viết không như một từ — chữ hoa sau chữ cái đầu ("ABX", "II", "pH"), một chữ hoa đứng riêng giữa câu ("loại V"), chữ nối
//      bằng gạch ("abx-qz") — mã chỉ chữ cái, số La Mã, viết tắt; trừ thuật ngữ pack khai (S2 đọc ra span thuật ngữ): pack quyết đâu là thuật ngữ (P6);
//   3. từ chỉ số (numberWords) và MỌI cách viết khác của nó — khác dấu thanh ("rưởi", "rười"), hay một từ không dấu ("mot") — trừ từ có nghĩa riêng
//      cùng khung chữ (otherMeaning: "từ", "đổi", "nữa", "sau"…); cả câu gõ không dấu thì không phân biệt được, từ có nghĩa riêng cũng tính;
//   4. "không" (số 0), "tư" (số 4) — mặt chữ trùng từ thường gặp (phủ định ở 32 / 99 câu kiến thức nghề thật; "tư vấn") — tính khi đứng ở CHỖ của số:
//      ngay trước một từ đo (measureWords; đơn vị pack khai thì S2 đã đọc "không gam" ra lượng) trừ mẫu "không … nào", hay "tư" ngay sau gấp / chia /
//      nhân / phần / thứ / mùng.
// Còn lọt (nói rõ, không đoán): từ có nghĩa riêng dùng thay từ chỉ số ("nữa giờ" thay "nửa giờ"), "không" là số 0 mà không đứng trước từ đo ("giảm về
// không"), từ xấp xỉ ("vài", "dăm", "mấy"), số đếm tiếng nước ngoài viết thường ("ten", "six") — luật từ vựng không quyết được nghĩa (bài học bước 3).

// numberWords là từ chỉ số tiếng Việt viết đúng dấu (tri thức ngôn ngữ, cùng bảng với data/normalization/numwords_vi.go, thêm "vạn") cộng "nửa", "đôi":
// đủ để nói một lượng / liều / tỷ lệ không cần chữ số ("năm phần trăm", "tỉ lệ một một", "chục gam", "gấp đôi", "nửa tiếng", "tỷ đồng"). Đóng khi lỗi:
// "một" làm mạo từ, "năm" (năm tháng), "đôi khi" cũng bị bắt — lời dặn lõi dặn model tránh. "linh", "lẻ" không cần: chúng chỉ là số giữa hai từ chỉ số.
var numberWords = []string{"một", "hai", "ba", "bốn", "năm", "lăm", "nhăm", "sáu", "bảy", "bẩy", "tám", "chín", "mười", "mươi", "mốt", "chục", "trăm",
	"nghìn", "ngàn", "vạn", "triệu", "tỷ", "tỉ", "rưỡi", "nửa", "đôi"}

// otherMeaning là các từ có nghĩa riêng cùng khung chữ với một từ chỉ số (cùng chữ khi bỏ dấu thanh, hay chính nó viết không dấu), liệt kê theo từng
// khung (không đối chiếu từ điển): từ nào không có ở đây mà cùng khung là một cách viết khác của từ chỉ số — thiếu một từ thì chặn oan (đóng khi lỗi).
var otherMeaning = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		hài hái hải hãi hại   bà bá bả bã bạ   bồn bổn bộn bôn bon   nằm nắm nặm nam   lắm lặm lam   nhằm nhắm nhặm nham   sau   bay bày
		bây bầy bấy bẫy bậy   tam tàm tạm   chỉn   chúc   trắm   ngan ngán ngạn   triều triêu   ty tý tỳ tỵ   ti tí tì tị   rươi rưới rượi
		nữa nứa   đối đồi đổi đỗi đội   van ván vàn vãn   khống khổng   từ tứ tử tự tu`) {
		m[w] = true
	}
	return m
}()

// notNumber là từ ghép có tiếng đầu mang mặt chữ của từ chỉ hàng mà không phải số ("tỷ lệ" ở 15 / 99 câu đo): tiếng đầu vẫn là số ở mọi chỗ khác
// ("tỷ đồng", "triệu đồng" — S2 không đọc ra span khi pack không khai đơn vị tiền).
var notNumber = []string{"tỷ lệ", "tỉ lệ", "tỷ trọng", "tỉ trọng", "tỷ số", "tỉ số", "triệu chứng"}

// measureWords là từ đo chung (tri thức ngôn ngữ) cho luật "không" / "tư" ở chỗ của số; đơn vị pack khai thì S2 tự đọc ra lượng (đơn vị thể tích chỉ từ
// pack — cổng từ miền). Không có từ mà "không" phủ định hay đứng trước thành từ ghép ("cân bằng", "phân tán", "tiếng động").
var measureWords = []string{"độ", "phẩy", "giờ", "phút", "giây", "ngày", "đêm", "tuần", "tháng", "ký", "kí", "lạng", "gam", "mét", "tấn", "tạ", "yến",
	"lần", "lớp", "mẻ"}

// HasNumber báo text mang số theo bốn luật ở trên. Luật của ý kiến thức nghề (TypedClaims); câu hỏi dùng AsksNumber.
func HasNumber(norm *normalization.Engine, text string, now time.Time) bool {
	return hasNumber(norm, text, now, false)
}

// AsksNumber là HasNumber cho CÂU HỎI ở luồng hỏi (câu hỏi mang số thì lượt đó không đi chế độ kiến thức nghề): thêm cả TỪNG từ gõ không dấu so bản bỏ
// dấu, kể cả từ có nghĩa riêng ("sau", "bay"). Bắt nhầm ở đây chỉ làm lượt đi chế độ chỉ bằng chứng (như mặc định), không chặn câu nào.
func AsksNumber(norm *normalization.Engine, text string, now time.Time) bool {
	return hasNumber(norm, text, now, true)
}

type word struct {
	w          string // chữ thường
	start, end int    // vị trí trong got.Raw
}

// hasNumber: perWord = từ không dấu nào cũng so bản bỏ dấu, kể cả từ có nghĩa riêng (câu hỏi).
func hasNumber(norm *normalization.Engine, text string, now time.Time, perWord bool) bool {
	text = strings.Map(func(r rune) rune { // ký tự định dạng vô hình (U+200B, U+00AD…) không tách từ: "mộ\u200bt" hiện ra là "một"
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	if strings.IndexFunc(text, unicode.IsNumber) >= 0 {
		return true
	}
	got := norm.Normalize(text, normalization.Options{Now: now})
	if slices.ContainsFunc(got.Spans, func(sp contracts.Span) bool {
		return sp.Kind == contracts.ValueQuantity || sp.Kind == contracts.ValueMoney || sp.Kind == contracts.ValueNumber || sp.Kind == contracts.ValueCode
	}) {
		return true
	}
	raw := got.Raw
	var words []word
	for i := 0; i < len(raw); {
		j := i + strings.IndexFunc(raw[i:], isWordRune)
		if j < i {
			break
		}
		k := j + strings.IndexFunc(raw[j:], func(r rune) bool { return !isWordRune(r) })
		if k < j {
			k = len(raw)
		}
		words = append(words, word{strings.ToLower(raw[j:k]), j, k})
		i = k
	}
	for i := range words {
		if symbolAt(raw, got.Spans, words, i) {
			return true
		}
	}
	lower := strings.ToLower(raw)
	plain := normalization.Fold(lower) == lower
	// is: w là n, hay bản bỏ dấu của n khi cả câu (hay, ở câu hỏi, chính từ đó) gõ không dấu. spelled: thêm mọi cách viết khác của n (khác dấu thanh,
	// hay không dấu) mà không phải từ có nghĩa riêng — chỉ cho từ chỉ số; từ đo / từ đứng trước dùng is ("tuân" cùng khung với "tuần").
	is := func(w, n string) bool {
		return w == n || (plain || perWord && normalization.Fold(w) == w) && w == normalization.Fold(n)
	}
	spelled := func(w, n string) bool {
		return is(w, n) || !otherMeaning[w] && (toneless(w) == toneless(n) || normalization.Fold(w) == w && w == normalization.Fold(n))
	}
	next := func(i int) string { // từ ngay sau, cùng vế câu ("" nếu có dấu câu ở giữa)
		if i+1 < len(words) && strings.TrimSpace(raw[words[i].end:words[i+1].start]) == "" {
			return words[i+1].w
		}
		return ""
	}
	measure := func(i int) bool { // từ ngay sau là từ đo, trừ "không ngày nào" (phủ định)
		n := next(i)
		return n != "" && next(i+1) != "nào" && slices.ContainsFunc(measureWords, func(m string) bool { return is(n, m) })
	}
	for i, wd := range words {
		w := wd.w
		if n := next(i); n != "" && slices.ContainsFunc(notNumber, func(c string) bool { return spelled(w+" "+n, c) }) {
			continue
		}
		if slices.ContainsFunc(numberWords, func(n string) bool { return spelled(w, n) }) {
			return true
		}
		if (spelled(w, "không") || spelled(w, "tư")) && measure(i) {
			return true
		}
		if spelled(w, "tư") && i > 0 && next(i-1) == w && slices.ContainsFunc([]string{"gấp", "chia", "nhân", "phần", "thứ", "mùng", "mồng"}, func(g string) bool {
			return is(words[i-1].w, g)
		}) {
			return true
		}
	}
	return false
}

// toneless bỏ năm dấu thanh (huyền, sắc, hỏi, ngã, nặng), giữ chữ cái gốc (ă, â, ê, ô, ơ, ư, đ): "rưởi" và "rưỡi" cùng khung "rươi".
func toneless(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if !strings.ContainsRune("\u0300\u0301\u0303\u0309\u0323", r) {
			b.WriteRune(r)
		}
	}
	return norm.NFC.String(b.String())
}

// symbolAt báo từ thứ i viết như một ký hiệu, không như một từ: chữ hoa sau chữ cái đầu, một chữ hoa đứng riêng không ở đầu câu, hay nối với từ kề bằng
// "-" / "_" — trừ khi nó nằm trong span thuật ngữ S2 đọc ra (thuật ngữ pack khai).
func symbolAt(raw string, spans []contracts.Span, words []word, i int) bool {
	wd := words[i]
	if slices.ContainsFunc(spans, func(sp contracts.Span) bool {
		return sp.Kind == contracts.ValueTerm && sp.Start <= wd.start && wd.end <= sp.End
	}) {
		return false
	}
	rs := []rune(raw[wd.start:wd.end])
	if slices.ContainsFunc(rs[1:], unicode.IsUpper) {
		return true
	}
	// Một chữ hoa đứng riêng: phụ âm thì luôn là ký hiệu; nguyên âm ("Ở", "Ý") chỉ là từ khi ở đầu câu — đầu chữ, sau xuống dòng, hay sau dấu kết câu
	// RỒI khoảng trắng ("A.B.X" không phải đầu câu).
	if len(rs) == 1 && unicode.IsUpper(rs[0]) {
		before := raw[:wd.start]
		t := strings.TrimRight(before, " \t\n")
		start := t == "" || strings.Contains(before[len(t):], "\n") || len(t) < len(before) && strings.ContainsAny(t[len(t)-1:], ".!?:;")
		if !start || !strings.ContainsAny(toneless(strings.ToLower(string(rs))), "aăâeêioôơuưy") {
			return true
		}
	}
	joined := func(a, b int) bool { g := raw[words[a].end:words[b].start]; return g == "-" || g == "_" }
	return i > 0 && joined(i-1, i) || i+1 < len(words) && joined(i, i+1)
}
