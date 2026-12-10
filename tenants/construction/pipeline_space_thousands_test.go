package construction_test

import (
	"strings"
	"testing"
)

func TestQueryConfirmGroupNghinNganTableStartCach(t *testing.T) {
	a := newAsk(t)
	zwsp := string(rune(0x200B))
	for _, c := range []struct {
		text, prefix, mustHave string
	}{
		{"3 850 lít EX-03 hôm nay được cấp đúng không?", "Đúng.", ""},
		{"3 850 L EX-03 hôm nay được cấp đúng không?", "Đúng.", ""},
		{"4 000 lít EX-03 hôm nay được cấp đúng không?", "Không.", "không phải 4.000 L"},
		{"1 490 lít EX-03 hôm nay được cấp đúng không?", "Không.", "không phải 1.490 L"},

		{"  3 850 lít EX-03 hôm nay được cấp đúng không?", "Đúng.", ""},

		{zwsp + "3 850 lít EX-03 hôm nay được cấp đúng không?", "", ""},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		xacNhan(t, r, c.text, c.prefix)
		if c.mustHave != "" && !strings.Contains(r.Answer, c.mustHave) {
			t.Errorf("%q: câu trả lời %q thiếu %q", c.text, r.Answer, c.mustHave)
		}
	}
}

func TestQueryConfirmGroupNghinNoValidStartThenClarify(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, group string }{
		{"EX-03 hôm nay được cấp 3 850 lít dầu đúng không?", "3 850 lít"},
		{"EX-03 hôm nay được cấp 3 850 L đúng không?", "3 850 L"},
		{"EX-03 hôm nay được cấp 4 000 lít dầu đúng không?", "4 000 lít"},
		{"EX-03 hôm nay được cấp bể #2 500 lít đúng không?", "2 500 lít"},
		{"EX-03 hôm nay được cấp bể: 2 500 lít đúng không?", "2 500 lít"},
		{"EX-03 hôm nay được cấp 3850 L (3 850 lít) đúng không?", "3 850 lít"},
		{"EX-03 hôm nay được cấp 3 850 lít, 4 000 lít đúng không?", "4 000 lít"},

		{"EX-03 hôm nay tổng số 3 850 lít đúng không?", "3 850 lít"},
		{"EX-03 hôm nay được cấp đợt 1 200 lít đúng không?", "1 200 lít"},
		{"EX-03 hôm nay được cấp phiếu 1 200 lít đúng không?", "1 200 lít"},
		{"EX-03 hôm nay được cấp ca 2 850 lít đúng không?", "2 850 lít"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		hoiLaiVe(t, r, c.text, "claimed", "Chưa rõ cách đọc", `"`+c.group+`"`)
		if strings.Contains(r.Answer, "không phải") {
			t.Errorf("%q: câu hỏi lại không được bác một con số: %q", c.text, r.Answer)
		}
	}
}

func TestConfirmQuerySpaceThousandsOverlappingEquipmentClarifies(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, group string }{
		{"lu 2 850 lít hôm nay được cấp đúng không?", "2 850 lít"},
		{"RL-02 lu 2 850 lít hôm nay được cấp đúng không?", "2 850 lít"},

		{"lu 2 850 lít hôm nay được cấp 1200 L đúng không?", "2 850 lít"},
		{"RL-02 hôm nay được cấp 1200 L, lu 2 850 lít đúng không?", "2 850 lít"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		hoiLaiVe(t, r, c.text, "claimed", "Chưa rõ cách đọc", `"`+c.group+`"`)
	}
}

func TestGroupNghinDifferentChieuHoacNguCanhNoBlocksPhanQuyet(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, prefix string }{
		{"EX-03 hôm nay được cấp 3 850 lít, vậy 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay được cấp 3850 lít, máy chạy 12 000 km đúng không?", ""},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		xacNhan(t, r, c.text, c.prefix)
		if strings.Contains(r.Answer, "không phải") {
			t.Errorf("%q: không được bác con số: %q", c.text, r.Answer)
		}
	}
}

func TestClarifySideGroupNghinNoOanAndNoAdjacentCandidate(t *testing.T) {
	a := newAsk(t)
	text := "RL-02 lu 2 000 km hôm nay được cấp 1200 L đúng không?"
	r := ask(t, a, user("director", ""), text).Response
	xacNhan(t, r, text, "")
	if strings.Contains(r.Answer, "Chưa rõ cách đọc") {
		t.Errorf("%q: nhóm khác chiều đo không phải con số xác nhận, không được hỏi lại về nó: %q", text, r.Answer)
	}
	text = "Máy 03 hôm nay được cấp 3 850 lít đúng không?"
	r = ask(t, a, user("site_engineer", "PRJ-A"), text).Response
	hoiLaiVe(t, r, text, "claimed", "Chưa rõ cách đọc", `"3 850 lít"`)
	if got := candidateIDs(r); len(got) != 0 {
		t.Errorf("%q: hỏi lại về nhóm số không được kể máy ứng viên: %v (%q)", text, got, r.Answer)
	}
}
