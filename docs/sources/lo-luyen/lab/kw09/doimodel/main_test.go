package main

import "testing"

func TestKhacKhongGianBiTuChoi(t *testing.T) {
	cu, moi := model{"model-cu", 1, 16}, model{"model-moi", 2, 16}
	if _, err := soSanh(cu.nhung("định mức dầu"), moi.nhung("định mức dầu")); err == nil {
		t.Error("so vector của hai model khác nhau mà không báo lỗi")
	}
	if _, err := soSanh(cu.nhung("định mức dầu"), cu.nhung("quy trình duyệt")); err != nil {
		t.Errorf("cùng model phải so được: %v", err)
	}
}

func TestNhungTatDinh(t *testing.T) {
	m := model{"m", 7, 8}
	a, b := m.nhung("máy đào"), m.nhung("máy đào")
	for i := range a.v {
		if a.v[i] != b.v[i] {
			t.Fatal("cùng model, cùng câu mà vector khác nhau")
		}
	}
}
