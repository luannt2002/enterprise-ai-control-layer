package normalization

import (
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestNormalizationOverflowSignedValuesClockAndClauseContext(t *testing.T) {
	toks := tokenize("một trăm nghìn triệu tỷ")
	val, _, _, ok := parseViNumberWords(toks, 0)
	if !ok || val.Sign() <= 0 || val.Num().String() != "100000000000000000000" {
		t.Fatalf("expected exact 1e20 without int64 overflow, got ok=%v val=%v", ok, val)
	}

	eng, err := Compile(Lexicon{
		Multipliers: []MultiplierDef{{Factor: "1000000", Aliases: []string{"tr"}}},
		Units: []UnitDef{
			{Unit: "VND", Kind: "money", Dimension: "money", ToBase: "1", Aliases: []string{"đồng"}},
			{Unit: "h", Kind: "quantity", Dimension: "duration", ToBase: "1", Aliases: []string{"h"}},
		},
	})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

	negMult := eng.Normalize("-1tr5", Options{Now: now})
	if len(negMult.Spans) != 1 || negMult.Spans[0].Value.Number != "-1500000" {
		t.Fatalf("-1tr5 should normalize to -1500000, got %+v", negMult.Spans)
	}

	negDur := eng.Normalize("-2h30", Options{Now: now})
	if len(negDur.Spans) != 1 || negDur.Spans[0].Value.Number != "-2.5" {
		t.Fatalf("-2h30 should normalize to -2.5h, got %+v", negDur.Spans)
	}

	for _, badClock := range []string{"10:99", "24:30", "10:30abc"} {
		in := eng.Normalize(badClock, Options{Now: now})
		for _, sp := range in.Spans {
			if sp.Kind == contracts.ValueTime {
				t.Errorf("%q must not parse as valid clock time: %+v", badClock, sp)
			}
		}
	}

	if FoldRune('Đ') != 'd' || FoldRune('Á') != 'a' {
		t.Fatal("FoldRune mismatch")
	}

	var emptyAsks Asks
	if !emptyAsks.Empty() {
		t.Fatal("zero Asks should be Empty")
	}
	if !Timed("trong 3 ngày") {
		t.Fatal("Timed('trong 3 ngày') should be true")
	}
}
