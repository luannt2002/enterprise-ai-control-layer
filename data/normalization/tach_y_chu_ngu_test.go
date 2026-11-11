package normalization

import (
	"slices"
	"testing"
)

// Vế hỏi SAU vế đầu mà không tự nêu đối tượng ("liều bao nhiêu phần trăm") là lược chủ ngữ của vế trước: tách riêng thì truy xuất không biết hỏi liều
// của chất nào và trả liều của chất khác (audit KO 02/11, A02: "Liều tạo đặc U-6299 … 0.2%" cho câu hỏi về chất thấm ướt). Giữ nguyên câu, không tách.
func TestSplitQuestionsViSauLuocChuNgu(t *testing.T) {
	for _, hoi := range []string{
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều bao nhiêu phần trăm?", // A02
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều dùng bao nhiêu phần trăm?",
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều bao nhiêu %?",
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều là bao nhiêu?",
		"Sơn phủ mờ dùng chất thấm ướt nào và liều mấy phần trăm?",
	} {
		if got := SplitQuestions(hoi); got != nil {
			t.Errorf("%q: vế sau lược chủ ngữ mà vẫn tách %q", hoi, got)
		}
	}
	// vế sau tự nêu đối tượng của nó thì vẫn tách
	hoi := "Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào và sơn lót pha theo công thức nào?"
	want := []string{"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào", "Trong đồ án, sơn lót pha theo công thức nào?"}
	if got := SplitQuestions(hoi); !slices.Equal(got, want) {
		t.Errorf("%q: tách %q, muốn %q", hoi, got, want)
	}
}
