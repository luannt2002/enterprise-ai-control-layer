// Thời gian một lượt = hàng đợi + mạng + prefill (đọc token vào) + decode (sinh token ra) + kiểm + thử lại.
// Tốc độ là minh hoạ: prefill nhanh vì đọc song song mọi token vào; decode chậm vì sinh từng token một (keyword 01).
package main

import "fmt"

const (
	hangDoi = 0.2    // giây
	mang    = 0.1    // giây, hai chiều
	prefill = 5000.0 // token vào mỗi giây
	decode  = 50.0   // token ra mỗi giây
	kiem    = 0.02   // giây, bước kiểm bằng code
	choThu  = 1.0    // giây chờ trước khi thử lại (429, Retry-After)
)

type ca struct {
	ten      string
	vao, ra  int
	soLanThu int // 1 = không thử lại
}

func motLan(c ca) (dau, tong float64) {
	dau = hangDoi + mang + float64(c.vao)/prefill + 1/decode // tới token đầu tiên
	tong = hangDoi + mang + float64(c.vao)/prefill + float64(c.ra)/decode
	return
}

func main() {
	cases := []ca{
		{"câu ngắn, trả lời ngắn", 500, 100, 1},
		{"nhét thêm 20.000 token tài liệu", 20500, 100, 1},
		{"trả lời dài 800 token", 500, 800, 1},
		{"câu ngắn, bị 429 một lần", 500, 100, 2},
	}
	fmt.Printf("%-32s %8s %8s %10s %10s\n", "ca", "vào", "ra", "token đầu", "tổng")
	for _, c := range cases {
		dau, tong := motLan(c)
		if c.soLanThu > 1 {
			them := float64(c.soLanThu-1) * (choThu + tong)
			dau, tong = dau+them, tong+them
		}
		tong += kiem
		fmt.Printf("%-32s %8d %8d %9.2fs %9.2fs\n", c.ten, c.vao, c.ra, dau, tong)
	}
}
