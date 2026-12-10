package validation

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

func Subjects(question string, draft contracts.Draft, ev []contracts.Evidence, groups [][][]string) []contracts.Violation {
	if len(groups) == 0 {
		return nil
	}
	cited := map[string]bool{}
	for _, c := range draft.Claims {
		for _, id := range c.EvidenceIDs {
			cited[id] = true
		}
	}
	var src strings.Builder
	for _, e := range ev {
		if cited[e.ID] {
			src.WriteString(e.Source.Name + "\n" + e.Text + "\n")
		}
	}
	var out []contracts.Violation
	for _, g := range groups {
		have := subjectsIn(src.String(), g)
		if len(have) == 0 {
			continue
		}
		for _, side := range []struct{ who, text string }{{"câu hỏi", question}, {"câu trả lời", draft.Text}} {
			said := subjectsIn(side.text, g)
			if len(said) > 0 && !shareSubject(said, have) {
				out = append(out, contracts.Violation{Validator: "knowledge_subject", Code: "SUBJECT_MISMATCH", Severity: contracts.SeverityS1,
					Detail: fmt.Sprintf("%s nêu %s mà đoạn được trích nêu %s — đối tượng khác cùng nhóm", side.who, quoted(said), quoted(have))})
			}
		}
	}
	return out
}

func subjectsIn(text string, g [][]string) map[int]string {
	out := map[int]string{}
	for i, phrases := range g {
		for _, p := range phrases {
			if normalization.ContainsPhrase(text, p) {
				out[i] = p
				break
			}
		}
	}
	return out
}

func shareSubject(a, b map[int]string) bool {
	for i := range a {
		if _, ok := b[i]; ok {
			return true
		}
	}
	return false
}

func quoted(m map[int]string) string {
	var q []string
	for _, i := range slices.Sorted(maps.Keys(m)) {
		q = append(q, contracts.Quote(m[i]))
	}
	return strings.Join(q, ", ")
}
