package main

import (
	"strings"
	"testing"
)

func TestMoiCaThatDuNamY(t *testing.T) {
	for _, c := range soCa {
		if loi := kiem(c); len(loi) > 0 {
			t.Errorf("%s: %v", c.ten, loi)
		}
	}
	if len(soCa) < 10 {
		t.Fatalf("chỉ %d ca: sổ rỗng không phải xanh", len(soCa))
	}
}

func TestBatCaThieu(t *testing.T) {
	c := soCa[0]
	c.nguon, c.tang = "", "LÒ VI SÓNG"
	loi := strings.Join(kiem(c), "; ")
	if !strings.Contains(loi, "thiếu nguồn") || !strings.Contains(loi, "không thuộc P10") {
		t.Errorf("ca thiếu nguồn, tầng lạ phải bị bắt; ra %q", loi)
	}
}
