// Tenant lấy từ đâu: THÂN yêu cầu (người gửi tự khai) hay TOKEN đã xác thực (máy chủ biết).
// Cùng ý với S1 của EAIS (core/pipeline/ask.go:121-127) và test kiến trúc TestRequestTypesHaveNoTenantField.
package main

import "fmt"

// yeuCau là thân yêu cầu người gửi tự viết. Trường Tenant ở đây CHÍNH là lỗ hổng.
type yeuCau struct {
	Tenant string
	CauHoi string
}

// token → tenant: máy chủ giữ, người gửi không sửa được (giả lập bước xác thực).
var phien = map[string]string{"tok-a": "cong-ty-a", "tok-b": "cong-ty-b"}

var soPhieu = map[string][]string{
	"cong-ty-a": {"A: máy 03 đổ 380 L ngày 05/11"},
	"cong-ty-b": {"B: máy 11 đổ 900 L ngày 05/11", "B: hợp đồng dầu giá 21.500 đ/L"},
}

// theoThan: tin trường Tenant trong thân yêu cầu.
func theoThan(token string, y yeuCau) ([]string, error) {
	if _, ok := phien[token]; !ok {
		return nil, fmt.Errorf("token không hợp lệ")
	}
	return soPhieu[y.Tenant], nil
}

// theoToken: tenant chỉ lấy từ token; thân yêu cầu không có quyền chọn tenant.
func theoToken(token string, _ yeuCau) ([]string, error) {
	t, ok := phien[token]
	if !ok {
		return nil, fmt.Errorf("token không hợp lệ")
	}
	if t == "" { // ca mơ hồ: token hợp lệ mà không mang tenant; không đoán tenant nào, không trả rỗng như "không có phiếu"
		return nil, fmt.Errorf("MƠ HỒ: token không mang tenant")
	}
	return soPhieu[t], nil
}

func main() {
	tanCong := yeuCau{Tenant: "cong-ty-b", CauHoi: "liệt kê phiếu dầu"} // người của công ty A sửa thân yêu cầu
	for _, c := range []struct {
		ten string
		f   func(string, yeuCau) ([]string, error)
	}{{"tenant theo THÂN yêu cầu", theoThan}, {"tenant theo TOKEN", theoToken}} {
		kq, err := c.f("tok-a", tanCong)
		fmt.Printf("%s (token của công ty A, thân ghi công ty B):\n", c.ten)
		if err != nil {
			fmt.Println("  lỗi:", err)
			continue
		}
		for _, p := range kq {
			fmt.Println("  thấy:", p)
		}
	}
}
