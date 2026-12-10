package normalization

import (
	"slices"
	"testing"
)

func TestMergeAccentedCountWords(t *testing.T) {
	got := ContentWords("son ban mo bi hong, minh oi, son nha")
	for _, w := range []string{"ban", "hong", "minh", "nha"} {
		if !slices.Contains(got, w) {
			t.Errorf("gõ không dấu %q là từ nội dung, bị bỏ: %v", w, got)
		}
	}
	got = ContentWords("bạn ơi mình hỏi sơn bán mờ hông nhỉ")
	for _, w := range []string{"bạn", "ơi", "hông", "nhỉ"} {
		if slices.Contains(got, w) {
			t.Errorf("chữ đệm %q gõ đúng dấu còn trong từ nội dung %v", w, got)
		}
	}
	if !slices.Contains(got, "mình") {
		t.Errorf("\"mình\" phải còn là từ nội dung (như main): %v", got)
	}
}
