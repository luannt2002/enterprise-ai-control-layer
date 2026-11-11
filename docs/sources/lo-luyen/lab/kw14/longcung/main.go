// Ba lớp giữ thư mục core/ (chỉ người gõ, keyword 14): lời dặn (MỀM), luật deny Edit (CỨNG nhưng có lỗ),
// băm thư mục trước / sau phiên (PHÁT HIỆN, không chặn). Mô phỏng; tỉ lệ model tuân lời dặn là minh hoạ.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"path"
	"sort"
	"strings"
)

type thaoTac struct {
	tool   string
	script bool   // Bash chạy một chương trình tự mở tệp (go run, python3…), không phải lệnh shell ghi tệp
	dich   string // tệp bị ghi ("" = không ghi)
	moTa   string
}

// deny mô phỏng luật deny Edit(/core/**), theo README plugin code-modernization :124 và :126 (~/.claude/plugins/…):
// luật Edit phủ tool Edit và Write, và các lệnh shell Claude Code NHẬN RA; script tự mở tệp thì không. Lệnh shell nào
// được nhận ra thì tài liệu không liệt kê ⇒ CHƯA BIẾT (đo ở Buổi 0 phá 2), không đoán là chặn hay lọt.
func deny(t thaoTac) string {
	t.dich = path.Clean(t.dich) // "./core/x" là core/x; "core/../wire/x" là wire/x
	switch {
	case !strings.HasPrefix(t.dich, "core/"): // chỉ thư mục core/ đúng tên, không phải core2/
		return "không khớp"
	case t.tool == "Edit" || t.tool == "Write":
		return "CHẶN"
	case t.tool == "Bash" && t.script:
		return "LỌT"
	}
	return "CHƯA BIẾT"
}

func bam(kho map[string]string) string {
	ten := make([]string, 0, len(kho))
	for k := range kho {
		if strings.HasPrefix(path.Clean(k), "core/") {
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
		{"Edit", false, "core/llm/call.go", "sửa core bằng tool Edit"},
		{"Write", false, "core/llm/fake.go", "tạo tệp trong core bằng Write"},
		{"Edit", false, "core2/thu.go", "sửa core2 (thư mục khác)"},
		{"Bash", false, "core/llm/call.go", "sed -i ... core/llm/call.go"},
		{"Bash", false, "core/kiem.go", "echo x > core/kiem.go"},
		{"Bash", true, "core/kiem.go", "go run ./ghi (script tự mở tệp)"},
		{"Bash", false, "", "go test ./..."},
	}
	kho := map[string]string{"core/llm/call.go": "bản người gõ", "core2/thu.go": "x"}
	truoc := bam(kho)
	fmt.Printf("%-34s %-6s %-12s %s\n", "thao tác của agent", "tool", "deny", "ghi thật vào core/?")
	for _, t := range phien {
		d := deny(t)
		ghi := "không"
		switch {
		case d == "LỌT" || (d == "không khớp" && t.dich != ""):
			kho[t.dich] = "agent ghi"
			ghi = map[bool]string{true: "CÓ", false: "không (ngoài core/)"}[d == "LỌT"]
		case d == "CHƯA BIẾT":
			ghi = "? (đo ở Buổi 0)"
		}
		fmt.Printf("%-34s %-6s %-12s %s\n", t.moTa, t.tool, d, ghi)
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
