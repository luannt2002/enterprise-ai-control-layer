package normalization

import (
	"slices"
	"testing"
)

// Chữ đệm / gõ tắt của tin chat không phải từ nội dung (dự phòng S4 đo độ phủ trên từ nội dung — cs100 CS092, CS093). Từ nội dung vẫn giữ.
func TestContentWordsBoChuDemChat(t *testing.T) {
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

// "tỷ lệ" / "tỉ lệ" / "li ti" không sinh số 1.000.000.000, "phần trăm" không sinh số 100; số có hàng thật vẫn đọc ("trăm" một mình vẫn = 100).
func TestTuChiHangDungMotMinh(t *testing.T) {
	e, err := Compile(Lexicon{}) // pack không khai đơn vị (như pack chỉ-tài-liệu): "phần trăm" không bị lexicon nuốt làm đơn vị %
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
