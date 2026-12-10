package reports

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"strings"
	"time"
	"unicode/utf8"
)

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
