// Mô hình ngôn ngữ nhỏ nhất: bigram theo từ. "Huấn luyện" = đếm từ nào hay đứng sau từ nào.
// Sinh câu = lặp: nhìn từ cuối → lấy phân phối từ kế → bốc 1 từ → nối vào. Đúng vòng lặp của LLM, chỉ khác là LLM nhìn CẢ đoạn trước chứ không chỉ 1 từ.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strings"
)

const kho = `máy 03 hôm qua đổ 400 lít dầu . máy 07 hôm qua đổ 380 lít dầu . kho xuất dầu cho máy 03 .
kho xuất dầu cho máy 05 . tài xế máy 05 báo đổ 410 lít dầu . hôm nay máy 03 nghỉ . hôm nay kho kiểm dầu .`

// train đếm cặp (từ, từ kế). Đây là toàn bộ "trọng số" của mô hình.
func train(text string) map[string]map[string]float64 {
	m := map[string]map[string]float64{}
	w := strings.Fields(text)
	for i := 0; i+1 < len(w); i++ {
		if m[w[i]] == nil {
			m[w[i]] = map[string]float64{}
		}
		m[w[i]][w[i+1]]++
	}
	return m
}

// next chọn từ kế. t = 0 là greedy (lấy từ đếm nhiều nhất); t > 0 bốc với xác suất ∝ đếm^(1/t), tức softmax(log đếm / t).
func next(m map[string]map[string]float64, w string, t float64, r *rand.Rand) string {
	var cand []string
	for c := range m[w] {
		cand = append(cand, c)
	}
	sort.Strings(cand) // thứ tự cố định để kết quả tái lập được
	if t == 0 {
		best := cand[0]
		for _, c := range cand {
			if m[w][c] > m[w][best] {
				best = c
			}
		}
		return best
	}
	weights, sum := make([]float64, len(cand)), 0.0
	for i, c := range cand {
		weights[i] = math.Pow(m[w][c], 1/t)
		sum += weights[i]
	}
	x := r.Float64() * sum
	for i, c := range cand {
		if x < weights[i] {
			return c
		}
		x -= weights[i]
	}
	return cand[len(cand)-1]
}

func generate(m map[string]map[string]float64, start string, t float64, seed uint64) string {
	r := rand.New(rand.NewPCG(seed, seed))
	out := []string{start}
	for cau := 0; cau < 3 && len(out) < 40; {
		w := next(m, out[len(out)-1], t, r)
		out = append(out, w)
		if w == "." {
			cau++
		}
	}
	return strings.Join(out, " ")
}

// that là sự thật trong kho: mỗi máy đổ bao nhiêu lít.
var that = map[string]string{"03": "400", "07": "380", "05": "410"}

// sai tìm khẳng định "máy X … đổ N" trong câu sinh ra mà N khác số kho ghi cho máy X: câu trôi chảy nhưng sai sự thật.
func sai(text string) []string {
	var out []string
	may := ""
	w := strings.Fields(text)
	for i, x := range w {
		switch {
		case x == ".":
			may = ""
		case x == "máy" && i+1 < len(w):
			may = w[i+1]
		case x == "đổ" && i+1 < len(w) && may != "" && that[may] != w[i+1]:
			out = append(out, fmt.Sprintf("máy %s đổ %s (kho ghi %s)", may, w[i+1], that[may]))
		}
	}
	return out
}

func main() {
	m := train(kho)
	fmt.Println("Phân phối sau từ \"máy\":", m["máy"])
	fmt.Println("Phân phối sau từ \"đổ\":  ", m["đổ"])
	fmt.Println()
	for _, c := range []struct {
		ten  string
		t    float64
		seed uint64
	}{{"greedy lần 1", 0, 1}, {"greedy lần 2", 0, 2}, {"T=1 seed 1", 1, 1}, {"T=1 seed 2", 1, 2}, {"T=1 seed 3", 1, 3}, {"T=1 seed 4", 1, 4}} {
		s := generate(m, "máy", c.t, c.seed)
		fmt.Printf("%-13s %s\n", c.ten, s)
		for _, x := range sai(s) {
			fmt.Printf("%-13s   ↳ khẳng định SAI: %s\n", "", x)
		}
	}
}
