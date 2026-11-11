package main

import (
	"strings"
	"testing"
)

// "4.000", "4,000": một dấu ngăn, đúng 3 chữ số sau ⇒ mơ hồ. Giá trị vẫn theo cách viết Việt nhưng kiem không dùng nó.
func TestChuanSo(t *testing.T) {
	for _, c := range []struct {
		in   string
		want float64
		moHo bool
	}{
		{"400", 400, false}, {"4.000", 4000, true}, {"4.000.000", 4000000, false}, {"4k", 4000, false},
		{"4 K", 4000, false}, {"0,41k", 410, false}, {"4,5", 4.5, false}, {"4,000", 4, true},
		{"4,0000", 4, false}, // 4 chữ số sau dấu phẩy: chỉ có thể là thập phân, không mơ hồ
	} {
		if got, ok, mh := chuanSo(c.in); !ok || got != c.want || mh != c.moHo {
			t.Errorf("chuanSo(%q) = %v, %v, mơ hồ %v; muốn %v, mơ hồ %v", c.in, got, ok, mh, c.want, c.moHo)
		}
	}
}

func TestKiemCheTenVaNgay(t *testing.T) {
	if vp := kiem("máy 03 đổ 380 lít", "Ngày 05/11 máy 03 đổ 380 lít."); len(vp) != 0 {
		t.Errorf("số trong tên máy và ngày không phải số liệu, không được báo: %v", vp)
	}
	if vp := kiem("máy 03 đổ 380 lít", "Máy 03 đổ 381 lít."); len(vp) != 1 {
		t.Errorf("381 không có trong bằng chứng, phải báo đúng 1 vi phạm: %v", vp)
	}
}

// Ca mơ hồ thứ hai: cách viết không đúng kiểu Việt. Không được đọc "38.0" thành 380, không được bỏ qua "4,000,000".
func TestCachVietKhacLaMoHo(t *testing.T) {
	for _, s := range []string{"38.0", "4.5", "4,000,000", "1,234.5"} {
		if _, ok, mh := chuanSo(s); !ok || !mh {
			t.Errorf("chuanSo(%q): muốn mơ hồ, ra ok=%v mơ hồ=%v", s, ok, mh)
		}
	}
	for _, cau := range []string{"Máy 03 đổ 38.0 lít.", "Máy 05 đổ 4,000,000 lít."} {
		if vp := kiem("máy 03 đổ 380 lít", cau); len(vp) != 1 || !strings.Contains(vp[0], "mơ hồ") {
			t.Errorf("%q phải bị báo mơ hồ đúng 1 lần: %v", cau, vp)
		}
	}
}

func TestKiemBaoMoHo(t *testing.T) {
	if vp := kiem(bangMau, "Máy 05 đổ 4,000 lít."); len(vp) != 1 || !strings.Contains(vp[0], "mơ hồ") {
		t.Errorf("\"4,000\" phải bị báo mơ hồ, không được tự đọc thành 4 hay 4000: %v", vp)
	}
}

// Số trong tên máy không phải số liệu: nhắc "máy 05" không được thành "số 5 không có trong bằng chứng".
func TestCheTenMay(t *testing.T) {
	for _, c := range [][2]string{{"[SO] máy 03 đổ 380 lít", "Máy 03 đổ 380 lít, máy 05 nghỉ."}, {"[SO] xe 05 đổ 250 lít", "Xe 05 đổ 250 lít, xe 12 nghỉ."}} {
		if vp := kiem(c[0], c[1]); len(vp) != 0 {
			t.Errorf("số trong tên máy, tên xe không phải số liệu, không được báo: %v", vp)
		}
	}
}

func TestMaPhaiCoTrongBangChung(t *testing.T) {
	if vp := kiem(bangMau, "Theo QT-17, máy đào đổ tối đa 400 lít."); len(vp) != 1 || !strings.Contains(vp[0], `mã "QT-17"`) {
		t.Errorf("mã QT-17 không có trong bằng chứng, phải báo đúng 1 vi phạm về mã: %v", vp)
	}
}

// Bằng chứng viết không kiểu Việt ("38.0") không được đọc thành 0 rồi cho câu "đổ 0 lít" qua.
func TestBangChungKhacKieuKhongThanhSo0(t *testing.T) {
	if vp := kiem("[SO] máy 03 đổ 38.0 lít", "Máy 03 đổ 0 lít."); len(vp) != 1 {
		t.Errorf("0 không có trong bằng chứng, phải báo đúng 1 vi phạm: %v", vp)
	}
}

// "#3" trong nhãn "[QT-01#3]" là số mục, không phải lượng: câu "đổ tối đa 3 lít" không được lọt nhờ nó.
func TestSoMucKhongPhaiLuong(t *testing.T) {
	if vp := kiem(bangMau, "Máy đào đổ tối đa 3 lít mỗi lần."); len(vp) != 1 {
		t.Errorf("3 không có trong bằng chứng (chỉ là số mục #3), phải báo đúng 1 vi phạm: %v", vp)
	}
}

// Số mục nhiều chữ số ("#12") cũng là số mục: che trọn, không để lại "2" làm số có trong bằng chứng.
func TestSoMucNhieuChuSo(t *testing.T) {
	if vp := kiem("[QT-01#12] máy đào đổ tối đa 400 lít", "Máy đào đổ tối đa 2 lít."); len(vp) != 1 {
		t.Errorf("2 không có trong bằng chứng (chỉ là mảnh của số mục #12), phải báo đúng 1 vi phạm: %v", vp)
	}
}

// Hậu tố "k" chỉ là nghìn khi đứng riêng ("4k", "4 K"); chữ "k" mở đầu một đơn vị ("40 km") thì số vẫn là 40. Đáp án ghi tay.
func TestHauToKKhongPhaiDonVi(t *testing.T) {
	if got := tachSo("đường công trường dài 40 km"); len(got) != 1 || got[0].v != 40 {
		t.Errorf("muốn một số 40, ra %+v", got)
	}
}

// Số mơ hồ vẫn bị báo khi MỘT cách đọc của nó có trong bằng chứng: không tự chọn cách đọc kiểu Việt cho khớp.
func TestMoHoDuCoTrongBangChung(t *testing.T) {
	for bc, cau := range map[string]string{"máy 03 đổ 4 lít": "Máy 03 đổ 4,000 lít.", "máy 03 đổ 4.000 lít": "Máy 03 đổ 4.000 lít."} {
		if vp := kiem(bc, cau); len(vp) != 1 || !strings.Contains(vp[0], "mơ hồ") {
			t.Errorf("kiem(%q, %q): muốn đúng một báo mơ hồ, ra %v", bc, cau, vp)
		}
	}
}
