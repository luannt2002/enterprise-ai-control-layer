package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Lớp gọi: thử lại đúng lỗi tạm, không thử lại lỗi của mình, và câu bị cắt không phải câu trả lời.
// Ca "cham" (phụ thuộc đồng hồ) không đưa vào test, kẻo chập chờn; nó có trong đầu ra của main.
func TestLopGoiTheoKichBan(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	for _, c := range []struct {
		kb      string
		lan     int
		thanhCo bool
	}{
		{"ok", 1, true},
		{"429-roi-ok", 2, true},
		{"502-mai", thuLaiMax + 1, false},
		{"400", 1, false},
		{"bi-cat", 1, false},
	} {
		mu.Lock()
		dem = map[string]int{}
		mu.Unlock()
		_, lan, err := goi(srv.URL + "/v1/chat/completions?kb=" + c.kb)
		if lan != c.lan || (err == nil) != c.thanhCo {
			t.Errorf("%s: muốn %d lần gửi, thành công=%v; ra %d lần, lỗi %v", c.kb, c.lan, c.thanhCo, lan, err)
		}
	}
}
