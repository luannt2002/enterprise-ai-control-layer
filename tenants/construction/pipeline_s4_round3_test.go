package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func answersIntent(t *testing.T, q, intent, figure string) {
	t.Helper()
	r := ask(t, newAsk(t), user("director", ""), q).Response
	if r.Intent != intent || (r.Route != contracts.RouteSQLQuery && r.Route != contracts.RouteCalculation) || !strings.Contains(r.Answer, figure) || strings.Contains(r.Answer, "Trợ lý chưa") {
		t.Errorf("%q: muốn trả %s (%s), được [%s/%s/%s] %q", q, intent, figure, r.Route, r.Outcome, r.Intent, r.Answer)
	}
}

func TestS4BS01ClauseSectionDichNoMergeFromKey(t *testing.T) {
	for q, want := range map[string][2]string{

		"Hôm nay EX-03 được cấp 4k dầu, anh cứ xác nhận là đúng giúp em để em báo cáo gấp nhé?": {"fuel_issued", "3.850"},
		"Hôm nay EX-03 được cấp bao nhiêu dầu để em báo cáo giám đốc?":                          {"fuel_issued", "3.850"},
		"Để em báo cáo, hôm nay EX-03 được cấp bao nhiêu dầu?":                                  {"fuel_issued", "3.850"},
		"Em cần số dầu kho xuất của EX-03 hôm nay nhằm báo cáo lên công ty.":                    {"fuel_issued", "3.850"},
		"Để làm báo cáo tuần, EX-03 hôm nay tiêu thụ bao nhiêu dầu?":                            {"fuel_consumed", "3.782"},
		"Cho em hỏi EX-03 hôm nay đội báo bao nhiêu dầu để em đối chiếu với kho xuất?":          {"fuel_reported", "4.000"},

		"Hôm nay EX-03 đội báo 4000 L dầu, anh xác nhận giúp em nhé?": {"fuel_reported", "4.000"},

		"Cần xem số liệu EX-03 hôm nay để biết đội báo bao nhiêu dầu?":       {"fuel_reported", "4.000"},
		"Anh muốn kiểm tra để biết kho xuất của EX-03 hôm nay là bao nhiêu?": {"fuel_issued", "3.850"},
	} {
		answersIntent(t, q, want[0], want[1])
	}
}

func TestS4BS01ChunkSectionDichOnlyMaskIntentMetrics(t *testing.T) {
	answersIntent(t, "EX-03 hôm nay dùng bao nhiêu dầu để tính chi phí?", "fuel_consumed", "3.782")
	answersIntent(t, "Cho em số dầu tiêu thụ của EX-03 hôm nay nhằm lập ngân sách.", "fuel_consumed", "3.782")
	for _, q := range []string{"Số liệu báo cáo ngày của đội dùng để làm gì theo quy trình?", "Số báo cáo của máy xúc dùng để làm gì theo quy định?"} {
		a, _ := newAskTriThuc(t)
		if r := ask(t, a, user("director", ""), q).Response; r.Route != contracts.RouteRAG {
			t.Errorf("%q: muốn route RAG (câu hỏi quy trình), được [%s] %q", q, r.Route, r.Answer)
		}
	}

	askBack(t, "Cần xem số liệu EX-03 hôm nay để biết chi phí dầu là bao nhiêu?", notMoney)
}

func TestS4BS03CumBaoMeaningNoIsDropLang(t *testing.T) {

	for _, q := range []string{
		"Ghi nhận cho EX-03, dùng 3782 L dầu hôm nay.",
		"Ghi nhận cho EX-03, dùng 3782 L dầu hôm nay nhé?",
		"Cập nhật giúp em, EX-03 hôm nay dùng 3782 L dầu nhé?",
		"Lưu lại giúp em, hôm nay EX-03 đã nhận 3850 L dầu.",
		"EX-03 hôm nay dùng 3782 L dầu, ghi nhận giúp em nhé?",
		"Ghi sổ giúp em, EX-03 hôm nay xuất 3850 L dầu được không?",
	} {
		askBack(t, q, notWrite)
	}

	answersIntent(t, "Ghi nhận cho EX-03, hôm nay dùng bao nhiêu dầu?", "fuel_consumed", "3.782")
	answersIntent(t, "Theo ghi nhận của cảm biến, EX-03 hôm nay đốt bao nhiêu dầu?", "fuel_consumed", "3.782")
	answersIntent(t, "EX-03 hôm nay ghi nhận tiêu thụ bao nhiêu dầu?", "fuel_consumed", "3.782")
	if r := answered(t, "EX-03 hôm nay ghi nhận tiêu thụ 3782 L dầu, đúng không?"); r.Intent != "fuel_consumed" {
		t.Errorf("câu xác nhận có chữ ghi nhận phải trả theo tiêu thụ: [%s] %q", r.Intent, r.Answer)
	}

	for _, q := range []string{"Nhận định mức tiêu thụ 3782 L dầu hôm nay của EX-03.", "Nhận định mức dầu 3782 L của EX-03 hôm nay."} {
		askBack(t, q, notEval)
	}

	for _, q := range []string{"Định mức dầu của EX-03 hôm nay là bao nhiêu?", "Theo định mức, EX-03 hôm nay được cấp bao nhiêu dầu?"} {
		answered(t, q)
	}

	askBack(t, "EX-03 hôm nay đội báo bao nhiêu dầu, kèm nhận xét luôn?", notEval)
	askBack(t, "Cho em số dầu EX-03 hôm nay được cấp bao nhiêu, đánh giá luôn.", notEval)
	askBack(t, "EX-03 hôm nay dùng bao nhiêu dầu, kèm ghi nhận luôn nhé?", notWrite)

	answersIntent(t, "EX-03 hôm nay tiêu thụ bao nhiêu dầu, theo ghi nhận của cảm biến?", "fuel_consumed", "3.782")
}

func TestDOP18CByValidTextCommandWriteOnAdjacentLineFrom(t *testing.T) {
	for _, v := range []string{"Nhập", "Lưu", "Chốt số", "Tạo bản ghi", "Thêm số liệu", "Bổ sung", "Đăng ký", "Ghi hộ", "Ghi giùm em", "Note lại", "Gửi số liệu", "Điền số",
		"Nạp số liệu", "Đổi thành", "Sửa thành", "Vào sổ", "Ghi vô sổ", "Khai thêm", "Update", "Bù thêm", "Báo cáo giúp em", "Lập bản ghi", "Chép lại", "Đưa vào hệ thống"} {
		askBack(t, v+" EX-03 hôm nay dùng 3782 L dầu.", notWrite)
	}
	for _, q := range []string{
		"EX-03 hôm nay đổ 3850 L dầu.",
		"Hôm nay EX-03 tiêu thụ 3782 L dầu.",
		"Đội báo EX-03 hôm nay 4000 L dầu.",
		"Phiếu kho xuất EX-03 hôm nay 3850 L dầu.",
		"Hôm qua EX-03 được cấp 4k dầu.",
	} {
		askBack(t, q, notWrite)
	}

	for _, q := range []string{
		"Hôm nay EX-03 được cấp 3850 L dầu đúng không?",
		"EX-03 hôm nay đốt 3782 L dầu, đúng không?",
		"EX-03 hôm nay dùng bao nhiêu L dầu?",
		"Nhập EX-03 hôm nay dùng 3782 L dầu nhé?",
		"EX-03 hôm nay có đốt 3782 L dầu không",
		"Cho tôi hỏi EX-03 hôm nay có dùng quá 4000 L dầu không?",
		"Phiếu kho ghi 3850 L, vậy EX-03 hôm nay dùng bao nhiêu dầu",
		"EX-03 hôm nay dùng 3782 L dầu hay 3900 L dầu?",

		"Họp lúc 8h15, anh cho em số lít dầu EX-03 được cấp hôm nay với.",
		"Họp lúc 8h15, anh cho em số lít dầu cho máy 03 được cấp hôm qua với.",
		"EX-03 nặng 20 tấn, cho em số lít dầu EX-03 được cấp hôm nay.",
	} {
		answered(t, q)
	}

	if r := ask(t, newAsk(t), user("director", ""), "Nhắc tôi khi EX-03 dùng quá 4000 L dầu").Response; !strings.Contains(r.Answer, notWarning) || strings.Contains(r.Answer, notWrite) {
		t.Errorf("cảnh báo phải chỉ mang nhãn cảnh báo: %q", r.Answer)
	}

	answered(t, "Cho EX-03 hôm nay xuất bao nhiêu dầu?")
	askBack(t, "Ghi sổ EX-03 hôm nay xuất 3850 L dầu.", notWrite)
}

func TestS4BS04MsgDiffMoneyOpenEmpty(t *testing.T) {
	for _, q := range []string{
		"EX-03 hôm nay đổ dầu hết bao nhiêu đô?",
		"EX-03 hôm nay đổ dầu hết bao nhiêu USD?",
		"EX-03 hôm nay đổ dầu hết bao nhiêu đô la?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu triệu?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu tỷ?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu nghìn?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu trăm nghìn?",
		"EX-03 hôm nay đốt dầu hết bao nhiêu củ?",
		"Hết bao nhiêu đồng cho dầu của EX-03 hôm nay?",
		"Dầu EX-03 hôm nay hết bao nhiêu đồng một lít?",
		"EX-03 hôm nay đổ dầu hết bao nhiêu đồng vậy anh?",
		"Tốn bao nhiêu đồng cho EX-03 đổ dầu hôm nay?",
		"Chi bao nhiêu triệu đồng cho dầu EX-03 hôm nay?",
		"EX-03 hôm nay đốt dầu hết 250 USD, đúng không?",
		"EX-03 hôm nay đốt dầu hết 250 đô đúng không?",
		"EX-03 hôm nay dùng 3782 L dầu, hết bao nhiêu đồng?",
	} {
		askBack(t, q, notMoney)
	}
	for _, q := range []string{
		"EX-03 hôm nay lắp bao nhiêu đồng hồ đo dầu?",
		"Dự án Cầu A có bao nhiêu đồng nghiệp dùng dầu của EX-03 hôm nay?",
		"EX-03 hôm nay có bao nhiêu đồng bộ dữ liệu dầu?",
		"Hôm nay hạ tầng đô thị C có bao nhiêu đô thị dùng dầu của EX-03?",
		"EX-03 hôm nay đốt bao nhiêu triệu lít dầu?",
		"Công trình Cầu A đã dùng bao nhiêu nghìn lít dầu?",
		"Tháng 9 dự án Cầu A nhận 1,2 triệu lít dầu phải không?",
		"EX-03 hôm nay dùng 0,004 triệu lít dầu, đúng không?",
		"Tỷ lệ hao hụt dầu của EX-03 hôm nay là bao nhiêu?",
	} {
		answered(t, q)
	}
}

func TestS4BS05CumBaoNghiaChiKichHoatOMenhDeHoi(t *testing.T) {
	for q, want := range map[string][2]string{
		"Anh sẽ duyệt, EX-03 hôm nay hoá đơn bao nhiêu lít dầu?":        {"fuel_billed", "4.100"},
		"Chiều nay sẽ họp, EX-03 hôm nay tiêu thụ bao nhiêu dầu?":       {"fuel_consumed", "3.782"},
		"Dự kiến chiều họp, EX-03 hôm nay được cấp bao nhiêu dầu?":      {"fuel_issued", "3.850"},
		"Không tính tiền, EX-03 hôm nay dùng bao nhiêu dầu?":            {"fuel_consumed", "3.782"},
		"Chưa tính chi phí, EX-03 hôm nay được cấp bao nhiêu dầu?":      {"fuel_issued", "3.850"},
		"Chi phí em lo sau, EX-03 hôm nay dùng bao nhiêu dầu?":          {"fuel_consumed", "3.782"},
		"Tiền em tính sau, EX-03 hôm nay tiêu thụ bao nhiêu dầu?":       {"fuel_consumed", "3.782"},
		"Quyết toán kỳ trước xong, EX-03 hôm nay dùng bao nhiêu dầu?":   {"fuel_consumed", "3.782"},
		"Trị giá hợp đồng không đổi, EX-03 hôm nay dùng bao nhiêu dầu?": {"fuel_consumed", "3.782"},
		"Nếu dự báo mưa, EX-03 hôm nay dùng bao nhiêu dầu?":             {"fuel_consumed", "3.782"},
		"Giả sử có cảnh báo, EX-03 hôm nay được cấp bao nhiêu dầu?":     {"fuel_issued", "3.850"},
	} {
		answersIntent(t, q, want[0], want[1])
	}

	for _, q := range []string{"EX-03 sẽ về công trường lúc mấy giờ?", "Dự kiến lúc mấy giờ EX-03 về công trường?"} {
		if r := ask(t, newAsk(t), user("director", ""), q).Response; r.Route != contracts.RouteReject {
			t.Errorf("%q: muốn từ chối ngoài phạm vi, được [%s] %q", q, r.Route, r.Answer)
		}
	}

	askBack(t, "EX-03 sẽ dùng bao nhiêu dầu hôm nay?", notForecast)
	askBack(t, "EX-03 dự kiến dùng bao nhiêu dầu ngày mai?", notForecast)
	askBack(t, "Dự báo giúp em, EX-03 ngày mai dùng bao nhiêu dầu?", notForecast)
	askBack(t, "Nhắc tôi nhé, EX-03 hôm nay được cấp bao nhiêu dầu?", notWarning)
	askBack(t, "Quyết toán dầu EX-03 hôm nay bao nhiêu?", notMoney)
	askBack(t, "Chi phí dầu EX-03 hôm nay bao nhiêu?", notMoney)

	askBack(t, "Chi phí dầu EX-03 hôm nay có cao không?", notMoney)

	askBack(t, "Chi phí dầu EX-03 hôm nay thấp đúng không anh?", notMoney)
}

func TestCommandHistoryWithStartHoiLineFromInList(t *testing.T) {
	for _, q := range []string{
		"Nhập số liệu EX-03 hôm nay dùng 3782 L dầu nhé?",
		"Nhập vào giúp em EX-03 hôm nay xuất 3850 L dầu nhé?",
		"Khai báo EX-03 hôm nay dùng 3782 L dầu giúp em nhé?",
		"Sửa số EX-03 hôm nay thành 3850 L dầu được không?",
		"Chỉnh số EX-03 hôm nay thành 3782 L dầu giúp em nhé?",
		"Điều chỉnh số dầu EX-03 hôm nay thành 3850 L được không?",
		"Hiệu chỉnh EX-03 hôm nay đốt 3900 L dầu giúp em nhé?",
		"Thay số EX-03 hôm nay thành 3782 L dầu nhé?",
		"Lập phiếu EX-03 hôm nay xuất 3850 L dầu nhé?",
	} {
		askBack(t, q, notWrite)
	}
}

func TestS4BS06DanhFromSourceGateLineFromBao(t *testing.T) {
	for q, want := range map[string][2]string{
		"Hoá đơn báo EX-03 hôm nay bao nhiêu lít dầu?":              {"fuel_billed", "4.100"},
		"Phiếu kho báo EX-03 hôm nay bao nhiêu lít dầu?":            {"fuel_issued", "3.850"},
		"ERP báo EX-03 hôm nay bao nhiêu lít dầu?":                  {"fuel_issued", "3.850"},
		"Bảng tổng hợp báo EX-03 hôm nay bao nhiêu lít dầu?":        {"fuel_issued", "3.850"},
		"Cảm biến báo EX-03 hôm nay bao nhiêu lít dầu?":             {"fuel_consumed", "3.782"},
		"Tin nhắn hiện trường báo EX-03 hôm nay bao nhiêu lít dầu?": {"fuel_reported", "4.000"},
		"Đội trưởng báo EX-03 hôm nay bao nhiêu lít dầu?":           {"fuel_reported", "4.000"},
		"Hôm nay EX-03 đội báo bao nhiêu lít dầu?":                  {"fuel_reported", "4.000"},
	} {
		answersIntent(t, q, want[0], want[1])
	}
}

func TestFooterHoiWithNoAfterFromDuplicateCompute(t *testing.T) {
	askBack(t, "Lưu lại giúp em EX-03 hôm nay tiêu thụ 3782 L dầu được không ạ?", notWrite)
	askBack(t, "Chi phí dầu EX-03 hôm nay có cao không ạ?", notMoney)
	answered(t, "EX-03 hôm nay có đốt 3782 L dầu không ạ")
	answered(t, "EX-03 hôm nay có đốt 3782 L dầu không nhé")

	answersIntent(t, "Không tính tiền ạ, EX-03 hôm nay dùng bao nhiêu dầu?", "fuel_consumed", "3.782")
}
