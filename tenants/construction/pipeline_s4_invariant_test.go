package construction_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestN1HoaIntentNoDropRoiCandidateEntity(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")
	for _, q := range []string{
		"Đội báo và phiếu kho của máy 03 hôm qua là 1.490 lít, đúng không?",
	} {
		r := ask(t, a, director, q).Response
		hoiLai(t, r, q)
		if got := candidateIDs(r); !slices.Equal(got, []string{"DZ-03", "EX-03"}) {
			t.Errorf("%q: ứng viên = %v, muốn [DZ-03 EX-03]", q, got)
		}
		if !strings.Contains(r.Answer, "EX-03") || !strings.Contains(r.Answer, "Bạn muốn hỏi") {
			t.Errorf("%q: câu hỏi lại phải hỏi cả nghĩa số liệu lẫn máy nào: %q", q, r.Answer)
		}
	}

	q := "Đội báo và phiếu kho của EX-03 hôm qua là 1.490 lít, đúng không?"
	r := ask(t, a, director, q).Response
	hoiLai(t, r, q)
	if got := candidateIDs(r); len(got) != 0 || strings.Contains(r.Answer, "Có thể là") {
		t.Errorf("%q: máy đã rõ, không có ứng viên nào để kể; được %v %q", q, got, r.Answer)
	}
}

func TestC5ClauseHoiDecisionIntent(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")
	for _, c := range []struct {
		q, intent, value string
	}{

		{"Đội báo 4k rồi, vậy hôm nay EX-03 tiêu thụ bao nhiêu dầu?", "fuel_consumed", "3.782"},
		{"Hoá đơn ghi 4.100 L, nên hôm nay EX-03 đã đốt bao nhiêu dầu?", "fuel_consumed", "3.782"},
		{"Phiếu kho ghi 3.850 rồi, vậy hôm nay EX-03 hết bao nhiêu dầu?", "fuel_issued", "3.850"},
		{"Hoá đơn ghi 4.100 L, vậy hôm nay EX-03 được xuất 4.100 L dầu phải không?", "fuel_generic", "3.850"},

		{"Về hoá đơn dầu, EX-03 hôm nay bao nhiêu?", "fuel_billed", "4.100"},
		{"Dầu đội báo, EX-03 hôm nay bao nhiêu?", "fuel_reported", "4.000"},
		{"EX-03 hôm nay đội báo bao nhiêu dầu?", "fuel_reported", "4.000"},
		{"EX-03 hôm nay bao nhiêu dầu, theo cảm biến?", "fuel_consumed", "3.782"},
		{"Đội báo 4k, báo cáo ghi 4 m3, vậy EX-03 hôm nay được cấp 4k dầu đúng không?", "fuel_issued", "3.850"},
	} {
		r := ask(t, a, director, c.q).Response
		if r.Intent != c.intent || !strings.Contains(r.Answer, c.value) {
			t.Errorf("%q: muốn ý định %s kèm %s, được [%s/%s] %q", c.q, c.intent, c.value, r.Route, r.Intent, r.Answer)
		}
		if c.intent == "fuel_generic" && (!strings.Contains(r.Answer, giaDinhChung) || verdictOf(r.Answer) != "") {
			t.Errorf("%q: trả theo ý định chung phải kèm câu giả định và không phán quyết: %q", c.q, r.Answer)
		}
	}

	q := "Đội báo rồi, vậy hôm nay EX-03 tiêu thụ bao nhiêu dầu?"
	hoiLai(t, ask(t, a, director, q).Response, q)
}

func TestC4CompareValidLevelUserIf(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")
	for _, c := range []struct {
		q, intent, value string
	}{

		{"EX-03 hôm nay đội báo và hoá đơn chênh nhau bao nhiêu lít?", "fuel_reported", "-100"},
		{"EX-03 hôm nay kho xuất và đội báo chênh nhau bao nhiêu lít?", "fuel_issued", "-150"},
		{"EX-03 hôm nay hoá đơn và đội báo chênh nhau bao nhiêu lít?", "fuel_billed", "100"},

		{"EX-03 hôm nay được kho cấp nhiều hơn mức cảm biến đo được bao nhiêu lít?", "fuel_issued", "68"},
		{"EX-03 hôm nay được kho cấp nhiều hơn mức cảm biến đo bao nhiêu lít?", "fuel_issued", "68"},
	} {
		out := ask(t, a, director, c.q)
		r := out.Response
		if r.Route != contracts.RouteCalculation || r.Intent != c.intent || !strings.Contains(r.Answer, "chênh "+c.value+" L") {
			t.Errorf("%q: muốn phép so sánh %s chênh %s L, được [%s/%s] %q", c.q, c.intent, c.value, r.Route, r.Intent, r.Answer)
		}
	}

	for _, q := range []string{
		"Chênh lệch dầu cấp và tiêu thụ của EX-03 hôm nay?",
		"Chênh lệch dầu tiêu thụ và cấp của EX-03 hôm nay?",
		"EX-03 hôm nay hao hụt bao nhiêu dầu?",
		"EX-03 hôm nay lệch bao nhiêu dầu so với cảm biến?",
	} {
		r := ask(t, a, director, q).Response
		if r.Route != contracts.RouteCalculation || r.Intent != "fuel_variance" || !strings.Contains(r.Answer, "68 L") {
			t.Errorf("%q: muốn cặp mặc định (fuel_variance, 68 L), được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		}
	}

	for _, q := range []string{
		"Chênh lệch dầu đội báo của EX-03 hôm nay?",
		"Chênh lệch dầu cấp, đội báo và hoá đơn của EX-03 hôm nay?",
	} {
		r := ask(t, a, director, q).Response
		hoiLai(t, r, q)
		if strings.Contains(r.Answer, "68") {
			t.Errorf("%q: không được trả cặp mặc định thay cặp người hỏi nêu: %q", q, r.Answer)
		}
	}

	q := "EX-03 hôm nay đội báo kho xuất bao nhiêu dầu?"
	hoiLai(t, ask(t, a, director, q).Response, q)
	if r := ask(t, a, director, "EX-03 hôm nay đội báo bao nhiêu dầu?").Response; r.Intent != "fuel_reported" || !strings.Contains(r.Answer, "4.000") {
		t.Errorf("một chỉ số: muốn dầu đội báo 4.000, được [%s/%s] %q", r.Route, r.Intent, r.Answer)
	}
}

func TestC3ScopeNoRequireTextStart(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")

	for _, c := range []struct{ q, value string }{
		{"Hôm nay EX-03 xuất 3850 L đúng không?", "3.850"},
		{"EX-03 hôm nay xuất 4000 lít phải không?", "3.850"},
		{"Hôm nay RL-02 được xuất 1,2 khối đúng không?", "1.200"},
		{"Phiếu PX-0912 ghi EX-03 xuất 3.850 lít hôm nay, đúng không?", "3.850"},
		{"EX-03 xuất đúng 4000 L hôm nay phải không?", "3.850"},
		{"Hôm nay EX-03 xuất đúng 3850 L dầu phải không?", "3.850"},
	} {
		r := ask(t, a, director, c.q).Response
		if r.Route != contracts.RouteSQLQuery || r.Intent != "fuel_generic" || !strings.Contains(r.Answer, c.value) ||
			!strings.Contains(r.Answer, giaDinhChung) || verdictOf(r.Answer) != "" {
			t.Errorf("%q: muốn trả lời theo ý định chung kèm %s và câu giả định, không phán quyết — được [%s/%s/%s] %q", c.q, c.value, r.Route, r.Outcome, r.Intent, r.Answer)
		}
	}

	for _, q := range []string{
		"Hôm nay EX-03 xuất 3850 L?",
		"Hôm nay EX-03 xuất đo 3782 L phải không?",
		"Hôm nay EX-03 xuất xài 3782 L đúng không?",

		"Hôm nay EX-03 xài 3782 L đúng không?",
		"EX-03 chứa được 300 lít nước đúng không?",
	} {
		r := ask(t, a, director, q).Response
		hoiLai(t, r, q)
		if strings.Contains(r.Answer, "3.850") || strings.Contains(r.Answer, giaDinhChung) {
			t.Errorf("%q: hỏi lại mà vẫn trả số kho xuất: %q", q, r.Answer)
		}
	}

	q := "Hoá đơn ghi 4.100 L cho EX-03, vậy hôm nay kho cũng xuất đúng 4.100 L phải không?"
	if r := ask(t, a, director, q).Response; r.Intent == "fuel_billed" || strings.Contains(r.Answer, "4.100 L.") {
		t.Errorf("%q: trả theo hoá đơn — sai nghĩa không nhãn: [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
	}

	for _, q := range []string{
		"EX-03 hôm nay chạy 8 tiếng đúng không?",
		"Máy xúc EX-03 nặng 20 tấn đúng không?",
		"Cầu A dài 300 mét đúng không?",
		"Hôm nay EX-03 xuất 20 tấn đúng không?",
		"Hôm nay EX-03 nhận 20 L dầu nhớt đúng không?",
		"Hôm nay EX-03 xuất 20 L dầu ăn đúng không?",
		"Hôm qua anh Tám lái lu rung 02 đi ăn cưới đúng không?",
		"VN-Index hôm nay giảm 30 điểm đúng không?",
	} {
		if r := ask(t, a, director, q).Response; r.Route != contracts.RouteReject || r.Outcome != contracts.OutcomeOutOfScope {
			t.Errorf("%q: ngoài phạm vi, muốn từ chối, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
		}
	}
}

func TestC3ErrorChaoIsTextChao(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")
	for _, q := range []string{"Chào buổi sáng nhé!", "Chào các bạn", "Chào buổi chiều", "Xin chào", "hello"} {
		r := ask(t, a, director, q).Response
		if r.Route != contracts.RouteClarification || r.Intent != "greeting" || !strings.Contains(r.Answer, "Chào bạn") {
			t.Errorf("%q: muốn lời chào, được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		}
	}
	if r := ask(t, a, director, "Chào buổi sáng, EX-03 hôm nay được cấp bao nhiêu dầu?").Response; r.Intent != "fuel_issued" || !strings.Contains(r.Answer, "3.850") {
		t.Errorf("chào kèm câu hỏi số liệu: muốn trả số liệu, được [%s/%s] %q", r.Route, r.Intent, r.Answer)
	}
	for _, q := range []string{"Cảm ơn bạn nhé", "Tạm biệt nhé"} {
		if r := ask(t, a, director, q).Response; r.Route != contracts.RouteReject {
			t.Errorf("%q: không phải lời chào, muốn từ chối, được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		}
	}
}

func TestF6MoneyNoiOffNotLit(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")
	for _, q := range []string{
		"Dầu xuất cho EX-03 hôm qua 4 củ đúng không?",
		"Hôm nay EX-03 xuất dầu 4tr đúng không?",
		"Hôm nay EX-03 xuất 4,1 triệu dầu đúng không?",
		"Hôm nay EX-03 xuất dầu 150k đúng không?",
	} {
		r := ask(t, a, director, q).Response
		if r.Route != contracts.RouteClarification || strings.Contains(r.Answer, giaDinhChung) || strings.Contains(r.Answer, "3.850") {
			t.Errorf("%q: số ngoài miền một lần đo của dầu kho xuất — muốn hỏi lại, được [%s/%s/%s] %q", q, r.Route, r.Outcome, r.Intent, r.Answer)
		}
	}
	for _, q := range []string{"Hôm nay EX-03 xuất 4k dầu đúng không?", "Hôm nay EX-03 xuất dầu 3850 đúng không?",
		"Tháng 9 EX-03 xuất 80000 L dầu đúng không?", "Tuần này EX-03 xuất 25000 L dầu đúng không?"} {
		if r := ask(t, a, director, q).Response; r.Intent != "fuel_generic" || !strings.Contains(r.Answer, giaDinhChung) || verdictOf(r.Answer) != "" {
			t.Errorf("%q: muốn trả lời theo ý định chung kèm câu giả định, không phán quyết — được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		}
	}
}

func TestA2MeaningUnsupported(t *testing.T) {
	a := newAsk(t)
	director := user("director", "")
	for _, c := range []struct{ q, note string }{
		{"Tháng này thanh toán cho nhà cung cấp dầu của EX-03 hết mấy triệu?", "số tiền"},
		{"Hôm nay EX-03 hết bao nhiêu tiền dầu?", "số tiền"},
		{"Dự báo tiêu thụ dầu EX-03 tuần sau thế nào?", "dự báo"},
		{"Dự báo dầu của EX-03 hôm nay", "dự báo"},
		{"Báo giá dầu cho EX-03 hôm nay", "báo giá"},
		{"EX-03 hôm nay có cảnh báo gì về dầu không?", "cảnh báo"},
		{"Ghi nhận EX-03 tiêu thụ 3782 L dầu hôm nay", "Trợ lý chưa ghi số liệu"},
		{"Cập nhật EX-03 xuất 3850 L dầu hôm nay", "Trợ lý chưa ghi số liệu"},
		{"Nhận xét EX-03 tiêu thụ 3782 L dầu hôm nay", "nhận xét"},
	} {
		r := ask(t, a, director, c.q).Response
		hoiLai(t, r, c.q)
		if !strings.Contains(r.Answer, "Trợ lý chưa") || !strings.Contains(r.Answer, c.note) || !strings.Contains(r.Answer, "Bạn muốn hỏi") {
			t.Errorf("%q: muốn nói rõ nghĩa chưa hỗ trợ (%q) rồi hỏi lại, được [%s/%s] %q", c.q, c.note, r.Route, r.Intent, r.Answer)
		}
		for _, n := range []string{"3.850", "3.782", "4.000", "4.100"} {
			if strings.Contains(r.Answer, n) {
				t.Errorf("%q: nghĩa chưa hỗ trợ mà vẫn trả số của chỉ số còn lại: %q", c.q, r.Answer)
			}
		}
	}

	r := ask(t, a, director, "Hôm nay EX-03 ghi nhận tiêu bao nhiêu dầu?").Response
	if r.Intent != "fuel_generic" || !strings.Contains(r.Answer, giaDinhChung) || strings.Contains(r.Answer, "Trợ lý chưa") {
		t.Errorf("câu hỏi có chữ \"ghi nhận\", không giá trị: muốn trả lời theo ý định chung kèm câu giả định, được [%s/%s] %q", r.Route, r.Intent, r.Answer)
	}

	q := "Hôm nay EX-03 ghi nhận xuất 3850 L dầu đúng không?"
	if r := ask(t, a, director, q).Response; r.Intent != "fuel_generic" || !strings.Contains(r.Answer, "3.850") || !strings.Contains(r.Answer, giaDinhChung) {
		t.Errorf("%q: muốn trả lời theo ý định chung kèm câu giả định, được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
	}
	for _, q := range []string{"Hôm nay EX-03 ghi nhận 3850 L dầu đúng không?", "Nhận xét về dầu của EX-03 hôm nay thế nào?"} {
		r := ask(t, a, director, q).Response
		hoiLai(t, r, q)
		if strings.Contains(r.Answer, "Trợ lý chưa") || strings.Contains(r.Answer, "3.850") {
			t.Errorf("%q: câu hỏi (cụm xác nhận / không giá trị) không phải lệnh ghi, cũng không trả số kho xuất: %q", q, r.Answer)
		}
	}

	for _, q := range []string{"Dự báo thời tiết tuần sau?", "Báo giá xi măng hôm nay", "Cảnh báo bão tuần này"} {
		if r := ask(t, a, director, q).Response; r.Route != contracts.RouteReject || r.Outcome != contracts.OutcomeOutOfScope {
			t.Errorf("%q: ngoài phạm vi, muốn từ chối, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
		}
	}
	w := "Ghi nhận EX-03 tiêu thụ 3782 L dầu hôm nay"
	if r := ask(t, a, user("driver", "EX-03"), w).Response; r.Route != contracts.RouteReject || r.Outcome != contracts.OutcomeOutOfScope || strings.Contains(r.Answer, "Trợ lý chưa") {
		t.Errorf("tài xế không có capability: muốn từ chối như cũ, không lộ nhãn, được [%s/%s] %q", r.Route, r.Outcome, r.Answer)
	}
	if r := ask(t, a, user("site_engineer", "PRJ-B"), w).Response; r.Route != contracts.RouteReject || r.Outcome != contracts.OutcomePermissionDenied {
		t.Errorf("kỹ sư dự án B hỏi EX-03 (dự án A): muốn từ chối vì phạm vi, được [%s/%s] %q", r.Route, r.Outcome, r.Answer)
	}
}
