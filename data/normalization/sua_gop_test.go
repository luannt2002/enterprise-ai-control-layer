package normalization

import (
	"slices"
	"testing"
)

// Sửa gộp lượt 2 (11/11), S1: vế sau SONG SONG với vế trước mang chủ ngữ riêng ("nghỉ ốm", "cát") dù dưới minTopicWords từ — tách như main 7d45aa6.
// Luật lược chủ ngữ của w-s2 (TestSplitQuestionsViSauLuocChuNgu) chỉ áp khi vế trước hỏi MỘT THỨ ("chất nào") và vế sau hỏi điều khác của thứ đó.
func TestSplitQuestionsVeSongSongCoChuNguRieng(t *testing.T) {
	for hoi, want := range map[string][]string{
		"Nghỉ phép năm được mấy ngày và nghỉ ốm được mấy ngày?": {"Nghỉ phép năm được mấy ngày", "nghỉ ốm được mấy ngày?"},
		"Định mức xi măng là bao nhiêu, cát là bao nhiêu?":      {"Định mức xi măng là bao nhiêu", "cát là bao nhiêu?"},
		// vế trước hỏi thời điểm ("khi nào"), không hỏi một thứ: không có đáp án nào để vế sau lược làm chủ ngữ
		"Nghỉ phép bắt đầu khi nào, nghỉ ốm mấy ngày?": {"Nghỉ phép bắt đầu khi nào", "nghỉ ốm mấy ngày?"},
		// vế trước hỏi một thứ, vế sau hỏi một thứ SONG SONG ("loại nào") với chủ ngữ riêng
		"Xi măng dùng loại nào, cát là loại nào?": {"Xi măng dùng loại nào", "cát là loại nào?"},
		// vế trước hỏi một thứ, vế sau tự nêu đối tượng (đủ minTopicWords từ nội dung)
		"Dùng xi măng loại nào và cát vàng mua ở đâu?": {"Dùng xi măng loại nào", "cát vàng mua ở đâu?"},
	} {
		if got := SplitQuestions(hoi); !slices.Equal(got, want) {
			t.Errorf("%q: tách %q, muốn %q", hoi, got, want)
		}
	}
}

// Sửa gộp lượt 2: gõ tắt của tin chat trùng thuật ngữ miền là từ nội dung — "bt" là "bê tông" trong pack xây dựng, không phải "biết".
func TestContentWordsGoTatTrungThuatNgu(t *testing.T) {
	if got := ContentWords("đổ bt mác 300 cho sàn"); !slices.Contains(got, "bt") {
		t.Errorf(`"bt" (bê tông) phải là từ nội dung: %q`, got)
	}
}
