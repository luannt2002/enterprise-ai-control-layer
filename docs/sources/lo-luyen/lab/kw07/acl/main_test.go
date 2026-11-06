package main

import "testing"

// Lọc trước: không bao giờ trả đoạn người hỏi không được thấy.
func TestLocTruocKhongLo(t *testing.T) {
	v := thayDuoc("doi-truong")
	for _, id := range top(cham("định mức dầu", v, v), 10) {
		for _, d := range kho {
			if d.id == id && !thay(d, "doi-truong") {
				t.Errorf("trả đoạn mật %s", id)
			}
		}
	}
}

// Điểm của đoạn được thấy không được đổi khi kho có thêm đoạn mật (không rò qua IDF).
func TestDiemKhongPhuThuocDoanMat(t *testing.T) {
	v := thayDuoc("doi-truong")
	truoc := cham("định mức dầu", v, v)["QT-01"]
	kho = append(kho, doan{"MAT-3", "định mức dầu bí mật số ba", "ban-gd"})
	defer func() { kho = kho[:len(kho)-1] }()
	v2 := thayDuoc("doi-truong")
	if sau := cham("định mức dầu", v2, v2)["QT-01"]; sau != truoc {
		t.Errorf("thêm một đoạn mật làm điểm QT-01 đổi %.3f → %.3f: thứ hạng mang dấu vết đoạn mật", truoc, sau)
	}
}
