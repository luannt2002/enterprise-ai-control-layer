package construction_test

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestL5bCountNumberPackDeclaredNotDate(t *testing.T) {
	q := "EX-03 hôm nay được cấp 3850 L cho 10-12 xe đúng không?"
	r := ask(t, newAsk(t), user("director", ""), q).Response
	if r.Route != contracts.RouteSQLQuery || r.Outcome != contracts.OutcomeResolved || r.Intent != "fuel_issued" || r.Clarification != nil ||
		!strings.Contains(r.Answer, "3.850 L") || strings.Contains(r.Answer, "mốc thời gian") {
		t.Errorf("%q: muốn trả số kho xuất 3.850 L (SQL_QUERY / RESOLVED / fuel_issued), không hỏi lại mốc thời gian; được [%s/%s/%s] %q",
			q, r.Route, r.Outcome, r.Intent, r.Answer)
	}
}

func TestL5bGiaTriDaNeuXetCaMenhDe(t *testing.T) {
	askBack(t, "Nhận xét định mức tiêu thụ bao nhiêu thì hợp lý với 3782 L dầu của EX-03 hôm nay", notEval)
}
