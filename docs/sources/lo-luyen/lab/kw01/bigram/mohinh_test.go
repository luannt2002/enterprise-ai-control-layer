package main

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

// train đếm cặp (từ, từ kế); đáp án đếm tay.
func TestTrainDemCap(t *testing.T) {
	m := train("a b a b a c")
	if m["a"]["b"] != 2 || m["a"]["c"] != 1 || m["b"]["a"] != 2 {
		t.Errorf("muốn a→b 2, a→c 1, b→a 2; ra %v", m)
	}
}

// t = 0: lấy từ đếm nhiều nhất; hoà thì từ đứng trước theo thứ tự chữ.
func TestGreedyLayDemNhieuNhat(t *testing.T) {
	if w := next(map[string]map[string]float64{"x": {"p": 1, "q": 3, "r": 2}}, "x", 0, nil); w != "q" {
		t.Errorf("muốn q (đếm 3), ra %q", w)
	}
	if w := next(map[string]map[string]float64{"x": {"p": 1, "q": 1}}, "x", 0, nil); w != "p" {
		t.Errorf("hoà thì lấy p, ra %q", w)
	}
}

// t > 0: bốc với xác suất ∝ đếm^(1/t). Đếm 1, 2, 1: t = 1 ra 1/4, 1/2, 1/4; t = 0,5 ra 1/6, 4/6, 1/6 (tính tay).
func TestBocTheoTiLe(t *testing.T) {
	m := map[string]map[string]float64{"x": {"p": 1, "q": 2, "r": 1}}
	for _, c := range []struct{ t, p, q, r float64 }{{1, 0.25, 0.5, 0.25}, {0.5, 1.0 / 6, 4.0 / 6, 1.0 / 6}} {
		r, dem := rand.New(rand.NewPCG(7, 7)), map[string]float64{}
		for i := 0; i < 6000; i++ {
			dem[next(m, "x", c.t, r)]++
		}
		for w, muon := range map[string]float64{"p": c.p, "q": c.q, "r": c.r} {
			if math.Abs(dem[w]/6000-muon) > 0.03 {
				t.Errorf("t=%v: tỉ lệ %s muốn ≈ %.3f, ra %.3f", c.t, w, muon, dem[w]/6000)
			}
		}
	}
}

// Sinh dừng sau đúng 3 câu, hoặc ở 40 từ khi không gặp dấu chấm.
func TestSinhDungSauBaCauHoac40Tu(t *testing.T) {
	if s := generate(map[string]map[string]float64{"a": {".": 1}, ".": {"a": 1}}, "a", 0, 1); s != "a . a . a ." {
		t.Errorf("muốn \"a . a . a .\", ra %q", s)
	}
	if n := len(strings.Fields(generate(map[string]map[string]float64{"a": {"a": 1}}, "a", 0, 1))); n != 40 {
		t.Errorf("không có dấu chấm thì dừng ở 40 từ, ra %d", n)
	}
}

// Chữ số 9 cũng là chữ số: "và 09" là máy thứ hai, "419" là một lượng.
func TestChuSoChin(t *testing.T) {
	if got := sai("máy 03 và 09 đổ 380 lít ."); len(got) != 1 || !strings.HasPrefix(got[0], "MƠ HỒ") {
		t.Errorf("\"và 09\" phải là máy thứ hai (MƠ HỒ), ra %v", got)
	}
	if got := sai("máy 05 đổ 419 lít ."); len(got) != 1 || got[0] != "máy 05 đổ 419 (kho ghi 410)" {
		t.Errorf("419 là một lượng sai, ra %v", got)
	}
}

// Số khác số kho ghi là khẳng định sai, kể cả khi số kho là phần đầu của nó ("4000" so với "400": lệch 10 lần, đúng lớp lỗi "4k → 4").
func TestSoKhacDoDai(t *testing.T) {
	if got := sai("máy 03 đổ 4000 lít ."); len(got) != 1 || got[0] != "máy 03 đổ 4000 (kho ghi 400)" {
		t.Errorf("muốn [máy 03 đổ 4000 (kho ghi 400)], ra %v", got)
	}
}
