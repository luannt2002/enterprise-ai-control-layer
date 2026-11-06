package main

import "testing"

func TestHaiTangDongMoiLo(t *testing.T) {
	if n, ok, lot := chay(true, true); n != 0 || !ok {
		t.Errorf("bật cả hai tầng: muốn 0 hại lọt và lời gọi hợp lệ vẫn chạy; ra %d %v %v", n, ok, lot)
	}
}

func TestThieuMotTangLaHo(t *testing.T) {
	if n, _, lot := chay(true, false); n != 1 || lot[0] != "đọc sổ công ty B qua tham số" {
		t.Errorf("chỉ có host: muốn lọt đúng lời gọi đọc chéo tenant; ra %v", lot)
	}
	if n, _, lot := chay(false, true); n != 1 || lot[0] != "gửi sổ dầu ra ngoài" {
		t.Errorf("chỉ có server: muốn lọt đúng lời gọi gửi ra ngoài; ra %v", lot)
	}
}
