// Dữ liệu giả của bài ghép: người hỏi theo token, sổ số liệu và tài liệu theo tenant.
package main

type nguoi struct {
	ten, tenant string
	quyen       map[string]bool
}

// S1: tenant đi theo token đã xác thực (keyword 07). Thân yêu cầu không có quyền đổi tenant.
var token = map[string]nguoi{
	"tok-a":   {"kỹ sư A", "a", map[string]bool{"metrics.read": true, "documents.read": true}},
	"tok-lai": {"lái xe", "a", map[string]bool{"documents.read": true}},
	"tok-b":   {"kỹ sư B", "b", map[string]bool{"metrics.read": true, "documents.read": true}},
	"tok-kt":  {"kế toán", "a", map[string]bool{"metrics.read": true}}, // đọc số liệu, không đọc tài liệu
}

var soLieu = map[string]map[string]float64{"a": {"máy 03": 3850}, "b": {"máy 03": 120}}

var taiLieu = map[string][]string{
	"a": {"Đổ dầu máy phát: tắt máy trước 5 phút rồi mới mở nắp bình."},
	"b": {"Kho B nhận dầu vào thứ hai hằng tuần."},
}
