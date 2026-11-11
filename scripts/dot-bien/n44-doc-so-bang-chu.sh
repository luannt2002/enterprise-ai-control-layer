#!/usr/bin/env bash
# Danh mục đột biến cho bộ đọc số bằng chữ (D-OP-14, data/normalization/numwords_vi.go): chữ số đứng ngay sau từ chỉ hàng là hàng kế dưới
# ("một nghìn hai" = 1.200, "ba nghìn tám rưỡi" = 3.850) và "muoi" không dấu đọc theo ngữ cảnh, tất định. Mỗi dòng: m <tệp> <chuỗi gốc>
# <chuỗi đột biến> <nhãn>. Kỳ vọng: mọi dòng "BỊ BẮT". Neo không còn khớp đúng một lần thì dòng in "KHÔNG ÁP ĐƯỢC" (trước 04/11 nó chỉ in rc=2
# rồi chạy tiếp — neo ND7 gãy âm thầm); cuối danh mục in tổng và thoát 1 nếu có dòng không áp được / sống sót / không biên dịch / nền đỏ.
# ND18–ND37: ngữ pháp cụm số (bước 2 S2, 04/11) — cụm có lõi, hàng đứng một mình trước đơn vị, hàng ghép, dấu nhất quán theo cả cụm (cụm có hàng
# mà dấu không nhất quán vẫn là số khi đơn vị đứng ngay sau).
cd "$(dirname "$0")/../.." || exit 1
bad=0
m() {
	if ! python3 -I -c 'import sys; sys.exit(open(sys.argv[1], encoding="utf-8").read().count(sys.argv[2]) != 1)' "$1" "$2"; then
		echo "[$4] KHÔNG ÁP ĐƯỢC: neo không khớp đúng một lần trong $1"
		bad=$((bad + 1))
		return
	fi
	echo "[$4] đã áp"
	scripts/mutate.sh "$1" "$2" "$3" "$4"
	r=$?
	echo "rc=$r"
	[ $r = 0 ] || bad=$((bad + 1))
}
export PKGS="./data/normalization/ ./core/pipeline/ ./tenants/construction/ ./reliability/validation/"
W=data/normalization/numwords_vi.go
E=data/normalization/engine.go
m $W 'implied = lastUnit / 10 //' 'implied = 1 //' 'ND1 chữ số sau từ chỉ hàng vẫn là hàng đơn vị'
m $W 'if prev == vwHundred || prev == vwScale {' 'if prev == vwScale {' 'ND2 chữ số sau "trăm" vẫn là hàng đơn vị'
m $W 'if prev == vwHundred || prev == vwScale {' 'if prev == vwHundred {' 'ND3 chữ số sau "nghìn" / "triệu" / "tỷ" vẫn là hàng đơn vị'
m $W '		group += pending * implied
		colloquial = colloquial || implied > 1' '		group += pending
		colloquial = colloquial || implied > 1' 'ND4 cuối dãy không nhân đơn vị hàng kế dưới'
m $W 'case pending >= 0 && implied > 1:' 'case false && pending >= 0 && implied > 1:' 'ND5 "rưỡi" sau "<hàng> <chữ số>" là nửa đơn vị'
m $W 'group += pending*implied + implied/2' 'group += pending * implied' 'ND6 "rưỡi" sau "<hàng> <chữ số>" bị bỏ'
m $W '			pending = w.value
			implied = 1' '			pending = w.value' 'ND7 đơn vị hàng kế dưới không đặt lại ở chữ số mới'
m $W '		prev = w.kind
		consumed++' '		consumed++' 'ND8 không nhớ loại từ vừa đọc'
m $W '			if pending >= 0 {
				w.kind = vwTens' '			if false {
				w.kind = vwTens' 'ND9 "muoi" sau chữ số không là "mươi"'
m $W '			w.kind = vwMuoi
			if pending >= 0 {' '			w.kind = vwTens
			if pending >= 0 {' 'ND10 "muoi" đứng đầu không là "mười"'
m $W 'case len(vs) == 2 && slices.Contains(vs, viNumWord{vwMuoi, 10}) && slices.Contains(vs, viNumWord{vwTens, 10}):' 'case false:' 'ND11 bảng không dấu bỏ "muoi"'
m $W 'case len(vs) == 1:' 'case false:' 'ND12 bảng không dấu bỏ mọi bản gấp'
m $W 'if _, exists := base[f]; !exists && !slices.Contains(folded[f], v) {' 'if _, exists := base[f]; !exists {' 'ND13 hai từ cùng nghĩa cùng gấp ("một" / "mốt") bị coi là xung đột'
# ND14 — `f != w` bỏ: từ không dấu gấp ra chính nó, đã có trong base nên nhánh exists loại — tương đương với mọi bảng
# m $W 'if f := Fold(w); f != w {' 'if f := Fold(w); true {' 'ND14 từ không dấu cũng vào bảng gấp'
# Soát khoá vòng 3 (S2-2): chỉ từ chỉ hàng nghìn trở lên làm số bằng chữ "tự mang chiều đo".
m $W 'if w, ok := lookupNumberWord(t.text); ok && t.kind == tokWord && w.kind == vwScale {' 'if w, ok := lookupNumberWord(t.text); ok && t.kind == tokWord && (w.kind == vwScale || w.kind == vwHundred) {' 'ND15 "trăm" tính như hàng nghìn ("ba trăm" thành lượng)'
m $W 'if w, ok := lookupNumberWord(t.text); ok && t.kind == tokWord && w.kind == vwScale {' 'if _, ok := lookupNumberWord(t.text); ok && t.kind == tokWord {' 'ND16 mọi chữ số đọc được đều tính như hàng nghìn ("mười chín" thành lượng)'
m $W 'if _, ok := lookupNumberWord(t.text); ok && t.kind == tokWord {' 'if _, ok := lookupNumberWord(t.text); ok && t.kind == tokWord && false {' 'ND17 hậu tố "trăm" / "chục" thành hậu tố tiếng lóng ("3 trăm" thành lượng)'
# Bước 2 S2 (04/11): ngữ pháp cụm số.
m $W 'if !ok || !(core || bare) {' 'if !ok || !(core || true) {' 'ND18 cụm không lõi vẫn là số ("tỷ lệ", "phần trăm", "công ty")'
m $W '			hasScale = true
				core = true
				consumed++' '			hasScale = true
				consumed++' 'ND19 bỏ "hàng + rưỡi" ("nghìn rưỡi" không còn là số)'
m $W '		case vwScale:
			g := group' '		case vwScale:
			if !core {
				stop = true // G3-04: cần chữ số đứng trước
				break
			}
			g := group' 'ND20 luật thô G3-04 "hàng cần chữ số đứng trước" ("triệu hai" gãy)'
m $W 'case w.value > scale:' 'case false && w.value > scale:' 'ND21 hàng ghép bằng chữ cộng thay vì nhân ("hai nghìn tỷ" = 1.000.002.000)'
m $W 'lastUnit *= w.value //' 'lastUnit = w.value //' 'ND22 "rưỡi" sau hàng ghép lấy nửa hàng cuối ("hai nghìn tỷ rưỡi")'
m $W 'consistent := typedConsistently(toks, i, next)' 'consistent := true || typedConsistently(toks, i, next)' 'ND23 luôn so bỏ dấu ("công ty hai" thành 1,2 tỷ)'
m $W '	case accented:
		return false' '	case false:
		return false' 'ND24 trộn dấu trong cụm vẫn đọc ("hai nghìn tam tram")'
m $W 'return !(folded(toks[i]) && accentedAt(i-1, -1))' 'return !(folded(toks[i]) && false)' 'ND25 từ bỏ dấu ở mép trái dính từ có dấu vẫn đọc ("công ty hai")'
m $W '&& !(folded(toks[n-1]) && accentedAt(n, 1))' '&& !(folded(toks[n-1]) && false)' 'ND26 từ bỏ dấu ở mép phải dính từ có dấu vẫn đọc ("sau giờ")'
m $W 'for s := runStart(toks, i); s < i; {' 'for s := i; s < i; {' 'ND27 đuôi của cụm bị loại được đọc lại thành số khác ("hai nghin tám trăm" thành 800)'
m $W '!core && !filler && (prev == vwScale || prev == vwHundred)' '!core && !filler && prev == vwScale' 'ND28 "trăm" đứng một mình trước đơn vị không là số ("trăm đồng" mất span tiền — ma trận vòng 4)'
m $W 'return value, next, hasScale, true, colloquial || unitOnly, unitOnly' 'return value, next, hasScale, true, colloquial, unitOnly' 'ND29 hàng đứng một mình không mang cờ nói tắt (luật 5 phán quyết "nghìn lít")'
m $E 'if (needUnit || unitOnly) && unit == nil {' 'if (needUnit || unitOnly && false) && unit == nil {' 'ND30 hàng đứng một mình không cần đơn vị ("tỷ lệ" thành 1 tỷ)'
m $E 'if !ok || frac.Sign() != 0 || g.Cmp(f) <= 0 {' 'if true || !ok || frac.Sign() != 0 || g.Cmp(f) <= 0 {' 'ND31 không ghép hàng sau chữ số ("100 nghìn tỷ" chỉ còn "100 nghìn")'
m $W 'if ok && colloquial && !(unitOnly && afterDigits(toks, i)) {' 'if ok && colloquial && !(unitOnly && false) {' 'ND33 hàng sau chữ số trong nguyên văn span bị coi là hàng đứng một mình ("1,2 nghìn" mất phán quyết)'
# ND32 — đề xuất 3 của soát vòng 1 (ghép hàng chỉ khi sau nó là đơn vị / từ số / dấu câu): phải BỊ BẮT vì lọt "100 nghìn tỷ đồng" khi pack
# không khai đơn vị tiền (S9, TestFidelityCumSoKhongNoiS9) — "<số> <hàng> tỷ lệ" để nợ P7, ghim ở TestCumSoBoNhan.
m $E '			val, f, end = new(big.Rat).Mul(val, g), g, mEnd' '			if rest := tokenize(s[skipGap(s, mEnd):]); len(rest) > 0 && rest[0].kind == tokWord {
				if _, num := lookupNumberWord(rest[0].text); !num {
					if _, _, _, unit := e.matchUnit(s, mEnd, false, false); !unit {
						break
					}
				}
			}
			val, f, end = new(big.Rat).Mul(val, g), g, mEnd' 'ND32 ghép hàng chỉ khi sau là đơn vị / từ số / dấu câu (đề xuất 3 của soát)'
# Vòng 3 (04/11): cụm có hàng mà dấu không nhất quán, đơn vị đứng ngay sau ("hết ba tram nghin đồng à?") vẫn là span tiền / lượng (S4AS-02).
m $W 'if !consistent && !hasScale {' 'if !consistent {' 'ND34 cụm dấu không nhất quán bị loại hẳn dù đơn vị đứng sau ("năm trăm nghin đồng" mất span tiền)'
m $W 'if !consistent && !hasScale {' 'if false && !consistent && !hasScale {' 'ND35 chữ số lẻ thiếu dấu cạnh đơn vị có dấu là số ("sau giờ" thành 6 giờ)'
m $W 'unitOnly = bare || !consistent' 'unitOnly = bare' 'ND36 cụm dấu không nhất quán không cần đơn vị ("công ty hai" thành 1,2 tỷ)'
# Vòng 4 (04/11): bộ đọc không tự loại hàng đứng sau chữ số — hậu tố nhân nuốt được thì đã nuốt; không nuốt được ("500 nghin đồng" trong câu có
# dấu) thì vẫn đọc như luật cũ, giữ span tiền.
m $W '	unitOnly = bare || !consistent
	return value' '	unitOnly = bare || !consistent
	if unitOnly && afterDigits(toks, i) {
		return nil, i, false, false, false, false
	}
	return value' 'ND37 bộ đọc loại hàng đứng sau chữ số ("500 nghin đồng" mất span tiền — hồi quy vòng 3)'
echo "n44: $bad dòng không áp được / không bị bắt"
[ $bad = 0 ]
