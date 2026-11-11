package pipeline

import (
	"fmt"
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

// knowledgeValues là giá trị có kiểu của một đoạn tri thức cho S9: số / lượng / tiền trong CHỮ của đoạn (như trước), cộng MÃ đã chuẩn hoá (S2, mẫu mã
// của pack) trong tên nguồn và chữ của đoạn — để "PA4855" / "TDS U-6920" của đoạn đỡ "PA-4855" / "U-6920" của bản nháp. Số trong TÊN NGUỒN không
// được tính (TestKnowledgeSoHieuNguonKhongPhaiBangChung: hai lần nới S9 theo tên nguồn đều lọt số bịa); mã là tên, không phải lượng.
func (a *Ask) knowledgeValues(e contracts.Evidence, now time.Time) []contracts.Value {
	out := a.valuesOf(e.Text, now)
	for _, sp := range a.RT.Normalizer.Normalize(e.Source.Name+"\n"+e.Text, normalization.Options{Now: now}).Spans {
		if sp.Kind == contracts.ValueCode {
			out = append(out, sp.Value)
		}
	}
	return out
}

// lenientNumbers (bật bằng pack number_kinds) trả các số của bản nháp (chữ nguyên văn, cho validation.TypedFidelity bỏ qua) mà không đoạn nào chứa
// nhưng TÍNH RA được theo đúng MỘT phép: x = a × b / 100 — a là LƯỢNG CÓ ĐƠN VỊ người hỏi gõ ở lượt này và có mặt trong bản nháp cùng đơn vị đó, b là
// GIÁ TRỊ PHẦN TRĂM của bằng chứng, x mang cùng đơn vị với a (cs100 CS023: "pha 500 g … cân bao nhiêu" → "cân 435 g PA-4855" = 500 g × 87 % của
// Bảng 2.5 bị S9 chặn vì 500 và 435 không nằm trong đoạn nào). Kèm một dòng vết cho mỗi số miễn: phép tính, toán hạng, đoạn chứa b.
//   - Chỉ phần trăm của lượng người hỏi đưa: cộng / trừ / chia / nhân thường, hay phép giữa hai số của tài liệu, gần như luôn trùng một số nhỏ bịa ra
//     (soát 02/11: 95 KU và 12 % trong bản nháp ⇒ "pH 8" ≈ 95 / 12, "độ bóng 83" = 95 − 12) — chưa case nào cần các phép đó.
//   - b chỉ là phần trăm (percentsOf): mọi số của bằng chứng (KU, năm, số nhà, số trang) làm b thì "pha 500 g … cần 85 g" qua nhờ "Building 17" (soát
//     vòng 2: với a = 500, mọi số bịa x = 5·b đều có b đỡ). a chỉ là số đứng riêng có chữ đơn vị theo sau (askedAmounts): số trong mã ("MT-024"), số
//     hiệu bảng / câu ("bảng 2.5", "Câu 12") không phải lượng.
//   - số người hỏi gõ CHỈ được miễn khi nó là toán hạng a của một số tính ra như trên ("500" của "500 g … 435 g"). Bản nháp lặp lại số của người hỏi để
//     xác nhận ("Đúng, báo trước 30 ngày") vẫn bị chặn như cũ, kể cả khi câu có số khác của tài liệu (TestKnowledgeSoCauHoiChiSoHieu).
//
// So bằng giá trị thập phân, làm tròn theo số chữ số thập phân của số trong bản nháp (người viết làm tròn kết quả phần trăm: "≈ 3 g").
// shortcut: đơn vị so theo chữ (bỏ dấu, chữ thường) — "lít" ở câu hỏi và "L" chuẩn của pack ở bản nháp không khớp (chặn oan, không lọt); cần thì so
// qua bảng đơn vị của pack.
func lenientNumbers(draft, asked contracts.NormalizedInput, ev []contracts.Evidence) ([]string, []string) {
	var inEv []string
	var pct []evPercent
	for _, e := range ev {
		for _, v := range e.Values {
			if v.Number != "" {
				inEv = append(inEv, v.Number)
			}
		}
		for _, p := range percentsOf(e.Text) {
			pct = append(pct, evPercent{p, e.ID})
		}
	}
	amounts := askedAmounts(asked)
	inAsk := make([]string, 0, len(amounts))
	for _, x := range amounts {
		inAsk = append(inAsk, x.n)
	}
	for _, sp := range asked.Spans { // mọi số người hỏi gõ (kể cả số hiệu): không bao giờ là KẾT QUẢ phép tính
		if sp.Value.Number != "" {
			inAsk = append(inAsk, sp.Value.Number)
		}
	}
	for _, m := range askedNumRe.FindAllString(asked.Raw, -1) {
		inAsk = append(inAsk, strings.Replace(m, ",", ".", 1))
	}
	var nums []draftNum
	for _, sp := range draft.Spans {
		switch sp.Kind {
		case contracts.ValueQuantity, contracts.ValueMoney, contracts.ValueNumber:
			if sp.Value.Number != "" {
				nums = append(nums, draftNum{sp.Raw, sp.Value.Number, unitOf(sp, draft.Raw)})
			}
		}
	}
	isAmount := func(d draftNum) bool { // a: lượng người hỏi gõ CÙNG đơn vị với bản nháp
		return d.unit != "" && slices.ContainsFunc(amounts, func(x draftNum) bool { return x.unit == d.unit && decimal.Equal(x.n, d.n) })
	}
	used := map[int]bool{} // vị trí trong nums của toán hạng a
	var out, why []string
	for i, x := range nums {
		if hasNum(inEv, x.n) || hasNum(inAsk, x.n) { // số người hỏi gõ không bao giờ là KẾT QUẢ phép tính: "khoản 500 nghìn" = 5 triệu × 10 % là trùng ngẫu nhiên
			continue
		}
		if a, b, ok := derived(x, nums, i, isAmount, pct); ok {
			out, used[a] = append(out, x.raw), true
			why = append(why, fmt.Sprintf("«%s» = %s %s × %s %% / 100 (a = %[2]s %[3]s người hỏi gõ; b = %[4]s %% ở %[5]s)", x.raw, nums[a].n, nums[a].unit, b.n, b.id))
		}
	}
	for i, x := range nums {
		if used[i] && !hasNum(inEv, x.n) && hasNum(inAsk, x.n) {
			out = append(out, x.raw)
		}
	}
	return out, why
}

// hasNum: n bằng (giá trị thập phân) một số trong set.
func hasNum(set []string, n string) bool {
	return slices.ContainsFunc(set, func(x string) bool { return decimal.Equal(x, n) })
}

// draftNum: một số — chữ nguyên văn, giá trị chuẩn, đơn vị (bỏ dấu, chữ thường; rỗng = số trần).
type draftNum struct{ raw, n, unit string }

// evPercent: một giá trị phần trăm của bằng chứng và mã đoạn chứa nó (cho vết).
type evPercent struct{ n, id string }

// derived: số x (vị trí skip trong nums) = a × b / 100 với a là số khác trong nums mà isAmount nhận (lượng người hỏi gõ, cùng đơn vị) và cùng đơn vị với
// x, b một phần trăm của bằng chứng. Trả vị trí của a và b.
func derived(x draftNum, nums []draftNum, skip int, isAmount func(draftNum) bool, pct []evPercent) (int, evPercent, bool) {
	scale := decimals(x.n)
	for i, a := range nums {
		if i == skip || a.unit != x.unit || !isAmount(a) {
			continue
		}
		for _, b := range pct {
			m, err := decimal.Mul(a.n, b.n)
			if err != nil {
				continue
			}
			if r, err := decimal.Quo(m, "100"); err == nil && roundEqual(r, x.n, scale) {
				return i, b, true
			}
		}
	}
	return 0, evPercent{}, false
}

// pctRe: "<số> %" trong văn xuôi; pctCellRe: ô bảng chỉ là một số.
var pctRe, pctCellRe = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s?%`), regexp.MustCompile(`^\d+(?:[.,]\d+)?$`)

// percentsOf: các giá trị PHẦN TRĂM trong chữ một đoạn — số viết liền "%" ("12 %", "U-6920 (50%)"), và ô số của bảng Markdown mà ô đầu của hàng
// ("Hàm rắn (%)") hay ô cùng cột ở dòng đầu khối bảng (header "| … | % |") ghi "%". Số khác (KU, năm, số nhà, STT) không phải phần trăm.
func percentsOf(text string) []string {
	var out []string
	for _, m := range pctRe.FindAllStringSubmatch(text, -1) {
		out = append(out, strings.Replace(m[1], ",", ".", 1))
	}
	var head []string
	for _, line := range strings.Split(text, "\n") {
		l := strings.TrimSpace(line)
		if !strings.HasPrefix(l, "|") {
			head = nil
			continue
		}
		cs := strings.Split(strings.Trim(l, "|"), "|")
		for i := range cs {
			cs[i] = strings.TrimSpace(cs[i])
		}
		first := head == nil
		if first {
			head = cs // dòng đầu khối: header nếu bảng có header; bảng không header thì vẫn xét như hàng theo ô đầu
		}
		for i := 1; i < len(cs); i++ {
			if pctCellRe.MatchString(cs[i]) && (strings.Contains(cs[0], "%") || !first && i < len(head) && strings.Contains(head[i], "%")) {
				out = append(out, strings.Replace(cs[i], ",", ".", 1))
			}
		}
	}
	return out
}

// askedAmounts: các LƯỢNG CÓ ĐƠN VỊ người hỏi gõ — số đứng riêng (không dính chữ / "-" / số phía trước: "MT-024", "PA4855"), không là số hiệu sau nhãn
// bảng / hình / câu / điều … (amountRefPattern), và có chữ đơn vị ngay sau ("500 g", "500g", "60 mẻ").
func askedAmounts(asked contracts.NormalizedInput) []draftNum {
	var refs [][2]int
	for _, m := range amountRefPattern.FindAllStringSubmatchIndex(asked.Raw, -1) {
		refs = append(refs, [2]int{m[6], m[7]})
	}
	var out []draftNum
	for _, m := range askedNumRe.FindAllStringIndex(asked.Raw, -1) {
		s, e := m[0], m[1]
		if r, _ := utf8.DecodeLastRuneInString(asked.Raw[:s]); s > 0 && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("-.,/", r)) {
			continue
		}
		if slices.ContainsFunc(refs, func(x [2]int) bool { return s < x[1] && e > x[0] }) {
			continue
		}
		if u := wordAfter(asked.Raw, e); u != "" {
			out = append(out, draftNum{asked.Raw[s:e], strings.Replace(asked.Raw[s:e], ",", ".", 1), u})
		}
	}
	return out
}

// amountRefPattern: nhãn số hiệu (refLabels), nhãn bảng / hình (docLabels) và "câu" (câu hỏi đánh số của đề) — số theo sau là tên, không phải lượng.
var amountRefPattern, _ = refRegexps(append(append(slices.Clone(refLabels), docLabels...), "câu"))

// unitOf: đơn vị của một span số — đơn vị chuẩn S2 đọc ra, không thì chữ ngay sau span ("435 g nhựa" khi pack không khai đơn vị "g").
func unitOf(sp contracts.Span, raw string) string {
	if sp.Value.Unit != "" {
		return normalization.Fold(strings.ToLower(sp.Value.Unit))
	}
	return wordAfter(raw, sp.End)
}

// wordAfter: từ (chỉ chữ cái) bắt đầu ngay ở i hay sau một khoảng trắng, bỏ dấu, chữ thường; rỗng nếu không có.
func wordAfter(raw string, i int) string {
	if i > len(raw) {
		return ""
	}
	rest := raw[i:]
	if t := strings.TrimLeft(rest, " "); len(rest)-len(t) <= 1 {
		rest = t
	}
	end := strings.IndexFunc(rest, func(r rune) bool { return !unicode.IsLetter(r) })
	if end < 0 {
		end = len(rest)
	}
	return normalization.Fold(strings.ToLower(rest[:end]))
}

// askedNumRe: một số viết bằng chữ số, có phần thập phân (có thể dính chữ đơn vị theo sau: "500g" — S2 không đọc thành số).
var askedNumRe = regexp.MustCompile(`\d+(?:[.,]\d+)?`)

// decimals: số chữ số sau dấu thập phân của chuỗi số chuẩn ("435" → 0, "0.25" → 2).
func decimals(n string) int {
	for i := len(n) - 1; i >= 0; i-- {
		if n[i] == '.' {
			return len(n) - 1 - i
		}
	}
	return 0
}

// roundEqual: r làm tròn tới scale chữ số thập phân bằng x — |r − x| ≤ nửa đơn vị của chữ số cuối VÀ ≤ 1 % của r, như luật "≈" của S9 có loại số
// (validation compute): "2 kg × 3 % = 0 kg" không khớp.
func roundEqual(r, x string, scale int) bool {
	tol := "0.5"
	for range scale {
		tol = "0.0" + tol[2:]
	}
	rel, err := decimal.Quo(strings.TrimPrefix(r, "-"), "100")
	if err != nil {
		return false
	}
	ok, err := decimal.Within(r, x, tol)
	near, err2 := decimal.Within(r, x, rel)
	return err == nil && err2 == nil && ok && near
}
