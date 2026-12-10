package normalization

import (
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestRatioPhraseDoesNotEmitBillion(t *testing.T) {
	e := mustEngine(t)
	numbers := func(in string) []string {
		var out []string
		for _, sp := range e.Normalize(in, Options{Now: now}).Spans {
			if sp.Value.Number != "" {
				out = append(out, sp.Value.Number)
			}
		}
		return out
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"Trong công thức sơn phủ mờ ban đầu, tỷ lệ bột mờ là bao nhiêu?", nil},
		{"Vì sao đồ án tăng tỷ lệ chất tạo đặc khi điều chỉnh công thức sơn phủ bóng?", nil},
		{"Pha paste màu với sơn trắng theo tỉ lệ 1/20 thì độ bóng có giảm không?", []string{"1", "20"}},
		{"Tỷ Lệ bột mờ", nil},
		{"ty le bot mo bao nhieu", nil},
		{"ti le pha son", nil},
		{"tỉ lệ", nil},
		{"có 3 tỷ lệ pha khác nhau", []string{"3"}},
		{"hai tỷ lệ pha", nil},

		{"vốn 3 tỷ đồng", []string{"3000000000"}},
		{"lãi 2 tỉ", []string{"2000000000"}},
		{"hai tỷ rưỡi", []string{"2500000000"}},
		{"ba tỷ lẻ năm", []string{"3000000005"}},
	} {
		if got := numbers(c.in); !slices.Equal(got, c.want) {
			t.Errorf("%q: số = %q, muốn %q", c.in, got, c.want)
		}
	}
}

func TestRatioABNotParsedAsDateTime(t *testing.T) {
	e := mustEngine(t)
	for _, in := range []string{
		"Pha paste màu với sơn trắng theo tỉ lệ 1/20 thì độ bóng có giảm không?",
		"Pha paste màu với sơn trắng theo tỉ lệ 1:20 thì độ bóng có giảm không?",
		"tỷ lệ 1/3",
		"ti le 1/3",
		"tỷ lệ 19/10",
	} {
		got := e.Normalize(in, Options{Now: now})
		if sp := got.SpansOf(contracts.ValueDate, contracts.ValuePeriod, contracts.ValueTime); len(sp) != 0 || len(got.InvalidDates) != 0 {
			t.Errorf("%q: tỉ số bị đọc thành ngày / giờ: %+v, ngày hỏng %q", in, sp, got.InvalidDates)
		}
	}
	for in, want := range map[string]string{"1/3": "2026-03-01", "ngày 1/3": "2026-03-01", "tỷ lệ 60/40 ngày 1/3": "2026-03-01"} {
		if _, v := dateSpans(e.Normalize(in, Options{Now: now})); !slices.Equal(v, []string{want}) {
			t.Errorf("%q: ngày = %q, muốn %q", in, v, want)
		}
	}
}
