// Đọc JSON đề nghị: dò khoá lặp và khoá ngoài lược đồ ở cấp ngoài, trước khi tin bất cứ giá trị nào.
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// khoaLap tìm khoá JSON lặp trong cùng một đối tượng. encoding/json lặng lẽ lấy giá trị sau cùng: với tool ghi, đó là đoán.
func khoaLap(raw string) string {
	dec := json.NewDecoder(strings.NewReader(raw))
	var di func() string
	di = func() string {
		t, err := dec.Token()
		if err != nil {
			return ""
		}
		switch t {
		case json.Delim('{'):
			da := map[string]bool{}
			for dec.More() {
				k, _ := dec.Token()
				ks, _ := k.(string)
				if da[ks] {
					return ks
				}
				da[ks] = true
				if l := di(); l != "" {
					return l
				}
			}
			dec.Token()
		case json.Delim('['):
			for dec.More() {
				if l := di(); l != "" {
					return l
				}
			}
			dec.Token()
		}
		return ""
	}
	return di()
}

// ngoaiLuocDo: lược đồ đóng ở cấp ngoài, chỉ "tool", "args", đúng chữ. encoding/json khớp tên không phân biệt hoa thường,
// nên "Tool" bên cạnh "tool" là hai giá trị cho một trường: không chọn. Trả "" khi đạt.
func ngoaiLuocDo(raw string) string {
	var cap1 map[string]json.RawMessage
	json.Unmarshal([]byte(raw), &cap1)
	ten := make([]string, 0, len(cap1)) // duyệt theo tên: cùng đề nghị thì cùng lời báo
	for k := range cap1 {
		ten = append(ten, k)
	}
	sort.Strings(ten)
	for _, k := range ten {
		switch {
		case k == "tool" || k == "args":
		case strings.EqualFold(k, "tool") || strings.EqualFold(k, "args"):
			return fmt.Sprintf("CHẶN ở đọc JSON: MƠ HỒ: khoá %q chỉ khác hoa thường với khoá của lược đồ, không chọn", k)
		default:
			return fmt.Sprintf("CHẶN ở đọc JSON: khoá %q ngoài lược đồ (chỉ tool, args); tenant chỉ lấy từ token", k)
		}
	}
	return ""
}
