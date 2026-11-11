package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Lớp gọi: thử lại đúng lỗi tạm, không thử lại lỗi của mình, và câu bị cắt không phải câu trả lời.
// Ca "cham" phụ thuộc đồng hồ nên có test riêng (TestNganSachCaLoiGoi) với ngưỡng rộng.
func TestLopGoiTheoKichBan(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	for _, c := range []struct {
		kb      string
		lan     int
		thanhCo bool
		moHo    bool
	}{
		{"ok", 1, true, false},
		{"429-roi-ok", 2, true, false},
		{"502-mai", 4, false, false},   // 1 lần gửi + 3 lần thử lại, đếm tay
		{"503-mai", 4, false, false},   // mọi 5xx là lỗi tạm, không riêng 502
		{"500-mai", 4, false, false},   // biên dưới: 500 cũng là 5xx
		{"504-mai", 4, false, false},   // mọi 5xx, không riêng các mã đã gặp
		{"499", 1, false, false},       // biên dưới của 5xx: 499 là lỗi của mình, không thử lại
		{"201", 1, false, false},       // chỉ 200 mới nhận, dù thân hợp lệ
		{"loc", 1, false, false},       // finish_reason content_filter: không nhận, không thử lại
		{"hong-json", 1, false, false}, // 200 mà JSON hỏng: không phải lỗi tạm, không thử lại
		{"429-khong", 2, true, false},  // Retry-After "0" hợp lệ (RFC 9110): chờ 0 giây rồi thử lại, không phải MƠ HỒ
		{"rong", 1, false, false},      // finish_reason stop mà nội dung rỗng: không phải câu trả lời
		{"khong-choice", 1, false, false},
		{"rong-khong-finish", 1, false, false}, // MƠ HỒ chỉ khi CÓ nội dung mà thiếu finish_reason
		{"200-ra-la", 1, true, false},          // Retry-After lạ trên phản hồi 200: không liên quan, vẫn nhận
		{"400", 1, false, false},
		{"bi-cat", 1, false, false},
		{"khong-finish", 1, false, true}, // ca mơ hồ: không nhận, không thử lại, báo MƠ HỒ
		{"429-la", 1, false, true},       // Retry-After đọc không được: không tự chọn thời gian chờ
		{"429-am", 1, false, true},       // Retry-After số âm: không hợp lệ, cũng là MƠ HỒ
		{"503-la", 1, false, true},       // Retry-After trên 5xx cũng được đọc: đọc không được thì MƠ HỒ như 429
	} {
		mu.Lock()
		dem = map[string]int{}
		mu.Unlock()
		_, lan, err := goi(srv.URL + "/v1/chat/completions?kb=" + c.kb)
		if lan != c.lan || (err == nil) != c.thanhCo || errors.Is(err, errMoHo) != c.moHo {
			t.Errorf("%s: muốn %d lần gửi, thành công=%v, mơ hồ=%v; ra %d lần, lỗi %v", c.kb, c.lan, c.thanhCo, c.moHo, lan, err)
		}
	}
}

// Nghe Retry-After: máy chủ bảo chờ 1 giây (hay tới một ngày giờ HTTP cách 1–2 giây) thì không được thử lại sau 200 ms; 503 kèm Retry-After cũng vậy.
func TestNgheRetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	for _, kb := range []string{"429-roi-ok", "429-ngay", "503-roi-ok"} {
		mu.Lock()
		dem = map[string]int{}
		mu.Unlock()
		t0 := time.Now()
		_, lan, err := goi(srv.URL + "/v1/chat/completions?kb=" + kb)
		if d := time.Since(t0); err != nil || lan != 2 || d < 900*time.Millisecond {
			t.Errorf("%s: muốn thành công ở lần gửi 2 sau ≥ 0,9 s, ra %d lần sau %v, lỗi %v", kb, lan, d, err)
		}
	}
}

// Tổng ngân sách: model treo thì cả lời gọi dừng ở khoảng 2,5 s, không chạy đủ 4 lần × 1 s cộng thời gian chờ.
func TestNganSachCaLoiGoi(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	t0 := time.Now()
	_, lan, err := goi(srv.URL + "/v1/chat/completions?kb=cham")
	if d := time.Since(t0); err == nil || !strings.Contains(err.Error(), "hết ngân sách") || d > 3*time.Second {
		t.Errorf("muốn lỗi \"hết ngân sách\" trước 3 s, ra lỗi %v sau %v", err, d)
	}
	if lan != 2 { // trần MỖI lần 1 s: lần 1 bị cắt ở 1 s, chờ 0,2 s, lần 2 bị cắt ở 2,2 s; không có trần mỗi lần thì chỉ gửi được 1 lần
		t.Errorf("muốn 2 lần gửi trong ngân sách, ra %d", lan)
	}
}

// Chờ theo cấp số nhân: 502 mãi thì chờ 0,2 + 0,4 + 0,8 = 1,4 s (tính tay) trước khi bỏ, không phải 3 × 0,2 = 0,6 s.
func TestChoCapSoNhan(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	t0 := time.Now()
	_, lan, _ := goi(srv.URL + "/v1/chat/completions?kb=502-mai")
	if d := time.Since(t0); lan != 4 || d < 1300*time.Millisecond {
		t.Errorf("muốn 4 lần gửi sau ≥ 1,3 s chờ, ra %d lần sau %v", lan, d)
	}
}

// Retry-After dài hơn ngân sách (5 s so với 2,5 s): không được thử lại sớm hơn lời máy chủ, nên chỉ có 1 lần gửi rồi hết ngân sách.
func TestRetryAfterVuotNganSach(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	mu.Lock()
	dem = map[string]int{}
	mu.Unlock()
	if _, lan, err := goi(srv.URL + "/v1/chat/completions?kb=429-lau"); lan != 1 || err == nil {
		t.Errorf("muốn 1 lần gửi rồi lỗi, ra %d lần, lỗi %v", lan, err)
	}
}
