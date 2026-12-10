package contracts

import "testing"

func TestValueAndSpanValidation(t *testing.T) {
	valid := []Value{
		{Kind: ValueNumber, Number: "42"},
		{Kind: ValueQuantity, Number: "4000", Unit: "L", Approx: true},
		{Kind: ValueMoney, Number: "1602000", Unit: "VND"},
		{Kind: ValueDate, Text: "2026-10-20"},
		{Kind: ValuePeriod, Text: "2026-10-01/2026-10-20"},
		{Kind: ValueTime, Text: "08:30"},
		{Kind: ValueCode, Text: "UNIT-03"},
		{Kind: ValueTerm, Text: "standard_term"},
	}
	for _, v := range valid {
		if err := v.Validate(); err != nil {
			t.Errorf("Value hợp lệ %+v lại lỗi: %v", v, err)
		}
	}

	invalid := []Value{
		{Kind: "unknown"},
		{Kind: ValueNumber},
		{Kind: ValueQuantity, Number: "100"},
		{Kind: ValueMoney, Unit: "VND"},
		{Kind: ValueDate, Text: "2026-02-31"},
		{Kind: ValuePeriod, Text: "2026-10-20/2026-10-01"},
		{Kind: ValueTime, Text: "25:99"},
		{Kind: ValueCode, Text: "   "},
	}
	for _, v := range invalid {
		if err := v.Validate(); err == nil {
			t.Errorf("Value không hợp lệ %+v phải lỗi nhưng trả nil", v)
		}
	}

	okSpan := Span{
		Kind:       ValueQuantity,
		Raw:        "4k",
		Start:      0,
		End:        2,
		Value:      Value{Kind: ValueQuantity, Number: "4000", Unit: "L"},
		Confidence: 0.9,
		Rule:       "qty_k",
	}
	if err := okSpan.Validate(); err != nil {
		t.Fatalf("Span hợp lệ lại lỗi: %v", err)
	}

	driftSpan := okSpan
	driftSpan.Kind = ValueNumber
	if err := driftSpan.Validate(); err == nil {
		t.Fatal("Span lệch Kind với Value.Kind phải báo lỗi")
	}

	in := NormalizedInput{InvalidDates: []string{"31/02"}}
	if !in.HasBlockingIssues() {
		t.Fatal("NormalizedInput có InvalidDates phải trả HasBlockingIssues=true")
	}
}

func TestValueValidateRejectsNonDecimalNumbers(t *testing.T) {
	for _, bad := range []string{"", "abc", "12.3.4", "--5", ".", "+"} {
		if err := (Value{Kind: ValueNumber, Number: bad}).Validate(); err == nil {
			t.Errorf("expected error for invalid number literal %q", bad)
		}
		if err := (Value{Kind: ValueQuantity, Number: bad, Unit: "L"}).Validate(); err == nil {
			t.Errorf("expected error for invalid quantity literal %q", bad)
		}
	}
	for _, good := range []string{"0", "42", "-12.5", "+3.14", "1602000"} {
		if err := (Value{Kind: ValueNumber, Number: good}).Validate(); err != nil {
			t.Errorf("expected valid number literal %q, got %v", good, err)
		}
	}
}
