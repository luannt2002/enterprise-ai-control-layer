package main

import (
	"strings"
	"testing"
)

// Có khoá: mạng đứt sau COMMIT thì kết cục là UNKNOWN, đối soát bằng đọc lại, kho vẫn đúng 1 phiếu.
func TestCoKhoaMangDutVanMotPhieu(t *testing.T) {
	for _, dut := range []int{0, 1} {
		k := &kho{theoKh: map[string]string{}, matLan: dut}
		kq := coKhoa(k, "lenh-1")
		if len(k.phieu) != 1 || !strings.Contains(kq, "báo DONE P-1") {
			t.Errorf("mạng đứt %d lần: muốn 1 phiếu và DONE P-1, ra %d phiếu, %q", dut, len(k.phieu), kq)
		}
		if dut == 1 && !strings.HasPrefix(kq, "UNKNOWN") {
			t.Errorf("mất câu trả lời sau COMMIT phải là UNKNOWN trước khi đối soát, ra %q", kq)
		}
	}
}

// Ca âm: bên gọi ngây thơ gặp mạng đứt thì ghi trùng. Test giữ để thấy vì sao cần khoá.
func TestNganThoGhiTrung(t *testing.T) {
	k := &kho{theoKh: map[string]string{}, matLan: 1}
	nganTho(k)
	if len(k.phieu) != 2 {
		t.Errorf("ngây thơ + mạng đứt 1 lần: muốn 2 phiếu (ghi trùng), ra %d", len(k.phieu))
	}
}

// C7: ghi xong mà đọc lại theo khoá không thấy (ở đây khoá rỗng nên kho không ghi khoá) thì không được báo DONE.
func TestDocLaiKhongKhopLaUnknown(t *testing.T) {
	k := &kho{theoKh: map[string]string{}}
	if got := coKhoa(k, ""); got != "ghi xong nhưng đọc lại không khớp: UNKNOWN" {
		t.Errorf("đọc lại không thấy phiếu mà ra %q", got)
	}
}

// Gửi lại CÙNG khoá thì kho trả lại phiếu cũ, không ghi thêm (ràng buộc UNIQUE trong DB thật). Đáp án ghi tay.
func TestCungKhoaTraPhieuCu(t *testing.T) {
	k := &kho{theoKh: map[string]string{}}
	a, _ := k.tao("lenh-2", 380)
	b, _ := k.tao("lenh-2", 380)
	if a != "P-1" || b != "P-1" || len(k.phieu) != 1 {
		t.Errorf("cùng khoá phải ra một phiếu P-1; ra %q, %q, %d phiếu", a, b, len(k.phieu))
	}
}
