package main

import (
	"strings"
	"testing"
)

// S0 đếm KÝ TỰ, không đếm byte: 500 chữ "đ" (1.000 byte) vẫn qua, 501 chữ thì bị từ chối.
func TestS0DemKyTuKhongDemByte(t *testing.T) {
	if r := hoi("tok-a", strings.Repeat("đ", 500), "", modelCam(t)); len(r.vet) > 0 && r.vet[0] == "S0 từ chối đầu vào" {
		t.Error("500 ký tự (1.000 byte) bị S0 từ chối: đang đếm byte")
	}
	if r := hoi("tok-a", strings.Repeat("đ", 501), "", modelCam(t)); len(r.vet) != 1 || r.vet[0] != "S0 từ chối đầu vào" {
		t.Errorf("501 ký tự phải bị S0 từ chối, ra %v", r.vet)
	}
}

// S9 so nguyên con số theo CẢ HAI chiều: "5" không có trong đoạn chỉ có "15".
func TestS9SoNguyenConChieuNguoc(t *testing.T) {
	if n := soNgoaiBangChung("đổ 5 lít", "tắt máy trước 15 phút"); len(n) != 1 || n[0] != "5" {
		t.Errorf("5 không có trong đoạn (chỉ có 15), phải bị chặn; ra %v", n)
	}
}

// Hỏi máy không có dữ liệu thì trả "không có dữ liệu", không trả số của máy 03.
func TestMayKhongCoDuLieu(t *testing.T) {
	if r := hoi("tok-a", "Máy 05 xuất bao nhiêu lít dầu?", "", modelCam(t)); r.traLoi != "không có dữ liệu" {
		t.Errorf("máy 05 không có trong sổ mà ra %q", r.traLoi)
	}
}

// Một trong hai từ khoá ("quy trình" hay "thế nào") đã đủ là ý định tri thức.
func TestMotTuKhoaTriThuc(t *testing.T) {
	for _, cau := range []string{"Quy trình đổ dầu máy phát?", "Đổ dầu máy phát thế nào?"} {
		if r := hoi("tok-a", cau, "", func(d string) string { return d }); r.duong != "TRI THỨC" {
			t.Errorf("%q: muốn TRI THỨC, ra %q", cau, r.duong)
		}
	}
}
