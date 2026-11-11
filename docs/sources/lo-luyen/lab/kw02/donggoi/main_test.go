package main

import (
	"strings"
	"testing"
)

// Ngân sách 130 token (tính tay: 400 − 90 − 30 − 150): hai đoạn đầu vừa (44 + 64 = 108), đoạn 40 token không vừa,
// đoạn nhà ăn (0,31) bị bỏ vì dưới sàn chứ không vì chỗ.
func TestChonTheoSanVaNganSach(t *testing.T) {
	muon := map[string]string{"QT-01#2": "vào", "QT-01#3": "vào", "QT-02#1": "chỗ", "QT-07#4": "chỗ", "QT-03#5": "chỗ", "QT-09#1": "sàn"}
	for _, q := range chon(kho, 130) {
		ra := "chỗ"
		if q.vao {
			ra = "vào"
		} else if q.san {
			ra = "sàn"
		}
		if ra != muon[q.d.id] {
			t.Errorf("%s: muốn %s, ra %s", q.d.id, muon[q.d.id], ra)
		}
	}
}

// Đoạn dưới sàn bị bỏ cả khi còn thừa chỗ; ngân sách 0 thì không đoạn nào vào.
func TestSanXetTruocCho(t *testing.T) {
	for _, q := range chon(kho, 10000) {
		if q.d.id == "QT-09#1" && q.vao {
			t.Error("đoạn 0,31 dưới sàn 0,5 mà vẫn vào khi còn thừa chỗ")
		}
	}
	for _, q := range chon(kho, 0) {
		if q.vao {
			t.Errorf("ngân sách 0 mà %s vẫn vào", q.d.id)
		}
	}
}

// Ngân sách trừ cả phần chừa cho câu trả lời: 400 − 90 − 30 − 150 = 130 (tính tay).
func TestNganSachTruPhanTraLoi(t *testing.T) {
	if n := nganSach(); n != 130 {
		t.Errorf("muốn 130, ra %d", n)
	}
}

// Kho chưa xếp theo điểm, ngân sách 10 token chỉ đủ một đoạn (30 byte = 10 token, tính tay): đoạn 0,9 đứng sau vẫn phải được xét trước và vào.
func TestDiemCaoXetTruoc(t *testing.T) {
	x := "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
	ra := chon([]doan{{"thap", 0.6, x}, {"cao", 0.9, x}}, 10)
	if ra[0].d.id != "cao" || !ra[0].vao || ra[1].vao {
		t.Errorf("muốn \"cao\" xét trước và vào, \"thap\" không vừa; ra %+v", ra)
	}
}

// Đoạn có điểm ĐÚNG bằng sàn 0,5 không bị bỏ vì sàn: "dưới sàn" là < 0,5 (tính tay, ngân sách thừa).
func TestDiemBangSanVanXet(t *testing.T) {
	if q := chon([]doan{{"bang-san", 0.5, "x"}}, 100); q[0].san || !q[0].vao {
		t.Errorf("đoạn 0,5 phải vào, ra %+v", q[0])
	}
}

// Một đoạn không vừa thì bỏ đoạn đó và XÉT TIẾP đoạn sau, không dừng: đoạn nhỏ điểm thấp hơn vẫn vào (tính tay: 3 byte = 1 token).
func TestKhongVuaThiXetTiep(t *testing.T) {
	ra := chon([]doan{{"to", 0.9, strings.Repeat("x", 300)}, {"nho", 0.8, "xxx"}}, 10)
	if len(ra) != 2 || ra[0].vao || !ra[1].vao {
		t.Errorf("muốn \"to\" bị bỏ vì không vừa, \"nho\" vẫn vào; ra %+v", ra)
	}
}
