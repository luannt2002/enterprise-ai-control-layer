package reports

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var (
	ErrNotFound           = errors.New("không có bản ghi với unit_key này")
	ErrInvalidItem        = errors.New("đơn vị đầu vào không hợp lệ")
	ErrDecisionNotAllowed = errors.New("quyết định không được phép cho bản ghi này")
	ErrMissingSeen        = errors.New("lệnh thiếu seen_duplicate_of")
	ErrNoCounterpart      = errors.New("không có bản kia để trùng")
	ErrStaleDecision      = errors.New("quyết định trên màn hình cũ")
)

func inputErr(sentinel error, format string, a ...any) error {
	return contracts.Label(contracts.FaultInput, fmt.Errorf("%w: %s", sentinel, fmt.Sprintf(format, a...)))
}

type StaleDecisionError struct{ Key, Seen, Current string }

func (e *StaleDecisionError) Error() string {
	return fmt.Sprintf("%v: bản %s: người quyết thấy duplicate_of = %q, hiện tại là %q", ErrStaleDecision, e.Key, e.Seen, e.Current)
}
func (e *StaleDecisionError) Is(target error) bool { return target == ErrStaleDecision }
func (e *StaleDecisionError) keepAudit() bool      { return true }

type Options struct {
	Window time.Duration

	Now func() time.Time

	Recipient func(entity string) string
}

func (o Options) window() time.Duration {
	if o.Window <= 0 {
		return 60 * time.Minute
	}
	return o.Window
}

func (o Options) now() time.Time {
	if o.Now == nil {
		return time.Now().UTC().Truncate(time.Microsecond)
	}
	return o.Now().UTC().Truncate(time.Microsecond)
}

type Command struct {
	Key      string
	Decision Decision
	Actor    string
	Why      string

	SeenDuplicateOf *string
	Entity          string
	Value           *Quantity
	OccurredOn      string
	NewKind         Kind
	Target          string
}

type Receipt struct {
	BatchID   string
	Entries   []DeliveryEntry
	ByOutcome map[Outcome]int
	ByReason  map[Reason]int
}

func BuildReceipt(batchID string, entries []DeliveryEntry) Receipt {
	r := Receipt{BatchID: batchID, Entries: entries, ByOutcome: map[Outcome]int{}, ByReason: map[Reason]int{}}
	for _, e := range entries {
		r.ByOutcome[e.Outcome]++
		if e.Reason != "" {
			r.ByReason[e.Reason]++
		}
	}
	return r
}

func (r Receipt) Conserved(manifest []string) error {
	if len(r.Entries) != len(manifest) {
		return fmt.Errorf("BB1: %d đơn vị vào nhưng %d dòng sổ (lô %s)", len(manifest), len(r.Entries), r.BatchID)
	}
	sum := 0
	for _, n := range r.ByOutcome {
		sum += n
	}
	if sum != len(manifest) {
		return fmt.Errorf("BB1: tổng các kết cục %d khác số đơn vị vào %d", sum, len(manifest))
	}
	for i, e := range r.Entries {
		if e.Ordinal != i+1 || e.Key != manifest[i] {
			return fmt.Errorf("BB1: dòng sổ %d là (%d, %q), muốn (%d, %q)", i, e.Ordinal, e.Key, i+1, manifest[i])
		}
		switch e.Outcome {
		case OutcomeAccepted, OutcomeHeld, OutcomeQuarantined, OutcomeDuplicate:
		default:
			return fmt.Errorf("BB1: dòng %q có kết cục %q ngoài bốn giá trị", e.Key, e.Outcome)
		}
		if e.RecordRef == "" {
			return fmt.Errorf("BB1: dòng %q không trỏ về bản ghi nào", e.Key)
		}
	}
	return nil
}

type Store interface {
	Deliver(ctx context.Context, batchID string, ordinal int, it Item) (DeliveryEntry, error)

	DeliverBatch(ctx context.Context, items []Item) (Receipt, error)

	Decide(ctx context.Context, cmd Command) (Record, error)

	Retract(ctx context.Context, key, actor, why string) error

	Amend(ctx context.Context, key string, it Item, actor, why string) error

	Record(ctx context.Context, key string) (Record, bool, error)
	Records(ctx context.Context) ([]Record, error)
	Ledger(ctx context.Context, batchID string) ([]DeliveryEntry, error)
	History(ctx context.Context, key string) ([]HistoryEntry, error)
	Receipt(ctx context.Context, batchID string) (Receipt, error)
	Totals(ctx context.Context) ([]Total, error)
}

func tenantFrom(ctx context.Context) (string, error) {
	t, ok := contracts.TenantFrom(ctx)
	if !ok {
		return "", contracts.Errorf(contracts.FaultPolicy, "truy vấn không mang tenant trong ngữ cảnh")
	}
	return string(t), nil
}

func sortRecords(rs []Record) { sort.Slice(rs, func(i, j int) bool { return rs[i].Key < rs[j].Key }) }

func sortLedger(es []DeliveryEntry) {
	sort.Slice(es, func(i, j int) bool {
		if es[i].BatchID != es[j].BatchID {
			return es[i].BatchID < es[j].BatchID
		}
		return es[i].Ordinal < es[j].Ordinal
	})
}
