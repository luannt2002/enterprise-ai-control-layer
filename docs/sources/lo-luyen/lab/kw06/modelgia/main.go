// Model quyết định giả: một model QUYẾT ĐỊNH cho câu có / không. Nó không sinh chữ, chỉ trả xác suất "có",
// nên nhãn luôn hợp lệ. Nhưng mỗi lần gọi có nhiễu nhỏ (như số thực đổi theo lô, keyword 01),
// nên câu sát ngưỡng có thể lật nhãn. So hai cách dùng: một ngưỡng 0,5 với ba vùng do code giữ.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

const (
	soLan  = 100
	nhieu  = 0.1 // độ lệch chuẩn của nhiễu trên logit mỗi lần gọi (minh hoạ)
	tren   = 0.7 // ≥ tren: trả "có"
	duoi   = 0.3 // ≤ duoi: trả "không"; ở giữa: hỏi lại hoặc chuyển người
	nguong = 0.5
)

func sigmoid(x float64) float64 { return 1 / (1 + math.Exp(-x)) }

func main() {
	r := rand.New(rand.NewPCG(6, 6)) // seed cố định: đầu ra tất định
	cau := []struct {
		ten   string
		logit float64 // logit gốc của "có" so với "không" (minh hoạ)
	}{
		{"câu rõ: \"đổ 380 lít có cần phó giám đốc duyệt không?\"", -2.2},
		{"câu sát ngưỡng: \"đổ đúng 400 lít có cần duyệt không?\"", 0.0},
	}
	for _, c := range cau {
		co, minP, maxP := 0, 1.0, 0.0
		lam, hoi, tuChoi := 0, 0, 0
		for i := 0; i < soLan; i++ {
			p := sigmoid(c.logit + r.NormFloat64()*nhieu)
			minP, maxP = math.Min(minP, p), math.Max(maxP, p)
			if p >= nguong {
				co++
			}
			switch {
			case p >= tren:
				lam++
			case p <= duoi:
				tuChoi++
			default:
				hoi++
			}
		}
		fmt.Printf("%s\n  P(có) dao động %.3f – %.3f qua %d lần gọi\n", c.ten, minP, maxP, soLan)
		fmt.Printf("  một ngưỡng 0,5 : \"có\" %d lần, \"không\" %d lần\n", co, soLan-co)
		fmt.Printf("  ba vùng 0,3/0,7: \"có\" %d · hỏi lại %d · \"không\" %d\n\n", lam, hoi, tuChoi)
	}
}
