// Embedding "đồ chơi": mỗi cụm từ có một vector cố định trong 6 chiều khái niệm (minh hoạ, không phải model thật).
// Câu = tổng vector các cụm từ có trong từ điển. Thứ không có trong từ điển (con số, "không", "năm") bị BỎ:
// đúng kiểu điểm yếu của embedding thật — nén câu vào vài hướng nghĩa, chi tiết nhỏ rơi mất.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// chiều: 0 nhiên liệu · 1 máy đào · 2 xe tải · 3 định mức · 4 lượng tiêu thụ · 5 duyệt
var tuDien = map[string][6]float64{
	"dầu": {1, 0, 0, 0, 0, 0}, "nhiên liệu": {1, 0, 0, 0, 0, 0}, "diesel": {0.9, 0, 0, 0, 0, 0},
	"máy đào": {0, 1, 0, 0, 0, 0}, "máy xúc": {0, 0.95, 0, 0, 0, 0}, "xe tải": {0, 0, 1, 0, 0, 0},
	"định mức": {0, 0, 0, 1, 0, 0}, "quy định": {0, 0, 0, 0.9, 0, 0},
	"tiêu": {0, 0, 0, 0, 1, 0}, "đổ": {0, 0, 0, 0, 0.9, 0}, "lít": {0, 0, 0, 0, 0.5, 0},
	"duyệt": {0, 0, 0, 0, 0, 1}, "vượt": {0, 0, 0, 0.3, 0, 0.3},
}

// nhung: cụm dài khớp trước, khớp rồi thì xoá để không đếm hai lần ("máy đào" trước "máy"). Duyệt khoá đã sắp: tất định.
func nhung(cau string) []float64 {
	c := " " + strings.ToLower(cau) + " "
	khoa := make([]string, 0, len(tuDien))
	for k := range tuDien {
		khoa = append(khoa, k)
	}
	sort.Slice(khoa, func(i, j int) bool {
		if len(khoa[i]) != len(khoa[j]) {
			return len(khoa[i]) > len(khoa[j])
		}
		return khoa[i] < khoa[j]
	})
	v := make([]float64, 6)
	for _, k := range khoa {
		n := strings.Count(c, " "+k+" ")
		c = strings.ReplaceAll(c, " "+k+" ", "  ")
		for i := range v {
			v[i] += float64(n) * tuDien[k][i]
		}
	}
	return v
}

// cosine như intelligence/rag/semantic.go:85-96 của EAIS: vector 0 thì trả 0, không chia cho 0.
func cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

func main() {
	cap := [][2]string{
		{"máy đào tiêu 40 lít dầu", "máy xúc tiêu 400 lít nhiên liệu"},
		{"được đổ vượt định mức", "không được đổ vượt định mức"},
		{"định mức dầu năm 2025", "định mức dầu năm 2026"},
		{"máy đào tiêu dầu", "xe tải tiêu dầu"},
		{"quy trình xin duyệt", "định mức dầu máy đào"},
	}
	for _, c := range cap {
		fmt.Printf("%.3f  %-28q ~ %q\n", cosine(nhung(c[0]), nhung(c[1])), c[0], c[1])
	}
}
