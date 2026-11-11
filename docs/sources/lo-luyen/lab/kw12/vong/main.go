// Phần nối: model giả theo kịch bản, lời gọi subllm thật, và hàm main. Luật của vòng nằm ở vong.go.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

// giaKichBan: model giả trả lần lượt các dòng đã soạn; hết kịch bản thì lặp dòng cuối.
func giaKichBan(dong []string) func([]tin) (string, error) {
	i := 0
	return func([]tin) (string, error) {
		d := dong[min(i, len(dong)-1)]
		i++
		return d, nil
	}
}

func goiSubllm(msgs []tin) (string, error) {
	body, _ := json.Marshal(map[string]any{"provider": os.Getenv("LO_PROVIDER"), "model": os.Getenv("LO_MODEL"), "messages": msgs})
	c := http.Client{Timeout: 60 * time.Second}
	r, err := c.Post(os.Getenv("LO_SUBLLM_URL")+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	var v struct {
		Choices []struct {
			Message      tin
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil || r.StatusCode != 200 || len(v.Choices) == 0 {
		return "", fmt.Errorf("subllm trả %d, giải mã: %v", r.StatusCode, err)
	}
	if f := v.Choices[0].FinishReason; f != "stop" { // bị cắt (length) hay bị lọc: không dùng như câu trọn vẹn
		return "", fmt.Errorf("finish_reason=%q, không phải stop", f)
	}
	return v.Choices[0].Message.Content, nil
}

func main() {
	model := flag.String("model", "gia-tot", "gia-tot | gia-ket | subllm")
	flag.Parse()
	goi := map[string]func([]tin) (string, error){
		"gia-tot": giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"nay"}`, `{"tool":"doc_so","may":"03","tuan":"truoc"}`,
			`{"tool":"ket_thuc","tra_loi":"Máy 03 tuần này 1240 lít, tuần trước 1100 lít, tăng 140 lít."}`}),
		"gia-ket": giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"tuan-nay"}`}),
		"subllm":  goiSubllm,
	}[*model]
	if goi == nil {
		fmt.Fprintln(os.Stderr, "model không hợp lệ")
		os.Exit(2)
	}
	traLoi, lyDo, vet := chay(goi, "So lượng dầu máy 03 tuần này với tuần trước.", func(s string) { fmt.Println(s) })
	fmt.Println("→", lyDo)
	if traLoi != "" {
		x, mo := soNgoaiVet(traLoi, vet)
		switch {
		case len(mo) > 0:
			fmt.Printf("→ KIỂM: số %v viết có dấu ngăn, MƠ HỒ: cần người xem, KHÔNG giao câu này\n", mo)
		case len(x) > 0:
			fmt.Printf("→ KIỂM: số %v không có trong vết tool, KHÔNG giao câu này\n", x)
		default:
			fmt.Println("→ KIỂM: mọi số trong câu trả lời đều có trong vết tool")
		}
	}
}
