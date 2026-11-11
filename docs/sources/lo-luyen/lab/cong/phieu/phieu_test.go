package phieu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const readmeMau = "#### 05 · Tool\n1. x\n2. **Pre-condition.** Bài L2.2 cần Postgres.\n3. **Acceptance criteria.**\n   - AC1: a;\n   - AC2: b.\n4. **DoD.** Đạt AC1–AC2 · L2.1, L2.2 ĐẠT.\n   - **Gồm:** chuỗi cổng, khoá chống trùng.\n\n#### 06 · Router\n"

const tepMau = "# x\n## 2. Pre-condition\nPostgres dùng một lần.\n## 3. Acceptance criteria\n| AC1 | x |\n| AC2 | y |\n## 4. Definition of Done\n- [ ] Đạt AC1–AC2. L2.1, L2.2 ĐẠT.\n## 5. Description\nchuỗi cổng và khoá chống trùng.\n"

func TestKhopPhieuThiQua(t *testing.T) {
	if loi := So(DocPhieu(readmeMau, "05"), DocTep(tepMau), tepMau); len(loi) != 0 {
		t.Fatalf("tệp khớp phiếu mà bị báo: %v", loi)
	}
}

func TestLechPhieuBiBao(t *testing.T) {
	for ten, tep := range map[string]string{
		"thêm AC":        strings.Replace(tepMau, "| AC2 | y |", "| AC2 | y |\n| AC3 | z |", 1),
		"thiếu bài lab":  strings.Replace(tepMau, "L2.1, L2.2 ĐẠT.", "L2.1 ĐẠT.", 1),
		"DoD khác dải":   strings.Replace(tepMau, "Đạt AC1–AC2.", "Đạt AC1.", 1),
		"thiếu Postgres": strings.Replace(tepMau, "Postgres dùng một lần.", "Đạt 04.", 1),
		"thiếu mục Gồm":  strings.Replace(tepMau, "khoá chống trùng", "khoá", 1),
	} {
		if loi := So(DocPhieu(readmeMau, "05"), DocTep(tep), tep); len(loi) == 0 {
			t.Errorf("%s: phải bị báo", ten)
		}
	}
}

func TestKhongCoPhieu(t *testing.T) {
	if loi := So(DocPhieu(readmeMau, "09"), DocTep(tepMau), tepMau); len(loi) != 1 {
		t.Errorf("phiếu không có phải bị báo, ra %v", loi)
	}
}

// Cổng thật: 17 tệp đối chiếu với 17 phiếu của README.
func TestCongPhieuLo(t *testing.T) {
	goc := filepath.Join("..", "..", "..")
	readme, err := os.ReadFile(filepath.Join(goc, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	tep, _ := filepath.Glob(filepath.Join(goc, "keyword", "[0-9][0-9]-*.md"))
	if len(tep) != 17 {
		t.Fatalf("muốn 17 tệp, có %d", len(tep))
	}
	so := 0
	for _, f := range tep {
		b, _ := os.ReadFile(f)
		nn := filepath.Base(f)[:2]
		p := DocPhieu(string(readme), nn)
		so += len(p.AC)
		for _, l := range So(p, DocTep(string(b)), string(b)) {
			t.Errorf("%s: %s", filepath.Base(f), l)
		}
	}
	if so < 80 { // rỗng không phải xanh
		t.Fatalf("chỉ đọc được %d AC từ 17 phiếu", so)
	}
}
