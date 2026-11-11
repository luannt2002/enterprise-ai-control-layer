package main

import (
	"math"
	"strings"
	"testing"
)

func TestKhacKhongGianBiTuChoi(t *testing.T) {
	cu, moi := model{"model-cu", 1, 16}, model{"model-moi", 2, 16}
	if _, err := soSanh(cu.nhung("định mức dầu"), moi.nhung("định mức dầu")); err == nil {
		t.Error("so vector của hai model khác nhau mà không báo lỗi")
	}
	if _, err := soSanh(cu.nhung("định mức dầu"), cu.nhung("quy trình duyệt")); err != nil {
		t.Errorf("cùng model phải so được: %v", err)
	}
}

// Ca mơ hồ: hai vector cùng không ghi không gian thì "giống nhau" mà vẫn không được so.
func TestKhongGianRongLaMoHo(t *testing.T) {
	v := model{"m", 1, 4}.nhung("x").v
	for _, c := range [][2]vecto{{{"", v}, {"", v}}, {{"", v}, {"m/4", v}}, {{"m/4", v}, {"", v}}} {
		if _, err := soSanh(c[0], c[1]); err == nil || !strings.Contains(err.Error(), "MƠ HỒ") {
			t.Errorf("không gian rỗng (dù chỉ một bên) phải là MƠ HỒ, ra %v", err)
		}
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

// Hai không gian cùng số chiều, tên dài bằng nhau mà khác nhau vẫn là hai không gian: so theo TÊN, không theo độ dài.
func TestKhongGianCungDoDaiVanKhac(t *testing.T) {
	v := model{"m", 1, 4}.nhung("x").v
	if _, err := soSanh(vecto{"aa/4", v}, vecto{"bb/4", v}); err == nil || !strings.Contains(err.Error(), "khác không gian") {
		t.Errorf("\"aa/4\" và \"bb/4\" phải là khác không gian, ra %v", err)
	}
}

// Cùng tên không gian mà khác số chiều: không cùng không gian, phải từ chối.
func TestCungTenKhacSoChieu(t *testing.T) {
	if _, err := soSanh(vecto{"m", []float64{1, 2}}, vecto{"m", []float64{1, 2, 3}}); err == nil {
		t.Error("2 chiều so với 3 chiều mà không báo lỗi")
	}
}

// Vector câu dùng đủ số chiều: cùng model, cùng câu ra cosine 1; hai câu khác nhau thì không phải ±1.
func TestCosineDungDuChieu(t *testing.T) {
	m := model{"m", 1, 16}
	if c, err := soSanh(m.nhung("dầu"), m.nhung("dầu")); err != nil || math.Abs(c-1) > 1e-12 {
		t.Errorf("cùng câu phải ra 1, ra %v %v", c, err)
	}
	if c, _ := soSanh(m.nhung("dầu"), m.nhung("định mức")); math.Abs(c) > 0.9 {
		t.Errorf("hai câu khác nhau trên 16 chiều ngẫu nhiên mà cosine %v", c)
	}
}
