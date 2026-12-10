package rag

import "math"

type ScoreCalibrator interface {
	Calibrate(raw []float64) []float64
}

type IdentityCalibrator struct{}

func (IdentityCalibrator) Calibrate(raw []float64) []float64 {
	out := make([]float64, len(raw))
	copy(out, raw)
	return out
}

type RelativePeakCalibrator struct {
	MinRawPeak float64
}

func (c RelativePeakCalibrator) Calibrate(raw []float64) []float64 {
	out := make([]float64, len(raw))
	if len(raw) == 0 {
		return out
	}
	peak := 0.0
	for _, s := range raw {
		if finitePositive(s) && s > peak {
			peak = s
		}
	}
	if peak == 0 || (c.MinRawPeak > 0 && peak < c.MinRawPeak) {
		return out
	}
	for i, s := range raw {
		if finitePositive(s) {
			out[i] = clampUnit(s / peak)
		}
	}
	return out
}

type SigmoidLogitCalibrator struct {
	Scale float64
	Bias  float64
}

func (c SigmoidLogitCalibrator) Calibrate(raw []float64) []float64 {
	out := make([]float64, len(raw))
	scale := c.Scale
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1.0
	}
	bias := c.Bias
	if math.IsNaN(bias) || math.IsInf(bias, 0) {
		bias = 0.0
	}
	for i, s := range raw {
		if math.IsNaN(s) {
			continue
		}
		if math.IsInf(s, 1) {
			out[i] = 1.0
			continue
		}
		if math.IsInf(s, -1) {
			out[i] = 0.0
			continue
		}
		z := scale*s + bias
		switch {
		case z >= 0:
			out[i] = 1.0 / (1.0 + math.Exp(-z))
		default:
			e := math.Exp(z)
			out[i] = e / (1.0 + e)
		}
	}
	return out
}

func finitePositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func clampUnit(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
