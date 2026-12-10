package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func verdictOf(answer string) string {
	for _, v := range []string{"Đúng.", "Không."} {
		if strings.HasPrefix(answer, v) {
			return v
		}
	}
	return ""
}

func noVerdictOK(t *testing.T, q string, r contracts.AskResponse) {
	t.Helper()
	switch r.Outcome {
	case contracts.OutcomeResolved, contracts.OutcomeClarificationRequired, contracts.OutcomeInsufficientEvidence:
	default:
		t.Errorf("%q: không phán quyết thì phải trả số / hỏi lại / thiếu bằng chứng, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
	}
}

func TestQueryProbeConfirmNoPhanQuyetInvalid(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ q, right string }{
		{"Định mức 5000 L, vậy EX-03 hôm nay được cấp con số 3850 đúng không?", "Đúng."},
		{"EX-03 hôm nay được cấp con số 4000 đúng không, kho xuất 3850 L?", "Không."},
		{"EX-03 hôm nay được cấp 3850 L, tại bể 7 đúng không?", ""},
		{"EX-03 hôm nay đã được cấp dầu theo chứng từ 912 đúng không?", ""},
		{"EX-03 hôm nay kho 2 được cấp dầu đúng không?", ""},
		{"Dự án A Q3 được cấp 4600 L đúng không?", ""},
		{"EX-03 tuần44 được cấp 3850 L đúng không?", ""},
		{"Định mức 5000 L, vậy EX-03 hôm nay được cấp 3850 kg đúng không?", ""},
		{"EX-03 hôm nay không được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay được cấp trên 3000 L đúng không?", "Đúng."},
		{"Cho hỏi 15-9 máy xúc EX-03 được cấp 3,5 m3 phải không?", ""},
		{"EX-03 15th Sep được cấp 3850 L đúng không?", ""},
		{"EX-03 ngày 12 ca 2 được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay ca 2 được cấp 3850 L đúng không?", ""},
		{"EX-03 sáng nay được cấp 3850 L đúng không?", ""},
	} {
		r := ask(t, a, user("director", ""), c.q).Response
		switch v := verdictOf(r.Answer); {
		case v == "":
			noVerdictOK(t, c.q, r)
		case v != c.right:
			t.Errorf("%q: phán quyết SAI %q (đúng: %q hoặc không phán quyết): %q", c.q, v, c.right, r.Answer)
		}
	}
}

func TestGatePhanQuyetCumIsLamLostPhanQuyet(t *testing.T) {
	a := newAsk(t)
	bases := []struct{ head, tail, verdict string }{
		{"EX-03 hôm nay", "được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay", "được cấp 4000 L đúng không?", "Không."},
		{"EX-03 hôm nay", "được cấp 4k dầu đúng không?", "Không."},
	}
	inserts := []string{
		"tại bể 7", "theo chứng từ 912", "kho 2", "ca 2", "buổi sáng", "đợt 3", "lần 2",
		"không", "chưa", "theo ERP", "đội báo", "cảm biến đo", "theo hoá đơn",
		"trên", "dưới", "hơn", "ít nhất", "tổng cộng", "trung bình", "mỗi ngày",
		"xyzzy", "riêng phần dầu xe bồn", "Q3", "tuần44", "15th",
	}
	for _, b := range bases {
		base := b.head + " " + b.tail
		if v := verdictOf(ask(t, a, user("director", ""), base).Response.Answer); v != b.verdict {
			t.Fatalf("câu gốc %q: muốn %q, được %q — tính chất không kiểm được", base, b.verdict, v)
		}
		for _, ins := range inserts {
			q := b.head + " " + ins + " " + b.tail
			r := ask(t, a, user("director", ""), q).Response
			if v := verdictOf(r.Answer); v != "" {
				t.Errorf("%q: chen %q mà vẫn phán quyết %q: %q", q, ins, v, r.Answer)
				continue
			}
			noVerdictOK(t, q, r)
		}
	}
}

func TestGatePhanQuyetFromDuplicateComputeKeepsPhanQuyet(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ q, verdict string }{
		{"Cho hỏi EX-03 hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay đã được cấp 4000 L đúng không ạ?", "Không."},
		{"Hôm nay máy xúc EX-03 được cấp 3.850 lít dầu phải không?", "Đúng."},
		{"Vậy EX-03 hôm nay có được cấp 4000 L đúng không?", "Không."},
		{"EX-03 hôm nay được cấp 3850 L, đúng không?", "Đúng."},
	} {
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != c.verdict || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: muốn RESOLVED %q, được [%s/%s] %q", c.q, c.verdict, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestGatePhanQuyetSourceAndNguCanh(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ q, verdict string }{
		{"Phiếu xuất kho ghi 3.850 L dầu cho EX-03 hôm nay đúng không?", "Đúng."},
		{"EX-03 ngày 19/10 phiếu xuất kho 4.000 L dầu đúng không?", "Không."},
		{"EX-03 hôm nay kho xuất ERP 3.900 L dầu đúng không?", ""},
		{"Hôm nay EX-03: phiếu kho 3.850 L, ERP 3.900 L, đội báo 4.000 L, vậy EX-03 được cấp 4.000 L dầu đúng không?", "Không."},
		{"Không tính ERP, EX-03 hôm nay được cấp 3850 L đúng không?", ""},
		{"Hôm nay ca 2 báo 2k, vậy EX-03 được cấp 3850 L đúng không?", ""},
		{"Phiếu kho 912, vậy EX-03 hôm nay được cấp 3850 L đúng không?", ""},
	} {
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != c.verdict || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: muốn RESOLVED %q, được [%s/%s] %q", c.q, c.verdict, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestGatePhanQuyetPatternNoPhanQuyet(t *testing.T) {
	a := newAsk(t)
	q := "EX-03 hôm nay được cấp 3850 L tại bể A đúng không?"
	r := ask(t, a, user("director", ""), q).Response
	if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850 L") || !strings.Contains(r.Answer, "Chưa kết luận") ||
		strings.Contains(r.Answer, "Đúng.") || strings.Contains(r.Answer, "Không.") || strings.Contains(r.Answer, "bể A") {
		t.Errorf("%q: muốn trả số 3.850 L + mẩu chưa kết luận, không phán quyết, không chép chữ người hỏi — được [%s] %q", q, r.Outcome, r.Answer)
	}
}

func TestCongPhanQuyetChieuChuaGiai(t *testing.T) {
	a := newAsk(t)
	for _, q := range []string{
		"EX-03 hôm nay tổng 3850 L dầu đúng không?",
		"EX-03 được cấp 3850 L dầu đúng không?",
		"EX-03 hôm nay được cấp khoảng 4000 L đúng không?",
	} {
		r := ask(t, a, user("director", ""), q).Response
		if v := verdictOf(r.Answer); v != "" || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: muốn RESOLVED không phán quyết, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestGatePhanQuyetAuditChangeKhang(t *testing.T) {
	std, low := newAsk(t), newAskFacts(t, "seed/facts-nguon-thap.yaml")
	for _, c := range []struct {
		q   string
		low bool
	}{
		{q: "Dự án A hôm nay được cấp 5050 L, vậy EX-03 được cấp 3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L, vậy dự án A được cấp 5050 L đúng không?"},
		{q: "Dự án A hôm nay được cấp 3850 L cho EX-03 đúng không?"},
		{q: "Cầu A (EX-03) hôm nay được cấp 3850 L đúng không?"},
		{q: "Hôm nay dự án A được cấp 5050 L. EX-03 được cấp 5050 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L đúng không, dự án A 3850 L đúng không?"},
		{q: "EX-03 của dự án B hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L cho dự án B đúng không?"},
		{q: "Lu 02 hôm nay được cấp 1,2 đúng không?"},
		{q: "Lu 02 hôm nay được cấp 1,200 khối đúng không?"},
		{q: "EX-03 hôm nay được cấp 3.850 m3 đúng không?"},
		{q: "EX-03 hom nay duoc cap co 4k dung khong?"},
		{q: "EX-03 hom nay duoc cap do 4000 L dung khong?"},
		{q: "EX-03 hom nay co the duoc cap 3850 L dung khong?"},
		{q: "Du an A dau thang 9 duoc cap 4600 L dung khong?"},
		{q: "EX-03 dau nam nay duoc cap 7350 L dung khong?"},
		{q: "Dự án A tuần 15/9 được cấp 4600 L đúng không?"},
		{q: "EX-03 hôm nay phiếu xuất kho ghi 3900 L đúng không?", low: true},
		{q: "EX-03 hôm nay phiếu kho ghi 3900 L đúng không?", low: true},
		{q: "EX-03 hôm nay báo cáo ngày ghi 4000 L đúng không?", low: true},
		{q: "EX-03 hôm nay được cấp –3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp —3850 L đúng không?"},
		{q: "Làm gì có, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Khi lệch, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L khối lượng đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L PX-0913 đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L 25.000 đồng đúng không?"},
		{q: "EX-03 hôm nay được cấp 3.850 đúng không?"},
	} {
		a := std
		if c.low {
			a = low
		}
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != "" || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: muốn trả số, KHÔNG phán quyết — được [%s] %q", c.q, r.Outcome, r.Answer)
		}
	}
	for _, c := range []struct {
		q, want string
		low     bool
	}{
		{q: "Máy 03 của dự án A hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 của dự án A hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Dự án A hôm nay được cấp 3850 L đúng không?", want: "Không."},
		{q: "EX-03 hôm nay phiếu xuất kho ghi 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay ERP ghi được cấp 3900 L đúng không?", want: "Đúng.", low: true},
		{q: "Lu rung 02 hôm nay được cấp 1,2 m3 đúng không?", want: "Đúng."},
		{q: "Đội báo 2k, vậy EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L có đúng không?", want: "Đúng."},
	} {
		a := std
		if c.low {
			a = low
		}
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != c.want {
			t.Errorf("%q: muốn %q — được [%s] %q", c.q, c.want, r.Outcome, r.Answer)
		}
	}
}

func TestGatePhanQuyetAuditChangeKhangRound2(t *testing.T) {
	std := newAsk(t)
	tiers := newAskWith(t, "seed/entities-bon-tang.yaml", "seed/facts-nguon-thap.yaml")
	for _, q := range []string{
		"EX-03 hôm nay được cấp 3850 L, dự án A 3850 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L; dự án A cấp 3850 L; đúng không?",
		"EX-03 hôm nay được cấp 3850 L (dự án A 3850 L) đúng không?",
		"EX-03 hôm nay được cấp 3850 L, 3850 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L, dự án A đúng không?",
		"Lu 02 hôm nay được cấp dầu 1,2 đúng không?",
		"EX-03 hôm nay tháng 10 được cấp 3850 L đúng không?",
	} {
		r := ask(t, std, user("director", ""), q).Response
		if v := verdictOf(r.Answer); v != "" || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: muốn trả số, KHÔNG phán quyết — được [%s] %q", q, r.Outcome, r.Answer)
		}
	}
	for _, c := range []struct {
		q, want string
		tiers   bool
	}{
		{q: "EX-03 hôm nay được cấp 3850 L (3850 lít) đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp dầu 3850 đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3.850 L đúng không?", want: "Đúng."},
		{q: "EX-03 của công ty ABC hôm nay được cấp 3900 L đúng không?", want: "Đúng.", tiers: true},
	} {
		a := std
		if c.tiers {
			a = tiers
		}
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != c.want {
			t.Errorf("%q: muốn %q — được [%s] %q", c.q, c.want, r.Outcome, r.Answer)
		}
	}
}

func TestGatePhanQuyetAuditLane3(t *testing.T) {
	std := newAsk(t)
	tiers := newAskWith(t, "seed/entities-bon-tang.yaml", "seed/facts-nguon-thap.yaml")
	for _, c := range []struct {
		q     string
		tiers bool
	}{
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A được cấp 5050 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A được cấp 3850 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A 5050 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L! Dự án A 3850 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L\nDự án A được cấp 3850 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp bao nhiêu dầu? Dự án A được cấp 3850 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3900 L. Công ty ABC 3900 L, đúng không?", tiers: true},

		{q: "EX-03 hôm nay được cấp 3850 L (3850 L của dự án A) đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L (3850 L cho dự án A) đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L 3850 L của dự án A đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L: dự án A đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L, dự án A, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L - dự án A đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L đúng không, dự án A?"},
		{q: "EX-03 hôm nay được cấp 3900 L (3900 L của công ty ABC) đúng không?", tiers: true},

		{q: "EX-03, dự án A đúng không, hôm nay được cấp 3850 L?"},
		{q: "EX-03 hôm nay, dự án A đúng không, được cấp 3850 L?"},

		{q: "EX-03 hôm nay được cấp 5050 L của dự án A đúng không?"},
		{q: "EX-03 hôm nay được cấp 5050 L (dự án A) đúng không?"},
	} {
		a := std
		if c.tiers {
			a = tiers
		}
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != "" || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: chủ thể của câu hỏi chưa giải, muốn trả số, KHÔNG phán quyết — được [%s] %q", c.q, r.Outcome, r.Answer)
		}
	}
	for _, c := range []struct{ q, want string }{
		{q: "Dự án A hôm nay được cấp 5050 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp dầu 3,85k đúng không?", want: "Đúng."},
		{q: "Lu 02 hôm nay được cấp 1,2 nghìn dầu đúng không?", want: "Đúng."},

		{q: "EX-03 hôm nay (được cấp 3850 L) 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L (3850 lít) (3850 L) đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L\n3850 L đúng không?", want: ""},
		{q: "EX-03 hôm nay được cấp dầu 3.850 đúng không?", want: ""},

		{q: "EX-03 hôm nay được cấp dầu 3,85K đúng không?", want: "Đúng."},
		{q: "Lu 02 hôm nay được cấp dầu 1,2k5 đúng không?", want: ""},
		{q: "EX-03 hôm nay được cấp dầu 3,5k35 đúng không?", want: ""},

		{q: "EX-03 hôm nay được cấp 3850 L (máy xúc EX-03) đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L máy 03 đúng không?", want: "Đúng."},
	} {
		r := ask(t, std, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != c.want {
			t.Errorf("%q: muốn %q — được [%s] %q", c.q, c.want, r.Outcome, r.Answer)
		}
	}
}

func TestGatePhanQuyetRound5(t *testing.T) {
	std := newAsk(t)
	tiers := newAskWith(t, "seed/entities-bon-tang.yaml", "seed/facts-nguon-thap.yaml")
	for _, c := range []struct {
		q     string
		tiers bool
	}{

		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A, 5050 L đúng không?"},
		{q: "EX-03: dự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 - dự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 (dự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 [dự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03\ndự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03,dự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3900 L. Công ty ABC, 5000 L đúng không?", tiers: true},
		{q: "EX-03: chương trình quốc lộ hôm nay được cấp 3900 L đúng không?", tiers: true},

		{q: "EX-03 hôm nay được cấp 3850 L. Dự án, 5050 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Công trình, 5050 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án, 3850 L đúng không?"},

		{q: "EX-03 hôm nay được cấp 3850 L. Máy 03 được cấp 3000 L, đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Máy 03, 3000 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Máy 03 3850 L, đúng không?"},

		{q: "EX-03 hôm nay được cấp 3850 L. ERP, 3900 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. ERP, 3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Định mức, 5000 L đúng không?"},
		{q: "ERP, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Đội báo, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03 hôm nay đội báo, được cấp 3850 L đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L. Đội báo, 4000 L được cấp đúng không?"},
		{q: "Định mức, hôm nay được cấp 3850 L cho EX-03 đúng không?"},
		{q: "Hôm nay EX-03 được cấp bao nhiêu dầu? Bảng tổng hợp, 3850 L đúng không?"},

		{q: "Ngày 19/10, ERP, EX-03 được cấp 3900 L đúng không?"},
		{q: "ERP ngày 19/10, EX-03 được cấp 3900 L đúng không?"},
		{q: "Hôm nay, ERP, EX-03 được cấp 3900 L đúng không?"},
		{q: "ERP ghi, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Cho hỏi, ERP, EX-03 hôm nay được cấp 3900 L đúng không?"},

		{q: "Dầu ERP, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Ngày 19/10, dầu ERP, EX-03 được cấp 3900 L đúng không?"},
		{q: "Dầu đội báo, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Kho xuất, ERP, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Phiếu xuất kho, ERP, EX-03 hôm nay được cấp 3850 L đúng không?"},

		{q: "Phiếu kho, EX-03 hôm nay được cấp 3900 L đúng không?", tiers: true},

		{q: "EX-03 hôm nay phiếu kho, được cấp 3900 L đúng không?", tiers: true},

		{q: "Bao nhiêu ERP, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "ERP bao nhiêu, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "ERP ghi bao nhiêu, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Dự án ERP, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Dầu ERP. EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "ERP.\nEX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "ERP: bao nhiêu? EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Đội báo. EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Bao nhiêu định mức, vậy EX-03 hôm nay được cấp 3850 L đúng không?"},

		{q: "ERP 8h, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "ERP ngày 19/10 tuần 43, EX-03 được cấp 3900 L đúng không?"},
		{q: "ERP hôm nay tuần 43, EX-03 được cấp 3900 L đúng không?"},
		{q: "Đội báo ngày 19/10 tuần 43, EX-03 được cấp 4000 L đúng không?"},
		{q: "ERP 2 ca, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "ERP 5 người, EX-03 hôm nay được cấp 3900 L đúng không?"},

		{q: "Lu 02 hôm nay được cấp một nghìn hai lẻ lít dầu đúng không?"},
		{q: "EX-03 hôm nay được cấp bốn nghìn lẻ lít dầu đúng không?"},
		{q: "Lu 02 hôm nay được cấp mười hai trăm lít dầu đúng không?"},

		{q: "Dầu ERP 19-10, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Dầu ERP 19-10, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Dầu đội báo 43, EX-03 hôm nay được cấp 4000 L đúng không?"},
		{q: "ERP, đội báo 4000 L, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "ERP, hoá đơn 4100 L, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Đội báo, ERP 3900 L, EX-03 hôm nay được cấp 4000 L đúng không?"},

		{q: "ERP, phiếu xuất kho 3850 L, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Đội báo, phiếu xuất kho 3850 L, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Hoá đơn, phiếu xuất kho 3850 L, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "Đội báo, ERP 3900 L, EX-03 hôm nay được cấp 3900 L đúng không?", tiers: true},
		{q: "ERP mười chín, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "ERP mười chín, EX-03 hôm nay được cấp 3900 L đúng không?"},
		{q: "Dầu ERP bốn mươi ba, EX-03 hôm nay được cấp 3850 L đúng không?"},
		{q: "ERP hai chục, EX-03 hôm nay được cấp 3850 L đúng không?"},

		{q: "Lu 02 hôm nay được cấp một nghìn hai lít dầu đúng không?"},
		{q: "EX-03 hôm nay được cấp ba nghìn tám lít dầu đúng không?"},
		{q: "EX-03 hôm nay được cấp ba nghìn tám rưỡi lít dầu đúng không?"},

		{q: "EX-03 ngày 19/10 được cấp 3850 L, máy 03 đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L; máy 03 đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L - máy 03 đúng không?"},
		{q: "EX-03 hôm nay được cấp 3850 L: máy 03 đúng không?"},
		{q: "EX-03, (máy 03) hôm nay được cấp 3850 L đúng không?"},
		{q: "Máy 03 hôm nay được cấp 3850 L, EX-03 đúng không?"},

		{q: "EX-03 hôm nay được cấp của dự án A 3850 L đúng không?"},
		{q: "EX-03: dự án A của chương trình quốc lộ hôm nay được cấp 3900 L đúng không?", tiers: true},

		{q: "EX-03 dự án A hôm nay được cấp 3850 L đúng không?"},
		{q: "EX-03, dự án A, hôm nay được cấp 3850 L, đúng không?"},
		{q: "EX-03 hôm nay Máy 03 được cấp 3850 L đúng không?"},
	} {
		a := std
		if c.tiers {
			a = tiers
		}
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != "" || r.Outcome != contracts.OutcomeResolved {
			t.Errorf("%q: claim chưa giải, muốn trả số, KHÔNG phán quyết — được [%s] %q", c.q, r.Outcome, r.Answer)
		}
	}
	for _, c := range []struct {
		q, want string
		tiers   bool
	}{

		{q: "EX-03 của dự án A hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 của dự án A hôm nay được cấp 5050 L đúng không?", want: "Không."},
		{q: "EX-03 của dự án A của chương trình quốc lộ hôm nay được cấp 3900 L đúng không?", want: "Đúng.", tiers: true},

		{q: "EX-03 ngày 19/10 được cấp 3850 L máy 03 đúng không?", want: "Đúng."},
		{q: "EX-03 ngày 19/10/2026 được cấp 3850 L máy 03 đúng không?", want: "Đúng."},
		{q: "EX-03 ngày 19.10 được cấp 3850 L máy 03 đúng không?", want: "Đúng."},
		{q: "EX-03 của dự án A ngày 19/10 được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "Định mức 5000 L, vậy EX-03 của dự án A hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "ERP ghi 3900 L, vậy EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Đội báo 4000 L, vậy EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Đội báo 4 khối, vậy EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Đội báo bốn ngàn, vậy EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "EX-03 hôm nay được cấp bao nhiêu? 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L, 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp dầu. Được cấp, 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L. Phiếu kho, 3850 L đúng không?", want: "Đúng."},

		{q: "Hôm nay EX-03 được cấp bao nhiêu dầu? Phiếu xuất kho, 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L. Phiếu xuất kho, 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L. Phiếu xuất kho, 3900 L đúng không?", want: "Không."},
		{q: "Phiếu xuất kho, EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Phiếu xuất kho ngày 19/10, EX-03 được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "Dầu, EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Kho xuất, EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Phiếu xuất kho, dầu, EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "Hôm nay, EX-03 được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Cho hỏi, EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "Đội báo hai nghìn tám lít, vậy EX-03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Máy 03 được cấp 3000 L. EX-03 hôm nay được cấp 3850 L, đúng không?", want: "Đúng."},
		{q: "Máy 03 được cấp 3000 L. EX-03 hôm nay được cấp 4000 L, đúng không?", want: "Không."},

		{q: "EX-03 CỦA dự án A hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp 3850 L, EX-03 (máy 03) đúng không?", want: "Đúng."},

		{q: "EX-03 (dự án A) hôm nay được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "Máy 03 (EX-03) hôm nay được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "EX-03 hôm nay đội báo 3k, vậy được cấp 3850 L đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay ERP ghi 3900 L, vậy được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "Dự án A máy 03 hôm nay được cấp 3850 L đúng không?", want: "Đúng."},

		{q: "Lu 02 hôm nay được cấp một nghìn hai trăm lít dầu đúng không?", want: "Đúng."},
		{q: "Lu 02 hôm nay được cấp một nghìn không trăm linh hai lít dầu đúng không?", want: "Không."},
		{q: "EX-03 hôm nay được cấp ba nghìn tám trăm năm mươi lít dầu đúng không?", want: "Đúng."},
		{q: "EX-03 hôm nay được cấp hai nghìn rưỡi lít dầu đúng không?", want: "Không."},
	} {
		a := std
		if c.tiers {
			a = tiers
		}
		r := ask(t, a, user("director", ""), c.q).Response
		if v := verdictOf(r.Answer); v != c.want {
			t.Errorf("%q: muốn %q — được [%s] %q", c.q, c.want, r.Outcome, r.Answer)
		}
	}
}
