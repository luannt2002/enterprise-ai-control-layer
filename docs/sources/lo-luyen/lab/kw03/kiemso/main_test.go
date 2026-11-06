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

func TestKiemBaoMoHo(t *testing.T) {
	if vp := kiem(bangMau, "Máy 05 đổ 4,000 lít."); len(vp) != 1 || !strings.Contains(vp[0], "mơ hồ") {
		t.Errorf("\"4,000\" phải bị báo mơ hồ, không được tự đọc thành 4 hay 4000: %v", vp)
	}
}
