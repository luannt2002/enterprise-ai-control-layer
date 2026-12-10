package normalization

import (
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestNhomNghinNganBangDauCach(t *testing.T) {
	e := mustEngine(t)
	for _, c := range []struct {
		in        string
		qty, nums []string
	}{
		{"cấp 3 850 lít", []string{"3850"}, nil},
		{"4 000 lít", []string{"4000"}, nil},
		{"đo 1 490 lít dầu", []string{"1490"}, nil},
		{"12 345 678 lít", []string{"12345678"}, nil},
		{"3 850 L", []string{"3850"}, nil},

		{"bước 3 850", nil, []string{"3", "850"}},
		{"máy 03 850 lít", []string{"850"}, []string{"3"}},
		{"3 85 lít", []string{"85"}, []string{"3"}},
		{"3 8500 lít", []string{"8500"}, []string{"3"}},
		{"1234 567 lít", []string{"567"}, []string{"1234"}},
		{"3  850 lít", []string{"850"}, []string{"3"}},

		{"đội 3 500 lít", []string{"3500"}, nil},
		{"phiếu 1 200 lít", []string{"1200"}, nil},
		{"máy 3 850 lít", []string{"3850"}, nil},
		{"tuần 2 400 lít", []string{"2400"}, nil},
		{"tổng số 3 850 lít", []string{"3850"}, nil},
		{"lu 2 850 lít ca 2", []string{"2850"}, []string{"2"}},

		{"cấp 03 850 lít", []string{"850"}, []string{"3"}},
	} {
		in := e.Normalize(c.in, Options{Now: now})
		var qty, nums []string
		for _, sp := range in.SpansOf(contracts.ValueQuantity) {
			qty = append(qty, sp.Value.Number)
		}
		for _, sp := range in.SpansOf(contracts.ValueNumber) {
			nums = append(nums, sp.Value.Number)
		}
		if !equalStrs(qty, c.qty) || !equalStrs(nums, c.nums) {
			t.Errorf("%q: lượng %v, số %v; muốn lượng %v, số %v", c.in, qty, nums, c.qty, c.nums)
		}
	}
}

func equalStrs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNhomNghinChuaPhanDinhKhiKhongDungDauVanBan(t *testing.T) {
	e := mustEngine(t)

	zwsp, bom, softHyphen := string(rune(0x200B)), string(rune(0xFEFF)), string(rune(0x00AD))
	for _, c := range []struct {
		in        string
		uncertain bool
	}{

		{"3 850 lít", false},
		{"3 850 lít dầu cho máy 03", false},
		{"  3 850 lít", false},
		{"\t\n3 850 lít", false},
		{zwsp + "3 850 lít", false},
		{bom + "3 850 lít", false},
		{softHyphen + "3 850 lít", false},
		{zwsp + " " + bom + " 3 850 lít", false},

		{"cấp 3 850 lít", true},
		{"bể 2 500 lít", true},
		{"bể #2 500 lít", true},
		{"bể: 2 500 lít", true},
		{"12 3 850 lít", true},
		{"máy 03 đổ 1 200 lít", true},
		{zwsp + "cấp 3 850 lít", true},

		{"tổng số 3 850 lít", true},
		{"đội 3 500 lít", true},
		{"phiếu 1 200 lít", true},
		{"máy 3 850 lít", true},
		{"tuần 2 400 lít", true},
	} {
		in := e.Normalize(c.in, Options{Now: now})
		var groups []contracts.Span
		for _, sp := range in.Spans {
			if SpaceGroup(sp) {
				groups = append(groups, sp)
			}
		}
		if len(groups) != 1 {
			t.Errorf("%q: muốn đúng một span nhóm nghìn, được %d (%v)", c.in, len(groups), in.Spans)
			continue
		}
		sp := groups[0]
		if got := UncertainGroup(sp); got != c.uncertain {
			t.Errorf("%q: UncertainGroup = %v, muốn %v (rule %q)", c.in, got, c.uncertain, sp.Rule)
		}
		if c.uncertain != (sp.Confidence < 1) {
			t.Errorf("%q: độ tin cậy %.2f, muốn < 1 khi và chỉ khi chưa phân định (%v)", c.in, sp.Confidence, c.uncertain)
		}
		if sp.Kind != contracts.ValueQuantity || sp.Value.Unit != "L" {
			t.Errorf("%q: cờ không được đổi kiểu / đơn vị của span: %+v", c.in, sp)
		}
	}
}

func TestNhomNghinOCoCauTrucLuonChacChan(t *testing.T) {
	e := mustEngine(t)
	for _, c := range []struct {
		in              string
		approx          bool
		uncertainInText bool
	}{
		{"3 850 L", false, false},
		{"khoảng 3 850 L", true, true},
		{"tầm 3 850 L", true, true},
		{"cỡ 1 200 000 L", true, true},
	} {
		cell := e.Normalize(c.in, Options{Now: now, Cell: true}).SpansOf(contracts.ValueQuantity)
		text := e.Normalize(c.in, Options{Now: now}).SpansOf(contracts.ValueQuantity)
		if len(cell) != 1 || len(text) != 1 {
			t.Fatalf("%q: muốn một lượng ở cả hai chế độ, ô %d, văn bản %d", c.in, len(cell), len(text))
		}
		if UncertainGroup(cell[0]) || cell[0].Confidence != 1 {
			t.Errorf("%q: ô có cấu trúc không được chưa phân định: %+v", c.in, cell[0])
		}
		if UncertainGroup(text[0]) != c.uncertainInText {
			t.Errorf("%q: ở văn bản thường UncertainGroup phải là %v: %+v", c.in, c.uncertainInText, text[0])
		}
		if cell[0].Value != text[0].Value || cell[0].Value.Approx != c.approx {
			t.Errorf("%q: giá trị ô %+v khác giá trị văn bản %+v, hoặc cờ ước lượng không phải %v", c.in, cell[0].Value, text[0].Value, c.approx)
		}
	}
}

func TestGroupSplitsName(t *testing.T) {
	e := mustEngine(t)
	in := e.Normalize("lu 2 850 lít ca 2", Options{Now: now})
	var group contracts.Span
	for _, sp := range in.Spans {
		if SpaceGroup(sp) {
			group = sp
		}
	}
	if group.Raw != "2 850 lít" || group.Start != 3 || group.End != 13 {
		t.Fatalf("muốn nhóm \"2 850 lít\" ở [3, 13), được %+v", group)
	}
	for _, c := range []struct {
		name       string
		start, end int
		want       bool
	}{
		{"đầu nhóm nằm trong tên", 0, 4, true},
		{"đuôi nhóm nằm trong tên", 8, 14, true},
		{"tên nằm trọn trong nhóm", 4, 7, true},
		{"nhóm nằm trọn trong tên", 0, 14, false},
		{"tên trùng khít nhóm", 3, 13, false},
		{"tên đứng trước, sát nhóm", 0, 3, false},
		{"tên đứng sau, sát nhóm", 13, 17, false},
		{"tên cách xa nhóm", 14, 17, false},
	} {
		if got := GroupSplitsName(group, c.start, c.end); got != c.want {
			t.Errorf("%s: GroupSplitsName(nhóm [3, 13), tên [%d, %d)) = %v, muốn %v", c.name, c.start, c.end, got, c.want)
		}
	}

	cell := e.Normalize("lu 2 850 lít", Options{Now: now, Cell: true}).SpansOf(contracts.ValueQuantity)
	if len(cell) != 1 || !GroupSplitsName(cell[0], 0, 4) {
		t.Errorf("ô có cấu trúc vẫn là nhóm nghìn chồng lên tên: %+v", cell)
	}

	plain := e.Normalize("lu 02 850 lít", Options{Now: now}).SpansOf(contracts.ValueQuantity)
	if len(plain) != 1 || SpaceGroup(plain[0]) || GroupSplitsName(plain[0], 0, 6) || GroupSplitsName(plain[0], 4, 10) {
		t.Errorf("lượng thường (\"850 lít\" ở [6, 14)) không phải nhóm nghìn, kể cả khi một cụm tên chồng một phần lên nó: %+v", plain)
	}
}

func TestNhomNghinTienVaKhacChieuDoGiuNghia(t *testing.T) {
	e := mustEngine(t)
	for _, c := range []struct {
		in, kind, number, unit string
		bare                   int
	}{
		{"tiền xe 500 000 đồng", "money", "500000", "VND", 0},
		{"sửa chữa 500 000 đồng", "money", "500000", "VND", 0},
		{"máy chạy 12 000 km", "quantity", "12000", "km", 0},
		{"xe chạy 12 000 km", "quantity", "12000", "km", 0},
		{"đội 3 25 000 đồng", "money", "25000", "VND", 1},
		{"ca 2 1 200 giờ", "quantity", "1200", "h", 1},
	} {
		in := e.Normalize(c.in, Options{Now: now})
		var groups []contracts.Span
		for _, sp := range in.Spans {
			if SpaceGroup(sp) {
				groups = append(groups, sp)
			}
		}
		if len(groups) != 1 || string(groups[0].Kind) != c.kind || groups[0].Value.Number != c.number || groups[0].Value.Unit != c.unit || !UncertainGroup(groups[0]) {
			t.Errorf("%q: muốn MỘT span nhóm nghìn %s %s %s chưa phân định, được %+v", c.in, c.kind, c.number, c.unit, in.Spans)
		}
		if bare := len(in.SpansOf(contracts.ValueNumber)); bare != c.bare {
			t.Errorf("%q: muốn %d số trần đứng riêng, được %d (%+v)", c.in, c.bare, bare, in.Spans)
		}
	}
}
