package dotbien

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// labGia dựng một "lab" nhỏ: một luật (số âm thì sai) và một test giữ nó.
func labGia(t *testing.T) string {
	g := t.TempDir()
	os.WriteFile(filepath.Join(g, "go.mod"), []byte("module gia\n\ngo 1.22\n"), 0o644)
	os.MkdirAll(filepath.Join(g, "p"), 0o755)
	os.WriteFile(filepath.Join(g, "p", "p.go"), []byte("package p\n\nfunc Sai(n int) bool { return n < 0 }\n"), 0o644)
	os.WriteFile(filepath.Join(g, "p", "p_test.go"), []byte("package p\n\nimport \"testing\"\n\nfunc TestSai(t *testing.T) {\n\tif !Sai(-1) {\n\t\tt.Error(\"-1 phải sai\")\n\t}\n}\n\nfunc TestKhac(t *testing.T) {}\n"), 0o644)
	os.WriteFile(filepath.Join(g, ".env"), []byte("BI_MAT=1\n"), 0o600)
	return g
}

func TestChayPhanBietDungSai(t *testing.T) {
	g := labGia(t)
	for _, c := range []struct {
		ten string
		d   DotBien
		dat bool
	}{
		{"đỏ đúng test", DotBien{"a", "p", "p/p.go", "n < 0", "n > 0", "TestSai", "luật"}, true},
		{"sống sót", DotBien{"b", "p", "p/p.go", "n < 0", "n < 0 || false", "TestSai", "luật"}, false},
		{"đỏ vì không biên dịch", DotBien{"c", "p", "p/p.go", "n < 0", "n <", "TestSai", "luật"}, false},
		{"đỏ sai test", DotBien{"d", "p", "p/p.go", "n < 0", "n > 0", "TestKhac", "luật"}, false},
		{"chuỗi cũ không có", DotBien{"e", "p", "p/p.go", "n <= 0", "n > 0", "TestSai", "luật"}, false},
		{"đỏ vì panic", DotBien{"f", "p", "p/p.go", "return n < 0", "return []bool{}[n+5]", "TestSai", "luật"}, false}, // sập, không phải kiểm bắt
	} {
		if err := Chay(g, t.TempDir(), c.d); (err == nil) != c.dat {
			t.Errorf("%s: muốn đạt=%v, ra %v", c.ten, c.dat, err)
		}
	}
}

func TestKhongChepBiMat(t *testing.T) {
	g, tam := labGia(t), t.TempDir()
	_ = Chay(g, tam, DotBien{"a", "p", "p/p.go", "n < 0", "n > 0", "TestSai", "luật"})
	if _, err := os.Stat(filepath.Join(tam, ".env")); err == nil {
		t.Error(".env bị chép vào bản đột biến")
	}
}

// Cổng thật: mọi dòng của bảng đỏ đúng; mọi gói lab có test có ít nhất một đột biến; mọi `dotbien:<id>` mà tài liệu nhắc có trong bảng.
func TestCongDotBien(t *testing.T) {
	ds, err := Doc("dotbien.tsv")
	if err != nil {
		t.Fatal(err)
	}
	gocLab, _ := filepath.Abs(filepath.Join("..", ".."))
	coBang := map[string]bool{}
	for _, d := range ds {
		coBang[d.Goi] = true
		if err := Chay(gocLab, t.TempDir(), d); err != nil {
			t.Error(err)
		}
	}
	tests, _ := filepath.Glob(filepath.Join(gocLab, "kw*", "*", "*_test.go"))
	var thieu []string
	for _, f := range tests {
		goi, _ := filepath.Rel(gocLab, filepath.Dir(f))
		if !coBang[goi] && !strings.Contains(strings.Join(thieu, " "), goi) {
			thieu = append(thieu, goi)
		}
	}
	sort.Strings(thieu)
	for _, g := range thieu {
		t.Errorf("gói %s có test mà bảng chưa có đột biến nào", g)
	}
	id := map[string]bool{}
	for _, d := range ds {
		id[d.ID] = true
	}
	tl, _ := filepath.Glob(filepath.Join(gocLab, "..", "keyword", "[0-9][0-9]-*.md"))
	re := regexp.MustCompile("`dotbien:([a-z0-9-]+)`")
	nhac := 0
	for _, f := range tl {
		b, _ := os.ReadFile(f)
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			nhac++
			if !id[m[1]] {
				t.Errorf("%s nhắc dotbien:%s mà bảng không có", filepath.Base(f), m[1])
			}
		}
	}
	if len(ds) < 28 || nhac < 20 { // rỗng không phải xanh
		t.Fatalf("bảng %d đột biến, tài liệu nhắc %d lần", len(ds), nhac)
	}
	luat := map[string]bool{}
	for _, d := range ds {
		luat[d.Goi+"\t"+d.Luat] = true
	}
	t.Logf("đã chạy %d đột biến; bảng luật đóng có %d luật; tài liệu nhắc %d lần", len(ds), len(luat), nhac)
}

// Bảng luật đóng: dòng thiếu cột tên luật, hay tên luật rỗng, làm cả bảng không đọc được.
func TestDocDoiTenLuat(t *testing.T) {
	for ten, dong := range map[string]string{
		"thiếu cột luật": "a\tp\tp/p.go\tn < 0\tn > 0\tTestSai\n",
		"tên luật rỗng":  "a\tp\tp/p.go\tn < 0\tn > 0\tTestSai\t \n",
	} {
		f := filepath.Join(t.TempDir(), "b.tsv")
		os.WriteFile(f, []byte(dong), 0o644)
		if _, err := Doc(f); err == nil {
			t.Errorf("%s: phải lỗi", ten)
		}
	}
	f := filepath.Join(t.TempDir(), "b.tsv")
	os.WriteFile(f, []byte("a\tp\tp/p.go\tn < 0\tn > 0\tTestSai\tsố âm thì sai\n"), 0o644)
	if ds, err := Doc(f); err != nil || len(ds) != 1 || ds[0].Luat != "số âm thì sai" {
		t.Errorf("dòng đủ 7 cột phải đọc được, ra %v, %v", ds, err)
	}
}
