package construction_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

func khongPhanQuyet(t *testing.T, r contracts.AskResponse, text string) {
	t.Helper()
	if strings.HasPrefix(r.Answer, "Đúng.") || strings.HasPrefix(r.Answer, "Không.") {
		t.Errorf("%q: không được phán quyết, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
	}
}

func hoiLaiVe(t *testing.T, r contracts.AskResponse, text, missing string, contains ...string) {
	t.Helper()
	hoiLai(t, r, text)
	if r.Clarification == nil || !slices.Contains(r.Clarification.Missing, missing) {
		t.Errorf("%q: câu hỏi lại phải ở khe %q: %+v", text, missing, r.Clarification)
	}
	for _, s := range contains {
		if !strings.Contains(r.Answer, s) {
			t.Errorf("%q: câu hỏi lại thiếu %q: %q", text, s, r.Answer)
		}
	}
}

func TestQueryConfirmDaiLietAdjacentLuaSelectNumberClarify(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 hôm nay được cấp từ 3800 đến 3900 L đúng không?",
		"EX-03 hôm nay được cấp 3800-3900 L đúng không?",
		"EX-03 hôm nay được cấp 3800 - 3900 L đúng không?",
		"EX-03 hôm nay được cấp từ 3 đến 4 m3 đúng không?",
		"EX-03 hôm nay được cấp từ 3800 tới 3900 L đúng không?",
		"EX-03 hôm nay được cấp 3850 chứ không phải 4000 L đúng không?",
		"EX-03 hôm nay được cấp 3850 hay 4000 L đúng không?",
		"EX-03 hôm nay được cấp 4000 hay 3850 L đúng không?",
		"EX-03 hôm nay được cấp 3850 hoặc 4000 L đúng không?",
		"EX-03 hôm nay được cấp 3850 và 4000 L đúng không?",
		"EX-03 hôm nay được cấp 3850 hay 4k đúng không?",

		"EX-03 hôm nay được cấp 3850 L hay 4000 đúng không?",
		"EX-03 hôm nay được cấp 3850 L chứ không phải 4000 đúng không?",
		"EX-03 hôm nay được cấp 3800 L đến 3900 đúng không?",
		"EX-03 hôm nay được cấp 3850 L (hoặc 4000) đúng không?",

		"EX-03 hôm nay được cấp 3850 L, hay 4000 L đúng không?",
		"EX-03 hôm nay được cấp 3850 L, chứ không phải 4000 L đúng không?",
		"EX-03 hôm nay được cấp 3850 L, hoặc 4000 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L, không phải 4000 L đúng không?",

		"EX-03 hom nay duoc cap 3850 hay 4000 L dung khong?",
	} {
		hoiLaiVe(t, ask(t, a, user("director", ""), text).Response, text, "claimed", "con số cần xác nhận")
	}
}

func TestQueryConfirmQuantityByPatternNumberNoThayNumberAllowedHoi(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"Định mức 5.000 L/ngày nên EX-03 hôm nay được cấp 3850 đúng không?",
		"Định mức 5 m3/ca nên EX-03 hôm nay được cấp 3850 đúng không?",
	} {
		hoiLaiVe(t, ask(t, a, user("director", ""), text).Response, text, "claimed")
	}

	for _, c := range []struct{ text, prefix string }{
		{"EX-03 hôm nay được cấp 3850 L/ngày đúng không?", ""},
		{"EX-03 hôm nay được cấp 4000 L/ngày đúng không?", ""},
		{"EX-03 hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay được cấp 3850 đúng không?", ""},
		{"EX-03 hôm nay được cấp 4000 đúng không?", ""},
		{"EX-03 hôm nay được cấp 3,85 m3 đúng không?", "Đúng."},

		{"EX-03 hôm nay được cấp 3850 hay 3850 L đúng không?", ""},
		{"EX-03 hôm nay được cấp 3,85 hay 3,85 m3 đúng không?", ""},
		{"EX-03 hôm nay được cấp 3850 L, hay 3850 L đúng không?", ""},

		{"Đội báo 2k, vậy EX-03 hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{"Kho xuất 4000 L, và EX-03 hôm nay được cấp 3850 L đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.text).Response, c.text, c.prefix)
	}
}

func TestQueryConfirmFromNoiNoBoundaryLabelThanhNumber(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 hôm nay được cấp 3850 L và 2 xe đúng không?",
		"EX-03 hôm nay được cấp 3850 L cho 1 máy đúng không?",
		"EX-03 hôm nay được cấp 3850 L, theo phiếu số 912 đúng không?",
		"EX-03 hôm nay được cấp 3850 L chứ không phải ca 2 đúng không?",
		"EX-03 hôm nay đội 3 và đội 4 được cấp 3850 L đúng không?",
		"EX-03 hôm nay ca 2 hay ca 3 được cấp 3850 L đúng không?",
		"EX-03 hôm nay được cấp 3850 L và phiếu 912 đúng không?",
	} {
		xacNhan(t, ask(t, a, user("director", ""), text).Response, text, "")
	}

	for _, text := range []string{
		"EX-03 hôm nay được cấp 3850 L và 4 bể đúng không?",
		"EX-03 hôm nay được cấp 3850 L cho bể 7 đúng không?",
		"EX-03 hôm nay bể 7 được cấp 3850 L đúng không?",
	} {
		if r := ask(t, a, user("director", ""), text).Response; r.Outcome != contracts.OutcomeClarificationRequired {
			t.Errorf("%q: muốn hỏi lại, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestEllipsisNotExhaustedQuery(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, prefix string }{
		{"Hôm nay EX-03 được cấp 3850 L ... đúng không?", "Đúng."},
		{"Hôm nay EX-03 được cấp 3850 L... đúng không?", "Đúng."},
		{"Hôm nay EX-03 được cấp 4000 L ... đúng không?", "Không."},
		{"Hôm nay EX-03 được cấp 3850 L .... đúng không?", "Đúng."},
		{"Hôm nay EX-03 được cấp 3850 L … đúng không?", "Đúng."},
		{"Hôm nay EX-03 được cấp 3850 ... đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.text).Response, c.text, c.prefix)
	}

	text := "Hôm nay EX-03 được cấp 3850 L. Đúng không?"
	khongPhanQuyet(t, ask(t, a, user("director", ""), text).Response, text)
}

func TestDailyApproxCountNotParsedAsDate(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, period string }{
		{"EX-03 mỗi ngày 3-4 chuyến được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 mỗi ngày 10-12 xe tải đến được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 mỗi ngày 2.5 chuyến được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 hàng ngày 3-4 chuyến được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 một ngày 3-4 chuyến được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 từng ngày 3-4 chuyến được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 mỗi ngày 3-4 chuyến, hôm qua được cấp bao nhiêu dầu?", "ngày 18/10/2026"},
		{"EX-03 mỗi ngày 10-12 xe tải đến, hôm qua được cấp bao nhiêu dầu?", "ngày 18/10/2026"},
		{"EX-03 mỗi ngày 3-4 chuyến, ngày 15/09 được cấp bao nhiêu dầu?", "ngày 15/09/2026"},

		{"EX-03 ngày 15-09 được cấp bao nhiêu dầu?", "ngày 15/09/2026"},
		{"EX-03 ngày 15.09 được cấp bao nhiêu dầu?", "ngày 15/09/2026"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		if r.Outcome == contracts.OutcomeClarificationRequired || !strings.Contains(r.Answer, c.period) {
			t.Errorf("%q: muốn trả lời cho %q, được [%s/%s] %q", c.text, c.period, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestDateDaoSideHoacLeakSingleChutClarify(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, raw string }{
		{"EX-03 10/19 được cấp bao nhiêu dầu?", "10/19"},
		{"EX-03 10/19/26 được cấp bao nhiêu dầu?", "10/19/26"},
		{"EX-03 11/30 được cấp bao nhiêu dầu?", "11/30"},
		{"EX-03 32/10 được cấp bao nhiêu dầu?", "32/10"},
		{"EX-03 35/10 được cấp bao nhiêu dầu?", "35/10"},
		{"EX-03 hôm qua 10/19 được cấp bao nhiêu dầu?", "10/19"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		hoiLai(t, r, c.text)
		if !strings.Contains(r.Answer, c.raw+" không hợp lệ") {
			t.Errorf("%q: câu hỏi lại phải nói rõ %q không hợp lệ: %q", c.text, c.raw, r.Answer)
		}
	}
	for _, text := range []string{
		"EX-03 chạy 24/24 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 hôm nay tỷ lệ 60/40 được cấp bao nhiêu dầu?",
		"Phiếu 12/34 của EX-03 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 hôm nay chạy 45/50 phút được cấp bao nhiêu dầu?",
		"EX-03 hôm nay 30/60 được cấp bao nhiêu dầu?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850 L") || strings.Contains(r.Answer, "không hợp lệ") {
			t.Errorf("%q: muốn RESOLVED 3.850 L, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestQueryProcedurePureIfTwoEntityStillIsQueryProcedure(t *testing.T) {
	a, m := newAskTriThuc(t)

	for _, c := range []struct {
		text     string
		resolved bool
	}{
		{"Khi lệch phiếu kho của EX-03 và RL-02 thì phải làm gì?", true},
		{"Phiếu kho của EX-03 và RL-02 lệch thì phải làm gì?", true},
		{"Quy trình xử lý khi lệch phiếu kho giữa EX-03 và RL-02 là gì?", true},
		{"Thủ tục xin cấp dầu cho dự án A và dự án B?", false},
		{"Việc cấp dầu cho EX-03 và RL-02 thực hiện theo quy trình nào?", false},
		{"Cấp dầu cho dự án A và dự án B cần thủ tục gì?", false},
	} {
		m.Reset()
		r := ask(t, a, user("director", ""), c.text).Response
		if r.Route != contracts.RouteRAG || (c.resolved && r.Outcome != contracts.OutcomeResolved) {
			t.Errorf("%q: muốn RAG (resolved=%v), được [%s/%s] %q", c.text, c.resolved, r.Route, r.Outcome, r.Answer)
		}
	}
	for _, text := range []string{
		"Thủ tục xin cấp dầu cho dự án A và dự án B là gì, mỗi dự án được cấp bao nhiêu?",
		"Khi lệch phiếu kho của EX-03 và RL-02 thì phải làm gì, EX-03 được cấp 3850 L đúng không?",
		"Quy trình định mức cấp dầu cho EX-03 và RL-02 là gì?",
		"Máy 03 và máy 07 được cấp dầu thế nào, quy trình xử lý khi lệch là gì?",
	} {
		m.Reset()
		r := ask(t, a, user("director", ""), text).Response
		hoiLai(t, r, text)
		if m.Calls() != 0 {
			t.Errorf("%q: hỏi lại thì không gọi model, được %d lần", text, m.Calls())
		}
	}
}

func TestAnchorTimeNotYetReadAllowedNoPhanQuyetForPeriodDifferent(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, raw string }{
		{"EX-03 năm 2025 được cấp 3850 L đúng không?", "năm 2025"},
		{"EX-03 tuần 41 được cấp 3850 L đúng không?", "tuần 41"},
		{"EX-03 quý 3 được cấp 3850 L đúng không?", "quý 3"},
		{"EX-03 ngày 12 được cấp 3850 L đúng không?", "ngày 12"},
		{"EX-03 7 ngày qua được cấp 3850 L đúng không?", "7 ngày"},
		{"RL-02 hôm 15 tháng 9 được cấp 1100 L đúng không?", "15"},
		{"EX-03 15 tháng 9 được cấp 3850 L đúng không?", "15"},
		{"EX-03 mùng 5 được cấp 3850 L đúng không?", "mùng 5"},
		{"EX-03 hôm 12 được cấp 3850 L đúng không?", "hôm 12"},
		{"EX-03 tháng 10 ngày 12 được cấp 3850 L đúng không?", "ngày 12"},
		{"EX-03 ngày 12 tháng trước được cấp 3850 L đúng không?", "ngày 12"},
		{"EX-03 tuần 41 tháng 10 được cấp 3850 L đúng không?", "tuần 41"},
		{"EX-03 2 tuần qua được cấp 3850 L đúng không?", "2 tuần"},

		{"EX-03 hôm nay tuần 44 được cấp 3850 L đúng không?", "tuần 44"},
		{"EX-03 hôm nay năm 2025 được cấp 3850 L đúng không?", "năm 2025"},
		{"EX-03 hôm nay quý 3 được cấp 3850 L đúng không?", "quý 3"},
		{"EX-03 hôm nay ngày 12 được cấp 3850 L đúng không?", "ngày 12"},

		{"EX-03 tuan 41 duoc cap 3850 L dung khong?", "tuan 41"},

		{"EX-03 19-10 được cấp 3850 L đúng không?", "19-10"},
		{"EX-03 19-10-26 được cấp 3850 L đúng không?", "19-10-26"},
		{"EX-03 được cấp 3850 L 19-10 đúng không?", "19-10"},
	} {
		hoiLaiVe(t, ask(t, a, user("director", ""), c.text).Response, c.text, "period", c.raw)
	}

	for _, c := range []struct{ text, period string }{
		{"Dự án A tháng 9 năm 2025 được cấp 4600 L đúng không?", "từ 01/09/2025 đến 30/09/2025"},
		{"EX-03 tháng 10 năm 2025 được cấp 3850 L đúng không?", "từ 01/10/2025 đến 31/10/2025"},
		{"EX-03 tháng 10/2025 được cấp 3850 L đúng không?", "từ 01/10/2025 đến 31/10/2025"},
		{"Dự án A tháng 9 năm 2025 được cấp bao nhiêu dầu?", "từ 01/09/2025 đến 30/09/2025"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		khongPhanQuyet(t, r, c.text)
		if r.Outcome != contracts.OutcomeInsufficientEvidence || !strings.Contains(r.Answer, c.period) {
			t.Errorf("%q: muốn INSUFFICIENT_EVIDENCE cho %q, được [%s/%s] %q", c.text, c.period, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestAnchorTimeMatchPeriodReadAllowedStillPhanQuyet(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, prefix string }{
		{"EX-03 hôm nay tuần 43 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 tuần 43 hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay quý 4 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay năm 2026 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay ngày 19 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay tuần 43 được cấp 4000 L đúng không?", "Không."},
		{"EX-03 tháng 10 năm 2026 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 ngày 19 tháng 10 năm 2026 được cấp 3850 L đúng không?", "Đúng."},

		{"EX-03 hôm nay tuần 43 được cấp 3850 đúng không?", ""},
		{"EX-03 hôm nay năm 2026 được cấp 4000 đúng không?", ""},

		{"EX-03 được cấp 3850 tuần này đúng không?", ""},
		{"EX-03 được cấp 4000 tuần này đúng không?", ""},
		{"EX-03 được cấp 500 tuần này đúng không?", ""},
		{"EX-03 được cấp 3850 hôm nay đúng không?", ""},
		{"EX-03 được cấp 3850 tháng 10 đúng không?", ""},
		{"EX-03 xuất kho 3850 hôm nay đúng không?", ""},
		{"EX-03 hôm nay phiếu kho 3850 đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.text).Response, c.text, c.prefix)
	}
}

func TestQueryConfirmNoIfQuantityNaoNoPhanQuyetByNumberLabel(t *testing.T) {
	a := newAsk(t)
	text := "Tuần 43 EX-03 được cấp dầu đúng không?"
	hoiLaiVe(t, ask(t, a, user("director", ""), text).Response, text, "period", "Tuần 43")
	for _, text := range []string{
		"EX-03 hôm nay đã được cấp dầu theo phiếu 912 đúng không?",
		"Dự án A hôm nay có đúng 2 máy được cấp dầu không?",
		"EX-03 hôm nay ca 2 được cấp dầu đúng không?",
		"EX-03 hôm nay đội 3 được cấp dầu đúng không?",
		"EX-03 hôm nay xe số 7 được cấp dầu đúng không?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		khongPhanQuyet(t, r, text)
		if r.Outcome == contracts.OutcomeClarificationRequired {
			t.Errorf("%q: câu rõ nghĩa, không hỏi lại: %q", text, r.Answer)
		}
	}

	for _, c := range []struct{ text, prefix string }{
		{"EX-03 hôm nay được cấp 3850 đúng không?", ""},
		{"EX-03 hôm nay đã nhận 4000 đúng không?", ""},
		{"EX-03 hôm nay được cấp dầu 3850 đúng không?", "Đúng."},
		{"EX-03 hôm nay ca 2 được cấp 3850 đúng không?", ""},
		{"EX-03 hôm nay phiếu 912 cấp 4000 đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.text).Response, c.text, c.prefix)
	}
}

func TestQuantityDocumentDecoratedAndLabelUnitBlocked(t *testing.T) {
	for _, body := range []string{
		"Định mức cấp phát cho máy xúc: **4.000** lít mỗi ca.",
		"Định mức cấp phát cho máy xúc: `4.000` lít mỗi ca.",
		"Định mức cấp phát cho máy xúc: <b>4.000</b> lít mỗi ca.",
		"Định mức cấp phát cho máy xúc: *4.000* *lít* mỗi ca.",
		"Định mức cấp phát cho máy xúc là 4.000 (đơn vị: lít) mỗi ca.",
		"Định mức cấp phát cho máy xúc là 4.000 (ĐVT: lít) mỗi ca.",
		"Định mức cấp phát cho máy xúc là 4.000 (tính bằng lít) mỗi ca.",

		"| Định mức cấp phát máy xúc | 4.000 | lít/ca |",
		"Định mức cấp phát cho máy xúc: 4.000, lít, mỗi ca.",
	} {
		a := askVoiTaiLieu(t, body, &models.Extractive{})
		r := ask(t, a, user("director", ""), "Tài liệu định mức cấp phát cho máy xúc nói gì?").Response
		if r.Outcome != contracts.OutcomeSystemFailure || strings.Contains(r.Answer, "4.000") {
			t.Errorf("%q: lượng của tài liệu lọt ra: [%s] %q", body, r.Outcome, r.Answer)
			continue
		}
		if !violationValidators(r)["knowledge_quantity_independent/QUANTITY_FROM_DOCUMENT"] {
			t.Errorf("%q: lớp kiểm độc lập phải bắt, được %v", body, violationValidators(r))
		}
	}

	for _, body := range []string{
		"| Bước | 24 | giờ |",
		"Biên bản đối soát lập trong vòng **24** giờ.",
		"1. **Bước 2** Lập biên bản đối soát trong vòng 24 giờ.",
	} {
		a := askVoiTaiLieu(t, body, &models.Extractive{})
		r := ask(t, a, user("director", ""), hoiQuyTrinh).Response
		if r.Outcome != contracts.OutcomeResolved || !r.Verdict.Pass {
			t.Errorf("%q: muốn RESOLVED, được [%s] %q (vi phạm %+v)", body, r.Outcome, r.Answer, r.Verdict.Violations)
		}
	}
}

func TestNumberCapStartClauseNoNoiStillIsNumberCanhTranh(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 hôm nay được cấp; 4000 rồi 3850 L đúng không?",
		"EX-03 hôm nay được cấp. 4000 rồi 3850 L đúng không?",
	} {
		hoiLaiVe(t, ask(t, a, user("director", ""), text).Response, text, "claimed")
	}
}

func TestClarifySideAnchorTimeNoAdjacentCandidateAndRejectsChange(t *testing.T) {
	a := newAsk(t)
	text := "Máy 03 tuần 41 được cấp 3850 L đúng không?"
	r := ask(t, a, user("site_engineer", "PRJ-A"), text).Response
	hoiLaiVe(t, r, text, "period", "tuần 41")
	if got := candidateIDs(r); len(got) != 0 {
		t.Errorf("%q: hỏi lại về mốc thời gian không được kể máy ứng viên: %v (%q)", text, got, r.Answer)
	}
	text = "EX-03 tuần 41 được cấp 3850 L (tuần 41) đúng không?"
	r = ask(t, a, user("director", ""), text).Response
	hoiLaiVe(t, r, text, "period", "tuần 41")
	if n := strings.Count(r.Answer, "tuần 41"); n != 1 {
		t.Errorf("%q: mốc viết hai lần chỉ được kê một lần, được %d lần: %q", text, n, r.Answer)
	}
	text = "EX-03 19-10 được cấp 3850 đúng không?"
	r = ask(t, a, user("director", ""), text).Response
	hoiLaiVe(t, r, text, "period", "19-10")
	if slices.Contains(r.Clarification.Missing, "claimed") {
		t.Errorf("%q: các số của ngày 19-10 không phải con số xác nhận thứ hai: %+v", text, r.Clarification)
	}
}
