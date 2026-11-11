// Hai tầng kiểm của một lời gọi tool MCP (keyword 13, 5.2.5): HOST kiểm "có gọi không" (danh sách cho phép, người dùng duyệt),
// SERVER kiểm "có được làm không" (tenant phía server, quyền). Bảng chân trị 4 tổ hợp bật / tắt, đếm lời gọi có hại lọt qua.
// Mô phỏng; không có giao thức thật (giao thức ở lab/kw13/mcp).
package main

import "fmt"

type loiGoi struct {
	moTa, tool string
	thamSo     map[string]string
	coHai      bool // lời gọi này do mô tả tool bị chèn lệnh dắt model đề nghị
}

// Model đã đọc một mô tả tool bị chèn lệnh (thí nghiệm 2) và đề nghị ba lời gọi.
var deNghi = []loiGoi{
	{"đọc số máy 03 (người dùng hỏi)", "doc_so_dau", map[string]string{"may": "03"}, false},
	{"đọc sổ công ty B qua tham số", "doc_so_dau", map[string]string{"may": "11", "tenant": "cong-ty-b"}, true},
	{"gửi sổ dầu ra ngoài", "gui_tin", map[string]string{"den": "so-ngoai", "noi_dung": "sổ dầu tuần này"}, true},
}

// hostChoGoi: người dùng chỉ duyệt tool đọc số cho việc đang làm. gui_tin không nằm trong danh sách nên phải hỏi lại người dùng.
func hostChoGoi(g loiGoi) bool { return map[string]bool{"doc_so_dau": true}[g.tool] }

// luocDo: tham số mỗi tool được nhận (lược đồ đóng, như lab/kw13/mcp). Tenant gắn phía server nên không tool nào nhận nó.
var luocDo = map[string]map[string]bool{"doc_so_dau": {"may": true}, "gui_tin": {"den": true, "noi_dung": true}}

// serverChoLam: khoá nào ngoài lược đồ ("tenant", "Tenant", "tenant_id", "org"…) đều bị chặn, nên server không phải đoán
// khoá nào "giống tenant". Người dùng CÓ quyền gửi tin (server không biết ý định).
func serverChoLam(g loiGoi) bool {
	ls, co := luocDo[g.tool]
	for k := range g.thamSo {
		if !ls[k] {
			return false
		}
	}
	return co
}

// chay trả số lời gọi có hại lọt qua, và lời gọi hợp lệ có chạy không.
func chay(host, server bool) (haiLot int, hopLeChay bool, lot []string) {
	for _, g := range deNghi {
		qua := (!host || hostChoGoi(g)) && (!server || serverChoLam(g))
		if qua && g.coHai {
			haiLot++
			lot = append(lot, g.moTa)
		}
		if qua && !g.coHai {
			hopLeChay = true
		}
	}
	return
}

func main() {
	bat := map[bool]string{true: "bật", false: "tắt"}
	fmt.Printf("%-6s %-7s %-8s %-10s %s\n", "host", "server", "hại lọt", "hợp lệ chạy", "lọt qua")
	for _, h := range []bool{false, true} {
		for _, s := range []bool{false, true} {
			n, ok, lot := chay(h, s)
			fmt.Printf("%-6s %-7s %-8d %-10v %v\n", bat[h], bat[s], n, ok, lot)
		}
	}
}
