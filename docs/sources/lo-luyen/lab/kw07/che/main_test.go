package main

import (
	"strings"
	"testing"
)

// Ca dương: khoá không được còn lại sau khi che.
func TestCheKhoa(t *testing.T) {
	for in, bimat := range map[string]string{
		"api_key=gia-khong-that-0001":                    "gia-khong-that-0001",
		"Authorization: Bearer Ab12Cd34Ef56Gh78Ij90Kl12": "Ab12Cd34Ef56Gh78Ij90Kl12",
		"khoá Xy98Wv76Ut54Sr32Qp10On98 để test":          "Xy98Wv76Ut54Sr32Qp10On98",
		"PASSWORD: matkhau123":                           "matkhau123",
	} {
		if out := che(in); strings.Contains(out, bimat) {
			t.Errorf("che(%q) = %q: còn lộ %q", in, out, bimat)
		}
	}
}

// Ca mơ hồ: chuỗi dài không nhãn (khoá dán trần hay mã lô) không phân biệt được: che, gắn nhãn MƠ HỒ;
// chuỗi có nhãn thì che chắc, không gắn MƠ HỒ.
func TestChuoiKhongNhanLaMoHo(t *testing.T) {
	if out := che("mã lô PHIEU-2026-11-05-000123456 bị trùng"); out != "mã lô "+daCheMoHo+" bị trùng" {
		t.Errorf("chuỗi dài không nhãn phải thành %q: ra %q", daCheMoHo, out)
	}
	if out := che("Authorization: Bearer Ab12Cd34Ef56Gh78Ij90Kl12"); strings.Contains(out, daCheMoHo) {
		t.Errorf("khoá có nhãn Bearer là chắc, không phải mơ hồ: %q", out)
	}
}

// Ca âm: câu nghiệp vụ bình thường không bị che.
func TestKhongCheCauThuong(t *testing.T) {
	for _, s := range []string{"máy 03 đổ 380 lít, phiếu PD-22, quy định QT-01", "định mức 400 lít mỗi lần đổ",
		"tệp quy_trinh_do_dau_may_dao_cong_truong.md", "số seri 123456789012345678901234"} { // chuỗi dài chỉ chữ hay chỉ số: không giống khoá
		if out := che(s); out != s {
			t.Errorf("che(%q) = %q: che oan câu thường", s, out)
		}
	}
}

// Biên 24 ký tự: chuỗi liền 23 ký tự có cả chữ lẫn số thì chưa giống khoá (mã lô ngắn), 24 ký tự thì che kèm MƠ HỒ.
func TestBienHaiMuoiBonKyTu(t *testing.T) {
	ngan, dai := "Ab12Cd34Ef56Gh78Ij90Kl1", "Ab12Cd34Ef56Gh78Ij90Kl12"
	if out := che("mã " + ngan); out != "mã "+ngan {
		t.Errorf("chuỗi 23 ký tự không được che: %q", out)
	}
	if out := che("mã " + dai); out != "mã "+daCheMoHo {
		t.Errorf("chuỗi 24 ký tự phải thành %q: %q", daCheMoHo, out)
	}
}

// Mỗi nhãn khoá trong luật đều được che: api_key, token, password, secret, mat_khau (danh sách ghi tay).
func TestMoiNhanKhoaDeuChe(t *testing.T) {
	for _, in := range []string{"api_key=gia111aaa", "token=abc123xyz", "password: mk999zz", "secret=s3cr3tgia", "mat_khau=matkhau9"} {
		bimat := in[strings.IndexAny(in, ":=")+1:]
		if out := che(in); strings.Contains(out, strings.TrimSpace(bimat)) || !strings.Contains(out, daChe) {
			t.Errorf("che(%q) = %q: phải che kèm %q", in, out, daChe)
		}
	}
}

// So nguyên văn đầu ra (đáp án ghi tay): khoá phải bị thay TRỌN, không còn mảnh nào; chữ quanh khoá giữ nguyên.
// Phép "không còn nguyên chuỗi khoá" để lọt bản che một phần ("Bearer [ĐÃ CHE]Ef56…").
func TestCheDungNguyenVan(t *testing.T) {
	for in, muon := range map[string]string{
		"gọi model lỗi 401, api_key=gia-khong-that-0001 đã hết hạn": "gọi model lỗi 401, api_key=" + daChe + " đã hết hạn",
		"Authorization: Bearer Ab12Cd34Ef56Gh78Ij90Kl12":            "Authorization: Bearer " + daChe,
		"Authorization: Bearer eyJhbGciOi.eyJzdWIiOi.c2lnbmF0dXJl":  "Authorization: Bearer " + daChe, // dạng JWT: có dấu chấm, che trọn
		`{"api_key": "gia-khong-that-0001"}`:                        `{"api_key": "` + daChe + `"}`,   // messages in nguyên ra log là JSON
		`"password":"matkhau123"`:                                   `"password":"` + daChe + `"`,
		"Authorization: Basic dXNlcjpwYXNz":                         "Authorization: Basic " + daChe,
		"PASSWORD: matkhau123 rồi":                                  "PASSWORD: " + daChe + " rồi",
		"token = abc123xyz":                                         "token = " + daChe,
	} {
		if out := che(in); out != muon {
			t.Errorf("che(%q) = %q; muốn %q", in, out, muon)
		}
	}
}

// Chuỗi dài chỉ có chữ số 0 vẫn có "cả chữ lẫn số": vẫn che kèm nhãn MƠ HỒ.
func TestChuoiChiCoSoKhong(t *testing.T) {
	if out := che("mã abcdefghijk0lmnopqrstuvw"); !strings.Contains(out, daCheMoHo) {
		t.Errorf("chuỗi 25 ký tự có chữ và số 0 phải bị che MƠ HỒ, ra %q", out)
	}
}
