package pipeline

import (
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const ReferenceLabel = "TÀI LIỆU THAM KHẢO, không phải của người hỏi — "

func (a *Ask) isReference(docID string) bool {
	for _, p := range a.RT.Meta.ReferencePrefixes {
		if p != "" && strings.HasPrefix(docID, p) {
			return true
		}
	}
	return false
}

func (a *Ask) labelReferences(ev []contracts.Evidence) []contracts.Evidence {
	if len(a.RT.Meta.ReferencePrefixes) == 0 || len(ev) == 0 {
		return ev
	}
	out := make([]contracts.Evidence, len(ev))
	for i, e := range ev {
		if a.isReference(e.Source.DocumentID) && !strings.HasPrefix(e.Source.Name, ReferenceLabel) {
			e.Source.Name = ReferenceLabel + e.Source.Name
		}
		out[i] = e
	}
	return out
}
