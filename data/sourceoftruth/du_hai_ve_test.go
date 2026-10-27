package sourceoftruth

import (
	"context"
	"testing"
)

// I5: phép so / chênh lệch cấp nhóm chỉ có nghĩa khi MỌI thực thể có fact trong kỳ có đủ hai vế. Đo trên bộ audit: Cầu A hôm qua ra
// 1.278 L chênh, trong đó 1.200 L là lượng kho xuất của RL-02 (không gắn cảm biến) — trong khi hỏi riêng RL-02 thì "chưa có dữ liệu".
// Thiếu vế ở thực thể nào (vế trái hay vế phải) ⇒ báo thiếu như khi hỏi riêng thực thể đó; đủ hai vế ⇒ hiệu như cũ.
func TestChenhLechCapNhomChiKhiDuHaiVe(t *testing.T) {
	c := catalog(t)
	s := MemoryStore{
		fact("x3", "issued_fuel", "EX-03", lit("3850"), "warehouse_slip", 8),
		fact("m3", "measured_consumption", "EX-03", lit("3782"), "fuel_sensor", 18),
		fact("x7", "issued_fuel", "EX-07", lit("1500"), "warehouse_slip", 8),
		fact("m7", "measured_consumption", "EX-07", lit("1490"), "fuel_sensor", 18),
		fact("x2", "issued_fuel", "RL-02", lit("1200"), "warehouse_slip", 8),       // không có cảm biến
		fact("m9", "measured_consumption", "EX-09", lit("700"), "fuel_sensor", 18), // không có phiếu kho
	}
	ctx := context.Background()
	for _, k := range []struct {
		name     string
		entities []string
		want     string // "" = báo thiếu (Total nil)
	}{
		{"đủ hai vế", []string{"EX-03", "EX-07"}, "78"},
		{"một thực thể thiếu vế phải", []string{"EX-03", "EX-07", "RL-02"}, ""},
		{"một thực thể thiếu vế trái", []string{"EX-03", "EX-09"}, ""},
		{"hỏi riêng thực thể thiếu vế", []string{"RL-02"}, ""},
	} {
		for _, op := range []string{"derive", "compare"} {
			var r Result
			var err error
			if op == "derive" {
				r, err = c.Derive(ctx, s, "issue_vs_measured", k.entities, d19, d19)
			} else {
				r, err = c.Compare(ctx, s, "issued_fuel", "measured_consumption", k.entities, d19, d19)
			}
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case k.want == "" && r.Total != nil:
				t.Errorf("%s (%s): chênh lệch %s, muốn báo thiếu", k.name, op, r.Total.Number)
			case k.want != "" && (r.Total == nil || r.Total.Number != k.want):
				t.Errorf("%s (%s): chênh lệch %+v, muốn %s", k.name, op, r.Total, k.want)
			case r.NeedsReview:
				t.Errorf("%s (%s): thiếu vế không phải xung đột nguồn, NeedsReview phải false", k.name, op)
			}
		}
	}
}
