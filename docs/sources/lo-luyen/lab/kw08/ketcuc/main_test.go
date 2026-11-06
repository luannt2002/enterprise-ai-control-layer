package main

import "testing"

func TestKetCuc(t *testing.T) {
	if chamTheoKetCuc(luot{loiKhai: "đã gửi thông báo", hopThu: 0}) {
		t.Error("danh sách rỗng mà chấm ĐẠT: đang chấm lời khai, không chấm kết cục")
	}
	if !chamTheoKetCuc(luot{nguoiNhan: []string{"a", "b"}, hopThu: 2}) {
		t.Error("đủ 2 thông báo trong hộp thư mà chấm TRƯỢT")
	}
}

// Bảng chân trị của theoID: mỗi trạng thái có một ca.
func TestTheoID(t *testing.T) {
	ds := []lanChay{
		{"r1", "a1", "x", "d-a1", 1, true},
		{"r2", "b2", "x", "d-b2", 2, false},
	}
	for _, c := range []struct{ commit, dig, want string }{
		{"a1", "d-a1", verified},
		{"a1", "d-xx", contradicted},
		{"b2", "d-b2", unverified}, // lần chạy của commit này hỏng
		{"zz", "d-a1", unverified},
		{"a1", "", inconclusive},
	} {
		if got := theoID(ds, c.commit, c.dig); got != c.want {
			t.Errorf("theoID(%q, %q) = %s; muốn %s", c.commit, c.dig, got, c.want)
		}
	}
}
