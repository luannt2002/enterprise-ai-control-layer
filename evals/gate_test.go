package evals

import "testing"

func TestEvalGatePassesAndDetectsViolations(t *testing.T) {
	gate := NewEvalGate(
		MinPassRateRule{Min: 0.90},
		MaxHallucinationRule{Max: 0.02},
		MaxErrorRateRule{Max: 0.05},
		MaxP95LatencyRule{MaxMs: 2500},
	)

	good := gate.Evaluate(GateMetrics{
		TotalCases:        100,
		PassedCases:       95,
		HallucinationRate: 0.01,
		ErrorRate:         0.02,
		P95LatencyMs:      1200,
	})
	if !good.Passed || len(good.Violations) != 0 {
		t.Fatalf("expected pass, got %+v", good)
	}

	bad := gate.Evaluate(GateMetrics{
		TotalCases:        100,
		PassedCases:       80,
		HallucinationRate: 0.05,
		ErrorRate:         0.10,
		P95LatencyMs:      3500,
	})
	if bad.Passed || len(bad.Violations) != 4 {
		t.Fatalf("expected 4 violations, got %+v", bad)
	}
}

type customRule struct{}

func (customRule) Name() string { return "custom_min_cases" }
func (customRule) Check(m GateMetrics) *GateViolation {
	if m.TotalCases < 10 {
		return &GateViolation{Rule: "custom_min_cases", Detail: "too few cases"}
	}
	return nil
}

func TestEvalGateSupportsOCPRegistration(t *testing.T) {
	gate := NewEvalGate()
	gate.Register(customRule{})
	rep := gate.Evaluate(GateMetrics{TotalCases: 3})
	if rep.Passed || len(rep.Violations) != 1 || rep.Violations[0].Rule != "custom_min_cases" {
		t.Fatalf("expected custom OCP rule failure, got %+v", rep)
	}
}

func TestEvaluateReportBridgesRunnerReportToGate(t *testing.T) {
	runRep := Report{
		Results: []CaseResult{
			{ID: "c1", Pass: true},
			{ID: "c2", Pass: true},
			{ID: "c3", Pass: false, Problems: []string{AskErrorProblem + "timeout"}},
		},
	}
	gate := NewEvalGate(MinPassRateRule{Min: 0.80}, MaxErrorRateRule{Max: 0.10})
	res := EvaluateReport(runRep, gate)
	if res.Passed || len(res.Violations) != 2 {
		t.Fatalf("expected 2 gate violations from report, got %+v", res)
	}
}
