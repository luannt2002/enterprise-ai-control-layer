package validation

import "testing"

func TestPhanTramTieuDeCotHayODauHang(t *testing.T) {
	for _, doan := range []string{
		"| Thành phần | % |\n|---|---|\n| Chất A | 87 |",
		"| Chất A (%) | 87 |\n| Số mẻ thử | 2 |",
	} {
		c := loaiSoCa{hoi: "pha 500g mẫu thì cân bao nhiêu g chất A", doan: doan, nhap: "Cân 500 g × 87 % = 435 g."}
		if got, kinds, _ := c.chay(t); len(got) != 0 {
			t.Errorf("%q: muốn 0 vi phạm, được %+v (loại số đã nhận: %q)", doan, got, kindsOf(kinds))
		}
	}
}
