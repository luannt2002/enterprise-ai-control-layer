package main

import (
	"strings"
	"testing"
)

// Ngày một chữ số, năm hai hay bốn chữ số, tên máy một chữ số: đều che, không thành số liệu.
func TestCheNgayVaTenNgan(t *testing.T) {
	for _, cau := range []string{"Ngày 5/1/2026 và 06/11/26 máy 03 đổ 380 lít.", "Máy 3 đổ 380 lít."} {
		if vp := kiem("máy 03 đổ 380 lít", cau); len(vp) != 0 {
			t.Errorf("%q: ngày và tên máy không phải số liệu, ra %v", cau, vp)
		}
	}
}

// Mã một chữ số ("QT-2") vẫn là MÃ: không có trong bằng chứng thì báo là mã, không thành "số 2".
func TestMaMotChuSo(t *testing.T) {
	if vp := kiem("QT-1: máy 03 đổ 380 lít", "Theo QT-2 máy 03 đổ 380 lít."); len(vp) != 1 || !strings.Contains(vp[0], "QT-2") {
		t.Errorf("muốn đúng một báo về mã QT-2, ra %v", vp)
	}
}

// Nhóm nghìn đầu ba chữ số: "400.000.000" = 400000000, không mơ hồ.
func TestNhomNghinDauBaChuSo(t *testing.T) {
	if v, ok, mo := chuanSo("400.000.000"); !ok || mo || v != 4e8 {
		t.Errorf("muốn 400000000, không mơ hồ; ra %v %v %v", v, ok, mo)
	}
}

// "k" trước một chữ cái (kể cả có dấu: "kỳ", "kể") là chữ, không phải hậu tố nghìn; "4 K" đứng riêng vẫn là 4000 qua cả kiem.
func TestHauToKVaChuCoDau(t *testing.T) {
	for s, muon := range map[string]float64{"trong 3 kỳ": 3, "400 kể cả xe tải": 400, "400 Kể cả": 400, "đổ 4 K lít": 4000, "đổ 4k lít": 4000} {
		if got := tachSo(s); len(got) != 1 || got[0].v != muon {
			t.Errorf("tachSo(%q): muốn một số %v, ra %+v", s, muon, got)
		}
	}
	if vp := kiem("máy 03 đổ 4 lít", "Máy 03 đổ 4 K lít."); len(vp) != 1 {
		t.Errorf("\"4 K\" là 4000, không có trong bằng chứng chỉ có 4: phải báo, ra %v", vp)
	}
}

// "K" hoa trước chữ hoa ("40 KM") cũng là chữ; số lệch 10 lần so với bằng chứng (4000 so với 400) là số KHÔNG có trong bằng chứng.
func TestKMHoaVaLechMuoiLan(t *testing.T) {
	if got := tachSo("đường dài 40 KM"); len(got) != 1 || got[0].v != 40 {
		t.Errorf("\"40 KM\": muốn một số 40, ra %+v", got)
	}
	if vp := kiem(bangMau, "Máy đào đổ tối đa 4000 lít."); len(vp) != 1 || !strings.Contains(vp[0], "4000") {
		t.Errorf("4000 không có trong bằng chứng (chỉ có 400): phải báo đúng một lần, ra %v", vp)
	}
}
