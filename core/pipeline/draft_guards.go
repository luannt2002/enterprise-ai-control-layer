package pipeline

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/reliability/validation"
)

func applyDraftGuards(draft *contracts.Draft) {
	if draft == nil || draft.Text == "" {
		return
	}
	draft.Text = validation.StripReasoning(draft.Text)
	if cr := validation.ParseCritiqueTokens(draft.Text); cr.SupportedCount > 0 || cr.UnsupportedCount > 0 {
		draft.Text = cr.Cleaned
		if validation.ShouldRefuseCritique(cr, 0.5) {
			draft.Refused = true
		}
	}
	if !draft.Refused && validation.DetectDegeneration(draft.Text, 24, 0.28, 0.45).Degenerated {
		draft.Refused = true
	}
}
