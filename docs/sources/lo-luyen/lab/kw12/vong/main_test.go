package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func im(string) {}

// Model kẹt (gọi sai mãi) thì CODE phải dừng vòng vì lỗi lặp, sớm hơn trần số bước.
func TestPhanhLoiLap(t *testing.T) {
	_, lyDo, _ := chay(giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"sai"}`}), "?", im)
	if !strings.HasPrefix(lyDo, "DỪNG: lỗi lặp") {
		t.Errorf("model kẹt phải bị ngắt vì lỗi lặp, lý do dừng là %q", lyDo)
	}
}

func TestToolLaBiTuChoi(t *testing.T) {
	if _, err := chayTool(buoc{Tool: "xoa_so", May: "03", Tuan: "nay"}); err == nil {
		t.Error("tool không có trong danh sách mà vẫn chạy")
	}
}

func TestSoNgoaiVet(t *testing.T) {
	vet := []string{"1240", "1100"}
	if x, _ := soNgoaiVet("máy 03: 1240 và 1100 lít", vet); len(x) != 0 {
		t.Errorf("số đều có trong vết mà bị báo: %v", x)
	}
	if x, _ := soNgoaiVet("tăng 140 lít", vet); len(x) != 1 {
		t.Errorf("140 do model tự trừ, không có trong vết, phải bị báo: %v", x)
	}
	if x, _ := soNgoaiVet("khoảng 100 lít", vet); len(x) != 1 {
		t.Errorf("100 không có trong vết (chỉ là chuỗi con của 1100), phải bị báo: %v", x)
	}
	// số có dấu ngăn: MƠ HỒ, không bị cắt thành "1" và "240", không tự chọn nghĩa
	if x, mo := soNgoaiVet("máy 03 tuần này 1.240 lít", vet); len(mo) != 1 || mo[0] != "1.240" || len(x) != 0 {
		t.Errorf("\"1.240\" phải vào nhóm mơ hồ nguyên khối; ra ngoài vết %v, mơ hồ %v", x, mo)
	}
}

// Đường gọi subllm thật, chạy trên máy chủ giả: gửi đúng provider / model / messages, đọc đúng choices[0].message.content.
func TestGoiSubllmMayChuGia(t *testing.T) {
	var nhan map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&nhan)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"tool\":\"ket_thuc\",\"tra_loi\":\"1240\"}"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()
	t.Setenv("LO_SUBLLM_URL", srv.URL)
	t.Setenv("LO_PROVIDER", "p")
	t.Setenv("LO_MODEL", "m")
	traLoi, lyDo, _ := chay(goiSubllm, "?", im)
	if traLoi != "1240" || lyDo != "model báo xong" {
		t.Errorf("ra %q, %q", traLoi, lyDo)
	}
	if nhan["provider"] != "p" || nhan["model"] != "m" || nhan["messages"] == nil {
		t.Errorf("thân gửi sai: %v", nhan)
	}
}

// Nội dung trông hợp lệ nhưng finish_reason khác stop (bị lọc / bị cắt): không dùng như câu trọn vẹn; tính là lỗi, phanh lỗi lặp dừng vòng.
func TestGoiSubllmCauBiCat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"tool\":\"ket_thuc\",\"tra_loi\":\"1240\"}"},"finish_reason":"content_filter"}]}`))
	}))
	defer srv.Close()
	t.Setenv("LO_SUBLLM_URL", srv.URL)
	if traLoi, lyDo, _ := chay(goiSubllm, "?", im); traLoi != "" || !strings.HasPrefix(lyDo, "DỪNG: lỗi lặp") {
		t.Errorf("câu bị cắt phải bị coi là lỗi; ra %q, %q", traLoi, lyDo)
	}
}
