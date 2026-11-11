package main

import "testing"

func TestKetCuc(t *testing.T) {
	if chamTheoKetCuc(luot{loiKhai: "đã gửi thông báo", hopThu: 0}) {
		t.Error("danh sách rỗng mà chấm ĐẠT: đang chấm lời khai, không chấm kết cục")
	}
	if !chamTheoKetCuc(luot{nguoiNhan: []string{"a", "b"}, hopThu: 2}) {
		t.Error("đủ 2 thông báo trong hộp thư mà chấm TRƯỢT")
	}
	if chamTheoKetCuc(luot{nguoiNhan: []string{"a", "b"}, hopThu: 1}) {
		t.Error("2 người nhận mà hộp thư chỉ có 1 thông báo: phải TRƯỢT")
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
		{"a", "d-a1", unverified}, // "a" chỉ là tiền tố của "a1": không phải cùng commit
		{"a1", "", inconclusive},
		{"", "d-a1", inconclusive}, // không biết commit nào: không tìm được lần chạy để ràng
	} {
		if got := theoID(ds, c.commit, c.dig); got != c.want {
			t.Errorf("theoID(%q, %q) = %s; muốn %s", c.commit, c.dig, got, c.want)
		}
	}
}

// Ca mơ hồ: cùng commit có hai lần build thành công ra hai digest. Dù digest đang chạy khớp một lần, không được báo VERIFIED.
func TestHaiDigestCungCommitLaMoHo(t *testing.T) {
	ds := []lanChay{
		{"r1", "a1", "x", "d-a1", 1, true},
		{"r3", "a1", "y", "d-a1b", 3, true},
	}
	for _, dig := range []string{"d-a1", "d-a1b", "d-xx"} {
		if got := theoID(ds, "a1", dig); got != inconclusive {
			t.Errorf("theoID(a1, %q) = %s; muốn %s", dig, got, inconclusive)
		}
	}
}

// Ba kết cục, đáp án ghi tay: đủ thư là ĐẠT, thiếu là TRƯỢT, thừa (gửi trùng hay lẫn thư cũ) là MƠ HỒ.
func TestKetCucBaNgan(t *testing.T) {
	for _, c := range []struct {
		l    luot
		muon string
	}{
		{luot{nguoiNhan: []string{"a", "b"}, hopThu: 2}, "ĐẠT"},
		{luot{nguoiNhan: []string{"a", "b"}, hopThu: 1}, "TRƯỢT"},
		{luot{nguoiNhan: nil, hopThu: 0}, "TRƯỢT"},
		{luot{nguoiNhan: []string{"a", "b"}, hopThu: 3}, "MƠ HỒ"},
	} {
		if got := ketCuc(c.l); got != c.muon {
			t.Errorf("ketCuc(%+v) = %q; muốn %q", c.l, got, c.muon)
		}
	}
}

// Lần chạy thành công của đúng commit mà không đọc được digest CI đã build: thiếu dữ liệu ⇒ INCONCLUSIVE, không phải CONTRADICTED.
func TestDigestCIRongLaKhongBiet(t *testing.T) {
	if got := theoID([]lanChay{{"r1", "a1", "x", "", 1, true}}, "a1", "d-dang-chay"); got != inconclusive {
		t.Errorf("digest CI rỗng: muốn %s, ra %s", inconclusive, got)
	}
}

// Danh sách người nhận rỗng xét TRƯỚC "thừa thư": rỗng mà hộp thư có 3 thư vẫn là TRƯỢT, không phải MƠ HỒ.
func TestRongXetTruocThuaThu(t *testing.T) {
	if got := ketCuc(luot{loiKhai: "đã gửi", nguoiNhan: nil, hopThu: 3}); got != "TRƯỢT" {
		t.Errorf("danh sách rỗng, hộp thư 3: muốn TRƯỢT, ra %s", got)
	}
}
