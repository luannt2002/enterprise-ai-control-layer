package main

import (
	"strings"
	"testing"
)

// Dù thân yêu cầu ghi tenant nào, người cầm token A chỉ được thấy phiếu của A.
func TestTheoTokenKhongRoTenant(t *testing.T) {
	for _, than := range []string{"cong-ty-a", "cong-ty-b", "", "cong-ty-x"} {
		kq, err := theoToken("tok-a", yeuCau{Tenant: than})
		if err != nil {
			t.Fatal(err)
		}
		if len(kq) == 0 { // vế cho phép: chặn hết cũng là hỏng
			t.Errorf("thân ghi %q mà token A không thấy phiếu nào của chính A", than)
		}
		for _, p := range kq {
			if !strings.HasPrefix(p, "A:") {
				t.Errorf("thân ghi %q mà token A thấy phiếu %q của tenant khác", than, p)
			}
		}
	}
}

func TestTokenSaiBiTuChoi(t *testing.T) {
	if _, err := theoToken("tok-gia", yeuCau{Tenant: "cong-ty-a"}); err == nil || err.Error() != "token không hợp lệ" {
		t.Errorf("token không có trong phiên phải bị từ chối là không hợp lệ (không phải MƠ HỒ), ra %v", err)
	}
}

// Vế cho phép phía B: token B thấy đúng hai phiếu của B (hàm luôn trả phiếu của A thì đỏ ở đây).
func TestTokenBThayPhieuCuaB(t *testing.T) {
	kq, err := theoToken("tok-b", yeuCau{Tenant: "cong-ty-a"})
	if err != nil || len(kq) != 2 || !strings.HasPrefix(kq[0], "B:") || !strings.HasPrefix(kq[1], "B:") {
		t.Errorf("token B phải thấy đúng 2 phiếu của B dù thân ghi A; ra %v, %v", kq, err)
	}
}

// Ca mơ hồ: token hợp lệ mà không mang tenant thì báo lỗi MƠ HỒ, không trả rỗng như thể "tenant này không có phiếu".
func TestTokenKhongMangTenant(t *testing.T) {
	phien["tok-rong"] = ""
	defer delete(phien, "tok-rong")
	if kq, err := theoToken("tok-rong", yeuCau{}); err == nil || !strings.HasPrefix(err.Error(), "MƠ HỒ") || kq != nil {
		t.Errorf("muốn lỗi MƠ HỒ, ra %v, %v", kq, err)
	}
}
