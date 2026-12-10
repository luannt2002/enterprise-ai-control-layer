package validation

import "testing"

func TestDecoratedOnlySkipWhenNumberWithInProgressQuantity(t *testing.T) {
	words := []string{"lít", "m³", "m3", "mét khối", "khối", "L", "l"}
	for _, c := range []struct {
		text  string
		block bool
	}{
		{"Bước 2, Khối Kế hoạch lập phiếu.", false},
		{"**Bước 2** Khối Kế hoạch lập phiếu.", false},
		{"<b>Bước 2</b> Khối Kế hoạch lập phiếu.", false},
		{"Mục 3, Khối Vận hành ký xác nhận.", false},
		{"Bước 2 Khối Kế hoạch lập phiếu.", false},

		{"| 2 | Lít dầu thừa ghi vào sổ kho |", false},

		{"Định mức cấp phát cho máy xúc: **4.000** lít mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: 4.000, lít, mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: <b>4.000</b> lít.", true},
		{"Định mức cấp phát cho máy xúc: **40** lít.", true},
		{"Định mức cấp phát cho máy xúc: 4 lít mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: **4** lít mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: **5** mét khối mỗi ngày.", true},
		{"Định mức cấp phát cho máy xúc: **4.000** khối mỗi ca.", true},

		{"Định mức cấp phát cho máy xúc: **5** khối mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: **5** Khối mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: **5** L mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: `5` l mỗi ca.", true},
		{"Định mức cấp phát cho máy xúc: <b>5</b> khối.", true},
		{"| Dung tích bể | 5 | khối |", true},
		{"| Dung tích bể | 5 | L |", true},
		{"Định mức cấp phát cho máy xúc là 5, khối dầu mỗi ca.", true},
		{"Định mức cấp phát: 4.000 Khối Dầu mỗi ca.", true},
	} {
		if got := len(ForbidUnitWords(c.text, words)) > 0; got != c.block {
			t.Errorf("%q: chặn = %v, muốn %v", c.text, got, c.block)
		}
	}
}
