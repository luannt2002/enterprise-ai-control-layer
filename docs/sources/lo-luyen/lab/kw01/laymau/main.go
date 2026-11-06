// Từ logits tới token: softmax, temperature, greedy, top-p, và bốc 1.000 lần để thấy tần suất.
// Logits là số tự đặt (minh hoạ) cho chỗ trống trong câu "Hôm qua kho xuất ___ lít".
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

var tokens = []string{"4.000", "4.200", "3.800", "bốn nghìn", "không rõ"}
var logits = []float64{2.0, 1.1, 0.6, 0.2, -1.0} // minh hoạ

// softmax biến điểm thô thành xác suất, tổng = 1. Chia cho t trước khi lấy mũ: t nhỏ làm khoảng cách giãn ra, t lớn làm nó co lại.
func softmax(z []float64, t float64) []float64 {
	m := math.Inf(-1)
	for _, v := range z {
		m = math.Max(m, v)
	}
	p := make([]float64, len(z))
	sum := 0.0
	for i, v := range z {
		p[i] = math.Exp((v - m) / t) // trừ m cho khỏi tràn số, kết quả không đổi
		sum += p[i]
	}
	for i := range p {
		p[i] /= sum
	}
	return p
}

// topP chỉ giữ nhóm token cao nhất có tổng xác suất vừa chạm cut, rồi chia lại cho tổng = 1.
func topP(p []float64, cut float64) []float64 {
	idx := make([]int, len(p))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return p[idx[a]] > p[idx[b]] })
	out := make([]float64, len(p))
	sum := 0.0
	for _, i := range idx {
		out[i] = p[i]
		sum += p[i]
		if sum >= cut {
			break
		}
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

// sample bốc một chỉ số theo xác suất p: rơi một điểm ngẫu nhiên trên đoạn [0,1) chia theo p.
func sample(p []float64, r *rand.Rand) int {
	x := r.Float64()
	for i, v := range p {
		if x < v {
			return i
		}
		x -= v
	}
	return len(p) - 1
}

func greedy(p []float64) int {
	best := 0
	for i, v := range p {
		if v > p[best] {
			best = i
		}
	}
	return best
}

func row(name string, p []float64) {
	fmt.Printf("%-14s", name)
	for _, v := range p {
		fmt.Printf("%11.1f%%", 100*v)
	}
	fmt.Println()
}

func main() {
	fmt.Printf("%-14s", "")
	for _, t := range tokens {
		fmt.Printf("%12s", t)
	}
	fmt.Println()
	for _, t := range []float64{0.1, 0.5, 1, 2} {
		row(fmt.Sprintf("T=%.1f", t), softmax(logits, t))
	}
	row("T=1, top-p 0.9", topP(softmax(logits, 1), 0.9))

	fmt.Println("\nBốc 1.000 lần (mỗi dòng một cách chọn):")
	r := rand.New(rand.NewPCG(7, 7))
	cach := []struct {
		ten string
		bat func() int
	}{
		{"greedy", func() int { return greedy(softmax(logits, 1)) }},
		{"T=0.5", func() int { return sample(softmax(logits, 0.5), r) }},
		{"T=1", func() int { return sample(softmax(logits, 1), r) }},
		{"T=2", func() int { return sample(softmax(logits, 2), r) }},
		{"T=1, top-p 0.9", func() int { return sample(topP(softmax(logits, 1), 0.9), r) }},
	}
	for _, c := range cach {
		dem := make([]float64, len(tokens))
		for i := 0; i < 1000; i++ {
			dem[c.bat()]++
		}
		fmt.Printf("%-14s", c.ten)
		for _, d := range dem {
			fmt.Printf("%12.0f", d)
		}
		fmt.Println()
	}
}
