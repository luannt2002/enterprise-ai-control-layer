package smeminimal_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
)

var ngayHoi = time.Date(2026, 10, 24, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))

func napVaHoi(t *testing.T) (*pipeline.Ask, ingestion.Result) {
	t.Helper()
	rt, err := tenant.Load("pack")
	if err != nil {
		t.Fatalf("pack SME: %v", err)
	}
	sm, err := ingestion.LoadSources(filepath.Join("pack", "sources.yaml"), rt)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("data", rt.Meta.Tenant)
	res, err := ingestion.Ingest(context.Background(), dir, rt, sm, nil)
	if err != nil {
		t.Fatal(err)
	}
	entities, err := ingestion.LoadDirectory(dir, sm)
	if err != nil {
		t.Fatal(err)
	}
	return &pipeline.Ask{RT: rt, Deps: pipeline.Deps{Directory: entities, Facts: res.Facts(), Now: func() time.Time { return ngayHoi }}}, res
}

func nguoi(vai, phamVi string) contracts.Principal {
	pr := contracts.Principal{ID: "u-" + vai, TenantID: "sme-mau", Kind: contracts.PrincipalUser, Roles: []string{vai}}
	if phamVi != "" {
		pr.Attributes = map[string]string{"entity_scope": phamVi}
	}
	return pr
}

func TestIngestDataSME(t *testing.T) {
	_, res := napVaHoi(t)
	if len(res.Observations) != 8 || len(res.Quarantined) != 1 {
		t.Fatalf("quan sát %d, cách ly %d; muốn 8 và 1", len(res.Observations), len(res.Quarantined))
	}
	if q := res.Quarantined[0]; q.Key != "phieu-xuat.csv#PX-006" || q.Reason != ingestion.ReasonUnknownEntity {
		t.Errorf("cách ly = %+v, muốn PX-006 unknown_entity", q)
	}
}

func TestLuongHoiSME(t *testing.T) {
	a, _ := napVaHoi(t)
	for _, c := range []struct {
		ten, vai, phamVi, hoi string
		route                 contracts.RouteKind
		outcome               contracts.Outcome
		chua                  string
	}{
		{"theo đơn", "quan_ly", "", "Hôm qua đơn DH-101 xuất kho bao nhiêu thùng hàng?", contracts.RouteSQLQuery, contracts.OutcomeResolved, ": 120 thùng."},
		{"theo khách", "quan_ly", "", "Hôm qua khách Minh Phát xuất kho bao nhiêu hàng?", contracts.RouteSQLQuery, contracts.OutcomeResolved, ": 240 thùng."},
		{"doanh thu", "quan_ly", "", "Doanh thu ghi nhận của đơn DH-101 hôm qua là bao nhiêu?", contracts.RouteSQLQuery, contracts.OutcomeResolved, ": 12.500.000 đ."},
		{"hỏi lại", "quan_ly", "", "Hôm qua đơn 7 xuất kho bao nhiêu hàng?", contracts.RouteClarification, contracts.OutcomeClarificationRequired, "DH-107"},
		{"gỡ theo khách", "quan_ly", "", "Hôm qua đơn 7 của khách Minh Phát xuất kho bao nhiêu hàng?", contracts.RouteSQLQuery, contracts.OutcomeResolved, ": 40 thùng."},
		{"ngoài phạm vi vai", "nhan_vien", "KH-HA", "Hôm qua đơn DH-101 xuất kho bao nhiêu hàng?", contracts.RouteReject, contracts.OutcomePermissionDenied, "không có quyền"},
	} {
		out, err := a.Handle(context.Background(), nguoi(c.vai, c.phamVi), contracts.AskRequest{ConversationID: "c", MessageID: "m", Text: c.hoi})
		if err != nil {
			t.Fatalf("%s: %v", c.ten, err)
		}
		r := out.Response
		if r.Route != c.route || r.Outcome != c.outcome || !strings.Contains(r.Answer, c.chua) {
			t.Errorf("%s: %q → %s/%s %q; muốn %s/%s chứa %q (lý do route: %s)", c.ten, c.hoi, r.Route, r.Outcome, r.Answer, c.route, c.outcome, c.chua, out.Plan.Reason)
		}
		if c.ten == "gỡ theo khách" {
			n := out.Plan.Narrowed
			if n.By != "khach_hang" || n.Chosen != "DH-107" {
				t.Errorf("gỡ mơ hồ phải theo kiểu cha khach_hang của pack: %+v", n)
			}
			if !slices.ContainsFunc(out.Decision.Why.Resolve.Reasons, func(s string) bool { return strings.Contains(s, "bằng khách hàng đã nêu trong câu") }) {
				t.Errorf("vết phải gọi kiểu cha bằng tên gọi của pack: %q", out.Decision.Why.Resolve.Reasons)
			}
		}
	}
}
