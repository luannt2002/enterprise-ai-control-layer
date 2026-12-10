package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/simulations/fixtures"
)

func TestVerdictGap(t *testing.T) {
	rt, err := tenant.Load("../../tenants/construction/pack")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := fixtures.LoadDirectory("../../tenants/construction/seed/entities.yaml")
	if err != nil {
		t.Fatal(err)
	}
	a := &Ask{RT: rt, Deps: Deps{Directory: dir}}
	def, _ := rt.Metrics.Metric("issued_fuel")
	now := time.Date(2026, 10, 19, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	ctx := contracts.WithTenant(context.Background(), "abc-infra")
	for _, c := range []struct {
		q, claimed, want string
		subject          string
		used             []string
	}{
		{q: "EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850"},
		{q: "EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "4000", want: "value"},
		{q: "EX-03 hôm nay được cấp ~4000 L đúng không?", claimed: "4000", want: "residual"},
		{q: "EX-03 hôm nay được cấp > 3000 L đúng không?", claimed: "3000", want: "residual"},
		{q: "EX-03 hôm nay được cấp 3850 L/ngày đúng không?", claimed: "3850", want: "residual"},
		{q: "EX-03 hôm nay được cấp 3850 đúng không?", claimed: "3850", want: "value"},
		{q: "EX-03 được cấp 3850 L đúng không?", claimed: "3850", want: "period"},

		{q: "EX-03 hôm nay được cấp 3.850 đúng không?", claimed: "3850", want: "value"},

		{q: "EX-03 hôm nay được cấp 3.850 m3 đúng không?", claimed: "3850000", want: "value"},

		{q: "EX-03 hôm nay được cấp —3850 L đúng không?", claimed: "3850", want: "residual"},

		{q: "EX-03 hom nay duoc cap 3850 L dung khong?", claimed: "3850", want: "accent"},

		{q: "EX-03 hôm nay được cấp 3850 L đúng không, 3850 L đúng không?", claimed: "3850", want: "marker"},

		{q: "EX-03 của dự án B hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "subject"},
		{q: "Dự án A hôm nay được cấp 3850 L cho EX-03 đúng không?", claimed: "3850", want: "subject"},
		{q: "Máy 03 của dự án A hôm nay được cấp 3850 L đúng không?", claimed: "3850", subject: "EX-03"},

		{q: "EX-03 hôm nay phiếu xuất kho ghi 3850 L đúng không?", claimed: "3850"},
		{q: "EX-03 hôm nay phiếu xuất kho ghi 3900 L đúng không?", claimed: "3900", want: "source", used: []string{"erp"}},
		{q: "EX-03 hôm nay phiếu kho ghi 3900 L đúng không?", claimed: "3900", want: "source", used: []string{"erp"}},
		{q: "EX-03 hôm nay ERP ghi 3900 L đúng không?", claimed: "3900", want: "source"},

		{q: "EX-03 tuần 15/9 được cấp 3500 L đúng không?", claimed: "3500", want: "residual"},

		{q: "EX-03 hôm nay được cấp 3850 L, dự án A 3850 L, đúng không?", claimed: "3850", want: "value"},
		{q: "EX-03 hôm nay được cấp 3850 L, dự án A đúng không?", claimed: "3850", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A được cấp 3850 L, đúng không?", claimed: "3850", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A 5050 L, đúng không?", claimed: "5050", want: "subject"},
		{q: "Lu 02 hôm nay được cấp dầu 1,2 đúng không?", claimed: "1.2", want: "value"},
		{q: "EX-03 hôm nay được cấp dầu 3,85k đúng không?", claimed: "3850"},
		{q: "EX-03 hôm nay được cấp dầu 3,85K đúng không?", claimed: "3850"},
		{q: "EX-03 hôm nay được cấp dầu 3,5k35 đúng không?", claimed: "3850", want: "value"},

		{q: "EX-03 hôm nay được cấp 3850 L (3850 L của dự án A) đúng không?", claimed: "3850", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L: dự án A đúng không?", claimed: "3850", want: "subject"},

		{q: "EX-03 hôm nay được cấp 3850 L. Dự án A, 5050 L đúng không?", claimed: "5050", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L. Dự án, 5050 L đúng không?", claimed: "5050", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L. Máy 03 được cấp 3000 L, đúng không?", claimed: "3000", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L. ERP, 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "ERP, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "EX-03 hôm nay đội báo, được cấp 3850 L đúng không?", claimed: "3850", want: "metric"},
		{q: "Dự án hôm nay được cấp 3850 L cho EX-03 đúng không?", claimed: "3850", want: "subject"},
		{q: "EX-03 hôm nay được cấp 3850 L, máy 03 đúng không?", claimed: "3850", want: "subject"},
		{q: "DZ-03 (máy 03) hôm nay được cấp 3850 L đúng không?", claimed: "3850", subject: "DZ-03"},
		{q: "Lu 02 hôm nay được cấp một nghìn hai lít dầu đúng không?", claimed: "1200", want: "value"},
		{q: "EX-03 hôm nay được cấp ba nghìn tám rưỡi lít dầu đúng không?", claimed: "3850", want: "value"},
		{q: "Lu 02 hôm nay được cấp một nghìn hai lẻ lít dầu đúng không?", claimed: "1200", want: "value"},
		{q: "Lu 02 hôm nay được cấp mười hai trăm lít dầu đúng không?", claimed: "210", want: "value"},

		{q: "Dầu ERP 19-10, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source"},
		{q: "ERP, đội báo 4000 L, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source"},

		{q: "ERP, phiếu xuất kho 3850 L, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source", used: []string{"warehouse_slip"}},
		{q: "ERP, phiếu kho 3850 L, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source", used: []string{"warehouse_slip"}},
		{q: "Đội báo, ERP 3900 L, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "metric", used: []string{"erp"}},
		{q: "ERP mười chín, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "residual", used: []string{"warehouse_slip"}},
		{q: "ERP 3 trăm, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "residual", used: []string{"warehouse_slip"}},
		{q: "Dầu ERP 3 trăm, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source", used: []string{"warehouse_slip"}},
		{q: "Đội báo 3k, vậy EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", used: []string{"warehouse_slip"}},
		{q: "Dầu ERP bốn mươi ba, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source", used: []string{"warehouse_slip"}},
		{q: "Đội báo bốn ngàn, vậy EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", used: []string{"warehouse_slip"}},

		{q: "ERP 8h, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Đội báo ngày 19/10 tuần 43, EX-03 được cấp 4000 L đúng không?", claimed: "4000", want: "metric"},

		{q: "Bao nhiêu ERP, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Dầu ERP. EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Đội báo. EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "metric"},
		{q: "Bao nhiêu định mức, vậy EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "metric"},

		{q: "EX-03 hôm nay đội báo được cấp 3850 L đúng không?", claimed: "3850", want: "residual"},

		{q: "Đội báo, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "metric"},
		{q: "Hoá đơn, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source"},
		{q: "ERP ơi, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Hôm nay, ERP, EX-03 được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Tháng 10, ERP, EX-03 được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Ngày 19/10, ERP, EX-03 được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Ngày 19/10, đội báo, EX-03 được cấp 3850 L đúng không?", claimed: "3850", want: "metric"},
		{q: "ERP ngày 19/10, EX-03 được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Hôm 19/10, ERP, EX-03 được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "“ERP”, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Phiếu xuất kho, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source", used: []string{"warehouse_slip", "erp"}},

		{q: "Dầu ERP, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Kho xuất, ERP, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "Phiếu xuất kho, ERP, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "source"},
		{q: "Dầu, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850"},
		{q: "Kho xuất, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850"},

		{q: "Phiếu kho, EX-03 hôm nay được cấp 3900 L đúng không?", claimed: "3900", want: "source", used: []string{"erp"}},

		{q: "Hôm nay, EX-03 được cấp 3850 L đúng không?", claimed: "3850"},
		{q: "Cho hỏi, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850"},
		{q: "Tổng, EX-03 hôm nay được cấp 3850 L đúng không?", claimed: "3850", want: "residual"},

		{q: "EX-03 hôm nay ERP, được cấp 3900 L đúng không?", claimed: "3900", want: "source"},
		{q: "ERP ghi 3900 L. EX-03 hôm nay đội báo, được cấp 3850 L đúng không?", claimed: "3850", want: "metric"},
		{q: "EX-03 ngày 19/10 được cấp 3850 L máy 03 đúng không?", claimed: "3850"},
	} {
		in := rt.Normalizer.Normalize(c.q, normalization.Options{Now: now})
		res, err := entityresolution.Resolve(ctx, dir, in)
		if err != nil {
			t.Fatal(err)
		}
		subject := c.subject
		if subject == "" {
			if len(res.Entities) == 0 {
				t.Fatalf("%q: không nhận ra thực thể nào", c.q)
			}
			subject = res.Entities[0].ID
		}
		subj, err := a.subjectOf(ctx, subject)
		if err != nil {
			t.Fatal(err)
		}
		used := c.used
		if used == nil {
			used = []string{"warehouse_slip"}
		}
		got := a.verdictGap(in, mentionsOf(res), contracts.Intent{Name: "fuel_issued"}, def,
			contracts.Value{Kind: contracts.ValueQuantity, Number: c.claimed, Unit: "L"}, subj, used)
		if got != c.want {
			t.Errorf("verdictGap(%q, %s) = %q, muốn %q", c.q, c.claimed, got, c.want)
		}
	}
}

func TestPredicateStartQueryRound5(t *testing.T) {
	for _, c := range []struct {
		s          string
		plain, brk bool
	}{
		{" hôm nay được cấp 3850 L ", true, false},
		{" ngày 19/10 được cấp 3850 L ", true, false},
		{" ngày 19/10/2026 ", true, false},
		{" ngày 19-10 ", true, false},
		{" lúc 8:30 ", true, false},
		{" 3.850 ", true, false},
		{" 0,5 ", true, false},
		{": dự án A ", false, false},
		{" - ", false, false},
		{" (", false, false},
		{", ", false, true},
		{". ", false, true},
		{"; ", false, true},
		{"\n", false, true},
		{"a, b", false, true},
		{"19/ 10", false, false},
		{"3850,", false, true},
		{",3850", false, true},
		{"a,5", false, true},
		{"3,a", false, true},
		{"3;850", false, false},
		{"? ", false, true},
		{"! ", false, true},
	} {
		if got := plainBetween(c.s); got != c.plain {
			t.Errorf("plainBetween(%q) = %v, muốn %v", c.s, got, c.plain)
		}
		if got := hasBreak(c.s); got != c.brk {
			t.Errorf("hasBreak(%q) = %v, muốn %v", c.s, got, c.brk)
		}
	}
	at := func(raw, sub string) (int, int) {
		i := strings.Index(raw, sub)
		return i, i + len(sub)
	}
	for _, c := range []struct {
		raw, first, second string
		want               bool
	}{
		{"EX-03 (dự án A) hôm nay", "EX-03", "dự án A", true},
		{"EX-03 [dự án A] hôm nay", "EX-03", "dự án A", true},
		{"EX-03 (dự án A hôm nay", "EX-03", "dự án A", false},
		{"EX-03 [dự án A) hôm nay", "EX-03", "dự án A", false},
		{"EX-03 - dự án A hôm nay", "EX-03", "dự án A", false},
		{"EX-03 ( dự án A ) hôm nay", "EX-03", "dự án A", true},
	} {
		_, fe := at(c.raw, c.first)
		ss, se := at(c.raw, c.second)
		if got := bareWrapped(c.raw, c.raw[fe:ss], se); got != c.want {
			t.Errorf("bareWrapped(%q, %q) = %v, muốn %v", c.raw, c.second, got, c.want)
		}
	}
	for _, c := range []struct {
		raw, sub string
		want     bool
	}{
		{"EX-03 (máy 03) hôm nay", "máy 03", true},
		{"EX-03 [ máy 03 ] hôm nay", "máy 03", true},
		{"EX-03 (máy 03] hôm nay", "máy 03", false},
		{"EX-03 máy 03 hôm nay", "máy 03", false},
	} {
		s, e := at(c.raw, c.sub)
		if got := wrapped(c.raw, s, e); got != c.want {
			t.Errorf("wrapped(%q, %q) = %v, muốn %v", c.raw, c.sub, got, c.want)
		}
	}
}

func TestSubjectGapScopeHoi(t *testing.T) {
	s := subjectFacts{id: "EX-03", ancestors: map[string]bool{"PRJ-A": true}}
	names := []mention{{start: 0, end: 5, ids: []string{"EX-03"}}, {start: 30, end: 37, ids: []string{"PRJ-A"}}}
	if got := s.gap(names, 20); got != "subject" {
		t.Errorf("gap(lo = 20) = %q, muốn \"subject\": phạm vi hỏi chỉ nêu cấp cha", got)
	}
	if got := s.gap(names, 0); got != "" {
		t.Errorf("gap(lo = 0) = %q, muốn \"\": phạm vi hỏi có nêu chủ thể", got)
	}
}
