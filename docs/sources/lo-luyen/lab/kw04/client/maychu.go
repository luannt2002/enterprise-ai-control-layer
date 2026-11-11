// Máy chủ giả đóng vai cổng model, chạy ngay trong chương trình (httptest): mỗi kịch bản ?kb=… là một kiểu hỏng.
package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

var (
	mu  sync.Mutex
	dem = map[string]int{} // máy chủ đếm số yêu cầu nhận được theo kịch bản
)

// mayChuGia đóng vai cổng model, hành xử theo kịch bản ?kb=…
func mayChuGia(w http.ResponseWriter, r *http.Request) {
	kb := r.URL.Query().Get("kb")
	mu.Lock()
	dem[kb]++
	n := dem[kb]
	mu.Unlock()
	tra := func(finish string) {
		fmt.Fprintf(w, `{"choices":[{"message":{"content":"Máy 03 đổ 380 lít."},"finish_reason":%q}],"usage":{"prompt_tokens":40,"completion_tokens":9}}`, finish)
	}
	switch kb {
	case "ok":
		tra("stop")
	case "429-roi-ok", "503-roi-ok", "429-khong": // lần đầu hết hạn mức (hay quá tải), bảo chờ 1 giây (hay 0 giây); lần sau được
		if n == 1 {
			w.Header().Set("Retry-After", map[bool]string{true: "0", false: "1"}[kb == "429-khong"])
			w.WriteHeader(map[string]int{"429-roi-ok": http.StatusTooManyRequests, "429-khong": http.StatusTooManyRequests, "503-roi-ok": http.StatusServiceUnavailable}[kb])
			return
		}
		tra("stop")
	case "429-ngay", "429-la", "429-am", "503-la": // Retry-After viết dạng ngày giờ HTTP (RFC 9110 cho phép), không đọc được, hay số âm
		if n == 1 {
			ra := "sớm thôi"
			if kb == "429-am" {
				ra = "-5"
			}
			if kb == "429-ngay" {
				ra = time.Now().Add(2 * time.Second).UTC().Format(http.TimeFormat)
			}
			w.Header().Set("Retry-After", ra)
			if kb == "503-la" {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		tra("stop")
	case "200-ra-la": // câu trả lời trọn vẹn, kèm Retry-After lạ: không có gì phải chờ
		w.Header().Set("Retry-After", "sớm thôi")
		tra("stop")
	case "rong": // finish_reason stop mà nội dung rỗng
		fmt.Fprint(w, `{"choices":[{"message":{"content":""},"finish_reason":"stop"}]}`)
	case "rong-khong-finish": // không nội dung, không finish_reason: không phải câu trả lời, nhưng cũng không có gì để mơ hồ
		fmt.Fprint(w, `{"choices":[{"message":{"content":""},"finish_reason":""}]}`)
	case "499", "201": // 499 không phải 5xx: lỗi của mình; 201 thân hợp lệ mà không phải 200: không nhận
		if kb == "201" {
			w.WriteHeader(http.StatusCreated)
			tra("stop")
			return
		}
		w.WriteHeader(499)
	case "429-lau": // bảo chờ 5 giây, dài hơn cả ngân sách 2,5 s: bên gọi phải bỏ, không được thử lại sớm hơn
		if n == 1 {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		tra("stop")
	case "loc": // bị lọc nội dung: có chữ mà không phải câu trọn vẹn
		tra("content_filter")
	case "hong-json": // 200 mà thân hỏng: lỗi đọc, không phải lỗi tạm
		fmt.Fprint(w, `{"choices":[`)
	case "khong-choice":
		fmt.Fprint(w, `{"choices":[]}`)
	case "503-mai":
		w.WriteHeader(http.StatusServiceUnavailable)
	case "500-mai", "504-mai": // 500 là biên dưới của 5xx; 504 nằm ngoài 500–503 mà vẫn là lỗi tạm
		w.WriteHeader(map[string]int{"500-mai": http.StatusInternalServerError, "504-mai": http.StatusGatewayTimeout}[kb])
	case "502-mai":
		w.WriteHeader(http.StatusBadGateway)
	case "cham": // model treo 3 giây
		select {
		case <-time.After(3 * time.Second):
			tra("stop")
		case <-r.Context().Done():
		}
	case "400":
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"thiếu messages"}`)
	case "bi-cat":
		tra("length")
	case "khong-finish": // có nội dung nhưng không ghi finish_reason
		tra("")
	}
}
