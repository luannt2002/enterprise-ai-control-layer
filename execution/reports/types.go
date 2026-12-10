package reports

import (
	"sort"
	"time"
)

type Outcome string

const (
	OutcomeAccepted    Outcome = "ACCEPTED"
	OutcomeHeld        Outcome = "HELD"
	OutcomeQuarantined Outcome = "QUARANTINED"
	OutcomeDuplicate   Outcome = "DUPLICATE"
)

type Disposition string

const (
	DispAccepted    Disposition = "ACCEPTED"
	DispHeld        Disposition = "HELD"
	DispQuarantined Disposition = "QUARANTINED"
	DispSuperseded  Disposition = "SUPERSEDED"
	DispRetracted   Disposition = "RETRACTED"
	DispRejected    Disposition = "REJECTED"
)

type Kind string

const (
	KindOccurred   Kind = "OCCURRED"
	KindPlan       Kind = "PLAN"
	KindCorrection Kind = "CORRECTION"
)

type Reason string

const (
	ReasonMissingValue           Reason = "missing_value"
	ReasonUnknownEntity          Reason = "unknown_entity"
	ReasonAmbiguousEntity        Reason = "ambiguous_entity"
	ReasonOutOfRange             Reason = "out_of_range"
	ReasonUnitDimension          Reason = "unit_dimension"
	ReasonUnparseable            Reason = "unparseable"
	ReasonMultipleItems          Reason = "multiple_items"
	ReasonNumberReadingUncertain Reason = "number_reading_uncertain"
	ReasonUnsupportedMedia       Reason = "unsupported_media"
	ReasonUnrecognizedLine       Reason = "unrecognized_line"
	ReasonUnreadableFile         Reason = "unreadable_file"
	ReasonUnknownSender          Reason = "unknown_sender"
	ReasonSenderNotAuthorized    Reason = "sender_not_authorized"
	ReasonDateConflict           Reason = "date_conflict"
	ReasonCorrectionUnconfirmed  Reason = "correction_unconfirmed"
	ReasonPossibleDuplicate      Reason = "possible_duplicate"
	ReasonAmbiguousKind          Reason = "ambiguous_kind"
	ReasonIDConflict             Reason = "id_conflict"
	ReasonDuplicateKey           Reason = "duplicate_key"
	ReasonDuplicateFingerprint   Reason = "duplicate_fingerprint"
)

var reasonOutcome = map[Reason]Outcome{
	ReasonMissingValue:           OutcomeQuarantined,
	ReasonUnknownEntity:          OutcomeQuarantined,
	ReasonAmbiguousEntity:        OutcomeHeld,
	ReasonOutOfRange:             OutcomeQuarantined,
	ReasonUnitDimension:          OutcomeQuarantined,
	ReasonUnparseable:            OutcomeQuarantined,
	ReasonMultipleItems:          OutcomeQuarantined,
	ReasonNumberReadingUncertain: OutcomeHeld,
	ReasonUnsupportedMedia:       OutcomeQuarantined,
	ReasonUnrecognizedLine:       OutcomeQuarantined,
	ReasonUnreadableFile:         OutcomeQuarantined,
	ReasonUnknownSender:          OutcomeQuarantined,
	ReasonSenderNotAuthorized:    OutcomeHeld,
	ReasonDateConflict:           OutcomeHeld,
	ReasonCorrectionUnconfirmed:  OutcomeHeld,
	ReasonPossibleDuplicate:      OutcomeHeld,
	ReasonAmbiguousKind:          OutcomeHeld,
	ReasonIDConflict:             OutcomeHeld,
	ReasonDuplicateKey:           OutcomeDuplicate,
	ReasonDuplicateFingerprint:   OutcomeDuplicate,
}

func (r Reason) Outcome() (Outcome, bool) {
	o, ok := reasonOutcome[r]
	return o, ok
}

func AllReasons() []Reason {
	out := make([]Reason, 0, len(reasonOutcome))
	for r := range reasonOutcome {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func ReasonsOf(o Outcome) []Reason {
	var out []Reason
	for _, r := range AllReasons() {
		if reasonOutcome[r] == o {
			out = append(out, r)
		}
	}
	return out
}

type Decision string

const (
	DecKeepBoth      Decision = "KEEP_BOTH"
	DecMarkDuplicate Decision = "MARK_DUPLICATE"
	DecReject        Decision = "REJECT"
	DecChoose        Decision = "CHOOSE"
	DecCorrect       Decision = "CORRECT"
	DecAuthorize     Decision = "AUTHORIZE"
	DecApply         Decision = "APPLY"
)

const (
	EventDelivered      = "DELIVERED"
	EventTR3Hold        = "TR3_HOLD"
	EventTR3Relink      = "TR3_RELINK"
	EventReturnedToHeld = "RETURNED_TO_HELD"
	EventDecision       = "DECISION"
	EventRefused        = "DECISION_REFUSED"
	EventRetracted      = "RETRACTED"
	EventAmended        = "AMENDED"
	EventSuperseded     = "SUPERSEDED"
	EventPairReset      = "PAIR_RESET"
)

const ActorTR3 = "tr3"

const DefaultRecipient = "director"

type Quantity struct {
	Number string `json:"number"`
	Unit   string `json:"unit"`
}

type Attachment struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

type Verdict struct {
	Outcome Outcome
	Reason  Reason
	Detail  string
}

type Item struct {
	Key         string
	Channel     string
	SourceType  string
	SenderID    string
	SentAt      time.Time
	SourceSeq   string
	OccurredOn  string
	Entity      string
	Metric      string
	Value       Quantity
	Approx      bool
	Kind        Kind
	Corrects    string
	Raw         string
	Attachments []Attachment
	Note        string
	Verdict     Verdict
	PackVersion string
	TraceID     string
}

type Record struct {
	Tenant        string       `json:"-"`
	Key           string       `json:"unit_key"`
	Channel       string       `json:"channel"`
	SourceType    string       `json:"source_type"`
	SenderID      string       `json:"sender_id"`
	SentAt        time.Time    `json:"sent_at"`
	OccurredOn    string       `json:"occurred_on"`
	Entity        string       `json:"entity"`
	Metric        string       `json:"metric"`
	Value         Quantity     `json:"value"`
	Approx        bool         `json:"approx"`
	Kind          Kind         `json:"kind"`
	Corrects      string       `json:"corrects"`
	Raw           string       `json:"-"`
	Attachments   []Attachment `json:"attachments"`
	Note          string       `json:"note"`
	Disposition   Disposition  `json:"disposition"`
	Reason        Reason       `json:"reason"`
	Detail        string       `json:"detail"`
	Recipient     string       `json:"recipient"`
	DuplicateOf   string       `json:"duplicate_of"`
	SupersededBy  string       `json:"superseded_by"`
	Version       int          `json:"version"`
	DecidedBy     string       `json:"decided_by"`
	DecidedAt     time.Time    `json:"decided_at"`
	Decision      Decision     `json:"decision"`
	ReviewedPairs []string     `json:"reviewed_pairs"`
	PackVersion   string       `json:"pack_version"`
	TraceID       string       `json:"trace_id"`
	Fingerprint   string       `json:"fingerprint"`
	ContentHash   string       `json:"content_sha256"`
}
