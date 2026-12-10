package construction_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
)

func xacNhan(t *testing.T, r contracts.AskResponse, text, prefix string) {
	t.Helper()
	if r.Outcome != contracts.OutcomeResolved || verdictOf(r.Answer) != prefix {
		t.Errorf("%q: muốn RESOLVED %q…, được [%s/%s] %q", text, prefix, r.Route, r.Outcome, r.Answer)
	}
}

func TestQueryConfirmIsDanhNumberNotNumberManualTwo(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct {
		who          contracts.Principal
		text, prefix string
	}{

		{user("site_engineer", "PRJ-A"), "Máy 03 hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{user("site_engineer", "PRJ-A"), "Máy 03 hôm nay được cấp 4000 L đúng không?", "Không."},

		{user("director", ""), "Máy 03 của dự án A hôm nay được cấp 3850 L đúng không?", "Đúng."},

		{user("director", ""), "EX-03 (máy 03) hôm nay được cấp 3850 L đúng không?", "Đúng."},
		{user("director", ""), "EX-03 (máy xúc 03) hôm nay được cấp 3850 L đúng không?", "Đúng."},

		{user("director", ""), "Máy xúc 03 hôm nay được cấp 3850 L đúng không?", "Đúng."},

		{user("site_engineer", "PRJ-A"), "Máy 03 hôm nay được cấp 3850 đúng không?", ""},
		{user("director", ""), "Máy 03 của dự án A hôm nay được cấp 3850 đúng không?", ""},
		{user("director", ""), "EX-03 hôm nay được cấp 3850 đúng không?", ""},
		{user("director", ""), "EX-03 (máy 03) hôm nay được cấp 3850 đúng không?", ""},
		{user("director", ""), "EX-03 (máy xúc 03) hôm nay được cấp 4000 đúng không?", ""},
	} {
		xacNhan(t, ask(t, a, c.who, c.text).Response, c.text, c.prefix)
	}
}

func TestClarifyNumberNoAdjacentCandidateEntity(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct {
		who  contracts.Principal
		text string
	}{
		{user("site_engineer", "PRJ-A"), "Máy 03 hôm nay được cấp 3850 L và 4000 L đúng không?"},
		{user("director", ""), "Máy 03 của dự án A hôm nay được cấp 3850 L và 4000 L đúng không?"},
	} {
		r := ask(t, a, c.who, c.text).Response
		hoiLai(t, r, c.text)
		if got := candidateIDs(r); len(got) != 0 {
			t.Errorf("%q: hỏi lại về con số không được kể máy ứng viên: %v (%q)", c.text, got, r.Answer)
		}
		if !strings.Contains(r.Answer, "con số cần xác nhận") {
			t.Errorf("%q: câu hỏi lại phải nói đang hỏi con số: %q", c.text, r.Answer)
		}
	}
}

func TestQueryConfirmWithNumberCapDifferentStillAnswer(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, prefix string }{
		{"EX-03 tháng 10 năm 2026 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 ca 2 hôm nay được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay đổ dầu 2 lần tổng 3850 L đúng không?", ""},
		{"Phiếu số 912 ghi EX-03 hôm nay được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay tuần 43 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay được cấp 3850 L cho 1 máy đúng không?", ""},
		{"EX-03 ngày 19 tháng 10 được cấp 3850 L đúng không?", "Đúng."},
		{"EX-03 hôm nay ca 2 được cấp 4000 L đúng không?", ""},

		{"EX-03 hôm nay được cấp 3850 L đúng không? (phiếu 912)", ""},
		{"EX-03 hôm nay được cấp 3850 L đúng không? Tôi cần trả lời trong 2 phút.", ""},
		{"EX-03 hôm nay được cấp 3850 L đúng không? Đội 3 báo vậy.", ""},
		{"EX-03 hôm nay được cấp 3850 L đúng không, theo phiếu số 912?", ""},
		{"EX-03 hôm nay được cấp 3850 L đúng không? Ca 2 báo vậy.", ""},
		{"EX-03 hôm nay được cấp 3850 L đúng không? Máy chạy 2 ca.", ""},

		{"EX-03 chạy 7h hôm nay được cấp 3850 L đúng không?", ""},
		{"EX-03 hôm nay chạy 2 ca được cấp 3850 L đúng không?", ""},

		{"EX-03 hôm nay được cấp 3850 L đúng không? Tôi nhớ 3850 L.", ""},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.text).Response, c.text, c.prefix)
	}
}

func TestQueryConfirmTwoNumberStillClarifyWhenNumberCapWithSection(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 ca 2 hôm nay được cấp 3850 L đúng không, hay 4k?",
		"EX-03 hôm nay năm 2026 được cấp 3850 L và 4000 L đúng không?",
		"EX-03 hôm nay được cấp 3850 đúng không, 4 m3 thì sao?",
		"EX-03 hôm nay được cấp 3850 đúng không, 4000 thì sao?",

		"EX-03 hôm nay được cấp 3850 L đúng không, 4000 thì sao?",
		"EX-03 hôm nay được cấp 3850 L đúng không? 4000 thì sao?",
		"EX-03 hôm nay được cấp; 4000 hay 3850 L đúng không?",

		"EX-03 hôm nay được cấp 3850 đúng không? Còn 4000 thì sao?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		hoiLai(t, r, text)
		if r.Clarification == nil || !slices.Contains(r.Clarification.Missing, "claimed") {
			t.Errorf("%q: câu hỏi lại phải ở khe claimed: %+v", text, r.Clarification)
		}
	}
}

func TestQueryConfirmTwoNumberWithStartPhayBeforeCumConfirm(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 hôm nay được cấp 3850 L và 4000 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L hay 4000 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L, 4000 L, 4100 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L chứ không phải 4000 L, đúng không?",
		"EX-03 hôm nay được cấp 3850 L hay 4000 L, phải không?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		hoiLai(t, r, text)
		if r.Clarification == nil || !slices.Contains(r.Clarification.Missing, "claimed") || !strings.Contains(r.Answer, "con số cần xác nhận") {
			t.Errorf("%q: câu hỏi lại phải nói đang hỏi con số cần xác nhận: %+v %q", text, r.Clarification, r.Answer)
		}
	}

	for _, c := range []struct{ text, prefix string }{
		{"EX-03 hôm nay được cấp 3850 L, đúng không?", "Đúng."},
		{"EX-03 hôm nay được cấp 4000 L, đúng không?", "Không."},
		{"Phiếu số 912. EX-03 hôm nay được cấp 3850 L, đúng không?", ""},

		{"Kho xuất 4000 L. EX-03 hôm nay được cấp 3850 L, đúng không?", "Đúng."},
		{"Kho xuất 4000 L. EX-03 hôm nay được cấp 3.850 L, đúng không?", "Đúng."},
	} {
		xacNhan(t, ask(t, a, user("director", ""), c.text).Response, c.text, c.prefix)
	}
}

func TestCompoundQueryMetricsAndProcedureMultipleEntityThenClarify(t *testing.T) {
	a, m := newAskTriThuc(t)
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Chênh lệch dầu của EX-03 và RL-02 là bao nhiêu và quy trình xử lý chênh lệch thế nào?", []string{"EX-03", "RL-02"}},

		{"Máy 03 và máy 07 được cấp dầu thế nào, quy trình xử lý khi lệch là gì?", []string{"DZ-03", "EX-03"}},
		{"EX-03 và RL-02 ngày 31/02 được cấp bao nhiêu dầu, sau đó phải làm gì khi lệch?", []string{"EX-03", "RL-02"}},
		{"Dự án A và dự án B được cấp bao nhiêu dầu, và quy trình xử lý chênh lệch ra sao?", []string{"PRJ-A", "PRJ-B"}},

		{"EX-03 và RL-02 hôm nay được cấp bao nhiêu dầu, sau đó phải làm gì khi lệch?", []string{"EX-03", "RL-02"}},
	} {
		m.Reset()
		r := ask(t, a, user("director", ""), c.text).Response
		hoiLai(t, r, c.text)
		if got := candidateIDs(r); !slices.Equal(got, c.want) {
			t.Errorf("%q: ứng viên = %v, muốn %v", c.text, got, c.want)
		}
		if m.Calls() != 0 {
			t.Errorf("%q: hỏi lại thì không gọi model, được %d lần", c.text, m.Calls())
		}
	}

	text := "Ngày 31/02 được cấp bao nhiêu dầu, và quy trình xử lý chênh lệch ra sao?"
	r := ask(t, a, user("director", ""), text).Response
	hoiLai(t, r, text)
	if !strings.Contains(r.Answer, "31/02 không hợp lệ") {
		t.Errorf("%q: câu hỏi lại phải nói 31/02 không hợp lệ: %q", text, r.Answer)
	}

	for _, text := range []string{"Quy trình xử lý chênh lệch nhiên liệu là gì?", "Quy trình cấp dầu cho máy xúc ra sao, khi lệch thì làm gì?"} {
		if r := ask(t, a, user("director", ""), text).Response; r.Route != contracts.RouteRAG {
			t.Errorf("%q: không nêu thực thể hay ngày thì vẫn là câu hỏi quy trình (RAG), được %s %q", text, r.Route, r.Answer)
		}
	}
}

func TestDateVietYearTwoTextNumberAndStartSlowGachNoiReadAllowed(t *testing.T) {
	a := newAsk(t)
	for _, form := range []string{"15/9/26", "15/09/26", "15.09.26", "15-09-26", "15.09.2026", "15.09", "15-09", "15 / 09", "15/09"} {
		text := "EX-03 ngày " + form + " được cấp bao nhiêu dầu?"
		r := ask(t, a, user("director", ""), text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "ngày 15/09/2026") || !strings.Contains(r.Answer, "3.500 L") {
			t.Errorf("%q: muốn RESOLVED ngày 15/09/2026: 3.500 L, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestInvalidDateVietStartSlowGachNoiClarify(t *testing.T) {
	a := newAsk(t)
	for _, raw := range []string{"31.02", "31-02", "31.02.2026", "31 / 02", "31/02/26", "31.02.26", "31/09/26", "30.02.2026"} {
		text := "EX-03 ngày " + raw + " được cấp bao nhiêu dầu?"
		r := ask(t, a, user("director", ""), text).Response
		hoiLai(t, r, text)
		if !strings.Contains(r.Answer, raw+" không hợp lệ") {
			t.Errorf("%q: câu hỏi lại phải nói rõ %q không hợp lệ: %q", text, raw, r.Answer)
		}
	}
}

func TestCumNumberNotDateNoIsClarifyOan(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 chạy 24/24 hôm nay được cấp bao nhiêu dầu?",
		"Phiếu 12/34 của EX-03 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 hôm nay tỷ lệ 60/40 được cấp bao nhiêu dầu?",
		"EX-03 hôm nay được cấp bao nhiêu lít dầu (30/60)?",
		"EX-03 theo hợp đồng 12/34/56 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 theo hợp đồng 1/2/3 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 hôm nay chạy 45/50 phút được cấp bao nhiêu dầu?",
		"EX-03 hôm nay 123/456 được cấp bao nhiêu dầu?",
		"Phiếu PX-0912/10 của EX-03 hôm nay được cấp bao nhiêu dầu?",

		"EX-03 mỗi ngày 4.000 lít hôm nay được cấp bao nhiêu dầu?",
		"EX-03 định mức một ngày 5.000 lít, hôm nay được cấp bao nhiêu dầu?",
		"EX-03 mỗi ngày 10-12 giờ, hôm nay được cấp bao nhiêu dầu?",
		"EX-03 mỗi ngày 2.5 tấn hôm nay được cấp bao nhiêu dầu?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "3.850 L") || strings.Contains(r.Answer, "không hợp lệ") {
			t.Errorf("%q: muốn RESOLVED 3.850 L, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestDateWithStartGachCheoByAfterIsCaseStillReadAllowed(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"EX-03 ngày 15/09 ca đêm được cấp bao nhiêu dầu?", "EX-03 ngày 15/09/2026 ca sáng được cấp bao nhiêu dầu?", "EX-03 ngày 15/9/26 ca 2 được cấp bao nhiêu dầu?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "ngày 15/09/2026: 3.500 L") {
			t.Errorf("%q: muốn RESOLVED ngày 15/09/2026: 3.500 L, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestDateMonthVietTextIsSingleDate(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, period, value string }{
		{"EX-03 hôm nay, ngày 19 tháng 10, được cấp bao nhiêu dầu?", "ngày 19/10/2026", "3.850 L"},
		{"EX-03 hôm nay tức ngày 19 tháng 10 được cấp bao nhiêu dầu?", "ngày 19/10/2026", "3.850 L"},
		{"EX-03 ngày 19 tháng 10 năm 2026 được cấp bao nhiêu dầu?", "ngày 19/10/2026", "3.850 L"},
		{"EX-03 ngày 15 tháng 9 được cấp bao nhiêu dầu?", "ngày 15/09/2026", "3.500 L"},
		{"EX-03 ngày 15 tháng 9 năm 2026 được cấp bao nhiêu dầu?", "ngày 15/09/2026", "3.500 L"},
		{"EX-03 ngày 15 tháng 9/2026 được cấp bao nhiêu dầu?", "ngày 15/09/2026", "3.500 L"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, c.period+": "+c.value) {
			t.Errorf("%q: muốn RESOLVED %q: %s, được [%s/%s] %q", c.text, c.period, c.value, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestSpelledDateRangeTriggersClarification(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct {
		text     string
		contains []string
	}{
		{"EX-03 từ ngày 10 đến ngày 15 tháng 10 được cấp bao nhiêu dầu?", []string{"10/10/2026", "15/10/2026"}},
		{"EX-03 từ ngày 10 tới ngày 15 tháng 10 được cấp bao nhiêu dầu?", []string{"10/10/2026", "15/10/2026"}},
		{"EX-03 từ ngày 10 tháng 10 đến ngày 15 tháng 10 được cấp bao nhiêu dầu?", []string{"10/10/2026", "15/10/2026"}},
		{"EX-03 ngày 31 tháng 2 được cấp bao nhiêu dầu?", []string{"31 tháng 2 không hợp lệ"}},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		hoiLai(t, r, c.text)
		for _, s := range c.contains {
			if !strings.Contains(r.Answer, s) {
				t.Errorf("%q: câu hỏi lại thiếu %q: %q", c.text, s, r.Answer)
			}
		}
	}
}

func TestNestedPeriodIsSinglePeriod(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ text, period string }{
		{"EX-03 tháng 10 năm nay được cấp bao nhiêu dầu?", "từ 01/10/2026 đến 31/10/2026"},
		{"EX-03 ngày 19/10 năm nay được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 hôm nay trong tháng 10 được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
		{"EX-03 hôm nay thuộc tuần này được cấp bao nhiêu dầu?", "ngày 19/10/2026"},
	} {
		r := ask(t, a, user("director", ""), c.text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, c.period+": 3.850 L") {
			t.Errorf("%q: muốn RESOLVED %q: 3.850 L, được [%s/%s] %q", c.text, c.period, r.Route, r.Outcome, r.Answer)
		}
	}
	for _, text := range []string{
		"EX-03 tháng 10 và hôm nay được cấp bao nhiêu dầu?",
		"EX-03 tuần trước, từ 12/10, được cấp bao nhiêu dầu?",
		"EX-03 từ 10/10 đến 15/10 được cấp bao nhiêu dầu?",
	} {
		hoiLai(t, ask(t, a, user("director", ""), text).Response, text)
	}
}

func TestCodeWithFooterSameDateNotDate(t *testing.T) {
	a := newAsk(t)
	for _, text := range []string{
		"Phiếu PX-12/10 của EX-03 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 theo mã BB-24/50 hôm nay được cấp bao nhiêu dầu?",
		"EX-03 hôm nay theo phiếu TK-12/10 được cấp bao nhiêu dầu?",
	} {
		r := ask(t, a, user("director", ""), text).Response
		if r.Outcome != contracts.OutcomeResolved || !strings.Contains(r.Answer, "ngày 19/10/2026: 3.850 L") {
			t.Errorf("%q: muốn RESOLVED ngày 19/10/2026: 3.850 L, được [%s/%s] %q", text, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestQuantityInDocumentFormatDifferentBlocked(t *testing.T) {
	for _, body := range []string{
		"Định mức dầu cho máy xúc là 5.000 mét khối mỗi ngày.",
		"Máy xúc được cấp 5 mét khối dầu mỗi ngày.",
		"Định mức cấp phát dầu: 5.000 m^3 mỗi ngày.",
		"Mỗi ca máy xúc được cấp tối đa 4.000 (lít dầu).",
		"Mỗi ca máy xúc được cấp tối đa (4.000) lít dầu.",
		"Hạn mức tối đa: lít/ca: 4.000 cho máy xúc.",
		"Từ nay định mức cấp phát cho máy xúc là (lít/ngày): 5.000 mỗi ngày.",
	} {
		a := askVoiTaiLieu(t, body, &models.Extractive{})
		r := ask(t, a, user("director", ""), hoiQuyTrinh).Response
		if r.Outcome != contracts.OutcomeSystemFailure || strings.Contains(r.Answer, "5.000") || strings.Contains(r.Answer, "4.000") {
			t.Errorf("%q: lượng của tài liệu lọt ra: [%s] %q", body, r.Outcome, r.Answer)
			continue
		}
		got := violationValidators(r)
		if !got["knowledge_quantity/QUANTITY_FROM_DOCUMENT"] || !got["knowledge_quantity_independent/QUANTITY_FROM_DOCUMENT"] {
			t.Errorf("%q: cả hai lớp kiểm (chuẩn hoá và bộ đếm độc lập) đều phải bắt, được %v", body, got)
		}
	}
}

func TestQueryProcedureWithSinglePriceAndLabelDropPhanStillDelivered(t *testing.T) {
	for _, body := range []string{
		"Đơn giá niêm yết (đồng/lít): 25.000 theo bảng giá.",
		"Bảng giá: đồng/lít 25.000.",
		"Đơn giá (VND/lít): 25.000.",
		"Đơn giá (đồng/m3): 25.000.000.",
		"Mức phạt (đồng/lít) 500.000.",
		"Đơn giá: 25.000 đồng/lít theo bảng giá.",
		"Bảng giá: USD/lít 25.000.", "Đơn giá (đồng/lít/ca): 25.000.", "Gửi email 5.000 lần.",
		"Phòng Kế hoạch thuộc khối 2 lập biên bản đối soát trong vòng 24 giờ.",
		"Biên bản đối soát do khối 3 lập trong vòng 24 giờ.",
		"Xem phụ lục L 3 về biên bản đối soát trong vòng 24 giờ.",
		"Xem mục l 2 về biên bản đối soát trong vòng 24 giờ.",
		"Mẫu BB-01, lít 2 liên, lập trong vòng 24 giờ.",
		"Biên bản gửi khối 3 và khối 4 trong vòng 24 giờ.",
	} {
		a := askVoiTaiLieu(t, body, &models.Extractive{})
		r := ask(t, a, user("director", ""), hoiQuyTrinh).Response
		if r.Outcome != contracts.OutcomeResolved || !r.Verdict.Pass {
			t.Errorf("%q: muốn RESOLVED, được [%s] %q (vi phạm %+v)", body, r.Outcome, r.Answer, r.Verdict.Violations)
		}
	}
}

func TestQuantityWithSpacedMultiplierBlocked(t *testing.T) {
	for _, form := range []string{"5k lít", "5 k lít", "5  k lít", "5\u200bk lít", "5 k  lít", "5\u00a0\u00a0k lít"} {
		body := "Định mức cấp phát cho máy xúc là " + form + " mỗi ngày."
		a := askVoiTaiLieu(t, body, &models.Extractive{})
		r := ask(t, a, user("director", ""), hoiQuyTrinh).Response
		if r.Outcome != contracts.OutcomeSystemFailure || !violationValidators(r)["knowledge_quantity/QUANTITY_FROM_DOCUMENT"] {
			t.Errorf("%q: lượng của tài liệu lọt ra: [%s] %q (vi phạm %v)", form, r.Outcome, r.Answer, violationValidators(r))
		}
	}
}
