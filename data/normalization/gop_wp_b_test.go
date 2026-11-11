package normalization

import (
	"slices"
	"testing"
)

// Gộp wp-b vào main (11/11): chữ đệm chat CÓ DẤU (wp-b TestChuDemCoDauChiKhopDungDau) trừ "mình" — main coi "mình" là từ nội dung của cụm quanh số
// (validation TestAskedNumbers: "phòng mình tầm 30 độ"). Gõ đúng dấu thì bỏ; gõ không dấu là từ nội dung ("son ban mo" = sơn bán mờ, "bi hong" = bị hỏng).
func TestGopChuDemCoDau(t *testing.T) {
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
