package hopdong

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const chungMau = `**Hợp đồng chung: tất định**
- **Cố định:** commit chứa khối Đoán.
- **Thay đổi:** một biến.
- **Cỡ mẫu:** tất định, n = 1.
- **Chi phí:** 0 lời gọi trả phí.
- **Dọn:** không xoá.

**Hợp đồng chung: subllm**
- **Cố định:** LO_MODEL.
- **Dọn:** không xoá.
`

func tep(kieu, them string) string {
	return "### 5.5 Thực hành\n#### Thí nghiệm 2 (" + kieu + "): x\n" +
		"- **Mục tiêu:** a\n- **Đoán trước:** b\n- **Cổng quyết định** (ghi trước): ≥ 1 ⇒ x; 0 ⇒ y.\n" +
		"- **Lưu:** đầu ra thô vào `lab/runs/kw03-tn2.txt`.\n- **Vế đỏ:** c\n" + them +
		"- **Làm:**\n  ```bash\n  go run ./kw03/x | tee runs/kw03-tn2.txt\n  ```\n### 5.6 X\n"
}

func kiem(t *testing.T, noiDung string) []string {
	t.Helper()
	tns := TachTep(noiDung)
	if len(tns) != 1 {
		t.Fatalf("tách được %d thí nghiệm", len(tns))
	}
	return Kiem(3, tns[0], DocChung(chungMau))
}

func TestGoDuNhoHopDongChung(t *testing.T) {
	if loi := kiem(t, tep("Go", "")); len(loi) != 0 {
		t.Fatalf("thí nghiệm Go đủ phần riêng phải qua: %v", loi)
	}
}

func TestSubllmPhaiTuGhiChiPhiCoMauThayDoi(t *testing.T) {
	loi := kiem(t, tep("subllm", ""))
	if len(loi) != 3 {
		t.Fatalf("subllm không được mượn Thay đổi/Cỡ mẫu/Chi phí từ hợp đồng chung: %v", loi)
	}
	du := "- **Thay đổi:** t\n- **Cỡ mẫu:** n = 5, SMOKE.\n- **Chi phí:** chạy **1** trước; trần **6** lời gọi; chưa duyệt thì chạy khô.\n"
	if loi := kiem(t, tep("subllm", du)); len(loi) != 0 {
		t.Fatalf("subllm ghi đủ phải qua: %v", loi)
	}
}

func TestCacCaAm(t *testing.T) {
	ca := map[string]string{
		"thiếu Vế đỏ":        strings.Replace(tep("Go", ""), "- **Vế đỏ:** c\n", "", 1),
		"Lưu lệch tên":       strings.Replace(tep("Go", ""), "lab/runs/kw03-tn2.txt", "lab/runs/kw03-tn5.txt", 1),
		"lệnh không ghi":     strings.Replace(tep("Go", ""), " | tee runs/kw03-tn2.txt", "", 1),
		"cổng một nhánh":     strings.Replace(tep("Go", ""), "; 0 ⇒ y", "", 1),
		"n nhỏ, không SMOKE": tep("subllm", "- **Thay đổi:** t\n- **Cỡ mẫu:** n = 5.\n- **Chi phí:** trần **6**, chạy khô.\n"),
		"không trần":         tep("subllm", "- **Thay đổi:** t\n- **Cỡ mẫu:** n = 5, SMOKE.\n- **Chi phí:** chạy khô.\n"),
	}
	for ten, noiDung := range ca {
		if loi := kiem(t, noiDung); len(loi) == 0 {
			t.Errorf("%s: phải bị báo", ten)
		}
	}
}

// Ca mơ hồ: kiểu lạ, và trường ghi hai lần — báo MƠ HỒ, không chọn đại.
func TestCaMoHo(t *testing.T) {
	if loi := kiem(t, tep("Python", "")); len(loi) != 1 || !strings.HasPrefix(loi[0], "MƠ HỒ") {
		t.Errorf("kiểu lạ phải là MƠ HỒ: %v", loi)
	}
	loi := kiem(t, tep("Go", "- **Vế đỏ:** d\n"))
	if len(loi) != 1 || !strings.HasPrefix(loi[0], "MƠ HỒ") {
		t.Errorf("trường ghi hai lần phải là MƠ HỒ: %v", loi)
	}
}

// Cổng thật: mọi thí nghiệm của 17 tệp, hợp đồng chung đọc từ README.md.
func TestCongHopDongLo(t *testing.T) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("cần cây git của EAIS: %v", err)
	}
	gocLo := filepath.Join(strings.TrimSpace(string(out)), "docs", "sources", "lo-luyen")
	readme, err := os.ReadFile(filepath.Join(gocLo, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	chung := DocChung(string(readme))
	if len(chung["tất định"]) != len(TruongChung) || len(chung["subllm"]) < 2 {
		t.Fatalf("README thiếu hợp đồng chung: %v", chung)
	}
	tep, _ := filepath.Glob(filepath.Join(gocLo, "keyword", "[0-9][0-9]-*.md"))
	so := 0
	for _, f := range tep {
		b, _ := os.ReadFile(f)
		nn, _ := strconv.Atoi(filepath.Base(f)[:2])
		if !regexp.MustCompile(`(?m)^### 5\.5[^\n]*\n(?:[^#][^\n]*\n|\n)*?[^\n]*Hợp đồng chung`).Match(b) {
			t.Errorf("%s: mục 5.5 phải trỏ tới Hợp đồng chung trước thí nghiệm đầu", filepath.Base(f))
		}
		for _, tn := range TachTep(string(b)) {
			so++
			for _, l := range Kiem(nn, tn, chung) {
				t.Errorf("%s:%d TN%d (%s): %s", filepath.Base(f), tn.Dong, tn.So, tn.Kieu, l)
			}
		}
	}
	if so < 60 { // rỗng không phải xanh
		t.Fatalf("chỉ tách được %d thí nghiệm", so)
	}
	t.Logf("đã kiểm %d thí nghiệm ở %d tệp", so, len(tep))
}
