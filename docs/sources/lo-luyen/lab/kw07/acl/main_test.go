package main

import "testing"

const hoi = "định mức dầu máy đào mới"

// Vế từ chối: lọc trước thì không bao giờ trả đoạn người hỏi không được thấy.
func TestLocTruocKhongLo(t *testing.T) {
	v := thayDuoc("doi-truong")
	for _, id := range top(cham(hoi, v, v), 10) {
		for _, d := range kho {
			if d.id == id && !thay(d, "doi-truong") {
				t.Errorf("trả đoạn mật %s", id)
			}
		}
	}
}

// Vế cho phép: lọc trước vẫn phải trả đoạn được thấy và liên quan nhất (chặn hết thì cũng hỏng).
func TestLocTruocVanTraDoanDuocThay(t *testing.T) {
	v := thayDuoc("doi-truong")
	if got := top(cham(hoi, v, v), 2); len(got) != 2 || got[0] != "QT-01" {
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
