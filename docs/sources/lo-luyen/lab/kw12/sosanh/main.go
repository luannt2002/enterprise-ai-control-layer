// Cùng việc "so dầu máy 03 tuần này với tuần trước": vòng agent đấu pipeline cố định.
// Pipeline: CODE đọc hai số và tính hiệu, model chỉ viết một câu (1 lời gọi). Agent: mỗi bước một lời gọi, mỗi bước gửi lại lịch sử.
// Tỉ lệ đúng mỗi bước, token và tốc độ đều là minh hoạ (tốc độ như kw11/tre).
package main

import (
	"fmt"
	"math"
)

const (
	pBuocModel  = 0.95 // mỗi bước model chọn đúng (minh hoạ)
	pVietCau    = 0.97 // model chỉ viết câu từ số đã có (minh hoạ)
	vaoGoc      = 800  // token chỉ dẫn + câu hỏi
	themMoiBuoc = 150  // token lịch sử thêm sau mỗi bước (đề nghị + kết quả tool)
	raMoiBuoc   = 60
	prefill     = 5000.0 // token vào / giây
	decode      = 50.0   // token ra / giây
	coDinh      = 0.3    // hàng đợi + mạng mỗi lời gọi, giây
)

type kq struct {
	ten           string
	goi           int
	vao, ra       int
	giay, xacSuat float64
}

func agent(buoc int) kq {
	k := kq{ten: fmt.Sprintf("agent %d bước", buoc), goi: buoc, xacSuat: math.Pow(pBuocModel, float64(buoc))}
	for i := 0; i < buoc; i++ {
		v := vaoGoc + i*themMoiBuoc // lịch sử dài dần (keyword 02: tiền tăng theo n²)
		k.vao += v
		k.ra += raMoiBuoc
		k.giay += coDinh + float64(v)/prefill + raMoiBuoc/decode
	}
	return k
}

func main() {
	p := kq{"pipeline cố định", 1, vaoGoc, raMoiBuoc, coDinh + vaoGoc/prefill + raMoiBuoc/decode, pVietCau}
	fmt.Printf("%-20s %6s %8s %6s %8s %12s\n", "cách làm", "lời gọi", "token vào", "ra", "giây", "đúng cả lượt")
	for _, k := range []kq{p, agent(3), agent(6)} {
		fmt.Printf("%-20s %6d %8d %6d %7.1fs %11.1f%%\n", k.ten, k.goi, k.vao, k.ra, k.giay, k.xacSuat*100)
	}
}
