package contracts

import "time"

type EvidenceKind string

const (
	EvidenceFact        EvidenceKind = "fact"
	EvidencePassage     EvidenceKind = "passage"
	EvidenceEvent       EvidenceKind = "event"
	EvidenceCalculation EvidenceKind = "calculation"
	EvidencePolicy      EvidenceKind = "policy"
	EvidenceHistory     EvidenceKind = "history"
	EvidenceQuestion    EvidenceKind = "question"
)

func (k EvidenceKind) Valid() bool {
	switch k {
	case EvidenceFact, EvidencePassage, EvidenceEvent, EvidenceCalculation, EvidencePolicy, EvidenceHistory, EvidenceQuestion:
		return true
	default:
		return false
	}
}

type SourceRef struct {
	SourceID        string `json:"source_id,omitempty"`
	SourceType      string `json:"source_type"`
	Name            string `json:"name"`
	DocumentID      string `json:"document_id,omitempty"`
	DocumentVersion int    `json:"document_version,omitempty"`
	URI             string `json:"uri,omitempty"`
}

type KnowledgeNoticeKind string

const (
	NoticeVersionConflict    KnowledgeNoticeKind = "version_conflict"
	NoticeNoEffectiveVersion KnowledgeNoticeKind = "no_effective_version"
)

type DocumentVersionInfo struct {
	Version                                  int
	Status, EffectiveFrom, EffectiveTo, Hold string
}

type KnowledgeNotice struct {
	Kind              KnowledgeNoticeKind
	DocumentID, Title string
	Versions          []DocumentVersionInfo
}

func (n *KnowledgeNotice) Error() string {
	if n == nil {
		return ""
	}
	return "tài liệu " + n.DocumentID + ": " + string(n.Kind)
}

type Evidence struct {
	ID         string       `json:"id"`
	Kind       EvidenceKind `json:"kind"`
	Text       string       `json:"text"`
	Values     []Value      `json:"values,omitempty"`
	Source     SourceRef    `json:"source"`
	Authority  int          `json:"authority"`
	ObservedAt time.Time    `json:"observed_at"`
	Confidence float64      `json:"confidence"`
	Formula    string       `json:"formula,omitempty"`
	Subject    string       `json:"subject,omitempty"`
	Metric     string       `json:"metric,omitempty"`
	Period     string       `json:"period,omitempty"`
}

type Conflict struct {
	Key         string        `json:"key"`
	EvidenceIDs []string      `json:"evidence_ids"`
	Policy      string        `json:"policy"`
	ChosenID    string        `json:"chosen_id"`
	NeedsReview bool          `json:"needs_review"`
	Reason      string        `json:"reason"`
	Others      []SourceValue `json:"others,omitempty"`
}

type SourceValue struct {
	SourceType  string   `json:"source_type"`
	Number      string   `json:"number"`
	Unit        string   `json:"unit"`
	EvidenceIDs []string `json:"evidence_ids,omitempty"`
}

type Dropped struct {
	EvidenceID string `json:"evidence_id"`
	Reason     string `json:"reason"`
}

type ContextPackage struct {
	Evidence  []Evidence `json:"evidence"`
	Conflicts []Conflict `json:"conflicts,omitempty"`
	Dropped   []Dropped  `json:"dropped,omitempty"`
	Chars     int        `json:"chars"`
}

func (p ContextPackage) Index() map[string]Evidence {
	idx := make(map[string]Evidence, len(p.Evidence))
	for _, e := range p.Evidence {
		idx[e.ID] = e
	}
	return idx
}

func (p ContextPackage) ByID(id string) (Evidence, bool) {
	for _, e := range p.Evidence {
		if e.ID == id {
			return e, true
		}
	}
	return Evidence{}, false
}
