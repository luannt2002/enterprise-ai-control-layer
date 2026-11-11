package trichdan

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTachCoTenVaChiSo(t *testing.T) {
	ds := Tach("x.md", 1, "S0 `core/pipeline/ask.go:117` rồi S1 `:121-127`, và `qit/04:22`")
	if len(ds) != 3 || ds[1].Tep != "core/pipeline/ask.go" || !ds[1].ChiCoSo || ds[1].Tu != 121 || ds[1].Den != 127 || ds[2].Tep != "qit/04" {
		t.Fatalf("tách sai: %+v", ds)
	}
}

// Ca mơ hồ: `:N` đứng một mình trên dòng thì không đoán tệp, báo rõ.
func TestChiSoKhongTepLaMoHo(t *testing.T) {
	ds := QuetTep("x.md", "đoạn trước có `a.go:1`\n\ndòng `:46` không có tên tệp")
	k := &Kho{}
	if len(ds) != 2 || !ds[1].KhongRoTep || k.Kiem(ds[1]) == nil {
		t.Fatalf("`:N` không rõ tệp phải bị báo; ra %+v", ds)
	}
}

func khoTam(t *testing.T) *Kho {
	goc := t.TempDir()
	os.MkdirAll(filepath.Join(goc, "lab"), 0o755)
	os.WriteFile(filepath.Join(goc, "lab", "x.go"), []byte("func a() {\n\n}\nfunc b() {}\n"), 0o644)
	return &Kho{GocLo: goc, dsEAIS: map[string]bool{}, theoTen: map[string][]string{}, dem: map[string][]string{}}
}

func TestDongCoNoiDungThiQuaDongRongThiDo(t *testing.T) {
	k := khoTam(t)
	if err := k.Kiem(TrichDan{Tep: "lab/x.go", Tu: 1, Den: 1}); err != nil {
		t.Errorf("dòng có nội dung phải qua: %v", err)
	}
	for _, n := range []int{2, 3} { // dòng rỗng, dòng chỉ có "}"
		if err := k.Kiem(TrichDan{Tep: "lab/x.go", Tu: n, Den: n}); err == nil {
			t.Errorf("dòng %d (rỗng / chỉ dấu đóng) phải bị báo", n)
		}
	}
	if err := k.Kiem(TrichDan{Tep: "lab/x.go", Tu: 4, Den: 9}); err == nil {
		t.Error("dải dòng vượt cuối tệp phải bị báo")
	}
}

func TestSoSuThat(t *testing.T) {
	k := khoTam(t)
	if err := k.KiemSo(MucSo{ID: "a", Tep: "lab/x.go", Dong: 4, Doan: "func b()"}); err != nil {
		t.Errorf("đoạn đúng phải qua: %v", err)
	}
	if err := k.KiemSo(MucSo{ID: "b", Tep: "lab/x.go", Dong: 1, Doan: "func b()"}); err == nil {
		t.Error("lệch một dòng phải bị bắt")
	}
}

// Cổng thật: quét mọi trích dẫn của lò và cả sổ sự thật.
func TestCongTrichDanLo(t *testing.T) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("cần cây git của EAIS: %v", err)
	}
	gocEAIS := strings.TrimSpace(string(out))
	gocLo := filepath.Join(gocEAIS, "docs", "sources", "lo-luyen")
	home, _ := os.UserHomeDir()
	k, err := MoKho(gocEAIS, gocLo, filepath.Join(gocEAIS, "..", "learning-with"), home)
	if err != nil {
		t.Fatal(err)
	}
	tep, _ := filepath.Glob(filepath.Join(gocLo, "keyword", "[0-9][0-9]-*.md"))
	tep = append(tep, filepath.Join(gocLo, "README.md"))
	so := 0
	for _, f := range tep {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		ten, _ := filepath.Rel(gocLo, f)
		for _, td := range QuetTep(ten, string(b)) {
			so++
			if err := k.Kiem(td); err != nil {
				t.Errorf("%s:%d: %v", ten, td.DongNguon, err)
			} else if err := k.KiemNhan(td); err != nil {
				t.Errorf("%s:%d: NHÃN: %v", ten, td.DongNguon, err)
			}
		}
	}
	if so < 300 { // rỗng không phải xanh
		t.Fatalf("chỉ tách được %d trích dẫn", so)
	}
	ms, err := DocSo("so.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) < 20 {
		t.Fatalf("sổ sự thật chỉ có %d mục", len(ms))
	}
	for _, m := range ms {
		if err := k.KiemSo(m); err != nil {
			t.Error(err)
		}
	}
	t.Logf("đã kiểm %d trích dẫn, %d mục sổ", so, len(ms))
}

// `:N` ở dòng dưới của bảng KHÔNG kế thừa tệp của dòng trên: phải ghi tên tệp (kế thừa từng gán nhầm tệp mà vẫn xanh).
func TestChiSoKhongKeThuaQuaDong(t *testing.T) {
	ds := QuetTep("x.md", "| C0 | `execution/commands/pipeline.go:421` |\n| C1 | `:488` |")
	if len(ds) != 2 || !ds[1].KhongRoTep {
		t.Fatalf("`:488` ở dòng dưới phải là mơ hồ: %+v", ds)
	}
}

// Trích dẫn có ghim commit kiểu `subllm/README.md @3e467b4:361` vẫn tách được.
func TestTachCoGhimCommit(t *testing.T) {
	ds := Tach("x.md", 1, "README `subllm/README.md @3e467b4:361-363`")
	if len(ds) != 1 || ds[0].Tep != "subllm/README.md" || ds[0].Tu != 361 || ds[0].Den != 363 {
		t.Fatalf("tách sai: %+v", ds)
	}
}

// Mục 5.11 (nhật ký sửa) không bị quét: nó cố ý ghi số dòng sai cũ.
func TestBoQuaNhatKySua(t *testing.T) {
	ds := QuetTep("x.md", "### 5.10 X\n`a.go:1`\n### 5.11 Nhật ký sửa\n| `ten_hang_test.go:107` → `:105` |\n")
	if len(ds) != 1 || ds[0].Tep != "a.go" {
		t.Fatalf("phải chỉ còn trích dẫn ngoài 5.11: %+v", ds)
	}
}

// Nhãn: lấy nhãn gần nhất trước trích dẫn; dòng nguồn không có 🎙 / 💬 là ghi chú người ghi.
func TestKiemNhan(t *testing.T) {
	goc := t.TempDir()
	os.MkdirAll(filepath.Join(goc, "lauren-tan", "docs"), 0o755)
	os.WriteFile(filepath.Join(goc, "lauren-tan", "docs", "07-x.md"), []byte("x"), 0o644)
	k := &Kho{GocLW: goc, dsEAIS: map[string]bool{}, theoTen: map[string][]string{}, dem: map[string][]string{}}
	k.dem["lw:lauren-tan/docs/07-x.md"] = []string{"1. 💬 **Kể đủ.**", "- người ghi rút ra: diễn giải lại", "- 🎙 \"câu nói\"", "> 💡 Lauren nói về đường cong (🎙); chia 4 nấc là cách người ghi sắp xếp."}
	k.dem["lw:LUONG-MINDSET.md"] = []string{"|---|---|", "| Hỏi | Kể đủ 1 → 2 → 3 | 💬 anh đi trước |"} // tệp ở gốc learning-with, tiền tố lw/
	for _, c := range []struct {
		dong string
		loi  bool
	}{
		{"💬 TD (`lt/07:1`)", false},
		{"💬 TD (`lt/07:2`)", true},        // dòng người ghi mà gắn lời TD
		{"💡 người ghi (`lt/07:2`)", true}, // 💡 là người viết lò; ghi chú người ghi phải 📝
		{"📝 người ghi (`lt/07:2`)", false},
		{"🎙 \"câu nói\" (`lt/07:3`)", false},
		{"🎙 (`lt/07:2`)", true},
		{"💡 suy từ lời nói (`lt/07:3`)", false},
		{"không nhãn (`lt/07:2`)", false},
		{"🎙 đường cong tin cậy (`lt/07:4`)", true}, // dòng mở đầu bằng 💡 mà nhắc 🎙: vẫn là ghi chú người ghi
		{"💡 nấc (`lt/07:4`)", true},
		{"📝 nấc (`lt/07:4`)", false},
		{"`lt/07:3` 🎙 \"câu nói\" · `lt/07:2`", false}, // nhãn đứng sau, chỉ áp cho vế của nó
		{"`lt/07:2` 🎙 \"x\"", true},
		{"💬 TD (`lw/LUONG-MINDSET.md:2`)", false},
		{"💬 TD (`lw/LUONG-MINDSET.md:1`)", true}, // tiền tố lw/ cũng qua cổng nhãn
	} {
		var loi error
		for _, td := range Tach("x.md", 1, c.dong) {
			if e := k.KiemNhan(td); e != nil {
				loi = e
			}
		}
		if (loi != nil) != c.loi {
			t.Errorf("%q: muốn lỗi=%v, ra %v", c.dong, c.loi, loi)
		}
	}
}
