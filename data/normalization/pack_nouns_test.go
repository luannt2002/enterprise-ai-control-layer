package normalization

import "testing"

func TestPackDeclaredLabelAndCountNouns(t *testing.T) {
	bare := testLexicon
	bare.LabelNouns, bare.CountNouns = nil, nil
	none, err := Compile(bare)
	if err != nil {
		t.Fatal(err)
	}
	other := testLexicon
	other.LabelNouns, other.CountNouns = []string{"bể"}, []string{"đơn"}
	own, err := Compile(other)
	if err != nil {
		t.Fatal(err)
	}
	pack := mustEngine(t)
	for _, c := range []struct {
		in, num         string
		pack, none, own bool
	}{
		{"cho 2 máy", "2", true, false, false},
		{"1 xe", "1", true, false, false},
		{"đổ 3-4 chuyến", "3", true, false, false},
		{"2 thiết bị", "2", true, false, false},
		{"3 dự án", "3", true, false, false},
		{"khối 2", "2", true, false, false},
		{"L 5", "5", true, false, false},
		{"lít 5", "5", true, false, false},
		{"3850 khối 19", "19", false, false, false},
		{"bể 7", "7", false, false, true},
		{"3 bể 7", "7", false, false, true},
		{"2 đơn", "2", false, false, true},
		{"theo phiếu 912", "912", true, true, true},
		{"đổ 3 lần", "3", true, true, true},
		{"mỗi ngày 3 bể", "3", true, true, true},
		{"được cấp 3850", "3850", false, false, false},
	} {
		start := indexOf(c.in, c.num)
		for _, k := range []struct {
			name string
			e    *Engine
			want bool
		}{{"pack đủ", pack, c.pack}, {"pack không khai", none, c.none}, {"pack khác", own, c.own}} {
			if got := k.e.LabelContext(c.in, start, start+len(c.num)); got != k.want {
				t.Errorf("%s: LabelContext(%q, %q) = %v, muốn %v", k.name, c.in, c.num, got, k.want)
			}
		}
	}

	for _, lex := range []Lexicon{{LabelNouns: []string{" "}}, {CountNouns: []string{""}}} {
		if _, err := Compile(lex); err == nil {
			t.Errorf("Compile(%+v) nhận danh từ rỗng, muốn lỗi", lex)
		}
	}
}
