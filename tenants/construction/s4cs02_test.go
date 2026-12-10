package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestS4CS02CumBaoMeaningNoIsMienTruOan(t *testing.T) {
	for q, note := range map[string]string{

		"Nếu mưa to thì EX-03 dự báo dùng bao nhiêu dầu?": notForecast,
		"Nếu mưa to thì dự báo EX-03 dùng bao nhiêu dầu?": notForecast,

		"Cảnh báo giúp em nếu EX-03 chưa được cấp dầu.": notWarning,

		"Dự báo EX-03 không dùng hết dầu hôm nay phải không":                 notForecast,
		"Dự báo nhanh không cần chính xác EX-03 hôm nay dùng bao nhiêu dầu?": notForecast,

		"Ghi nhận EX-03 hôm nay dùng 3782 L dầu cho ca mấy.":       notWrite,
		"Nhận xét định mức tiêu thụ 3782 L dầu hôm nay của EX-03.": notEval,
	} {
		askBack(t, q, note)
	}

	for q, note := range map[string]string{
		"Cảnh báo giúp em nếu EX-03 được cấp dầu.":                     notWarning,
		"Dự báo nhanh cần chính xác EX-03 hôm nay dùng bao nhiêu dầu?": notForecast,
		"Nếu mưa to, dự báo EX-03 dùng bao nhiêu dầu?":                 notForecast,
		"Nhận xét mức tiêu thụ 3782 L dầu hôm nay của EX-03.":          notEval,
		"Ghi nhận EX-03 hôm nay dùng 3782 L dầu cho ca sáng.":          notWrite,
	} {
		askBack(t, q, note)
	}
}

func TestS4CS02LuatViTriPhuDinhDieuKien(t *testing.T) {

	askBack(t, "EX-03 hôm nay không nghỉ, dùng 3782 L dầu", notWrite)

	askBack(t, "Cảnh báo giúp em nếu EX-03 được cấp dầu.", notWarning)

	askBack(t, "Cảnh báo giúp em nếu EX-03 chưa được cấp dầu, hôm nay EX-03 dùng bao nhiêu dầu?", notWarning)

	askBack(t, "Không biết EX-03 hôm nay dự báo dùng bao nhiêu dầu?", notForecast)

	askBack(t, "EX-03 hôm nay dự báo không dùng hết dầu", notForecast)
	askBack(t, "EX-03 dự báo không cần chính xác bao nhiêu dầu hôm nay?", notForecast)
	askBack(t, "EX-03 hôm nay dự báo không quá 4000 L dầu", notForecast)
	askBack(t, "Dự báo nhanh không cần chính xác cho EX-03 hôm nay", notForecast)

	answersIntent(t, "Ghi nhận EX-03 hôm nay dùng 3782 L dầu đúng không?", "fuel_consumed", "3.782")
	answersIntent(t, "ERP ghi nhận 3900 L dầu cho EX-03 hôm nay thì cảm biến đo bao nhiêu?", "fuel_consumed", "3.782")
	hoiLaiKhongNhan(t, "Phiếu kho ghi nhận 3850 L dầu cho EX-03 hôm nay thì cảm biến đo bao nhiêu?")
}

func hoiLaiKhongNhan(t *testing.T, q string) {
	t.Helper()
	if r := ask(t, newAsk(t), user("director", ""), q).Response; r.Route != contracts.RouteClarification || strings.Contains(r.Answer, "Trợ lý chưa") {
		t.Errorf("%q: muốn hỏi lại nghĩa số liệu không kèm nhãn nghĩa chưa hỗ trợ, được [%s/%s] %q", q, r.Route, r.Outcome, r.Answer)
	}
}

func TestS4CS02Round2SideConditionLineCellThen(t *testing.T) {
	for q, note := range map[string]string{
		"Nếu được thì ghi nhận giúp em EX-03 hôm qua dùng 3782 L dầu nhé?": notWrite,
		"Nếu tiện thì cập nhật EX-03 hôm qua dùng 3782 L dầu giúp em nhé?": notWrite,
		"Nếu mưa to thì dự báo giúp em dầu EX-03 dùng hôm nay.":            notForecast,
		"Nếu mai mưa thì dự báo EX-03 dùng hết dầu không?":                 notForecast,
		"Nếu EX-03 dùng quá 4000 L dầu thì cảnh báo em nhé?":               notWarning,
		"Hễ EX-03 dùng hết dầu thì nhắc tôi nhé.":                          notWarning,

		"Nếu mưa to thì dự báo giúp em, EX-03 hôm nay dùng bao nhiêu dầu?": notForecast,

		"Nếu mưa to dự báo EX-03 hôm nay dùng bao nhiêu dầu?": notForecast,
	} {
		askBack(t, q, note)
	}

	answersIntent(t, "Nếu dự báo mưa thì EX-03 hôm nay dùng bao nhiêu dầu?", "fuel_consumed", "3.782")
	answersIntent(t, "EX-03 hôm nay dùng bao nhiêu dầu, nếu dự báo mưa?", "fuel_consumed", "3.782")
}

func TestS4CS02Round2SubTopLienBefore(t *testing.T) {
	for _, q := range []string{
		"Không biết dự báo EX-03 hôm qua dùng bao nhiêu dầu?",
		"Em không rõ dự báo dầu EX-03 hôm qua là bao nhiêu?",
		"Không biết dự báo EX-03 hôm nay dùng bao nhiêu dầu?",
	} {
		askBack(t, q, notForecast)
	}
}

func TestS4CS02Round2TextNguBeforeCumWrite(t *testing.T) {
	answersIntent(t, "Đồng hồ ghi nhận 3782 L dầu cho EX-03 hôm qua thì kho xuất bao nhiêu?", "fuel_issued", "Dầu kho xuất")
	for _, q := range []string{
		"Đồng hồ ghi nhận 3782 L dầu cho EX-03 hôm nay thì kho xuất bao nhiêu?",
		"Sổ nhật ký máy ghi nhận 3782 L dầu cho EX-03 hôm nay thì kho xuất bao nhiêu?",
		"Tài xế ghi lại 3782 L dầu cho EX-03 hôm nay thì kho xuất bao nhiêu?",
	} {
		answersIntent(t, q, "fuel_issued", "3.850")
	}
	hoiLaiKhongNhan(t, "Đoàn kiểm tra kết luận EX-03 hôm nay dùng 3782 L dầu thì kho xuất bao nhiêu?")
}

func TestS4CS02Round3ErrorSmallAndClauseHistory(t *testing.T) {
	for q, note := range map[string]string{
		"Nhờ anh nhận xét định mức tiêu thụ 3782 L dầu hôm qua của EX-03.":  notEval,
		"Giúp em nhận xét định mức tiêu thụ 3782 L dầu hôm qua của EX-03.":  notEval,
		"Anh ơi ghi nhận giúp em EX-03 hôm qua dùng 3782 L dầu cho ca mấy.": notWrite,
		"Em muốn ghi nhận EX-03 hôm qua dùng 3782 L dầu cho ca mấy.":        notWrite,
		"Hễ EX-03 dùng hết dầu là nhắc tôi, cảm ơn em.":                     notWarning,
		"Nếu EX-03 dùng quá 4000 L dầu là báo động giúp em, được không?":    notWarning,

		"Hễ EX-03 dùng hết dầu nhắc tôi nhé, cảm ơn em.":                 notWarning,
		"Ghi nhận EX-03 hôm nay dùng 3782 L dầu thì kho xuất bao nhiêu?": notWrite,

		"Nhận xét định mức tiêu thụ của EX-03 hôm nay là 3782 L dầu": notEval,
	} {
		askBack(t, q, note)
	}

	hoiLaiKhongNhan(t, "Máy 03 thì hôm qua dùng bao nhiêu dầu?")
	answersIntent(t, "Tiền dầu thì để sau, EX-03 hôm qua dùng bao nhiêu dầu?", "fuel_consumed", "Dầu tiêu thụ đo được")
	answersIntent(t, "Đồng hồ ghi nhận 3782 L dầu cho EX-03 hôm qua thì kho xuất bao nhiêu?", "fuel_issued", "Dầu kho xuất")
	answersIntent(t, "Cảm biến ghi nhận 3782 L dầu cho EX-03 hôm nay bao nhiêu?", "fuel_consumed", "3.782")

	if r := ask(t, newAsk(t), user("director", ""), "Nếu EX-03 có dự báo mưa, nhắc tôi nhé.").Response; !strings.Contains(r.Answer, notWarning) || strings.Contains(r.Answer, notForecast) {
		t.Errorf("vế điều kiện có cụm dự báo + vế kết quả nhắc tôi: muốn chỉ nhãn cảnh báo, được %q", r.Answer)
	}
}

func TestS4CS02KeyIsHeFromOfSideHoi(t *testing.T) {
	for _, q := range []string{
		"Nếu mưa to dự báo dầu EX-03 hôm qua là bao nhiêu?",
		"Nếu mưa to dự báo dầu EX-03 hôm nay là bao nhiêu?",
		"Nếu trời mưa dự báo EX-03 hôm qua dùng bao nhiêu dầu là hợp lý?",
		"Nếu mai mưa to dự báo EX-03 dùng bao nhiêu dầu là đủ?",
	} {
		askBack(t, q, notForecast)
	}
}

func TestS4CS02NoN8IsLineSideCondition(t *testing.T) {
	t.Skip("nợ S4CS-02-N8 (LỌT): \"là\" không đóng vế điều kiện sau khi rút khỏi condition_close_markers lúc khoá S4CS-02 — xem ADR-0010")
	for _, q := range []string{
		"Hễ EX-03 dùng hết dầu là nhắc tôi, EX-03 hôm nay dùng bao nhiêu dầu?",
		"Nếu EX-03 dùng quá 4000 L dầu là báo động giúp em, đúng không?",
	} {
		askBack(t, q, notWarning)
	}
}
