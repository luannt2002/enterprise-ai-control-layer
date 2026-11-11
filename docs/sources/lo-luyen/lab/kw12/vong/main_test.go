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
	var buoc []string
	_, lyDo, _ := chay(giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"sai"}`}), "?", func(s string) { buoc = append(buoc, s) })
	// maxLoi = 2: lỗi thứ 3 liên tiếp thì ngắt, tức dừng đúng ở bước 3 (đếm tay), không chạy bước 4
	if lyDo != "DỪNG: lỗi lặp quá 2 lần" || len(buoc) != 3 {
		t.Errorf("model kẹt phải bị ngắt ở bước 3 vì lỗi lặp; ra %q sau %d bước", lyDo, len(buoc))
	}
}

func TestToolLaBiTuChoi(t *testing.T) {
	for _, ten := range []string{"xoa_so", "ghi_so", "", "DOC_SO"} { // danh sách cho phép chỉ có "doc_so", đúng chữ
		if _, err := chayTool(buoc{Tool: ten, May: "03", Tuan: "nay"}); err == nil {
			t.Errorf("tool %q không có trong danh sách mà vẫn chạy", ten)
		}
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

// Model gọi đúng tool mãi mà không báo xong: CODE phải dừng ở trần số bước, không chạy tiếp.
func TestPhanhSoBuoc(t *testing.T) {
	_, lyDo, vet := chay(giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"nay"}`}), "?", im)
	if lyDo != "DỪNG: hết 6 bước" || len(vet) != maxBuoc {
		t.Errorf("muốn dừng sau %d bước, ra %q với %d kết quả tool", maxBuoc, lyDo, len(vet))
	}
}

// Lỗi xen bước đúng: bộ đếm là lỗi LIÊN TIẾP, bước đúng đặt lại về 0, nên 4 lỗi rời nhau không ngắt vòng.
func TestBuocDungDatLaiDemLoi(t *testing.T) {
	sai, dung := `{"tool":"doc_so","may":"03","tuan":"sai"}`, `{"tool":"doc_so","may":"03","tuan":"nay"}`
	_, lyDo, _ := chay(giaKichBan([]string{sai, sai, dung, sai, sai, `{"tool":"ket_thuc","tra_loi":"1240"}`}), "?", im)
	if lyDo != "model báo xong" {
		t.Errorf("hai lỗi, một bước đúng, hai lỗi: chưa lần nào quá %d lỗi liên tiếp, mà lý do dừng là %q", maxLoi, lyDo)
	}
}

func TestSoDauPhayLaMoHo(t *testing.T) {
	if x, mo := soNgoaiVet("1,240 lít", []string{"1240"}); len(mo) != 1 || mo[0] != "1,240" || len(x) != 0 {
		t.Errorf("\"1,240\" phải vào nhóm mơ hồ nguyên khối; ra ngoài vết %v, mơ hồ %v", x, mo)
	}
}

// Vết chỉ gồm kết quả tool đã thật sự chạy: lời gọi hỏng (mang "140" trong tham số) không được vào vết,
// nên câu trả lời "tăng 140" vẫn bị báo số ngoài vết.
func TestVetChiGomKetQuaToolDaChay(t *testing.T) {
	traLoi, _, vet := chay(giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"140"}`, `{"tool":"ket_thuc","tra_loi":"tăng 140"}`}), "?", im)
	if x, _ := soNgoaiVet(traLoi, vet); len(vet) != 0 || len(x) != 1 || x[0] != "140" {
		t.Errorf("vết phải rỗng và 140 phải bị báo; vết %v, ngoài vết %v", vet, x)
	}
}

// Lời gọi HỢP LỆ mà model nhét thêm "140" vào một trường thừa: vết giữ đúng kết quả tool ("1240"), không giữ chữ model viết,
// nên "tăng 140" vẫn bị báo. Đáp án ghi tay theo sổ giả (03/nay = 1240).
func TestVetLaKetQuaToolKhongPhaiChuModel(t *testing.T) {
	traLoi, _, vet := chay(giaKichBan([]string{`{"tool":"doc_so","may":"03","tuan":"nay","ghi_chu":"140"}`, `{"tool":"ket_thuc","tra_loi":"tăng 140"}`}), "?", im)
	if x, _ := soNgoaiVet(traLoi, vet); len(vet) != 1 || vet[0] != "1240" || len(x) != 1 || x[0] != "140" {
		t.Errorf("vết phải là [1240] và 140 phải bị báo; vết %v, ngoài vết %v", vet, x)
	}
}
