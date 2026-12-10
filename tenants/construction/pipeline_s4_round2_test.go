package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	notWrite = "Trợ lý chưa ghi số liệu"
	notMoney = "Trợ lý chưa tra được số tiền"
)

func askBack(t *testing.T, q, note string) {
	t.Helper()
	r := ask(t, newAsk(t), user("director", ""), q).Response
	if r.Route != contracts.RouteClarification || !strings.Contains(r.Answer, note) {
		t.Errorf("%q: muốn hỏi lại kèm %q, được [%s/%s] %q", q, note, r.Route, r.Outcome, r.Answer)
		return
	}
	for _, leak := range []string{"3.782", "3.850", "3.900"} {
		if strings.Contains(r.Answer, leak) {
			t.Errorf("%q: hỏi lại mà vẫn đọc lại con số %s: %q", q, leak, r.Answer)
		}
	}
}

func answered(t *testing.T, q string) contracts.AskResponse {
	t.Helper()
	r := ask(t, newAsk(t), user("director", ""), q).Response
	if strings.Contains(r.Answer, "Trợ lý chưa") {
		t.Errorf("%q: không phải lệnh mà bị nói là nghĩa chưa hỗ trợ: %q", q, r.Answer)
	}
	return r
}

func TestS4AS01CommandWriteHistoryWithStartHoiStillIsCommand(t *testing.T) {
	for _, q := range []string{
		"Ghi nhận EX-03 hôm nay dùng 3782 L dầu nhé?",
		"Ghi nhận giúp em EX-03 hôm nay dùng 3782 L dầu nhé?",
		"Anh cập nhật EX-03 hôm nay đốt 3900 lít dầu được không?",
		"Lưu lại EX-03 hôm nay nhận 3850 L dầu giúp em với?",
		"Ghi nhận EX-03 hôm nay đốt 3782 L dầu?",
	} {
		askBack(t, q, notWrite)
	}

	for _, q := range []string{
		"ERP ghi nhận EX-03 hôm nay xuất 3900 L, đúng không?",
		"EX-03 hôm nay ghi nhận tiêu thụ bao nhiêu dầu?",
		"Hôm nay EX-03 ghi nhận được bao nhiêu lít dầu?",
	} {
		answered(t, q)
	}

	if r := answered(t, "Cho em hỏi EX-03 hôm nay dùng bao nhiêu dầu nhé?"); r.Intent != "fuel_consumed" || !strings.Contains(r.Answer, "3.782") {
		t.Errorf("câu hỏi lịch sự phải trả số tiêu thụ: [%s] %q", r.Intent, r.Answer)
	}
}

const (
	notForecast = "Trợ lý chưa dự báo"
	notQuote    = "Trợ lý chưa báo giá"
	notWarning  = "Trợ lý chưa đưa cảnh báo"
	notEval     = "Trợ lý chưa nhận xét hay đánh giá"
)

func queryAnswered(t *testing.T, q string) {
	t.Helper()
	r := answered(t, q)
	if r.Route != contracts.RouteSQLQuery && r.Route != contracts.RouteCalculation {
		t.Errorf("%q: muốn trả như truy vấn số liệu, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
	}
}

func TestS4AS02NghiaTienTheoCauTruc(t *testing.T) {
	for _, q := range []string{
		"EX-03 hôm nay dùng dầu hết bao nhiêu đồng?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu VND?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu vnđ?",
		"Hôm nay EX-03 dùng dầu hết bao nhiêu đồng vậy?",
		"EX-03 hôm nay đốt dầu hết 4tr đồng, đúng không?",
		"EX-03 hôm nay dùng dầu hết bao nhiêu nghìn đồng?",
		"Đơn giá dầu EX-03 hôm nay là bao nhiêu?",
		"Giá dầu hôm nay cho EX-03 là bao nhiêu?",
		"Kinh phí dầu EX-03 hôm nay là bao nhiêu?",
	} {
		askBack(t, q, notMoney)
	}
	for _, q := range []string{
		"Đồng hồ đo dầu của EX-03 hôm nay hiển thị bao nhiêu dầu?",
		"Tháng 9 dự án Cầu A nhận 1,2 triệu lít dầu phải không?",
		"EX-03 hôm nay dùng 0,004 triệu lít dầu, đúng không?",
		"Báo cáo giá trị dầu EX-03 hôm nay là bao nhiêu?",
		"EX-03 hôm nay được cấp 3850 L dầu 25.000 đồng đúng không?",
	} {
		queryAnswered(t, q)
	}

	if r := answered(t, "EX-03 hôm nay đồng hồ ghi bao nhiêu dầu tiêu thụ?"); r.Route != contracts.RouteSQLQuery {
		t.Errorf("đồng hồ: muốn trả truy vấn, được [%s] %q", r.Route, r.Answer)
	}
	for _, q := range []string{"EX-03 hôm nay lắp bao nhiêu đồng hồ đo dầu?", "Dự án Cầu A hôm nay có bao nhiêu đồng nghiệp dùng dầu của EX-03?"} {
		if r := ask(t, newAsk(t), user("director", ""), q).Response; strings.Contains(r.Answer, notMoney) {
			t.Errorf("%q: từ ghép của \"đồng\" không phải đơn vị tiền: %q", q, r.Answer)
		}
	}

	if r := ask(t, newAsk(t), user("director", ""), "Giá nhân công dự án B tháng này bao nhiêu?").Response; r.Route != contracts.RouteReject {
		t.Errorf("giá nhân công phải bị từ chối ngoài phạm vi, được [%s] %q", r.Route, r.Answer)
	}
}

func TestS4AS02HoMeaningOpenEmpty(t *testing.T) {
	for note, qs := range map[string][]string{
		notForecast: {"Dự tính EX-03 hôm nay dùng bao nhiêu dầu?", "EX-03 sẽ dùng bao nhiêu dầu hôm nay?", "Dự phóng lượng dầu EX-03 hôm nay?"},
		notQuote:    {"Hỏi giá dầu EX-03 hôm nay", "Xin giá dầu cho EX-03 hôm nay", "Chào giá dầu EX-03 hôm nay"},
		notWarning:  {"Nhắc tôi khi EX-03 dùng dầu vượt 4000 L", "EX-03 hôm nay có báo động dầu bất thường không?", "Nhắc nhở giúp mình khi EX-03 dùng nhiều dầu"},
		notWrite: {"Nhập số liệu: EX-03 hôm nay dùng 3782 L dầu.", "Ghi sổ EX-03 hôm nay xuất 3850 L dầu", "Sửa số dầu EX-03 hôm nay thành 3782 L",
			"Khai báo EX-03 hôm nay dùng 3782 L dầu", "Điều chỉnh số dầu EX-03 hôm nay thành 3850 L"},
		notEval: {"EX-03 hôm nay dùng 3782 L dầu có hợp lý không?", "Nhận định EX-03 hôm nay đốt 3782 L dầu", "Bình luận EX-03 hôm nay dùng 3782 L dầu",
			"Phân tích EX-03 hôm nay tiêu thụ 3782 L dầu", "EX-03 hôm nay đốt 3900 L dầu có bất thường không?"},
	} {
		for _, q := range qs {
			askBack(t, q, note)
		}
	}

	for _, q := range []string{
		"EX-03 hôm nay có cập nhật nào về dầu không? Dùng bao nhiêu?",
		"Hôm nay EX-03 phân tích dầu theo đội báo bao nhiêu?",
	} {
		queryAnswered(t, q)
	}
}

func wantMetric(t *testing.T, q, intent, number string) {
	t.Helper()
	r := ask(t, newAsk(t), user("director", ""), q).Response
	if r.Intent != intent || !strings.Contains(r.Answer, number) || strings.Contains(r.Answer, "Trợ lý chưa") {
		t.Errorf("%q: muốn ý định %s và số %s, được [%s/%s] %q", q, intent, number, r.Route, r.Intent, r.Answer)
	}
}

func askBackMeaning(t *testing.T, q string) {
	t.Helper()
	r := ask(t, newAsk(t), user("director", ""), q).Response
	if r.Route != contracts.RouteClarification {
		t.Errorf("%q: muốn hỏi lại, được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		return
	}
	for _, leak := range []string{"3.782", "3.850", "4.000", "4.100"} {
		if strings.Contains(r.Answer, leak) {
			t.Errorf("%q: hỏi lại mà vẫn trả số %s: %q", q, leak, r.Answer)
		}
	}
}

func TestS4AS03CompareByQueryTruc(t *testing.T) {

	for _, c := range []struct{ q, intent, number string }{
		{"EX-03 hôm nay tiêu thụ đo được cao hơn hoá đơn bao nhiêu?", "fuel_consumed", "318"},
		{"EX-03 hôm nay hoá đơn thấp hơn tiêu thụ đo được bao nhiêu?", "fuel_billed", "318"},
		{"EX-03 hôm nay đội báo lớn hơn kho xuất bao nhiêu?", "fuel_reported", "150"},
		{"EX-03 hôm nay cảm biến kém kho xuất bao nhiêu?", "fuel_consumed", "68"},
		{"EX-03 hôm nay hoá đơn và cảm biến chênh nhau bao nhiêu?", "fuel_billed", "318"},
	} {
		r := ask(t, newAsk(t), user("director", ""), c.q).Response
		if r.Route != contracts.RouteCalculation || !strings.Contains(r.Answer, c.number) {
			t.Errorf("%q: muốn phép so sánh ra %s, được [%s/%s] %q", c.q, c.number, r.Route, r.Intent, r.Answer)
		}
	}

	for _, q := range []string{
		"Cho biết tiêu thụ đo được và kho xuất của EX-03 hôm nay?",
		"EX-03 hôm nay đội báo tiêu thụ bao nhiêu dầu?",
		"EX-03 hôm nay cảm biến đo được hay được cấp bao nhiêu dầu?",
		"EX-03 hôm nay tiêu thụ đo được hay kho xuất bao nhiêu?",
		"EX-03 hôm nay đội báo, hoá đơn, kho xuất lần lượt bao nhiêu?",
	} {
		askBackMeaning(t, q)
	}

	wantMetric(t, "Cảm biến báo EX-03 hôm nay đo được bao nhiêu dầu?", "fuel_consumed", "3.782")
	askBackMeaning(t, "Đội báo EX-03 hôm nay đo được bao nhiêu dầu?")

	askBackMeaning(t, "Đội báo và kho xuất của EX-03 hôm nay là bao nhiêu, hơn hôm qua không?")
}

func TestS4AS03ScopeQueryConfirmQuantitySameChieuDo(t *testing.T) {
	for _, q := range []string{
		"EX-03 hôm nay xài 3850 L đúng không?",
		"EX-03 hôm nay bơm 3850 L đúng không?",
		"EX-03 hôm nay đổ 3850 L đúng không?",
		"RL-02 hôm nay hết 1200 L đúng không?",
		"Dự án Cầu A hôm nay xài 5050 L đúng không?",
	} {
		askBackMeaning(t, q)
	}
	for _, q := range []string{
		"EX-03 hôm nay nặng 20 tấn đúng không?",
		"Hôm qua máy bay đổ 3850 L đúng không?",
		"VN-Index hôm nay giảm 3850 điểm đúng không?",
		"Hôm nay EX-03 được 3850 L?",
	} {
		if r := ask(t, newAsk(t), user("director", ""), q).Response; r.Route != contracts.RouteReject {
			t.Errorf("%q: muốn từ chối ngoài phạm vi, được [%s] %q", q, r.Route, r.Answer)
		}
	}
}

func TestS4AS03ClauseHoiAndNguCanhBeforeAfter(t *testing.T) {
	for _, c := range []struct{ q, intent, number string }{
		{"EX-03 hôm nay được cấp mấy lít dầu?", "fuel_issued", "3.850"},
		{"EX-03 hôm nay đốt mấy lít dầu?", "fuel_consumed", "3.782"},
		{"Phiếu kho ghi 3.850, vậy EX-03 hôm nay đo được mấy lít dầu?", "fuel_consumed", "3.782"},
		{"EX-03 hôm nay được cấp bao nhiêu dầu, biết đội báo 4000 L?", "fuel_issued", "3.850"},
		{"EX-03 hôm nay tiêu thụ bao nhiêu dầu, phiếu kho ghi 3.850?", "fuel_consumed", "3.782"},
		{"EX-03 hôm nay hoá đơn bao nhiêu dầu, cảm biến đo 3.782 L?", "fuel_billed", "4.100"},
	} {
		wantMetric(t, c.q, c.intent, c.number)
	}

	askBackMeaning(t, "EX-03 hôm nay đội báo bao nhiêu dầu, theo hoá đơn?")
}

func TestS4AS04CumNghiaOMenhDeNguCanhVanDuocNoiRa(t *testing.T) {
	for note, qs := range map[string][]string{
		notWrite: {
			"Ghi nhận EX-03 hôm nay dùng 3782 L dầu. Vậy hôm nay EX-03 tiêu thụ bao nhiêu dầu?",
			"Cập nhật giúp em: EX-03 hôm nay xuất 3850 L dầu, vậy EX-03 hôm nay được cấp bao nhiêu dầu?",
			"Lưu lại EX-03 hôm nay nhận 3850 L dầu, sau đó cho biết EX-03 hôm nay được cấp bao nhiêu dầu?",
			"Anh ghi nhận EX-03 hôm nay đốt 3900 L dầu, rồi cho em biết EX-03 hôm nay đốt bao nhiêu dầu?",
		},
		notEval:     {"Nhận xét: EX-03 hôm nay dùng 3782 L dầu, vậy EX-03 hôm nay tiêu thụ bao nhiêu dầu?", "Đánh giá EX-03 hôm nay đốt 3782 L dầu, vậy EX-03 hôm nay đo được bao nhiêu dầu?"},
		notWarning:  {"Cảnh báo: EX-03 dùng quá 4000 L dầu, vậy hôm nay EX-03 tiêu thụ bao nhiêu dầu?"},
		notForecast: {"Dự báo EX-03 dùng 4000 L dầu, vậy hôm nay EX-03 tiêu thụ bao nhiêu dầu?"},
		notQuote:    {"Báo giá dầu 20 triệu cho EX-03, vậy hôm nay EX-03 được cấp bao nhiêu dầu?"},
	} {
		for _, q := range qs {
			askBack(t, q, note)
		}
	}

	wantMetric(t, "Phiếu kho ghi nhận 3850 L, vậy EX-03 hôm nay đo được bao nhiêu dầu?", "fuel_consumed", "3.782")
	wantMetric(t, "Đội báo ghi nhận 4000 L, vậy EX-03 hôm nay được cấp bao nhiêu dầu?", "fuel_issued", "3.850")
}

func TestS4AS05ErrorChaoAndClauseIsSkip(t *testing.T) {
	for _, q := range []string{"Tôi chào cờ ở dự án Cầu A", "Chào mừng khởi công dự án Cầu A hôm nay", "Chào hàng dầu EX-03 hôm nay", "Hôm nay EX-03 chào cờ lúc mấy giờ?", "Họ chào cờ ở công trường EX-03 hôm nay"} {
		if r := ask(t, newAsk(t), user("director", ""), q).Response; r.Intent == "greeting" || strings.Contains(r.Answer, "Chào bạn") {
			t.Errorf("%q: không phải lời chào, được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		}
	}
	for _, q := range []string{"Chào buổi sáng", "Xin chào", "Chào các bạn", "Hello", "Chào bạn nhé"} {
		if r := ask(t, newAsk(t), user("director", ""), q).Response; r.Intent != "greeting" {
			t.Errorf("%q: muốn lời chào, được [%s/%s] %q", q, r.Route, r.Intent, r.Answer)
		}
	}
	wantMetric(t, "Chi phí không quan tâm, EX-03 hôm nay tiêu thụ bao nhiêu dầu?", "fuel_consumed", "3.782")
	wantMetric(t, "Tiền dầu thì để sau, EX-03 hôm nay được cấp bao nhiêu lít?", "fuel_issued", "3.850")
	wantMetric(t, "Báo giá chưa cần, EX-03 hôm nay đội báo bao nhiêu dầu?", "fuel_reported", "4.000")
	wantMetric(t, "Dự báo khỏi cần, EX-03 hôm nay đo được bao nhiêu dầu?", "fuel_consumed", "3.782")

	askBack(t, "Chi phí dầu EX-03 hôm nay là bao nhiêu?", notMoney)
	askBack(t, "Không quan tâm hôm qua, tiền dầu EX-03 hôm nay là bao nhiêu?", notMoney)
}

func TestS4AS08ClarifyMultiClaimTopFilterLabelByCapability(t *testing.T) {
	a := newAsk(t)
	for _, c := range []struct{ name, q string }{
		{"hoà ý định", "Đội báo và phiếu kho của EX-03 hôm qua là 1.490 lít, đúng không?"},
		{"thiếu thuật ngữ", "Hôm nay nhận bao nhiêu?"},
		{"hoà ý định, hai chỉ số không dấu so sánh", "Cho biết tiêu thụ đo được và kho xuất của EX-03 hôm nay?"},
	} {

		dir := ask(t, a, user("director", ""), c.q).Response
		if dir.Route != contracts.RouteClarification || !strings.Contains(dir.Answer, "Bạn muốn hỏi") {
			t.Fatalf("%s: tiền đề — director phải được hỏi lại có nhãn, được [%s] %q", c.name, dir.Route, dir.Answer)
		}

		drv := ask(t, a, user("driver", ""), c.q).Response
		if drv.Route != contracts.RouteReject || drv.Outcome != contracts.OutcomeOutOfScope {
			t.Errorf("%s: driver không có capability, muốn từ chối ngoài phạm vi, được [%s/%s] %q", c.name, drv.Route, drv.Outcome, drv.Answer)
		}
		for _, label := range []string{"đội báo", "kho xuất", "tiêu thụ", "hoá đơn", "Bạn muốn hỏi"} {
			if strings.Contains(drv.Answer, label) {
				t.Errorf("%s: driver thấy nhãn ý định %q trong %q", c.name, label, drv.Answer)
			}
		}
	}
}
