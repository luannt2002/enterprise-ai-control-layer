package main

import "testing"

var kho = []muc{{"a", "định mức dầu năm 2025 là bao nhiêu", "400 lít"}}

func TestCoKhoaKhongTrungNham(t *testing.T) {
	if _, ok := tra(kho, "a", "định mức dầu năm 2026 là bao nhiêu", true); ok {
		t.Error("khác năm mà vẫn trúng cache")
	}
	if _, ok := tra(kho, "b", "định mức dầu năm 2025 là bao nhiêu", true); ok {
		t.Error("khác tenant mà vẫn trúng cache: rò dữ liệu")
	}
}

func TestCoKhoaVanTrungCauGiong(t *testing.T) {
	if _, ok := tra(kho, "a", "định mức dầu năm 2025 là bao nhiêu ạ", true); !ok {
		t.Error("cùng tenant, cùng số, chỉ thêm \"ạ\" mà không trúng: cache vô dụng")
	}
}
