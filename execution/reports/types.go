package reports

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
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

func (r *Record) clone() Record {
	c := *r
	c.Attachments = append([]Attachment(nil), r.Attachments...)
	c.ReviewedPairs = append([]string(nil), r.ReviewedPairs...)
	return c
}

func (r *Record) reviewedWith(key string) bool {
	for _, k := range r.ReviewedPairs {
		if k == key {
			return true
		}
	}
	return false
}

type DeliveryEntry struct {
	Tenant      string
	BatchID     string
	Ordinal     int
	Key         string
	Outcome     Outcome
	Reason      Reason
	Detail      string
	RecordRef   string
	PackVersion string
	TraceID     string
	RecordedAt  time.Time
}

type HistoryEntry struct {
	Tenant      string
	Key         string
	Seq         int
	At          time.Time
	Actor       string
	Event       string
	From        Disposition
	To          Disposition
	Reason      Reason
	Detail      string
	Version     int
	DuplicateOf string
	Decision    Decision
	PackVersion string
}

type Total struct {
	Entity     string
	OccurredOn string
	Unit       string
	Number     string
	Count      int
	Approx     bool
}

func cleanText(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "�")
	}
	if strings.IndexByte(s, 0) >= 0 {
		s = strings.ReplaceAll(s, "\x00", "")
	}
	return s
}

const dateLayout = "2006-01-02"

func (it Item) sanitized() Item {
	it.Key = cleanText(it.Key)
	it.Channel = cleanText(it.Channel)
	it.SourceType = cleanText(it.SourceType)
	it.SenderID = cleanText(it.SenderID)
	it.SourceSeq = cleanText(it.SourceSeq)
	it.OccurredOn = cleanText(it.OccurredOn)
	it.Entity = cleanText(it.Entity)
	it.Metric = cleanText(it.Metric)
	it.Corrects = cleanText(it.Corrects)
	it.Note = cleanText(it.Note)
	it.PackVersion = cleanText(it.PackVersion)
	it.TraceID = cleanText(it.TraceID)
	it.Verdict.Detail = cleanText(it.Verdict.Detail)
	it.Value.Unit = cleanText(it.Value.Unit)
	if c, ok := decimal.Canonical(it.Value.Number); ok {
		it.Value.Number = c
	}
	if !it.SentAt.IsZero() {
		it.SentAt = it.SentAt.UTC().Truncate(time.Microsecond)
	}
	if it.Kind == "" {
		it.Kind = KindOccurred
	}
	if len(it.Attachments) > 0 {
		at := make([]Attachment, len(it.Attachments))
		for i, a := range it.Attachments {
			at[i] = Attachment{Kind: cleanText(a.Kind), Ref: cleanText(a.Ref)}
		}
		it.Attachments = at
	}
	return it
}

func (it Item) validate() error {
	bad := func(format string, a ...any) error { return inputErr(ErrInvalidItem, format, a...) }
	if it.Key == "" {
		return bad("thiếu unit_key")
	}
	switch it.Kind {
	case KindOccurred, KindPlan, KindCorrection:
	default:
		return bad("loại tin %q ngoài {OCCURRED, PLAN, CORRECTION}", it.Kind)
	}
	if it.OccurredOn != "" {
		if _, err := time.Parse(dateLayout, it.OccurredOn); err != nil {
			return bad("ngày xảy ra %q không phải YYYY-MM-DD", it.OccurredOn)
		}
	}
	if it.Value.Number != "" {
		if _, ok := decimal.Canonical(it.Value.Number); !ok {
			return bad("lượng %q không phải số thập phân", it.Value.Number)
		}
	}
	v := it.Verdict
	switch v.Outcome {
	case OutcomeAccepted:
		if v.Reason != "" {
			return bad("kết cục ACCEPTED không mang mã lý do (%s)", v.Reason)
		}
		if it.Entity == "" || it.OccurredOn == "" || it.Value.Number == "" || it.Value.Unit == "" {
			return bad("đơn vị ACCEPTED phải có thực thể, ngày xảy ra, lượng và đơn vị (BB6: không nhận bản đoán)")
		}
	case OutcomeHeld, OutcomeQuarantined:
		o, ok := v.Reason.Outcome()
		if !ok || o != v.Outcome {
			return bad("mã lý do %q không thuộc kết cục %s trong danh sách đóng (§3.4)", v.Reason, v.Outcome)
		}
		switch v.Reason {
		case ReasonPossibleDuplicate:
			return bad("mã possible_duplicate do TR3 sở hữu, luật đọc không được đề xuất")
		}
	default:
		return bad("kết cục đề xuất %q ngoài {ACCEPTED, HELD, QUARANTINED}: DUPLICATE do chống trùng quyết, không do luật đọc", v.Outcome)
	}
	return nil
}

func durationText(d time.Duration) string {
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}
