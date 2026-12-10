package tenant

import (
	"fmt"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

type foldedPhrase struct {
	raw    string
	folded string
}

func checkExclusiveSubjects(groups [][][]string) []string {
	var problems []string
	for gi, g := range groups {
		if len(g) < 2 {
			problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d cần ít nhất 2 đối tượng", gi+1))
		}
		subjects := make([][]foldedPhrase, len(g))
		for si, s := range g {
			if len(s) == 0 {
				problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d đối tượng %d không có cụm nào", gi+1, si+1))
			}
			for _, p := range s {
				if strings.TrimSpace(p) == "" {
					problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d đối tượng %d có cụm rỗng", gi+1, si+1))
					continue
				}
				subjects[si] = append(subjects[si], foldedPhrase{
					raw:    p,
					folded: normalization.Fold(normalization.NFC(p)),
				})
			}
		}
		for si := range subjects {
			for _, p := range subjects[si] {
				for sj := si + 1; sj < len(subjects); sj++ {
					for _, q := range subjects[sj] {
						if p.folded == q.folded || normalization.ContainsPhrase(p.raw, q.raw) || normalization.ContainsPhrase(q.raw, p.raw) {
							problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d: cụm %q và %q của hai đối tượng trùng, chỉ khác dấu hay chứa nhau", gi+1, p.raw, q.raw))
						}
					}
				}
			}
		}
	}
	return problems
}
