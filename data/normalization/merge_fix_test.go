package normalization

import (
	"slices"
	"testing"
)

func TestSplitQuestionsParallelSubjectClauses(t *testing.T) {
	for hoi, want := range map[string][]string{
		"Nghỉ phép năm được mấy ngày và nghỉ ốm được mấy ngày?": {"Nghỉ phép năm được mấy ngày", "nghỉ ốm được mấy ngày?"},
		"Định mức xi măng là bao nhiêu, cát là bao nhiêu?":      {"Định mức xi măng là bao nhiêu", "cát là bao nhiêu?"},

		"Nghỉ phép bắt đầu khi nào, nghỉ ốm mấy ngày?": {"Nghỉ phép bắt đầu khi nào", "nghỉ ốm mấy ngày?"},

		"Xi măng dùng loại nào, cát là loại nào?": {"Xi măng dùng loại nào", "cát là loại nào?"},

		"Dùng xi măng loại nào và cát vàng mua ở đâu?": {"Dùng xi măng loại nào", "cát vàng mua ở đâu?"},
	} {
		if got := SplitQuestions(hoi); !slices.Equal(got, want) {
			t.Errorf("%q: tách %q, muốn %q", hoi, got, want)
		}
	}
}

func TestContentWordsShorthandMatchesTerm(t *testing.T) {
	if got := ContentWords("đổ bt mác 300 cho sàn"); !slices.Contains(got, "bt") {
		t.Errorf(`"bt" (bê tông) phải là từ nội dung: %q`, got)
	}
}
