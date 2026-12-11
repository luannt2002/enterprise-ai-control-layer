package router

import (
	"math"
	"strings"
)

type SemanticRoute struct {
	Name       string
	Threshold  float64
	Utterances [][]float32
}

type SemanticMatch struct {
	Route   string
	Score   float64
	Matched bool
}

type SemanticRouter struct {
	routes           []normalizedRoute
	defaultThreshold float64
}

type normalizedRoute struct {
	name      string
	threshold float64
	vecs      [][]float32
}

func NewSemanticRouter(routes []SemanticRoute, defaultThreshold float64) *SemanticRouter {
	if defaultThreshold <= 0 || defaultThreshold > 1 {
		defaultThreshold = 0.78
	}
	norm := make([]normalizedRoute, 0, len(routes))
	for _, r := range routes {
		name := strings.TrimSpace(r.Name)
		if name == "" || len(r.Utterances) == 0 {
			continue
		}
		th := r.Threshold
		if th <= 0 || th > 1 {
			th = defaultThreshold
		}
		vecs := make([][]float32, 0, len(r.Utterances))
		for _, u := range r.Utterances {
			if unit, ok := normalizeUnit32(u); ok {
				vecs = append(vecs, unit)
			}
		}
		if len(vecs) > 0 {
			norm = append(norm, normalizedRoute{name: name, threshold: th, vecs: vecs})
		}
	}
	return &SemanticRouter{routes: norm, defaultThreshold: defaultThreshold}
}

func (sr *SemanticRouter) Match(queryVec []float32) SemanticMatch {
	if sr == nil || len(sr.routes) == 0 {
		return SemanticMatch{}
	}
	qUnit, ok := normalizeUnit32(queryVec)
	if !ok {
		return SemanticMatch{}
	}
	best := SemanticMatch{}
	for _, r := range sr.routes {
		routeBest := -1.0
		for _, u := range r.vecs {
			if len(u) != len(qUnit) {
				continue
			}
			if sim := dotUnit32(qUnit, u); sim > routeBest {
				routeBest = sim
			}
		}
		if routeBest >= r.threshold && routeBest > best.Score {
			best = SemanticMatch{Route: r.name, Score: routeBest, Matched: true}
		}
	}
	return best
}

func normalizeUnit32(v []float32) ([]float32, bool) {
	if len(v) == 0 {
		return nil, false
	}
	var sum float64
	for _, x := range v {
		f := float64(x)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, false
		}
		sum += f * f
	}
	if sum == 0 {
		return nil, false
	}
	inv := float32(1.0 / math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out, true
}

func dotUnit32(a, b []float32) float64 {
	var sum float64
	for i := range a {
		sum += float64(a[i]) * float64(b[i])
	}
	return sum
}
