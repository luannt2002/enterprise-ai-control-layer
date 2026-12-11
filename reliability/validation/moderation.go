package validation

import "strings"

type ModerationAction string

const (
	ModerationAllow    ModerationAction = "allow"
	ModerationSoftFlag ModerationAction = "soft_flag"
	ModerationBlock    ModerationAction = "block"
)

type ModerationPolicy struct {
	BlockScore            float64
	Strict                bool
	AlwaysBlockCategories map[string]struct{}
	CategoryThresholds    map[string]float64
}

type ModerationResult struct {
	Action      ModerationAction
	TopCategory string
	TopScore    float64
}

func DefaultModerationPolicy() ModerationPolicy {
	return ModerationPolicy{
		BlockScore: 0.90,
		AlwaysBlockCategories: map[string]struct{}{
			"sexual/minors": {},
		},
	}
}

func DecideModeration(policy ModerationPolicy, flagged bool, scores map[string]float64) ModerationResult {
	threshold := policy.BlockScore
	if threshold <= 0 {
		threshold = 0.90
	}
	if !flagged && len(scores) == 0 {
		return ModerationResult{Action: ModerationAllow}
	}
	topCat := ""
	topScore := -1.0
	var blockCat string
	blockScore := -1.0
	for cat, score := range scores {
		normCat := strings.ToLower(strings.TrimSpace(cat))
		if _, always := policy.AlwaysBlockCategories[normCat]; always && (flagged || score >= 0.05) {
			return ModerationResult{Action: ModerationBlock, TopCategory: normCat, TopScore: score}
		}
		if score > topScore {
			topScore = score
			topCat = normCat
		}
		catThreshold := threshold
		if custom, ok := policy.CategoryThresholds[normCat]; ok && custom > 0 {
			catThreshold = custom
		}
		if score >= catThreshold && score > blockScore {
			blockScore = score
			blockCat = normCat
		}
	}
	if !flagged {
		return ModerationResult{Action: ModerationAllow, TopCategory: topCat, TopScore: max(topScore, 0)}
	}
	if len(scores) == 0 || policy.Strict {
		return ModerationResult{Action: ModerationBlock, TopCategory: topCat, TopScore: max(topScore, 0)}
	}
	if blockCat != "" {
		return ModerationResult{Action: ModerationBlock, TopCategory: blockCat, TopScore: blockScore}
	}
	return ModerationResult{Action: ModerationSoftFlag, TopCategory: topCat, TopScore: max(topScore, 0)}
}
