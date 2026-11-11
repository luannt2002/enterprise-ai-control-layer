// Cache ngữ nghĩa: câu hỏi mới "giống" câu đã trả lời (cosine ≥ ngưỡng) thì trả lại câu trả lời cũ.
// Trúng nhầm khi câu chỉ khác NĂM hay khác TENANT — những thứ embedding nén mất (xem kw09/vecto).
// Cách chữa: phần phải khớp TUYỆT ĐỐI (tenant, con số, đơn vị, phủ định) nằm trong khoá; độ giống chỉ dùng cho phần còn lại.
package main

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
)

var reSo = regexp.MustCompile(`\d+`)

// nhung: túi từ, trọng số chữ số rất nhỏ (0,1) — minh hoạ điểm yếu đã biết: model nhúng nhạy với chủ đề, kém với con số.
func nhung(cau string) map[string]float64 {
	v := map[string]float64{}
	for _, w := range strings.Fields(strings.ToLower(cau)) {
		if reSo.MatchString(w) {
			v[w] += 0.1
		} else {
			v[w]++
		}
	}
	return v
}

func cosine(a, b map[string]float64) float64 {
	var dot, na, nb float64
	for w, x := range a {
		dot += x * b[w]
		na += x * x
	}
	for _, y := range b {
		nb += y * y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

type muc struct{ tenant, cau, traLoi string }

const nguong = 0.90 // minh hoạ

// khoaCung: phần phải khớp tuyệt đối. Đơn vị và phủ định đổi nghĩa mà gần như không đổi cosine ("… khối", "… không phải …").
func khoaCung(cau string) string {
	var k []string
	for _, w := range strings.FieldsFunc(strings.ToLower(cau), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) { // "khối?" vẫn là "khối"
		if reSo.MatchString(w) || tuCung[w] {
			k = append(k, w)
		}
	}
	return strings.Join(k, ",")
}

var tuCung = map[string]bool{"lít": true, "khối": true, "kg": true, "tấn": true, "không": true, "chưa": true, "chẳng": true}

// tra: coKhoa = false chỉ so độ giống; coKhoa = true bắt thêm cùng tenant và cùng khoá cứng. Nhiều mục trúng mà khác câu
// trả lời thì mơ hồ: không dùng cache (trả trượt), để hệ trả lời lại từ nguồn.
func tra(kho []muc, tenant, cau string, coKhoa bool) (string, bool) {
	// Dấu tổ hợp (chữ gõ kiểu NFD): "không" bị tách thành "kho" + "ng", phủ định rơi khỏi khoá cứng. Thư viện chuẩn không có NFC
	// (EAIS chuẩn hoá NFC trước khi tách từ), nên không chắc khoá ⇒ trượt cache. shortcut: mất trúng cache với chữ NFD.
	if coKhoa && strings.IndexFunc(cau, func(r rune) bool { return unicode.Is(unicode.Mn, r) }) >= 0 {
		return "", false
	}
	tl := ""
	for _, m := range kho {
		if coKhoa && (m.tenant != tenant || khoaCung(m.cau) != khoaCung(cau)) {
			continue
		}
		if cosine(nhung(m.cau), nhung(cau)) >= nguong {
			if tl != "" && tl != m.traLoi {
				return "", false
			}
			tl = m.traLoi
		}
	}
	return tl, tl != ""
}

func main() {
	kho := []muc{{"cong-ty-a", "định mức dầu máy đào năm 2025 là bao nhiêu", "400 lít (QT-01 bản 2025)"}}
	hoi := []struct{ tenant, cau string }{
		{"cong-ty-a", "định mức dầu máy đào năm 2025 là bao nhiêu ạ"},
		{"cong-ty-a", "định mức dầu máy đào năm 2026 là bao nhiêu"},
		{"cong-ty-b", "định mức dầu máy đào năm 2025 là bao nhiêu"},
	}
	for _, h := range hoi {
		a, ok1 := tra(kho, h.tenant, h.cau, false)
		b, ok2 := tra(kho, h.tenant, h.cau, true)
		fmt.Printf("[%s] %q\n  chỉ so độ giống : trúng=%-5v %s\n  có khoá tenant+số: trúng=%-5v %s\n",
			h.tenant, h.cau, ok1, a, ok2, b)
	}
}
