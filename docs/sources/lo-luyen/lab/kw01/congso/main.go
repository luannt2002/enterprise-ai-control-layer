// Vì sao temperature = 0 vẫn chưa tất định: cộng CÙNG các số theo cách chia nhóm khác nhau ra tổng khác nhau.
// Máy chủ chia phép cộng theo kích thước lô, mà kích thước lô đổi theo tải. Ở đây "chunk" đóng vai cách chia đó.
package main

import (
	"fmt"
	"math/rand/v2"
)

// sumChunks cộng từng nhóm chunk số, rồi cộng các tổng nhóm. Về toán thì mọi chunk cho cùng một tổng.
func sumChunks(x []float32, chunk int) float32 {
	var total float32
	for i := 0; i < len(x); i += chunk {
		var part float32
		for _, v := range x[i:min(i+chunk, len(x))] {
			part += v
		}
		total += part
	}
	return total
}

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	x := make([]float32, 10000)
	for i := range x {
		x[i] = float32(r.NormFloat64() * 100) // số dương, âm, to nhỏ lẫn lộn, như các tích trong một phép nhân ma trận
	}

	fmt.Println("1) Cùng 10.000 số, chỉ khác cách chia nhóm khi cộng:")
	chunks := []int{1, 8, 32, 256, 4096}
	sums := map[int]float32{}
	lo, hi := float32(0), float32(0)
	for i, c := range chunks {
		s := sumChunks(x, c)
		sums[c] = s
		if i == 0 || s < lo {
			lo = s
		}
		if i == 0 || s > hi {
			hi = s
		}
		fmt.Printf("   chunk %4d → tổng = %.6f\n", c, s)
	}

	fmt.Println("\n2) Phép cộng số thực không có tính kết hợp:")
	a, b, c := float32(1e8), float32(-1e8), float32(1)
	fmt.Printf("   (a+b)+c = %v   a+(b+c) = %v   với a=1e8, b=-1e8, c=1\n", (a+b)+c, a+(b+c))

	// Token A có logit = tổng ở trên. Token B có logit đặt (minh hoạ) nằm giữa các tổng: hai token sát nút nhau.
	logitB := (lo + hi) / 2
	fmt.Printf("\n3) Hai token sát nút: logit B = %.6f (minh hoạ). Greedy chọn token có logit lớn hơn:\n", logitB)
	for _, c := range chunks {
		chon := "B"
		if sums[c] > logitB {
			chon = "A"
		}
		fmt.Printf("   chunk %4d → logit A = %.6f → greedy chọn %s\n", c, sums[c], chon)
	}
}
