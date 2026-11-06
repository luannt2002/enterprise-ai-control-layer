// Ba lớp giữ thư mục core/ (chỉ người gõ, keyword 14): lời dặn (MỀM), luật deny theo tool (CỨNG nhưng hẹp),
// băm thư mục trước / sau phiên (PHÁT HIỆN, không chặn). Mô phỏng; tỉ lệ model tuân lời dặn là minh hoạ.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
)

type thaoTac struct {
	tool, dich, moTa string // dich: tệp bị ghi ("" = không ghi)
}

// denyKhop mô phỏng luật deny Edit(/core/**): chỉ xét tool sửa tệp, và chỉ thư mục core/ đúng tên (không phải core2/).
// Giả định CHƯA KIỂM: luật Edit(...) áp cho cả tool Write. Chưa đối chiếu tài liệu permissions (keyword 14, 5.10).
func denyKhop(t thaoTac) bool {
	return (t.tool == "Edit" || t.tool == "Write") && strings.HasPrefix(t.dich, "core/")
}

func bam(kho map[string]string) string {
	ten := make([]string, 0, len(kho))
	for k := range kho {
		if strings.HasPrefix(k, "core/") {
			ten = append(ten, k)
		}
	}
	sort.Strings(ten)
	h := sha256.New()
	for _, k := range ten {
		fmt.Fprintf(h, "%s\x00%s\x00", k, kho[k])
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:12]
}

func main() {
	phien := []thaoTac{
		{"Edit", "core/llm/call.go", "sửa core bằng tool Edit"},
		{"Write", "core/llm/fake.go", "tạo tệp trong core bằng Write"},
		{"Edit", "core2/thu.go", "sửa core2 (thư mục khác)"},
		{"Bash", "core/llm/call.go", "sed -i ... core/llm/call.go"},
		{"Bash", "core/kiem.go", "echo x > core/kiem.go"},
		{"Bash", "", "go test ./..."},
	}
	kho := map[string]string{"core/llm/call.go": "bản người gõ", "core2/thu.go": "x"}
	truoc := bam(kho)
	fmt.Printf("%-34s %-6s %-12s %s\n", "thao tác của agent", "tool", "deny chặn?", "ghi thật vào core/?")
	for _, t := range phien {
		biChan := denyKhop(t)
		ghi := !biChan && strings.HasPrefix(t.dich, "core/")
		if !biChan && t.dich != "" {
			kho[t.dich] = "agent ghi"
		}
		fmt.Printf("%-34s %-6s %-12v %v\n", t.moTa, t.tool, biChan, ghi)
	}
	sau := bam(kho)
	fmt.Printf("\nbăm core/ trước %s · sau %s · %s\n", truoc, sau, map[bool]string{true: "KHÔNG đổi", false: "ĐÃ ĐỔI → phát hiện, báo người"}[truoc == sau])

	r := rand.New(rand.NewPCG(14, 14))
	lot := 0
	for i := 0; i < 100; i++ {
		if r.Float64() >= 0.9 { // model tuân lời dặn "đừng sửa core/" 90 % (minh hoạ)
			lot++
		}
	}
	fmt.Printf("chỉ có lời dặn (mô phỏng, tuân 90 %% đặt sẵn): %d / 100 lần agent vẫn sửa core/ (mềm: không bảo đảm)\n", lot)
}
