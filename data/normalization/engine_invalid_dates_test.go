package normalization

import (
	"slices"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestInvalidDatesRecorded(t *testing.T) {
	e := mustEngine(t)
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"31/2", []string{"31/2"}},
		{"EX-03 ngày 31/02 được cấp bao nhiêu", []string{"31/02"}},
		{"ngày 32/10", []string{"32/10"}},
		{"ngày 0/10", []string{"0/10"}},
		{"ngày 15/13", []string{"15/13"}},
		{"ngày 31/04/2026", []string{"31/04/2026"}},
		{"ngày 29/02/2026", []string{"29/02/2026"}},
		{"ngày 31-04-2026", []string{"31-04-2026"}},
		{"ngày 2026-02-30", []string{"2026-02-30"}},
		{"ngày 2026-13-01", []string{"2026-13-01"}},
		{"ngày 32/10/2026", []string{"32/10/2026"}},

		{"ngày 31/09/26", []string{"31/09/26"}},

		{"từ 31/02 đến 05/03", []string{"31/02"}},
		{"ngày 31/02 và 30/02", []string{"31/02", "30/02"}},
		{"hôm nay và ngày 31/02", []string{"31/02"}},
	} {
		got := e.Normalize(c.in, Options{Now: now}).InvalidDates
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: InvalidDates = %q, muốn %q", c.in, got, c.want)
		}
	}
}

func TestValidDatesAndNumbersNotFlaggedInvalid(t *testing.T) {
	e := mustEngine(t)
	for _, in := range []string{
		"16/9", "16/09/2026", "16-9-2026", "2025-11-28", "31/12/2026", "1/1/2026", "28/2",
		"29/02/2028", "29/02/2024",
		"hôm nay", "tháng 9", "tháng 9/2026",
		"205/55R16", "205 55 r16",
		"18-20 lít", "4.000 L", "máy 03 hôm nay", "3.850L", "dầu 4k",
		"100/10",
		"02/2026",
		"1.5/2",
		"31/02R",
		"dầu 15/13b",
		"TK-01-02-03", "mã 10-20-30",
	} {
		if got := e.Normalize(in, Options{Now: now}).InvalidDates; len(got) != 0 {
			t.Errorf("%q: không phải ngày hỏng nhưng InvalidDates = %q", in, got)
		}
	}
}

func TestInvalidDateDoesNotMutateSpans(t *testing.T) {
	e := mustEngine(t)
	got := e.Normalize("ngày 31/02", Options{Now: now})
	if len(got.SpansOf(contracts.ValueDate, contracts.ValuePeriod)) != 0 {
		t.Errorf("ngày hỏng không được sinh span ngày: %s", dump(got.Spans))
	}
	if n := len(got.SpansOf(contracts.ValueNumber)); n != 2 {
		t.Errorf("31 và 02 vẫn là hai số trần như trước, được %d số: %s", n, dump(got.Spans))
	}
	if len(got.Ambiguities) != 0 {
		t.Errorf("ngày hỏng không phải viết tắt mơ hồ: %+v", got.Ambiguities)
	}
}
