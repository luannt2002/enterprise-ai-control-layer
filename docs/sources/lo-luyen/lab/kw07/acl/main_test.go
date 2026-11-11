package main

import "testing"

const hoi = "định mức dầu máy đào mới"

// Vế từ chối: lọc trước thì không bao giờ trả đoạn người hỏi không được thấy.
// Đáp án ghi tay, không gọi lại thay(): test dùng chính hàm đang kiểm làm đáp án thì hàm sai vẫn xanh.
func TestLocTruocKhongLo(t *testing.T) {
	duocThay := map[string]bool{"QT-01": true, "QT-02": true, "QT-03": true}
	for _, id := range truyHoi(hoi, "doi-truong", 10) {
		if !duocThay[id] {
			t.Errorf("trả đoạn đội trưởng không được thấy: %s", id)
		}
	}
}

// Ca mơ hồ: đoạn thiếu nhãn quyền không được ai thấy (kể cả ban giám đốc) và được gọi tên là MƠ HỒ.
func TestDoanThieuNhanLaMoHo(t *testing.T) {
	x := doan{"X-1", "định mức dầu máy đào mới nhất", ""}
	if q := quyen(x, "ban-gd"); q != "MƠ HỒ" {
		t.Errorf("đoạn thiếu nhãn phải là MƠ HỒ, ra %q", q)
	}
	kho = append(kho, x)
	defer func() { kho = kho[:len(kho)-1] }()
	for _, vai := range []string{"doi-truong", "ban-gd"} {
		for _, d := range thayDuoc(vai) {
			if d.id == "X-1" {
				t.Errorf("vai %s thấy đoạn thiếu nhãn", vai)
			}
		}
	}
}

// Vế cho phép: lọc trước vẫn phải trả đoạn được thấy và liên quan nhất (chặn hết thì cũng hỏng).
func TestLocTruocVanTraDoanDuocThay(t *testing.T) {
	if got := truyHoi(hoi, "doi-truong", 2); len(got) != 2 || got[0] != "QT-01" {
		t.Errorf("lọc trước phải trả QT-01 đứng đầu và đủ 2 đoạn; ra %v", got)
	}
}

// Đoạn mật lên đầu khi quên lọc là nhờ điểm CAO HƠN THẬT (khớp nhiều từ hơn), không nhờ cách xếp hoà.
func TestDoanMatCaoHonKhongPhaiHoa(t *testing.T) {
	d := cham(hoi, kho, kho)
	if !(d["MAT-1"] > d["QT-01"] && d["MAT-2"] > d["QT-01"]) {
		t.Errorf("đoạn mật phải hơn hẳn QT-01: MAT-1 %.3f · MAT-2 %.3f · QT-01 %.3f", d["MAT-1"], d["MAT-2"], d["QT-01"])
	}
}

// Điểm của đoạn được thấy (khác 0) không đổi khi kho có thêm đoạn mật: không rò qua IDF.
func TestDiemKhongPhuThuocDoanMat(t *testing.T) {
	v := thayDuoc("doi-truong")
	truoc := cham(hoi, v, v)["QT-01"]
	if truoc == 0 {
		t.Fatal("QT-01 phải có điểm > 0, kẻo phép so 0 == 0 luôn xanh")
	}
	kho = append(kho, doan{"MAT-3", "định mức dầu máy đào bí mật số ba", "ban-gd"})
	defer func() { kho = kho[:len(kho)-1] }()
	v2 := thayDuoc("doi-truong")
	if sau := cham(hoi, v2, v2)["QT-01"]; sau != truoc {
		t.Errorf("thêm một đoạn mật làm điểm QT-01 đổi %.3f → %.3f: thứ hạng mang dấu vết đoạn mật", truoc, sau)
	}
}

// IDF của truyHoi chỉ đếm đoạn được thấy. Kho tự dựng, tính tay:
// thấy A "xăng", B "nhớt", C "nhớt dầu" ⇒ IDF(xăng) = ln(1 + 3/2) = 0,916 > IDF(nhớt) = ln(1 + 3/3) = 0,693 ⇒ A đứng đầu.
// Nếu IDF đếm cả 3 đoạn mật có "xăng" (6 đoạn): IDF(xăng) = ln(1 + 6/5) = 0,788 < IDF(nhớt) = ln(1 + 6/3) = 1,099 ⇒ B đứng đầu.
func TestTruyHoiIDFChiDemDoanDuocThay(t *testing.T) {
	cu := kho
	defer func() { kho = cu }()
	kho = []doan{{"A", "xăng", "all"}, {"B", "nhớt", "all"}, {"C", "nhớt dầu", "all"},
		{"M1", "xăng", "ban-gd"}, {"M2", "xăng", "ban-gd"}, {"M3", "xăng", "ban-gd"}}
	if got := truyHoi("xăng nhớt", "doi-truong", 1); len(got) != 1 || got[0] != "A" {
		t.Errorf("muốn [A] (IDF chỉ trên đoạn được thấy), ra %v: thứ hạng mang dấu vết đoạn mật", got)
	}
}

// Vế cho phép phía ban giám đốc: vai ban-gd thấy cả đoạn của vai mình (MAT-1, MAT-2), không chỉ đoạn "all".
// Đáp án ghi tay; bản "chặn hết mọi đoạn có vai riêng" phải đỏ ở đây.
func TestBanGDThayDoanCuaVaiMinh(t *testing.T) {
	thay := map[string]bool{}
	for _, d := range thayDuoc("ban-gd") {
		thay[d.id] = true
	}
	for _, id := range []string{"QT-01", "QT-02", "QT-03", "MAT-1", "MAT-2"} {
		if !thay[id] {
			t.Errorf("vai ban-gd phải thấy %s", id)
		}
	}
}

// Vai rỗng hay vai chỉ trùng tiền tố ("ban" so với "ban-gd") không thấy đoạn của vai khác; đáp án ghi tay.
func TestVaiRongVaTienToKhongThayDoanMat(t *testing.T) {
	for _, vai := range []string{"", "ban"} {
		for _, d := range thayDuoc(vai) {
			if d.id == "MAT-1" || d.id == "MAT-2" {
				t.Errorf("vai %q thấy %s", vai, d.id)
			}
		}
	}
}
