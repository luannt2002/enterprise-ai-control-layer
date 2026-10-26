package normalization

import (
	"slices"
	"strings"
	"testing"
)

// AsksOf đọc điều câu hỏi đòi mà đoạn trả lời phải mang: kỳ của một tần suất ("một năm" sau đơn vị đếm, "mỗi tháng", "/tuần") và số kèm đơn
// vị thời gian ("bao nhiêu ngày", "mấy giờ"). "nghỉ phép năm" (năm là tính từ), "nghỉ một tuần" (thời lượng), "Năm 2025" (mốc) không đòi gì; "bao lâu" chỉ
// xếp đoạn có số kèm đơn vị thời gian lên trước (HowLong).
func TestAsksOf(t *testing.T) {
	for _, c := range []struct {
		hoi      string
		periods  []string
		duration bool
		howLong  bool
	}{
		{"Theo quy định, nghỉ phép năm được bao nhiêu ngày một năm?", []string{"năm"}, true, false},
		{"Mỗi tháng được nghỉ mấy ngày?", []string{"tháng"}, true, false},
		{"Hằng năm phải đổi mật khẩu mấy lần?", []string{"năm"}, false, false},
		{"Định mức là bao nhiêu ngày/năm?", []string{"năm"}, true, false},
		{"theo quy dinh nghi phep nam duoc bao nhieu ngay mot nam", []string{"năm"}, true, false},
		{"Mật khẩu tài khoản quản trị phải đổi sau bao nhiêu ngày?", nil, true, false},
		{"Sự cố phải báo trong mấy tiếng?", nil, true, false},
		{"Quy trình xin nghỉ phép năm phải gửi đơn trước bao lâu?", nil, false, true},
		{"quy trinh xin nghi phep nam gui don truoc bao lau", nil, false, true},
		{"Nghỉ một tuần thì xin phép ai?", nil, false, false},
		{"Năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?", nil, false, true},
		{"Theo quy trình mua sắm, cần mấy báo giá?", nil, false, false},
	} {
		got := AsksOf(c.hoi)
		if !slices.Equal(got.Periods, c.periods) || got.Duration != c.duration || got.HowLong != c.howLong {
			t.Errorf("%q: được %+v, muốn kỳ %v, thời lượng %v, bao lâu %v", c.hoi, got, c.periods, c.duration, c.howLong)
		}
	}
}

// Missing: đoạn mang kỳ khi có tần suất cùng kỳ, "trong (một) năm", hay một con số đứng TRƯỚC từ chỉ kỳ trong cùng mệnh đề ("12 ngày nghỉ phép
// năm"); "nghỉ phép năm … 5 ngày làm việc" (năm đứng trước số) không mang. Số kèm đơn vị thời gian: chữ số hay số bằng chữ ngay trước đơn vị, "24h".
func TestAsksMissing(t *testing.T) {
	nam := Asks{Periods: []string{"năm"}, Duration: true}
	for _, c := range []struct {
		asks  Asks
		doan  string
		thieu []string
	}{
		{nam, "1. Nhân viên gửi đơn nghỉ phép năm cho trưởng nhóm trước ít nhất 5 ngày làm việc, qua cổng nhân sự nội bộ.", []string{"kỳ năm"}},
		{nam, "Mỗi nhân viên được 12 ngày nghỉ phép năm.", nil},
		{nam, "Nhân viên được nghỉ 12 ngày mỗi năm.", nil},
		{nam, "Định mức 12 ngày/năm.", nil},
		{nam, "Trong một năm, nhân viên được nghỉ mười hai ngày.", nil},
		{nam, "Trưởng nhóm duyệt đơn nghỉ phép năm.", []string{"kỳ năm", "số kèm đơn vị thời gian"}},
		// soát độc lập 26/10: cách viết nhãn / bảng hay gặp — từ chỉ kỳ ĐỨNG TRƯỚC số, số không do "trước / sau / trong vòng" dẫn
		{nam, "Nghỉ phép năm: 12 ngày làm việc.", nil},
		{nam, "| Phép năm | 12 ngày |", nil},
		{nam, "Phép năm: mười hai ngày.", nil},
		{nam, "Nghỉ phép năm phải báo sau 3 ngày làm việc.", []string{"kỳ năm"}},
		{Asks{Duration: true}, "Mật khẩu quản trị đổi mỗi quý một lần.", nil}, // tần suất là câu trả lời của "sau bao nhiêu ngày"
		{Asks{Duration: true}, "Lập biên bản trong vòng 24h.", nil},
		{Asks{Duration: true}, "Báo trong vòng hai ngày làm việc.", nil},
		{Asks{Duration: true}, "Báo trưởng nhóm trong buổi sáng của ngày nghỉ.", []string{"số kèm đơn vị thời gian"}},
		{Asks{}, "bất kỳ", nil},
		{Asks{HowLong: true}, "Báo trưởng nhóm trong buổi sáng của ngày nghỉ.", nil},
	} {
		if got := c.asks.Missing(c.doan); !slices.Equal(got, c.thieu) {
			t.Errorf("%+v trên %q: thiếu %q, muốn %q", c.asks, c.doan, got, c.thieu)
		}
	}
}

// SplitQuestions tách câu hỏi nhiều ý khi các vế nối bằng "và" / "," / "?" và MỖI vế sau phần ngữ cảnh đầu câu có chữ hỏi; ngữ cảnh đầu câu ghép vào
// từng ý. Không tách: một ý, vế sau không có chữ hỏi, vế hỏi quá ngắn (chủ ngữ bị lược: "ai duyệt?"), quá 3 ý, "và" nối hai danh từ.
func TestSplitQuestions(t *testing.T) {
	for _, c := range []struct {
		hoi string
		y   []string
	}{
		{"Theo quy trình mua sắm, cần mấy báo giá và khoản trên 50 triệu ai duyệt?",
			[]string{"Theo quy trình mua sắm, cần mấy báo giá", "Theo quy trình mua sắm, khoản trên 50 triệu ai duyệt?"}},
		{"Theo quy định, nghỉ phép phải báo trước bao lâu và mật khẩu quản trị đổi sau bao nhiêu ngày?",
			[]string{"Theo quy định, nghỉ phép phải báo trước bao lâu", "Theo quy định, mật khẩu quản trị đổi sau bao nhiêu ngày?"}},
		{"Nghỉ phép phải báo trước bao lâu? Mật khẩu quản trị đổi sau bao nhiêu ngày?",
			[]string{"Nghỉ phép phải báo trước bao lâu?", "Mật khẩu quản trị đổi sau bao nhiêu ngày?"}},
		{"Có cần lấy báo giá không, và khoản trên 50 triệu ai duyệt?", []string{"Có cần lấy báo giá không", "khoản trên 50 triệu ai duyệt?"}},
		{"Theo quy trình mua sắm, khoản mua trên 50 triệu đồng do ai phê duyệt?", nil},
		{"Quy trình nghỉ ốm và nghỉ phép khác nhau thế nào?", nil},
		{"Nghỉ phép phải báo trước bao lâu và ai duyệt?", nil},
		{"Nghỉ phép báo trước bao lâu, theo quy định mới", nil},
		{"Năm 2025, quy trình nghỉ phép phải gửi đơn trước bao lâu?", nil},
		{"Ai duyệt đơn nghỉ phép, ai duyệt mua sắm, ai duyệt làm thêm, ai cấp lại mật khẩu?", nil},
		{"may xuc va may ui xuat bao nhieu dau", nil},
		{"Mua 3,5 triệu đồng cần mấy báo giá và ai là người duyệt khoản đó?",
			[]string{"Mua 3,5 triệu đồng cần mấy báo giá", "ai là người duyệt khoản đó?"}},
	} {
		if got := SplitQuestions(c.hoi); !slices.Equal(got, c.y) {
			t.Errorf("%q: tách %q, muốn %q", c.hoi, got, c.y)
		}
	}
}

// Độ phủ theo luật dấu của chỉ mục: từ có dấu khớp đúng dấu ("kiệm" ≠ "kiểm"), từ không dấu khớp mọi dạng; hư từ không tính.
func TestContentWordsCoveredBy(t *testing.T) {
	w := ContentWords("Lãi suất tiết kiệm tại ngân hàng hiện tại là bao nhiêu?")
	if strings.Join(w, " ") != "lãi suất tiết kiệm ngân hàng" {
		t.Fatalf("từ nội dung: %q", w)
	}
	if n := CoveredBy(w, "Tổ chức kiểm tra tài sản tại trung tâm dữ liệu."); n != 0 {
		t.Errorf("chữ khác dấu không được tính: %d", n)
	}
	// "lai" không dấu trùng hư từ "lại" nên bị bỏ (từ không dấu nhập nhằng); 5 từ còn lại khớp dạng có dấu
	if w := ContentWords("lai suat tiet kiem ngan hang"); len(w) != 5 || CoveredBy(w, "Lãi suất tiết kiệm của ngân hàng") != 5 {
		t.Errorf("câu không dấu phải khớp dạng có dấu: %q", w)
	}
}
