package main

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"strconv"
	"strings"
)

const tn = "abc-infra"

type spy struct{ last []contracts.Evidence }

func (s *spy) Generate(_ context.Context, req models.Request) (contracts.Draft, error) {
	s.last = req.Evidence
	return contracts.Draft{Text: "x"}, nil
}

func paragraph(rt *tenant.Runtime, names map[string]string, o ingestion.Observation) string {
	label := o.Metric
	if d, ok := rt.Metrics.Metric(o.Metric); ok && d.Label != "" {
		label = d.Label
	}
	name := names[o.Entity]
	if name == "" {
		name = o.Entity
	}
	return fmt.Sprintf("Ngày %s, %s: %s %s (%s).", o.On.Format("2006-01-02"), name, label, o.Raw, rt.Metrics.SourceLabel(o.Metric, o.Source))
}

type comp struct{ ent, date, metric, src string }

var derived = map[string][]comp{
	"WIN-I-022": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-07", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"RL-02", "2026-10-19", "issued_fuel", "warehouse_slip"}},
	"WIN-I-115": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-07", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"RL-02", "2026-10-19", "issued_fuel", "warehouse_slip"}},
	"WIN-I-023": {{"EX-03", "2026-09-15", "issued_fuel", "warehouse_slip"}, {"RL-02", "2026-09-20", "issued_fuel", "warehouse_slip"}, {"EX-07", "2026-09-22", "issued_fuel", "warehouse_slip"}},
	"WIN-I-057": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-03", "2026-10-20", "issued_fuel", "warehouse_slip"}},
	"WIN-I-058": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-03", "2026-10-20", "issued_fuel", "warehouse_slip"}, {"EX-07", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"RL-02", "2026-10-19", "issued_fuel", "warehouse_slip"}},
	"WIN-I-095": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-03", "2026-10-19", "measured_consumption", "fuel_sensor"}},
	"WIN-I-096": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-03", "2026-10-19", "measured_consumption", "fuel_sensor"}},
	"WIN-I-097": {{"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}, {"EX-03", "2026-10-19", "measured_consumption", "fuel_sensor"}},
	"WIN-I-098": {{"EX-03", "2026-10-19", "reported_fuel", "site_report_form"}, {"EX-03", "2026-10-19", "issued_fuel", "warehouse_slip"}},
}

func isWorldEnt(e string) bool {
	switch e {
	case "EX-03", "DZ-05", "EX-07", "RL-07", "RL-02":
		return true
	}
	return false
}

func num(s string) (float64, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "-")
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Count(s, ".") >= 1 && len(s) > 4 && s[len(s)-4] == '.' {
		s = strings.ReplaceAll(s, ".", "")
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}

func isNum(s string) bool { _, ok := num(s); return ok }
