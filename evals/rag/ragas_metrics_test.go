package ragcases

import (
	"math"
	"testing"
)

func TestRAGASMetrics(t *testing.T) {
	apGood := ContextPrecisionAtK([]bool{true, true, false})
	apBad := ContextPrecisionAtK([]bool{false, true, true})
	if math.Abs(apGood-1.0) > 1e-9 || apBad >= apGood {
		t.Fatalf("expected rank-sensitive AP@K good=%.3f > bad=%.3f", apGood, apBad)
	}
	if FaithfulnessScore(3, 4) != 0.75 || FaithfulnessScore(0, 0) != 1.0 {
		t.Fatal("unexpected FaithfulnessScore")
	}
	if AnswerRelevanceCosine([]float64{1, 0}, []float64{-1, 0}) != 0 || math.Abs(AnswerRelevanceCosine([]float64{1, 1}, []float64{1, 1})-1.0) > 1e-9 {
		t.Fatal("unexpected AnswerRelevanceCosine")
	}
}
