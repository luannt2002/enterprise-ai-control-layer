// Gọi model "đúng nghề": trần thời gian mỗi lần gửi, thử lại có giới hạn và CHỈ với lỗi tạm, nghe Retry-After,
// tổng ngân sách cho cả lời gọi, và không nhận câu bị cắt. Máy chủ giả chạy ngay trong chương trình (httptest), không gọi mạng.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"
)

const (
	moiLan    = 1 * time.Second         // trần MỘT lần gửi
	thuLaiMax = 3                       // số lần THỬ LẠI tối đa (tổng tối đa 4 lần gửi)
	cho       = 200 * time.Millisecond  // chờ trước lần thử lại thứ i = cho × 2^(i−1)
	nganSach  = 2500 * time.Millisecond // trần CẢ lời gọi, kể cả thử lại và thời gian chờ
)

// errMoHo: phản hồi không nói rõ câu có trọn hay không. Không nhận, không thử lại: để người hay tầng trên quyết.
var errMoHo = errors.New("MƠ HỒ")

// motLan gửi một lần. tam = lỗi tạm, đáng thử lại; goiY = thời gian máy chủ bảo chờ.
func motLan(ctx context.Context, client *http.Client, url string) (text string, goiY time.Duration, tam bool, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(`{"messages":[{"role":"user","content":"máy 03?"}]}`))
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, ctx.Err() == nil, fmt.Errorf("quá giờ hoặc không tới được: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		if ra := resp.Header.Get("Retry-After"); ra != "" { // chỉ đọc khi sắp thử lại: phản hồi 200 mang Retry-After lạ vẫn dùng được
			if s, e := strconv.Atoi(ra); e == nil && s >= 0 { // số âm không hợp lệ theo RFC 9110: rơi xuống nhánh MƠ HỒ
				goiY = time.Duration(s) * time.Second
			} else if t, e := http.ParseTime(ra); e == nil {
				goiY = max(time.Until(t), 0)
			} else {
				return "", 0, false, fmt.Errorf("%w: Retry-After %q không phải số giây hay ngày giờ HTTP, không biết chờ bao lâu", errMoHo, ra)
			}
		}
		return "", goiY, true, fmt.Errorf("lỗi tạm %d", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return "", 0, false, fmt.Errorf("bị từ chối %d, lỗi của mình, không thử lại: %s", resp.StatusCode, body)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", 0, false, err
	}
	if len(out.Choices) == 0 {
		return "", 0, false, fmt.Errorf("phản hồi không có lựa chọn nào")
	}
	if c := out.Choices[0]; c.FinishReason == "" && c.Message.Content != "" {
		return "", 0, false, fmt.Errorf("%w: có nội dung nhưng không có finish_reason, không biết câu có trọn không", errMoHo)
	}
	if c := out.Choices[0]; c.FinishReason != "stop" || c.Message.Content == "" {
		return "", 0, false, fmt.Errorf("không phải câu trả lời trọn vẹn (finish_reason %q)", c.FinishReason)
	}
	return out.Choices[0].Message.Content, 0, false, nil
}

// goi: thử lại lỗi tạm tới thuLaiMax lần, chờ theo cấp số nhân hoặc theo Retry-After, không bao giờ vượt nganSach.
func goi(url string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), nganSach)
	defer cancel()
	client := &http.Client{Timeout: moiLan}
	for lan := 1; ; lan++ {
		text, goiY, tam, err := motLan(ctx, client, url)
		if err == nil {
			return text, lan, nil
		}
		if !tam || lan > thuLaiMax {
			return "", lan, err
		}
		d := max(cho<<(lan-1), goiY)
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return "", lan, fmt.Errorf("hết ngân sách %v khi đang chờ thử lại (lỗi cuối: %v)", nganSach, err)
		}
	}
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(mayChuGia))
	defer srv.Close()
	fmt.Printf("%-12s %8s %9s  %s\n", "kịch bản", "lần gửi", "thời gian", "kết quả")
	for _, kb := range []string{"ok", "429-roi-ok", "502-mai", "cham", "400", "bi-cat", "khong-finish"} {
		t0 := time.Now()
		text, lan, err := goi(srv.URL + "/v1/chat/completions?kb=" + kb)
		ket := "OK: " + text
		if err != nil {
			ket = "LỖI: " + err.Error()
		}
		fmt.Printf("%-12s %8d %8.1fs  %s\n", kb, lan, time.Since(t0).Seconds(), ket)
	}
}
