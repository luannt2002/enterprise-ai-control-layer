package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestKhongTenHangTrongMaLo(t *testing.T) {
	goc, err := gocRepo()
	if err != nil {
		t.Fatalf("cần cây git của EAIS: %v", err)
	}
	cam, n, gap, err := quet(goc)
	if err != nil {
		t.Fatal(err)
	}
	if cam < 10 || n < 50 { // rỗng không phải xanh
		t.Fatalf("chỉ có %d băm, quét %d tệp", cam, n)
	}
	for f, k := range gap {
		switch phanLoai(f, k, choPhep) {
		case "CẤM":
			t.Errorf("%s: %d từ trùng danh sách tên hãng — tên hãng, model, endpoint chỉ ở .env", f, k)
		case "CẦN NGƯỜI XEM":
			t.Logf("%s: %d từ trùng, tệp đang được tạm giữ (%s): cần người xem", f, k, choPhep[f])
		}
	}
	for f := range choPhep {
		if phanLoai(f, gap[f], choPhep) == "THỪA" {
			t.Errorf("%s được tạm giữ mà không còn tên hãng: gỡ mục giữ", f)
		}
	}
}

// Ca âm cho cách tách từ, với một tên giả (băm tính lúc chạy): bắt được khi dính trong định danh CamelCase và cạnh số.
func TestTachTuBatTenDinh(t *testing.T) {
	h := sha256.Sum256([]byte("hangxyz"))
	cam := hex.EncodeToString(h[:])
	for _, s := range []string{"// hangxyz", "type HangxyzClient struct{}", "model := \"hangxyz3\"", "var hangXYZ = 1", "const HANGXYZ3 = 1", "var myHANGXYZ = 1"} { // "hangXYZ": chỉ cả từ viết thường mới bắt; hai ca cuối: mảnh viết hoa toàn bộ
		bat := false
		for w := range tu(s) {
			g := sha256.Sum256([]byte(w))
			bat = bat || hex.EncodeToString(g[:]) == cam
		}
		if !bat {
			t.Errorf("không bắt được tên giả trong %q", s)
		}
	}
}

// Ba kết cục và ca mơ hồ: tệp được tạm giữ mà có tên hãng thì "cần người xem", không tự kết luận.
func TestPhanLoaiTenHang(t *testing.T) {
	giu := map[string]string{"lab/x.go": "đang đổi sang .env"}
	for _, c := range []struct {
		rel  string
		so   int
		muon string
	}{
		{"lab/y.go", 2, "CẤM"},
		{"lab/x.go", 2, "CẦN NGƯỜI XEM"},
		{"lab/x.go", 0, "THỪA"},
		{"lab/y.go", 0, ""},
	} {
		if got := phanLoai(c.rel, c.so, giu); got != c.muon {
			t.Errorf("phanLoai(%s, %d) = %q; muốn %q", c.rel, c.so, got, c.muon)
		}
	}
}

// Phạm vi quét: mọi tệp mã .go .sh .py .yaml .yml .json, không riêng .go; tài liệu .md không thuộc phạm vi này.
func TestDuoiTepDuocQuet(t *testing.T) {
	for _, f := range []string{"a.go", "b.sh", "c.py", "d.yaml", "e.yml", "f.json"} {
		if !duoiMa.MatchString(f) {
			t.Errorf("%s phải được quét", f)
		}
	}
	if duoiMa.MatchString("g.md") {
		t.Error("g.md không phải tệp mã")
	}
}

// Quét MỌI thư mục con của lò, kể cả thư mục sâu: dựng một gốc repo giả với danh sách băm của tên giả "hangxyz".
func TestQuetMoiThuMuc(t *testing.T) {
	goc := t.TempDir()
	h := sha256.Sum256([]byte("hangxyz"))
	ghi := func(rel, noiDung string) {
		p := filepath.Join(goc, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(noiDung), 0o644)
	}
	ghi("ten_hang_test.go", "var tenHangSHA256 = []string{\""+hex.EncodeToString(h[:])+"\"}\nvar tenHangChoPhep = 1\n")
	ghi(filepath.Join(thuMucLo, "a", "sach.go"), "package a")
	ghi(filepath.Join(thuMucLo, "kw11", "sau", "x.go"), "// hangxyz")
	ghi(filepath.Join(thuMucLo, "ghi-chu.md"), "hangxyz") // không phải tệp mã: không quét
	_, n, gap, err := quet(goc)
	if err != nil || n != 2 || gap[filepath.Join(thuMucLo, "kw11", "sau", "x.go")] != 1 {
		t.Errorf("muốn quét 2 tệp mã và bắt kw11/sau/x.go, ra n=%d gap=%v err=%v", n, gap, err)
	}
}
