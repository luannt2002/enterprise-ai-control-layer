package validation

import "testing"

// Sửa gộp lượt 2 (11/11), S3: MỘT cách đọc "ô nào là phần trăm" (PercentCell) — "%" ở tiêu đề cột hay ở ô đầu hàng cho cùng kết quả: phép tính
// "500 g × 87 % = 435 g" có toán hạng 87 % lấy nguồn từ ô bảng trong cả hai cách trình bày.
func TestPhanTramTieuDeCotHayODauHang(t *testing.T) {
	for _, doan := range []string{
		"| Thành phần | % |\n|---|---|\n| Chất A | 87 |", // "%" ở tiêu đề cột
		"| Chất A (%) | 87 |\n| Số mẻ thử | 2 |",         // "%" ở ô đầu hàng
	} {
		c := loaiSoCa{hoi: "pha 500g mẫu thì cân bao nhiêu g chất A", doan: doan, nhap: "Cân 500 g × 87 % = 435 g."}
		if got, kinds, _ := c.chay(t); len(got) != 0 {
			t.Errorf("%q: muốn 0 vi phạm, được %+v (loại số đã nhận: %q)", doan, got, kindsOf(kinds))
		}
	}
}
