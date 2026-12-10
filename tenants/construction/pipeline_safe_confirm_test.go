package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestQueryConfirmMultipleNumberNoPhanQuyetInvalid(t *testing.T) {
	a := newAsk(t)
	for _, q := range []string{
		"Định mức 5.000 L nên EX-03 hôm nay được cấp 3850 đúng không?",
		"Bồn chứa 10 m3 nên EX-03 hôm nay được cấp 3850 đúng không?",
		"Định mức 5.000 lít mỗi ngày nên EX-03 hôm nay được cấp 3850 đúng không?",
		"EX-03 hôm nay được cấp 3800 ~ 3900 L đúng không?",
		"EX-03 hôm nay được cấp 3850 chứ ko phải 4000 L đúng không?",
		"EX-03 đội báo 3850 L hoặc 4000 hôm nay đúng không?",
		"EX-03 được cấp 4000 L hay 3850 hôm nay đúng không?",
	} {
		r := ask(t, a, user("director", ""), q).Response
		if strings.HasPrefix(r.Answer, "Không.") || r.Outcome != contracts.OutcomeClarificationRequired {
			t.Errorf("%q: muốn hỏi lại (không phán quyết thay người hỏi), được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestQueryConfirmAnchorNotYetReadAllowedThenClarify(t *testing.T) {
	a := newAsk(t)
	for _, q := range []string{
		"Quý 3 dự án A được cấp 4600 L đúng không?",
		"Tuần 41 máy xúc EX-03 được cấp 3850 L đúng không?",
		"EX-03 tuần thứ 41 được cấp 3850 L đúng không?",
		"EX-03 ngày số 12 được cấp 3850 L đúng không?",
		"EX-03 tháng 9 2025 được cấp 3500 L đúng không?",
		"Hôm 15 máy xúc 03 đã nhận 3850 L đúng không?",
		"EX-03 15 thg 9 được cấp 3850 L đúng không?",

		"RL-02 phiếu 20-9 được cấp 1100 L đúng không?",
		"EX-03 phiếu 15-9 được cấp 3500 L đúng không?",
		"EX-03 đợt 12-10 được cấp 3850 L đúng không?",
		"EX-03 hôm nay theo phiếu 12-10 được cấp 3850 L đúng không?",
	} {
		r := ask(t, a, user("director", ""), q).Response
		if r.Outcome != contracts.OutcomeClarificationRequired {
			t.Errorf("%q: muốn hỏi lại mốc thời gian, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestQueryConfirmSingleSideStillPhanQuyet(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ q, prefix string }{
		{"EX-03 hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay được cấp 4000 L đúng không?", "Không."},
		{"EX-03 hôm nay được cấp 3850 đúng không?", ""},
		{"EX-03 hôm nay theo phiếu 912 được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay ca 2 được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay theo phiếu 12-45 được cấp 3850 L đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.q).Response, c.q, c.prefix)
	}
}

func TestQueryConfirmNumberNoiAfterQuantityValidSharedUnit(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ q, prefix string }{
		{"EX-03 hôm nay được cấp 3,85 m3 hay 3,85 đúng không?", ""},
		{"EX-03 hôm nay được cấp 3,85 m3 (hoặc 3,85) đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.q).Response, c.q, c.prefix)
	}
	q := "EX-03 hôm nay được cấp 3,85 m3 hay 3,85 bể đúng không?"
	if r := ask(t, a, user("director", ""), q).Response; r.Outcome != contracts.OutcomeClarificationRequired {
		t.Errorf("%q: muốn hỏi lại (3,85 bể là số đếm, không nối vào m3), được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
	}
}
