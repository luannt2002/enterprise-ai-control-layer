package normalization

import (
	"slices"
	"testing"
)

func TestSplitQuestionsOmittedSubjectClause(t *testing.T) {
	for _, hoi := range []string{
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều bao nhiêu phần trăm?",
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều dùng bao nhiêu phần trăm?",
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều bao nhiêu %?",
		"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào, liều là bao nhiêu?",
		"Sơn phủ mờ dùng chất thấm ướt nào và liều mấy phần trăm?",
	} {
		if got := SplitQuestions(hoi); got != nil {
			t.Errorf("%q: vế sau lược chủ ngữ mà vẫn tách %q", hoi, got)
		}
	}

	hoi := "Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào và sơn lót pha theo công thức nào?"
	want := []string{"Trong đồ án, sơn phủ mờ dùng chất thấm ướt nào", "Trong đồ án, sơn lót pha theo công thức nào?"}
	if got := SplitQuestions(hoi); !slices.Equal(got, want) {
		t.Errorf("%q: tách %q, muốn %q", hoi, got, want)
	}
}
