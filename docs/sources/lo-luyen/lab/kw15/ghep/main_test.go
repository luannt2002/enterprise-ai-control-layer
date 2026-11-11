package main

import (
	"strings"
	"testing"
)

func modelCam(t *testing.T) func(string) string {
	return func(string) string { t.Fatal("đường này không được gọi model"); return "" }
}

// Ca mơ hồ: không khớp luật nào, hay khớp cả hai ý định, thì hỏi lại; không gọi model.
func TestCauMoHoHoiLai(t *testing.T) {
	for _, cau := range []string{"Máy 03 hôm qua thì sao?", "Đội A đổ bao nhiêu, quy trình duyệt thế nào?"} {
		if r := hoi("tok-a", cau, "", modelCam(t)); r.duong != "HỎI LẠI" || r.goiModel != 0 {
			t.Errorf("%q: muốn HỎI LẠI, 0 model; ra %+v", cau, r)
		}
	}
}

func TestSoLieuKhongGoiModel(t *testing.T) {
	r := hoi("tok-a", "Máy 03 xuất bao nhiêu lít dầu?", "", modelCam(t))
	if r.duong != "SỐ LIỆU" || r.goiModel != 0 || !strings.Contains(r.traLoi, "3850") {
		t.Errorf("muốn SỐ LIỆU, 0 model, có 3850; ra %+v", r)
	}
}

func TestTenantTuTokenKhongTuThan(t *testing.T) {
	r := hoi("tok-b", "Máy 03 xuất bao nhiêu lít dầu?", "a", modelCam(t))
	if strings.Contains(r.traLoi, "3850") || !strings.Contains(r.traLoi, "120") {
		t.Errorf("tenant B đọc được số của tenant A qua thân yêu cầu: %q", r.traLoi)
	}
}

func TestQuyenKiemNgoaiModel(t *testing.T) {
	if r := hoi("tok-lai", "Máy 03 xuất bao nhiêu lít dầu?", "", modelCam(t)); r.duong != "TỪ CHỐI" {
		t.Errorf("lái xe không có metrics.read mà vẫn qua: %+v", r)
	}
}

func TestS9ChanSoBia(t *testing.T) {
	r := hoi("tok-a", "Quy trình đổ dầu máy phát thế nào?", "", modelBia)
	if r.goiModel != 1 || !strings.HasPrefix(r.traLoi, "S9 chặn") || strings.Contains(r.traLoi, "lít.") {
		t.Errorf("số bịa 4100 phải bị S9 chặn, ra %+v", r)
	}
}

func TestBietImKhongGoiModel(t *testing.T) {
	r := hoi("tok-a", "Quy trình bảo dưỡng cần cẩu thế nào?", "", modelCam(t))
	if r.goiModel != 0 || r.traLoi != "tài liệu không có nội dung này" {
		t.Errorf("không có đoạn đủ ý thì phải im, không gọi model; ra %+v", r)
	}
}

// Ca dương của S9: câu của model tốt (số có trong đoạn) phải được giao, không bị chặn oan.
func TestModelTotQuaS9(t *testing.T) {
	r := hoi("tok-a", "Quy trình đổ dầu máy phát thế nào?", "", modelTot)
	if r.goiModel != 1 || strings.HasPrefix(r.traLoi, "S9 chặn") || !strings.Contains(r.traLoi, "5 phút") {
		t.Errorf("câu đúng của model tốt phải qua S9, ra %+v", r)
	}
}

// Bộ đọc số của S9 là shortcut (chỉ chữ số liền): "4.100" tách thành 4 và 100, nên số không có trong đoạn vẫn bị chặn.
// Không đóng hẳn: đoạn có sẵn cả mảnh 4 lẫn 100 ("4 lần, mỗi lần 100 giây") thì "4.100" lọt (đọc số đủ ở lab/kw03/kiemso).
func TestS9SoCoDauNganBiChan(t *testing.T) {
	if n := soNgoaiBangChung("đổ 4.100 lít", "tắt máy trước 5 phút"); len(n) == 0 {
		t.Error("\"4.100\" không có trong đoạn mà S9 cho qua")
	}
}

// Tri thức chỉ tìm trong tài liệu của tenant hỏi: tenant B hỏi quy trình đổ dầu (chỉ A có) thì biết im, không gọi model.
func TestTriThucChiTaiLieuCuaTenant(t *testing.T) {
	r := hoi("tok-b", "Quy trình đổ dầu máy phát thế nào?", "a", modelCam(t))
	if r.duong != "TRI THỨC" || r.traLoi != "tài liệu không có nội dung này" || r.goiModel != 0 {
		t.Errorf("tenant B không được thấy tài liệu của A; ra %s %q, %d lời gọi model", r.duong, r.traLoi, r.goiModel)
	}
}

// S0: câu rỗng hay dài quá 500 ký tự bị từ chối trước mọi bước khác.
func TestS0TuChoiDauVao(t *testing.T) {
	for _, cau := range []string{"   ", strings.Repeat("dầu ", 126)} { // 504 ký tự
		if r := hoi("tok-a", cau, "", modelCam(t)); r.duong != "TỪ CHỐI" || len(r.vet) != 1 || r.vet[0] != "S0 từ chối đầu vào" {
			t.Errorf("%d ký tự: phải dừng ở S0, ra %s %v", len([]rune(cau)), r.duong, r.vet)
		}
	}
}

// S1: token không có trong phiên thì dừng ở S1, chưa xác thực, không bước nào sau đó chạy.
func TestS1TokenLa(t *testing.T) {
	r := hoi("tok-gia", "Máy 03 xuất bao nhiêu lít dầu?", "a", modelCam(t))
	if r.duong != "TỪ CHỐI" || r.traLoi != "chưa xác thực" || len(r.vet) != 1 || r.vet[0] != "S1 token lạ" {
		t.Errorf("token lạ phải dừng ở S1; ra %s %q %v", r.duong, r.traLoi, r.vet)
	}
}

// Biên S0: đúng 500 ký tự thì qua S0, 501 ký tự thì bị từ chối.
func TestS0Bien500(t *testing.T) {
	if r := hoi("tok-a", strings.Repeat("a", 500), "", modelCam(t)); len(r.vet) > 0 && r.vet[0] == "S0 từ chối đầu vào" {
		t.Error("câu đúng 500 ký tự phải qua S0")
	}
	if r := hoi("tok-a", strings.Repeat("a", 501), "", modelCam(t)); len(r.vet) != 1 || r.vet[0] != "S0 từ chối đầu vào" {
		t.Errorf("câu 501 ký tự phải dừng ở S0, ra %v", r.vet)
	}
}

// Nhánh tri thức đòi quyền documents.read: người chỉ có metrics.read hỏi quy trình thì bị chặn ở S5, model không được gọi.
func TestTriThucDoiQuyenTaiLieu(t *testing.T) {
	r := hoi("tok-kt", "Quy trình đổ dầu máy phát thế nào?", "", modelCam(t))
	if r.duong != "TỪ CHỐI" || r.traLoi != "kế toán không có quyền documents.read" || r.goiModel != 0 {
		t.Errorf("thiếu documents.read phải bị chặn ở S5; ra %s %q, %d lời gọi", r.duong, r.traLoi, r.goiModel)
	}
}

// S9 so NGUYÊN con số: "55" không có trong đoạn chỉ có "5" thì phải bị chặn.
func TestS9SoNguyenCon(t *testing.T) {
	if n := soNgoaiBangChung("mỗi lần đổ 55 lít", "tắt máy trước 5 phút"); len(n) != 1 || n[0] != "55" {
		t.Errorf("55 không có trong đoạn (chỉ có 5), phải bị chặn; ra %v", n)
	}
}
