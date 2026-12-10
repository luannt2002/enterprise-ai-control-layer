package intent

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func TestHasFigureReadLabelPackDeclared(t *testing.T) {
	yes := func(string) bool { return true }
	s, err := Compile(nil, yes, yes)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := normalization.Compile(normalization.Lexicon{CountNouns: []string{"máy"}})
	if err != nil {
		t.Fatal(err)
	}
	figure := func(raw, num string) bool {
		at := strings.Index(raw, num)
		in := contracts.NormalizedInput{Raw: raw, Spans: []contracts.Span{{Kind: contracts.ValueNumber, Raw: num, Start: at, End: at + len(num)}}}
		return s.hasFigure(in, contracts.Resolution{}, 0, len(raw))
	}
	for _, c := range []struct {
		raw, num            string
		khongKhai, packKhai bool
	}{
		{"cho 2 máy", "2", true, false},
		{"theo phiếu 912", "912", false, false},
		{"đổ 3 lần", "3", false, false},
		{"được cấp 3850", "3850", true, true},
	} {
		s.SetOptions(Options{})
		if got := figure(c.raw, c.num); got != c.khongKhai {
			t.Errorf("Labels không khai: %q có con số = %v, muốn %v", c.raw, got, c.khongKhai)
		}
		s.SetOptions(Options{Labels: eng.LabelContext})
		if got := figure(c.raw, c.num); got != c.packKhai {
			t.Errorf("Labels của pack khai \"máy\": %q có con số = %v, muốn %v", c.raw, got, c.packKhai)
		}
	}
}

func TestSuggestAmbiguousByTypeParentPackDeclared(t *testing.T) {
	yes := func(string) bool { return true }
	s, err := Compile(nil, yes, yes)
	if err != nil {
		t.Fatal(err)
	}
	res := contracts.Resolution{Ambiguous: []contracts.AmbiguousMention{alias("may 3", "equipment")}}
	for _, c := range []struct {
		parent, want string
	}{
		{"khách hàng", " — có cụm mơ hồ " + contracts.Quote("may 3") + " (router có thể gỡ ở S5 bằng khách hàng đã nêu hay phạm vi dữ liệu của người hỏi)"},
		{"", " — có cụm mơ hồ " + contracts.Quote("may 3") + " (router có thể gỡ ở S5 bằng phạm vi dữ liệu của người hỏi)"},
	} {
		s.SetOptions(Options{NarrowParentLabel: c.parent})
		if got := s.ambiguousHint(res); got != c.want {
			t.Errorf("kiểu cha %q: gợi ý = %q, muốn %q", c.parent, got, c.want)
		}
		if got := s.ambiguousHint(contracts.Resolution{}); got != "" {
			t.Errorf("kiểu cha %q, không cụm mơ hồ: gợi ý = %q, muốn rỗng", c.parent, got)
		}
	}
}
