package normalization

import "testing"

// Raw là phép gấp DUY NHẤT cho NormalizedInput.Raw: Normalize trả đúng Raw(x), để nơi khác dùng Raw (cầu chat xét bí mật như S8) không lệch về sau.
// Các ca phải thật sự bị gấp (toàn chiều rộng, U+2028, U+3000, NBSP, ZWSP giữa hai chữ số, "ℓ", NFD) — hàm đồng nhất cũng khớp ở chữ ASCII trơn.
func TestRawKhopNormalize(t *testing.T) {
	e := mustEngine(t)
	for _, c := range []struct{ in, want string }{
		{"ｓｋ－ａｂｃ１２３", "sk-abc123"},
		{"Bearer\u2028abcdefghij0123456789", "Bearer abcdefghij0123456789"},
		{"Bearer\u3000x", "Bearer x"},
		{"a\u00a0b", "a b"},
		{"sk-0123456789\u200b0123456789", "sk-01234567890123456789"},
		{"5ℓ", "5l"},
		{"Tie\u0302\u0301ng Vie\u0323\u0302t", "Tiếng Việt"},
		{"chữ thường 4 lít", "chữ thường 4 lít"},
	} {
		if got := Raw(c.in); got != c.want {
			t.Errorf("Raw(%q) = %q, muốn %q", c.in, got, c.want)
		}
		if got := e.Normalize(c.in, Options{}).Raw; got != Raw(c.in) {
			t.Errorf("Normalize(%q).Raw = %q, Raw = %q: hai nơi gấp lệch nhau", c.in, got, Raw(c.in))
		}
	}
}
