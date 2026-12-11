package ragcases

import "math"

func ContextPrecisionAtK(relevant []bool) float64 {
	if len(relevant) == 0 {
		return 0
	}
	totalRel := 0
	sumPrec := 0.0
	for i, isRel := range relevant {
		if !isRel {
			continue
		}
		totalRel++
		sumPrec += float64(totalRel) / float64(i+1)
	}
	if totalRel == 0 {
		return 0
	}
	return sumPrec / float64(totalRel)
}

func FaithfulnessScore(supportedClaims, totalClaims int) float64 {
	if totalClaims <= 0 {
		return 1.0
	}
	if supportedClaims <= 0 {
		return 0
	}
	if supportedClaims >= totalClaims {
		return 1.0
	}
	return float64(supportedClaims) / float64(totalClaims)
}

func AnswerRelevanceCosine(queryVec, reverseQuestionVec []float64) float64 {
	if len(queryVec) == 0 || len(queryVec) != len(reverseQuestionVec) {
		return 0
	}
	var dot, na, nb float64
	for i := range queryVec {
		dot += queryVec[i] * reverseQuestionVec[i]
		na += queryVec[i] * queryVec[i]
		nb += reverseQuestionVec[i] * reverseQuestionVec[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	cos := dot / (math.Sqrt(na) * math.Sqrt(nb))
	if cos < 0 {
		return 0
	}
	if cos > 1 {
		return 1
	}
	return cos
}
