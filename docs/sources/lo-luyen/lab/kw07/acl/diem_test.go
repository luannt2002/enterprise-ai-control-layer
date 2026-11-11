package main

import (
	"math"
	"testing"
)

// Điểm = tổng IDF, IDF = ln(1 + N/(1+n)). Tính tay (Python độc lập với mã): QT-01 = 2·ln 2 + ln 1,75 + 2·ln 2,5 ≈ 3,7785
// khi chỉ đếm 3 đoạn được thấy; ≈ 3,6143 khi IDF đếm cả 5 đoạn (khớp TN2).
func TestDiemLaTongIDF(t *testing.T) {
	v := thayDuoc("doi-truong")
	if d := cham(hoi, v, v)["QT-01"]; math.Abs(d-3.7785) > 1e-3 {
		t.Errorf("IDF trên đoạn được thấy: muốn ≈ 3,7785, ra %.4f", d)
	}
	if d := cham(hoi, v, kho)["QT-01"]; math.Abs(d-3.6143) > 1e-3 {
		t.Errorf("IDF đếm cả đoạn mật: muốn ≈ 3,6143, ra %.4f", d)
	}
}

// top xếp theo điểm giảm dần, hoà điểm thì theo mã đoạn; mã đoạn cố ý ngược thứ tự điểm. Đáp án ghi tay.
func TestTopXepTheoDiem(t *testing.T) {
	got := top(map[string]float64{"a": 1, "b": 3, "c": 2, "d": 2}, 3)
	if len(got) != 3 || got[0] != "b" || got[1] != "c" || got[2] != "d" {
		t.Errorf("muốn [b c d], ra %v", got)
	}
}
