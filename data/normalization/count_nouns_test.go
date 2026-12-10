package normalization

import (
	"slices"
	"testing"
)

func TestContentWordsStripsCountNouns(t *testing.T) {
	got := ContentWords("mt024 lieu dung bn z a, e hoi wax vs 2516 ok chưa mn ơi")
	for _, w := range []string{"bn", "z", "e", "vs", "ok", "mn", "ơi"} {
		if slices.Contains(got, w) {
			t.Errorf("chữ đệm %q còn trong từ nội dung %v", w, got)
		}
	}
	for _, w := range []string{"mt024", "lieu", "dung", "wax", "2516"} {
		if !slices.Contains(got, w) {
			t.Errorf("mất từ nội dung %q: %v", w, got)
		}
	}
}

func TestStandaloneScaleWord(t *testing.T) {
	e, err := Compile(Lexicon{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"tỷ lệ pha 1:1", "tỉ lệ trộn", "bọt li ti", "ti le tron", "chiếm 87 phần trăm", "87 phan tram"} {
		for _, sp := range e.Normalize(s, Options{}).Spans {
			if sp.Value.Number == "1000000000" || sp.Value.Number == "100" {
				t.Errorf("%q: từ chỉ hàng một mình thành số %s", s, sp.Raw)
			}
		}
	}
	for s, want := range map[string]string{"hai tỷ đồng": "2000000000", "nghìn rưỡi": "1500", "ba triệu": "3000000", "hai trăm": "200"} {
		got := ""
		for _, sp := range e.Normalize(s, Options{}).Spans {
			if sp.Value.Number != "" {
				got = sp.Value.Number
			}
		}
		if got != want {
			t.Errorf("%q: muốn số %s, được %q", s, want, got)
		}
	}
}
