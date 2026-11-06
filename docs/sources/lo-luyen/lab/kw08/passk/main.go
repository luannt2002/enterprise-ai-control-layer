// pass@k và pass^k: chạy mỗi bài k lần. Trung bình một lần chạy che mất độ thiếu ổn định.
// 20 bài: 12 bài hệ làm đúng gần như luôn (tỉ lệ 0,97), 8 bài chập chờn (tỉ lệ 0,5). Tỉ lệ là giả định (minh hoạ).
package main

import (
	"fmt"
	"math/rand/v2"
)

const k = 5

func main() {
	r := rand.New(rand.NewPCG(8, 8))
	var tiLe []float64
	for i := 0; i < 20; i++ {
		if i < 12 {
			tiLe = append(tiLe, 0.97)
		} else {
			tiLe = append(tiLe, 0.5)
		}
	}
	dat1, datMot, datHet := 0, 0, 0 // lần thử đầu đạt · pass@k · pass^k
	for _, p := range tiLe {
		dung := 0
		for t := 0; t < k; t++ {
			if r.Float64() < p {
				dung++
				if t == 0 {
					dat1++
				}
			}
		}
		if dung > 0 {
			datMot++
		}
		if dung == k {
			datHet++
		}
	}
	n := len(tiLe)
	fmt.Printf("20 bài, mỗi bài chạy k=%d lần\n", k)
	fmt.Printf("  chạy MỘT lần (lần đầu)        : %2d/%d bài đạt\n", dat1, n)
	fmt.Printf("  pass@%d (ít nhất 1 lần đạt)    : %2d/%d bài\n", k, datMot, n)
	fmt.Printf("  pass^%d (cả %d lần đều đạt)     : %2d/%d bài\n\n", k, k, datHet, n)
	fmt.Println("tính bằng công thức, một bài có tỉ lệ đúng p:")
	for _, p := range []float64{0.97, 0.9, 0.75, 0.5} {
		hetK, motK := 1.0, 1.0
		for t := 0; t < k; t++ {
			hetK *= p
			motK *= 1 - p
		}
		fmt.Printf("  p=%.2f  pass^%d = %.3f   pass@%d = %.3f\n", p, k, hetK, k, 1-motK)
	}
}
