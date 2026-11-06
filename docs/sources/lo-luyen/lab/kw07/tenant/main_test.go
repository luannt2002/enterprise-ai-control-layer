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
	if _, err := theoToken("tok-gia", yeuCau{Tenant: "cong-ty-a"}); err == nil {
		t.Error("token không có trong phiên phải bị từ chối")
	}
}
