// Giá prompt khi có cache tiền tố. Hệ số theo tài liệu prompt caching của nhà cung cấp model (mở 05/11/2026, tệp hiểu 3 §12.7):
// ghi cache 1,25× (hạn 5 phút), đọc cache 0,1×; tiền tố ngắn hơn ngưỡng thì KHÔNG được cache và KHÔNG báo lỗi.
// Ngưỡng 1.024 token là minh hoạ, nằm trong dải 512–4.096 của tài liệu đó. Đơn vị: giá 1 token vào thường = 1.
package main

import "fmt"

const (
	heSoGhi = 1.25
	heSoDoc = 0.10
	nguong  = 1024
)

// chiPhi: soLan lời gọi liên tiếp trong hạn sống của cache. suaDauMoiLan = mỗi lượt sửa phần đầu (ví dụ chèn giờ hiện tại).
func chiPhi(tienTo, phanDoi, soLan int, suaDauMoiLan bool) (khongCache, coCache float64) {
	khongCache = float64(soLan * (tienTo + phanDoi))
	if tienTo < nguong {
		return khongCache, khongCache // không được cache, không có lỗi nào báo
	}
	for i := 0; i < soLan; i++ {
		if i == 0 || suaDauMoiLan {
			coCache += float64(tienTo)*heSoGhi + float64(phanDoi)
		} else {
			coCache += float64(tienTo)*heSoDoc + float64(phanDoi)
		}
	}
	return khongCache, coCache
}

func main() {
	fmt.Printf("%-48s %12s %12s\n", "ca", "không cache", "có cache")
	for _, c := range []struct {
		ten              string
		tienTo, doi, lan int
		sua              bool
	}{
		{"tiền tố 3.000, câu hỏi 200, 1 lần", 3000, 200, 1, false},
		{"tiền tố 3.000, câu hỏi 200, 2 lần", 3000, 200, 2, false},
		{"tiền tố 3.000, câu hỏi 200, 10 lần", 3000, 200, 10, false},
		{"tiền tố 900 (dưới ngưỡng), 10 lần", 900, 200, 10, false},
		{"tiền tố 3.000 nhưng mỗi lượt sửa phần đầu, 10 lần", 3000, 200, 10, true},
	} {
		a, b := chiPhi(c.tienTo, c.doi, c.lan, c.sua)
		fmt.Printf("%-48s %12.0f %12.0f\n", c.ten, a, b)
	}
}
