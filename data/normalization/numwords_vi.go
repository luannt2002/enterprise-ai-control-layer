package normalization

import (
	"math/big"
	"slices"
	"strings"
)

// Đọc số viết bằng chữ tiếng Việt: "bốn ngàn", "ba trăm năm chục", "hai triệu rưỡi",
// "một trăm linh năm", "hai mươi mốt".
//
// Đây là tri thức NGÔN NGỮ (dùng chung mọi tenant tiếng Việt), không phải tri thức của
// một ngành, nên nằm trong mã chứ không trong pack.

type viWord int

const (
	vwDigit      viWord = iota + 1
	vwMuoi              // "mười" — số 10, đứng đầu
	vwTens              // "mươi", "chục" — nhân 10 cho chữ số đứng trước
	vwHundred           // "trăm"
	vwScale             // "nghìn", "ngàn", "triệu", "tỷ"
	vwFiller            // "linh", "lẻ" — số 0 ở hàng chục
	vwHalf              // "rưỡi" — một nửa đơn vị vừa đọc
	vwMuoiOrTens        // "muoi" (gõ không dấu): "mươi" khi có chữ số đứng trước, "mười" khi đứng đầu
)

type viNumWord struct {
	kind  viWord
	value int64
}

// viNumberBase là từ chỉ số viết ĐÚNG DẤU — cụm số gõ có dấu chỉ tra ở đây (xem typedPlain).
var viNumberBase = map[string]viNumWord{
	"không": {vwDigit, 0}, "một": {vwDigit, 1}, "mốt": {vwDigit, 1}, "hai": {vwDigit, 2},
	"ba": {vwDigit, 3}, "bốn": {vwDigit, 4}, "tư": {vwDigit, 4}, "năm": {vwDigit, 5},
	"lăm": {vwDigit, 5}, "nhăm": {vwDigit, 5}, "sáu": {vwDigit, 6}, "bảy": {vwDigit, 7},
	"bẩy": {vwDigit, 7}, "tám": {vwDigit, 8}, "chín": {vwDigit, 9},
	"mười": {vwMuoi, 10}, "mươi": {vwTens, 10}, "chục": {vwTens, 10},
	"trăm": {vwHundred, 100}, "nghìn": {vwScale, 1000}, "ngàn": {vwScale, 1000},
	"triệu": {vwScale, 1000000}, "tỷ": {vwScale, 1000000000}, "tỉ": {vwScale, 1000000000},
	"linh": {vwFiller, 0}, "lẻ": {vwFiller, 0}, "rưỡi": {vwHalf, 0},
}

// viNumberWords có cả bản có dấu lẫn bản đã bỏ dấu (người gõ không dấu).
var viNumberWords = func() map[string]viNumWord {
	base := viNumberBase
	m := map[string]viNumWord{}
	folded := map[string][]viNumWord{}
	for w, v := range base {
		m[w] = v
		// Bản bỏ dấu chỉ thêm khi không đè một từ có dấu khác nghĩa.
		if f := Fold(w); f != w {
			if _, exists := base[f]; !exists && !slices.Contains(folded[f], v) {
				folded[f] = append(folded[f], v)
			}
		}
	}
	// Quyết bản bỏ dấu SAU vòng duyệt để không phụ thuộc thứ tự duyệt map (D-OP-14): "mười" và "mươi" cùng gấp thành "muoi" thì để
	// bộ đọc quyết theo ngữ cảnh; hai từ khác nghĩa khác cùng gấp về một chữ thì bỏ bản bỏ dấu (không đoán).
	for f, vs := range folded {
		switch {
		case len(vs) == 1:
			m[f] = vs[0]
		case len(vs) == 2 && slices.Contains(vs, viNumWord{vwMuoi, 10}) && slices.Contains(vs, viNumWord{vwTens, 10}):
			m[f] = viNumWord{vwMuoiOrTens, 10}
		}
	}
	return m
}()

// ratioWord báo a, b là hai chữ của "tỉ lệ" / "tỷ lệ" (cả gõ không dấu "ti le", "ty le"): "tỉ" ở đây là "so sánh", không phải hàng tỷ — không sinh
// số 1 000 000 000, và cặp số ngay sau là tỉ số chứ không phải ngày / giờ. "le" không dấu tính là "lệ": "hai tỷ lẻ năm" phải viết có dấu mới đọc thành số.
func ratioWord(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return (a == "tỉ" || a == "tỷ" || a == "ti" || a == "ty") && (b == "lệ" || b == "le")
}

// lookupNumberWord tra một từ: có dấu thì tra đúng dấu; không dấu thì tra bản bỏ dấu.
func lookupNumberWord(word string) (viNumWord, bool) {
	w := strings.ToLower(word)
	if v, ok := viNumberWords[w]; ok {
		return v, true
	}
	if !hasDiacritic(w) {
		if v, ok := viNumberWords[Fold(w)]; ok {
			return v, true
		}
	}
	return viNumWord{}, false
}

// percentWord: token i là "trăm" của "phần trăm" (gõ không dấu "phan tram") — đơn vị %, không phải số 100 ("trăm" một mình = một trăm). cs100 CS022 đo
// 02/11: câu trả lời "… 100 phần trăm" bị S9 chặn vì số "trăm" không có trong bằng chứng.
func percentWord(toks []token, i int) bool {
	if w, _ := lookupNumberWord(toks[i].text); w.kind != vwHundred || i < 2 || toks[i-1].kind != tokSpace || toks[i-2].kind != tokWord {
		return false
	}
	return Fold(strings.ToLower(toks[i-2].text)) == "phan"
}

// readNumberPhrase đọc CỤM số bằng chữ bắt đầu ở token i theo ngữ pháp cụm số:
//   - dãy từ chỉ số liền nhau được cắt thành cụm bằng chính bộ đọc, và i phải đứng ĐẦU một cụm: cụm chứa i đã bị loại thì phần đuôi không được
//     đọc lại thành một số khác ("cấp ba nghin tam tram" bị loại thì "nghin tam tram" không thành 1.800);
//   - cụm có LÕI: chữ số, "mười" hay "rưỡi" ("nghìn rưỡi", "triệu hai" của D-OP-14; "hai tỷ"). Cụm không lõi chỉ là số khi là bare: chỉ gồm
//     hàng ("trăm", "tỷ", "trăm triệu", "nghìn tỷ") — giá trị 1 × hàng là cách nói tắt ("trăm đồng", "tỷ đồng"). "trăm" của "phần trăm" thì
//     không: matchQuantity bỏ nó (percentWord), "phần trăm khối lượng" không thành 100 m3;
//   - cụm gõ không nhất quán dấu (typedConsistently) mà có từ chỉ hàng ("ba tram nghin đồng", "năm trăm nghin đồng", "ty đồng") vẫn đọc trên cả
//     cụm như bare; chỉ có chữ số lẻ ("sau giờ", "Sau công") thì không phải số — đó là chữ khác.
//
// unitOnly: bên gọi chỉ nhận cụm khi ngay sau là một đơn vị ("tỷ lệ", "Triệu chứng", "công ty hai" không), và giá trị là cách đọc nói tắt nên
// colloquial: S4 / S9 vẫn thấy span tiền / lượng, cổng phán quyết (ADR-0009 luật 5) không phán quyết.
func readNumberPhrase(toks []token, i int) (value *big.Rat, next int, hasScale, ok, colloquial, unitOnly bool) {
	if toks[i].kind != tokWord {
		return nil, i, false, false, false, false
	}
	if _, isNum := lookupNumberWord(toks[i].text); !isNum {
		return nil, i, false, false, false, false
	}
	for s := runStart(toks, i); s < i; {
		_, n, _, read, _, _, _ := readViNumberWords(toks, s)
		if !read {
			n = s + 1 // từ không mở được cụm ("mươi" đứng đầu)
		}
		if n > i {
			return nil, i, false, false, false, false
		}
		if s = n; s < len(toks) && toks[s].kind == tokSpace {
			s++
		}
	}
	value, next, hasScale, ok, colloquial, core, bare := readViNumberWords(toks, i)
	if !ok || !(core || bare) {
		return nil, i, false, false, false, false
	}
	consistent := typedConsistently(toks, i, next)
	if !consistent && !hasScale {
		return nil, i, false, false, false, false // "sau giờ": chữ số lẻ gõ thiếu dấu cạnh từ có dấu là chữ khác, không phải "sáu"
	}
	unitOnly = bare || !consistent
	return value, next, hasScale, true, colloquial || unitOnly, unitOnly
}

// runStart lùi từ token i về từ đầu của dãy từ chỉ số liền nhau (cách nhau một khoảng trắng, như bộ đọc đi qua).
func runStart(toks []token, i int) int {
	for i >= 2 && toks[i-1].kind == tokSpace && toks[i-2].kind == tokWord {
		if _, ok := lookupNumberWord(toks[i-2].text); !ok {
			break
		}
		i -= 2
	}
	return i
}

// typedConsistently báo cụm toks[i:n] gõ nhất quán dấu — chỉ so bỏ dấu khi cụm thật sự gõ không dấu. Cụm có từ chỉ khớp sau khi bỏ dấu
// ("nghin", "ty", "sau") thì không từ nào của cụm được mang dấu ("hai nghìn tam tram": trộn dấu, không đọc), và từ bỏ dấu ở mép cụm không dính
// vào từ có dấu bên cạnh: đó là chữ khác ("công ty", "sau giờ"), không phải từ chỉ số gõ thiếu dấu. "cấp ba nghin tam tram lit dầu" đọc được.
func typedConsistently(toks []token, i, n int) bool {
	folded := func(t token) bool {
		_, exact := viNumberBase[strings.ToLower(t.text)]
		return t.kind == tokWord && !exact && !hasDiacritic(t.text)
	}
	accentedAt := func(k, step int) bool { // từ liền bên cạnh (qua một khoảng trắng) có dấu
		if k >= 0 && k < len(toks) && toks[k].kind == tokSpace {
			k += step
		}
		return k >= 0 && k < len(toks) && toks[k].kind == tokWord && hasDiacritic(toks[k].text)
	}
	var accented, plain bool
	for _, t := range toks[i:n] {
		accented = accented || (t.kind == tokWord && hasDiacritic(t.text))
		plain = plain || folded(t)
	}
	switch {
	case !plain:
		return true
	case accented:
		return false
	}
	return !(folded(toks[i]) && accentedAt(i-1, -1)) && !(folded(toks[n-1]) && accentedAt(n, 1))
}

// AmbiguousNumberWords báo s có dãy số bằng chữ mà giá trị do CÁCH NÓI TẮT quyết, không do các từ viết ra (readViNumberWords trả
// colloquial): chữ số đứng ngay sau từ chỉ hàng ở cuối dãy là hàng kế dưới ("một nghìn hai" = 1.200, "hai trăm năm" = 250, "ba nghìn tám
// rưỡi" = 3.850; trước D-OP-14 bộ đọc cộng như hàng đơn vị: 1.002, 205, 3.008,5), hay dãy kết thúc bằng "linh" / "lẻ" ("một nghìn hai lẻ",
// "hai trăm lẻ" = hơn một chút: xấp xỉ). Dạng viết rõ hàng ("một nghìn hai trăm", "một trăm linh năm", "hai nghìn rưỡi", "ba nghìn tám
// trăm rưỡi") không tính. Cổng phán quyết (khoá ở ADR-0009) dùng hàm này để không phán quyết các dạng đó, kể cả sau khi bộ đọc đã sửa.
// Hàng đứng một mình ("tỷ" của "tỷ đồng", "nghìn" của "nghìn lít") cũng là nói tắt: s là nguyên văn của một span.
func AmbiguousNumberWords(s string) bool {
	toks := tokenize(s)
	for i := 0; i < len(toks); i++ {
		if toks[i].kind != tokWord {
			continue
		}
		if _, isNum := lookupNumberWord(toks[i].text); !isNum {
			continue
		}
		_, next, _, ok, colloquial, unitOnly := readNumberPhrase(toks, i)
		if ok && colloquial && !(unitOnly && afterDigits(toks, i)) {
			return true
		}
		if next > i {
			i = next - 1
		}
	}
	return false
}

// afterDigits báo token i đứng ngay sau một số viết bằng chữ số (qua một khoảng trắng). Trong nguyên văn một span, hàng ở đó là hậu tố nhân
// của chính số đó ("1,2 nghìn"), không phải hàng đứng một mình. Bộ chuẩn hoá không cần luật này: đường chữ số đọc hậu tố trước, từ nào
// hậu tố không nuốt được ("500 nghin đồng" trong câu có dấu) thì vẫn được đọc như một cụm riêng, như luật cũ.
func afterDigits(toks []token, i int) bool {
	k := i - 1
	if k > 0 && toks[k].kind == tokSpace {
		k--
	}
	return k >= 0 && toks[k].kind == tokNum
}

// HasThousandsWord báo s có từ chỉ hàng nghìn trở lên ("bốn ngàn", "hai triệu", "3 nghìn"): hàng lớn cho biết con số được nói theo hàng,
// là một lượng như "4k". Số nhỏ đọc thành chữ ("mười chín", "hai chục", "bốn mươi ba") không có hàng đó — như số trần "19", nó có thể là
// ngày, số hiệu. Cổng phán quyết (khoá ở ADR-0009) dùng hàm này: số không đơn vị chỉ "tự mang chiều đo" khi có hàng lớn hay hậu tố nhân.
func HasThousandsWord(s string) bool {
	for _, t := range tokenize(s) {
		if w, ok := lookupNumberWord(t.text); ok && t.kind == tokWord && w.kind == vwScale {
			return true
		}
	}
	return false
}

// HasNumberWord báo s có từ chỉ số ("trăm", "chục", "mười", "nghìn"…). Hậu tố nhân tiếng lóng của pack ("k", "tr", "củ") không phải từ
// chỉ số: "3k" không có, "3 trăm" có.
func HasNumberWord(s string) bool {
	for _, t := range tokenize(s) {
		if _, ok := lookupNumberWord(t.text); ok && t.kind == tokWord {
			return true
		}
	}
	return false
}

// parseViNumberWords đọc dãy từ chỉ số bắt đầu từ token i.
//
// Trả về giá trị, chỉ số token kế tiếp, và hasScale = dãy có từ chỉ hàng (mươi, trăm,
// nghìn, rưỡi…). Bên gọi chỉ chấp nhận dãy KHÔNG có hàng khi ngay sau là một đơn vị:
// "năm" một mình còn là "năm (year)", "năm 2026" không phải số 5. Cụm chỉ là số khi có đơn vị (unitOnly, xem readNumberPhrase) không tính:
// chỉ bên gọi biết đơn vị.
func parseViNumberWords(toks []token, i int) (value *big.Rat, next int, hasScale bool, ok bool) {
	value, next, hasScale, ok, _, unitOnly := readNumberPhrase(toks, i)
	return value, next, hasScale, ok && !unitOnly
}

// readViNumberWords quét dãy từ chỉ số bắt đầu từ token i (tra cả bản bỏ dấu); ok = đọc được ít nhất một từ. colloquial: giá trị do cách nói tắt
// quyết — chữ số cuối dãy đứng ngay sau từ chỉ hàng được hiểu là hàng kế dưới, hay dãy kết thúc bằng "linh" / "lẻ" (xem AmbiguousNumberWords).
// core: dãy có chữ số, "mười" hay "rưỡi"; bare: không lõi, chỉ gồm hàng (trăm trở lên). Luật nhận cụm ở readNumberPhrase.
func readViNumberWords(toks []token, i int) (value *big.Rat, next int, hasScale, ok, colloquial, core, bare bool) {
	total := new(big.Rat)
	var group int64
	pending := int64(-1) // chữ số đang chờ hàng; -1 = không có
	implied := int64(1)  // đơn vị của chữ số đang chờ khi nó đứng NGAY sau từ chỉ hàng: "một nghìn hai" = 1.200 (D-OP-14)
	lastUnit := int64(1)
	var scale int64 // hàng lớn nhất đã đọc ("nghìn", "triệu", "tỷ"); hàng lớn hơn nó nhân cả phần đứng trước
	filler := false // đã đọc "linh" / "lẻ"
	var prev viWord // loại của từ chỉ số vừa đọc
	consumed := 0
	j := i
	last := i

	for j < len(toks) {
		t := toks[j]
		if t.kind == tokSpace {
			// chỉ đi qua đúng một khoảng trắng giữa hai từ chỉ số
			if j+1 < len(toks) && toks[j+1].kind == tokWord {
				if _, isNum := lookupNumberWord(toks[j+1].text); isNum {
					j++
					continue
				}
			}
			break
		}
		if t.kind != tokWord {
			break
		}
		w, isNum := lookupNumberWord(t.text)
		if !isNum || (j+2 < len(toks) && toks[j+1].kind == tokSpace && ratioWord(t.text, toks[j+2].text)) {
			break
		}
		if w.kind == vwMuoiOrTens {
			w.kind = vwMuoi
			if pending >= 0 {
				w.kind = vwTens // "hai muoi" = hai mươi
			}
		}
		stop := false
		switch w.kind {
		case vwDigit:
			if pending >= 0 {
				stop = true // "hai ba" — hai chữ số liền nhau không thành một số
				break
			}
			core = true
			pending = w.value
			implied = 1
			if prev == vwHundred || prev == vwScale {
				implied = lastUnit / 10 // hàng kế dưới: "hai trăm năm" = 250, "ba nghìn tám" = 3.800
			}
			lastUnit = 1
		case vwMuoi:
			if pending >= 0 {
				stop = true
				break
			}
			group += 10
			lastUnit = 10
			hasScale = true
			core = true
		case vwTens:
			if pending < 0 {
				stop = true // "mươi" không có chữ số đứng trước
				break
			}
			group += pending * 10
			pending = -1
			lastUnit = 10
			hasScale = true
		case vwHundred:
			if group > 0 {
				colloquial = true // "mười hai trăm" (= 1.200 kiểu nói tắt): bộ đọc cộng dồn ra 210, không đọc chắc
			}
			if pending < 0 {
				pending = 1 // "trăm" một mình = một trăm
			}
			group += pending * 100
			pending = -1
			lastUnit = 100
			hasScale = true
		case vwScale:
			g := group
			if pending >= 0 {
				g += pending
			}
			if g == 0 && (total.Sign() == 0 || w.value <= scale) {
				g = 1 // "nghìn rưỡi", "triệu hai"
			}
			switch {
			case w.value > scale:
				// hàng ghép: hàng lớn hơn mọi hàng đã đọc nhân cả phần đứng trước — "hai nghìn tỷ" = 2.000 tỷ, không phải 2.000 + 1 tỷ
				total.Mul(total.Add(total, new(big.Rat).SetInt64(g)), new(big.Rat).SetInt64(w.value))
				if prev == vwScale {
					lastUnit *= w.value // "nghìn tỷ" là một hàng: "một nghìn tỷ rưỡi" = 1.500 tỷ
				} else {
					lastUnit = w.value
				}
				scale = w.value
			default:
				total.Add(total, new(big.Rat).SetInt64(g*w.value))
				lastUnit = w.value
			}
			group, pending = 0, -1
			hasScale = true
		case vwFiller:
			// "linh/lẻ" chỉ có nghĩa khi theo sau là một chữ số
			filler = true
		case vwHalf:
			switch {
			case lastUnit >= 1000:
				total.Add(total, new(big.Rat).SetInt64(lastUnit/2))
			case lastUnit == 100 || lastUnit == 10:
				group += lastUnit / 2
			case pending >= 0 && implied > 1:
				group += pending*implied + implied/2 // "ba nghìn tám rưỡi" = 3.850, "một trăm hai rưỡi" = 125
				pending = -1
				colloquial = true
			case pending >= 0:
				group += pending
				pending = -1
				total.Add(total, big.NewRat(1, 2))
			default:
				stop = true
			}
			if !stop {
				hasScale = true
				core = true
				consumed++
				last = j
				j++
				// "rưỡi" luôn là từ cuối của một số
				goto done
			}
		}
		if stop {
			break
		}
		prev = w.kind
		consumed++
		last = j
		j++
	}
done:
	if consumed == 0 {
		return nil, i, false, false, false, false, false
	}
	if pending >= 0 {
		group += pending * implied
		colloquial = colloquial || implied > 1
	}
	if toks[last].kind == tokWord {
		if w, _ := lookupNumberWord(toks[last].text); w.kind == vwFiller {
			colloquial = true // "linh" / "lẻ" đứng cuối dãy: "hơn một chút", không phải số đúng
		}
	}
	total.Add(total, new(big.Rat).SetInt64(group))
	return total, last + 1, hasScale, true, colloquial, core, !core && !filler && (prev == vwScale || prev == vwHundred)
}
