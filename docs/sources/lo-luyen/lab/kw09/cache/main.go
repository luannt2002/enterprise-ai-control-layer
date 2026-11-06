// Cache ngữ nghĩa: câu hỏi mới "giống" câu đã trả lời (cosine ≥ ngưỡng) thì trả lại câu trả lời cũ.
// Trúng nhầm khi câu chỉ khác NĂM hay khác TENANT — những thứ embedding nén mất (xem kw09/vecto).
// Cách chữa: phần phải khớp TUYỆT ĐỐI (tenant, các con số) nằm trong khoá; độ giống chỉ dùng cho phần còn lại.
package main

import (
	"fmt"
	"math"
	"regexp"
	"strings"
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

// tra: coKhoa = false chỉ so độ giống; coKhoa = true bắt thêm cùng tenant và cùng tập con số.
func tra(kho []muc, tenant, cau string, coKhoa bool) (string, bool) {
	for _, m := range kho {
		if coKhoa && (m.tenant != tenant || strings.Join(reSo.FindAllString(m.cau, -1), ",") != strings.Join(reSo.FindAllString(cau, -1), ",")) {
			continue
		}
		if cosine(nhung(m.cau), nhung(cau)) >= nguong {
			return m.traLoi, true
		}
	}
	return "", false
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
