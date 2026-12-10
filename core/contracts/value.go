package contracts

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type ValueKind string

const (
	ValueNumber   ValueKind = "number"
	ValueQuantity ValueKind = "quantity"
	ValueMoney    ValueKind = "money"
	ValueDate     ValueKind = "date"
	ValuePeriod   ValueKind = "period"
	ValueTime     ValueKind = "time"
	ValueCode     ValueKind = "code"
	ValueTerm     ValueKind = "term"
)

func (k ValueKind) Valid() bool {
	switch k {
	case ValueNumber, ValueQuantity, ValueMoney, ValueDate, ValuePeriod, ValueTime, ValueCode, ValueTerm:
		return true
	default:
		return false
	}
}

type Value struct {
	Kind   ValueKind `json:"kind"`
	Number string    `json:"number,omitempty"`
	Unit   string    `json:"unit,omitempty"`
	Text   string    `json:"text,omitempty"`
	Approx bool      `json:"approx,omitempty"`
}

type valueValidator func(Value) error

var valueValidators = map[ValueKind]valueValidator{
	ValueNumber: func(v Value) error {
		if !isDecimalLiteral(v.Number) {
			return Errorf(FaultData, fmt.Sprintf("value number không phải số thập phân hợp lệ: %q", v.Number))
		}
		return nil
	},
	ValueQuantity: validateMeasuredValue,
	ValueMoney:    validateMeasuredValue,
	ValueDate: func(v Value) error {
		if _, err := time.Parse("2006-01-02", v.Text); err != nil {
			return Errorf(FaultData, fmt.Sprintf("value date sai định dạng YYYY-MM-DD: %q", v.Text))
		}
		return nil
	},
	ValuePeriod: func(v Value) error {
		start, end, ok := strings.Cut(v.Text, "/")
		if !ok {
			return Errorf(FaultData, fmt.Sprintf("value period sai định dạng YYYY-MM-DD/YYYY-MM-DD: %q", v.Text))
		}
		t1, err1 := time.Parse("2006-01-02", start)
		t2, err2 := time.Parse("2006-01-02", end)
		if err1 != nil || err2 != nil || t2.Before(t1) {
			return Errorf(FaultData, fmt.Sprintf("value period không hợp lệ: %q", v.Text))
		}
		return nil
	},
	ValueTime: func(v Value) error {
		if _, err := time.Parse("15:04", v.Text); err != nil {
			return Errorf(FaultData, fmt.Sprintf("value time sai định dạng HH:MM: %q", v.Text))
		}
		return nil
	},
	ValueCode: validateTextValue,
	ValueTerm: validateTextValue,
}

func validateMeasuredValue(v Value) error {
	if !isDecimalLiteral(v.Number) || strings.TrimSpace(v.Unit) == "" {
		return Errorf(FaultData, fmt.Sprintf("value %s phải có đủ number hợp lệ và unit", v.Kind))
	}
	return nil
}

func validateTextValue(v Value) error {
	if strings.TrimSpace(v.Text) == "" {
		return Errorf(FaultData, fmt.Sprintf("value %s thiếu trường text", v.Kind))
	}
	return nil
}

func isDecimalLiteral(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[0] == '-' || s[0] == '+' {
		i = 1
	}
	if i >= len(s) {
		return false
	}
	digits := 0
	seenDot := false
	for ; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '.' && !seenDot {
			seenDot = true
			continue
		}
		return false
	}
	return digits > 0
}

func (v Value) Validate() error {
	fn, ok := valueValidators[v.Kind]
	if !ok {
		return Errorf(FaultData, fmt.Sprintf("value kind không hợp lệ: %q", v.Kind))
	}
	return fn(v)
}

type Span struct {
	Kind       ValueKind `json:"kind"`
	Raw        string    `json:"raw"`
	Start      int       `json:"start"`
	End        int       `json:"end"`
	Value      Value     `json:"value"`
	Confidence float64   `json:"confidence"`
	Rule       string    `json:"rule"`
}

func (s Span) Validate() error {
	if s.Start < 0 || s.End < s.Start {
		return Errorf(FaultData, fmt.Sprintf("span có vị trí không hợp lệ: [%d:%d]", s.Start, s.End))
	}
	if !(s.Confidence >= 0 && s.Confidence <= 1) {
		return Errorf(FaultData, fmt.Sprintf("span confidence ngoài [0,1]: %v", s.Confidence))
	}
	if s.Kind != s.Value.Kind {
		return Errorf(FaultData, fmt.Sprintf("span.kind (%q) lệch với span.value.kind (%q)", s.Kind, s.Value.Kind))
	}
	return s.Value.Validate()
}

type Ambiguity struct {
	Raw        string  `json:"raw"`
	Candidates []Value `json:"candidates"`
	Reason     string  `json:"reason"`
}

type NormalizedInput struct {
	Raw          string      `json:"raw"`
	Text         string      `json:"text"`
	Folded       string      `json:"folded"`
	Canonical    string      `json:"canonical"`
	Spans        []Span      `json:"spans"`
	Ambiguities  []Ambiguity `json:"ambiguities,omitempty"`
	InvalidDates []string    `json:"invalid_dates,omitempty"`
}

func (n NormalizedInput) HasBlockingIssues() bool {
	return len(n.InvalidDates) > 0 || len(n.Ambiguities) > 0
}

func (n NormalizedInput) SpansOf(kinds ...ValueKind) []Span {
	var out []Span
	for _, s := range n.Spans {
		if slices.Contains(kinds, s.Kind) {
			out = append(out, s)
		}
	}
	return out
}
