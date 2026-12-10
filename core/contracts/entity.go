package contracts

import "slices"

type EntityRef struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	Key        string  `json:"key"`
	Name       string  `json:"name"`
	Mention    string  `json:"mention"`
	Confidence float64 `json:"confidence"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
}

type AmbiguousMention struct {
	Mention    string      `json:"mention"`
	Type       string      `json:"type"`
	Candidates []EntityRef `json:"candidates"`
	Start      int         `json:"start"`
	End        int         `json:"end"`
}

type Resolution struct {
	Entities  []EntityRef        `json:"entities"`
	Ambiguous []AmbiguousMention `json:"ambiguous,omitempty"`
}

func (r Resolution) OfType(types ...string) (EntityRef, bool) {
	for _, e := range r.Entities {
		if slices.Contains(types, e.Type) {
			return e, true
		}
	}
	return EntityRef{}, false
}
