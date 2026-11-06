// Chọn ngưỡng "làm" trên bộ PHÁT TRIỂN, rồi kiểm trên bộ GIỮ RIÊNG chưa nhìn.
// Mỗi câu có một điểm (độ tin model tự báo) và nhãn đúng / sai do người chấm. Dữ liệu sinh bằng seed cố định (minh hoạ).
package main

import (
	"fmt"
	"math/rand/v2"
)

type cau struct {
	diem float64
	dung bool
}

const muc = 0.90 // yêu cầu: trong vùng "làm", ≥ 90 % câu phải đúng

// sinh: điểm càng cao càng hay đúng, nhưng không tuyệt đối (model tự báo độ tin không hoàn hảo).
func sinh(r *rand.Rand, n int) []cau {
	out := make([]cau, n)
	for i := range out {
		d := r.Float64()
		out[i] = cau{d, r.Float64() < 0.35+0.6*d}
	}
	return out
}

// do: trong các câu có điểm ≥ t, bao nhiêu câu (phủ) và tỉ lệ đúng.
func do(bo []cau, t float64) (phu int, tiLe float64) {
	dung := 0
	for _, c := range bo {
		if c.diem >= t {
			phu++
			if c.dung {
				dung++
			}
		}
	}
	if phu == 0 {
		return 0, 0
	}
	return phu, float64(dung) / float64(phu)
}

// chon: ngưỡng THẤP nhất (phủ nhiều câu nhất) mà tỉ lệ đúng trên bộ cho trước vẫn ≥ muc.
func chon(bo []cau) float64 {
	for t := 0.0; t <= 1.0; t += 0.05 {
		if phu, tl := do(bo, t); phu > 0 && tl >= muc {
			return t
		}
	}
	return 1.01 // không ngưỡng nào đạt: không cho model tự làm câu nào
}

func main() {
	r := rand.New(rand.NewPCG(6, 7))
	phatTrien, giuRieng := sinh(r, 40), sinh(r, 40)
	t := chon(phatTrien)
	p1, tl1 := do(phatTrien, t)
	p2, tl2 := do(giuRieng, t)
	fmt.Printf("ngưỡng chọn trên bộ phát triển: %.2f (yêu cầu ≥ %.0f %% đúng trong vùng \"làm\")\n\n", t, muc*100)
	fmt.Printf("bộ phát triển (đã nhìn để chọn): phủ %2d/40 câu, đúng %.1f %%\n", p1, tl1*100)
	fmt.Printf("bộ giữ riêng (chưa nhìn)        : phủ %2d/40 câu, đúng %.1f %%\n", p2, tl2*100)
}
