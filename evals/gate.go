package evals

import "fmt"

type GateMetrics struct {
	TotalCases        int
	PassedCases       int
	HallucinationRate float64
	ErrorRate         float64
	P95LatencyMs      float64
}

func (m GateMetrics) PassRate() float64 {
	if m.TotalCases <= 0 {
		return 0
	}
	return float64(m.PassedCases) / float64(m.TotalCases)
}

type GateViolation struct {
	Rule   string
	Detail string
}

type EvalRule interface {
	Name() string
	Check(m GateMetrics) *GateViolation
}

type MinPassRateRule struct {
	Min float64
}

func (r MinPassRateRule) Name() string { return "min_pass_rate" }
func (r MinPassRateRule) Check(m GateMetrics) *GateViolation {
	if m.PassRate() < r.Min {
		return &GateViolation{
			Rule:   r.Name(),
			Detail: fmt.Sprintf("pass_rate %.4f < required %.4f (%d/%d)", m.PassRate(), r.Min, m.PassedCases, m.TotalCases),
		}
	}
	return nil
}

type MaxHallucinationRule struct {
	Max float64
}

func (r MaxHallucinationRule) Name() string { return "max_hallucination_rate" }
func (r MaxHallucinationRule) Check(m GateMetrics) *GateViolation {
	if m.HallucinationRate > r.Max {
		return &GateViolation{
			Rule:   r.Name(),
			Detail: fmt.Sprintf("hallucination_rate %.4f > max %.4f", m.HallucinationRate, r.Max),
		}
	}
	return nil
}

type MaxErrorRateRule struct {
	Max float64
}

func (r MaxErrorRateRule) Name() string { return "max_error_rate" }
func (r MaxErrorRateRule) Check(m GateMetrics) *GateViolation {
	if m.ErrorRate > r.Max {
		return &GateViolation{
			Rule:   r.Name(),
			Detail: fmt.Sprintf("error_rate %.4f > max %.4f", m.ErrorRate, r.Max),
		}
	}
	return nil
}

type MaxP95LatencyRule struct {
	MaxMs float64
}

func (r MaxP95LatencyRule) Name() string { return "max_p95_latency_ms" }
func (r MaxP95LatencyRule) Check(m GateMetrics) *GateViolation {
	if r.MaxMs > 0 && m.P95LatencyMs > r.MaxMs {
		return &GateViolation{
			Rule:   r.Name(),
			Detail: fmt.Sprintf("p95_latency_ms %.2f > max %.2f", m.P95LatencyMs, r.MaxMs),
		}
	}
	return nil
}

type GateReport struct {
	Passed     bool
	Violations []GateViolation
}

type EvalGate struct {
	rules []EvalRule
}

func NewEvalGate(rules ...EvalRule) *EvalGate {
	g := &EvalGate{}
	for _, r := range rules {
		if r != nil {
			g.rules = append(g.rules, r)
		}
	}
	return g
}

func (g *EvalGate) Register(rule EvalRule) {
	if g != nil && rule != nil {
		g.rules = append(g.rules, rule)
	}
}

func (g *EvalGate) Evaluate(m GateMetrics) GateReport {
	rep := GateReport{Passed: true}
	if g == nil {
		return rep
	}
	for _, r := range g.rules {
		if v := r.Check(m); v != nil {
			rep.Passed = false
			rep.Violations = append(rep.Violations, *v)
		}
	}
	return rep
}
