package main

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/evals"
)

func TestMcNemarExactDerivedNumberTay(t *testing.T) {
	for _, c := range []struct {
		b, c int
		p    float64
	}{
		{0, 0, 1},
		{1, 6, 2 * 8.0 / 128},
		{6, 1, 2 * 8.0 / 128},
		{0, 5, 2 * 1.0 / 32},
		{2, 10, 2 * 79.0 / 4096},
		{5, 5, 1},
		{3, 4, 1},
		{1, 9, 2 * 11.0 / 1024},
	} {
		if got := evals.McNemarExact(c.b, c.c); math.Abs(got-c.p) > 1e-12 {
			t.Errorf("McNemarExact(%d, %d) = %.12g, muốn %.12g", c.b, c.c, got, c.p)
		}
	}
}

func viet(t *testing.T, dir, ten, body string) string {
	t.Helper()
	p := filepath.Join(dir, ten)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMcNemarCompoundTwoFile(t *testing.T) {
	dir := t.TempDir()
	a := viet(t, dir, "a.jsonl", `{"Bo":"x","Ma":"1","Dat":true}
{"Bo":"x","Ma":"2","Dat":true}
{"Bo":"x","Ma":"3","Dat":false}
{"Bo":"y","Ma":"1","Dat":true}
{"Bo":"x","Ma":"4","Dat":true,"KhongCham":true}
{"Bo":"x","Ma":"1","Dat":false,"Lan":2}
`)
	b := viet(t, dir, "b.jsonl", `{"Bo":"y","Ma":"1","Dat":false}
{"Bo":"x","Ma":"3","Dat":true}
{"Bo":"x","Ma":"2","Dat":true}
{"Bo":"x","Ma":"1","Dat":false}
{"Bo":"x","Ma":"4","Dat":false}
`)
	var out bytes.Buffer
	if code := run([]string{a, b}, &out); code != 0 {
		t.Fatalf("mã thoát %d: %s", code, out.String())
	}
	for _, want := range []string{"4 cặp (bỏ 1 câu", "b = A đạt, B trượt: 2", "c = A trượt, B đạt: 1", "p McNemar chính xác hai phía = 1", "b: [x/1 y/1]", "c: [x/3]"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("thiếu %q:\n%s", want, out.String())
		}
	}
	khac := viet(t, dir, "c.jsonl", `{"Bo":"x","Ma":"1","Dat":true}`+"\n")
	out.Reset()
	if code := run([]string{a, khac}, &out); code != 2 || !strings.Contains(out.String(), "không cùng bộ câu") {
		t.Errorf("khác bộ câu: mã %d %s", code, out.String())
	}
	rong := viet(t, dir, "r.jsonl", `{"Bo":"x","Ma":"4","Dat":true,"KhongCham":true}`+"\n")
	out.Reset()
	if code := run([]string{rong, rong}, &out); code != 2 {
		t.Errorf("không cặp nào chấm được phải lỗi, mã %d %s", code, out.String())
	}
}
