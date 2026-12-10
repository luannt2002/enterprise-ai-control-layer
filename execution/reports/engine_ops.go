package reports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"sort"
	"strconv"
)

func (c *opctx) get(key string) (*Record, error) {
	if r, ok := c.cache[key]; ok {
		return r, nil
	}
	if c.missing[key] {
		return nil, nil
	}
	r, err := c.tx.getRecord(key)
	if err != nil {
		return nil, err
	}
	if r == nil {
		c.missing[key] = true
		return nil, nil
	}
	c.cache[key] = r
	return r, nil
}

func (c *opctx) slotRecs(s slotKey) ([]*Record, error) {
	if err := c.ensureLock(lockRef{slot: s}); err != nil {
		return nil, err
	}
	if !c.loaded[s] {
		rs, err := c.tx.slotRecords(s.Entity, s.Day)
		if err != nil {
			return nil, err
		}
		for _, r := range rs {
			if _, ok := c.cache[r.Key]; !ok {
				c.cache[r.Key] = r
			}
		}
		c.loaded[s] = true
		if c.afterSlotRead != nil {
			c.afterSlotRead()
		}
	}
	var out []*Record
	for _, r := range c.cache {
		if k, ok := slotOf(r); ok && k == s {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func (c *opctx) touch(r *Record) {
	if k, ok := slotOf(r); ok {
		c.slots[k] = true
	}
}

func (c *opctx) commit(r *Record) {
	if k, ok := slotOf(r); ok {
		c.slots[k] = true
	}
	c.dirty[r.Key] = true
}

func (c *opctx) sortedSlots() []slotKey {
	out := make([]slotKey, 0, len(c.slots))
	for k := range c.slots {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Entity != out[j].Entity {
			return out[i].Entity < out[j].Entity
		}
		return out[i].Day < out[j].Day
	})
	return out
}

func (c *opctx) hist(r *Record, event string, from Disposition, actor, detail string, dec Decision) {
	c.history = append(c.history, HistoryEntry{
		Tenant: c.tenant, Key: r.Key, At: c.now, Actor: actor, Event: event, From: from, To: r.Disposition, Reason: r.Reason,
		Detail: detail, Version: r.Version, DuplicateOf: r.DuplicateOf, Decision: dec, PackVersion: r.PackVersion,
	})
}

func (c *opctx) recipientFor(entity string) string {
	if c.opt.Recipient != nil && entity != "" {
		if s := c.opt.Recipient(entity); s != "" {
			return s
		}
	}
	return DefaultRecipient
}

func snapshotJSON(r *Record) []byte {
	b, err := json.Marshal(r)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func versionOf(r *Record) versionRow {
	return versionRow{Key: r.Key, Version: r.Version, ContentHash: r.ContentHash, Fingerprint: r.Fingerprint, Raw: r.Raw, Snapshot: snapshotJSON(r)}
}

func (c *opctx) versionsOf(key string) ([]versionRow, error) {
	vs, err := c.tx.versionsOf(key)
	if err != nil {
		return nil, err
	}
	for _, v := range c.versions {
		if v.Key == key {
			vs = append(vs, v)
		}
	}
	return vs, nil
}

func (c *opctx) finishVerdict(r *Record) {
	switch r.Disposition {
	case DispHeld, DispQuarantined:
		if r.Detail == "" {
			r.Detail = "mã lý do " + string(r.Reason) + " (luật đọc không ghi chi tiết)"
		}
		r.Recipient = c.recipientFor(r.Entity)
	case DispAccepted:
		r.Reason = ""
	}
}

func (c *opctx) newRecord(it Item, hash, fp string) *Record {
	r := &Record{
		Tenant: c.tenant, Key: it.Key, Channel: it.Channel, SourceType: it.SourceType, SenderID: it.SenderID, SentAt: it.SentAt,
		OccurredOn: it.OccurredOn, Entity: it.Entity, Metric: it.Metric, Value: it.Value, Approx: it.Approx, Kind: it.Kind,
		Corrects: it.Corrects, Raw: it.Raw, Attachments: append([]Attachment(nil), it.Attachments...), Note: it.Note,
		Disposition: Disposition(it.Verdict.Outcome), Reason: it.Verdict.Reason, Detail: it.Verdict.Detail,
		Version: 1, PackVersion: it.PackVersion, TraceID: it.TraceID, Fingerprint: fp, ContentHash: hash,
	}
	c.finishVerdict(r)
	return r
}

func (c *opctx) deliver(batchID string, ordinal int, it Item) (DeliveryEntry, error) {
	if batchID == "" || ordinal < 1 {
		return DeliveryEntry{}, inputErr(ErrInvalidItem, "lần giao cần mã lô khác rỗng và thứ tự từ 1 (lô %q, thứ tự %d)", batchID, ordinal)
	}
	it = it.sanitized()
	if err := it.validate(); err != nil {
		return DeliveryEntry{}, err
	}
	if s, ok := slotOfItem(it); ok {
		if err := c.ensureLock(lockRef{slot: s}); err != nil {
			return DeliveryEntry{}, err
		}
	}
	c.cause = "bản " + it.Key + " đến (thứ tự " + strconv.Itoa(ordinal) + " trong lô)"
	orig := it.Key
	hash, fp := contentHashOf(it.Raw), fingerprintOf(c.tenant, it)
	hit, err := c.tr12(&it, hash, fp)
	if err != nil {
		return DeliveryEntry{}, err
	}
	if hit != nil {
		return c.logDelivery(c.duplicateEntry(batchID, ordinal, orig, it, hit)), nil
	}
	r := c.newRecord(it, hash, fp)
	c.cache[r.Key] = r
	c.isNew[r.Key] = true
	c.commit(r)
	c.versions = append(c.versions, versionOf(r))
	c.hist(r, EventDelivered, "", "ingest", "lô "+batchID+", thứ tự "+strconv.Itoa(ordinal), "")
	if err := c.settle(); err != nil {
		return DeliveryEntry{}, err
	}
	return c.logDelivery(DeliveryEntry{
		Tenant: c.tenant, BatchID: batchID, Ordinal: ordinal, Key: orig, Outcome: Outcome(r.Disposition), Reason: r.Reason,
		Detail: r.Detail, RecordRef: r.Key, PackVersion: it.PackVersion, TraceID: it.TraceID, RecordedAt: c.now,
	}), nil
}

func (c *opctx) duplicateEntry(batchID string, ordinal int, orig string, it Item, h *dupHit) DeliveryEntry {
	detail := "lần giao trùng bản " + h.ref
	switch h.reason {
	case ReasonDuplicateKey:
		detail += " theo khoá nguồn (TR1)"
	case ReasonDuplicateFingerprint:
		detail += " theo vân tay (TR2)"
	}
	return DeliveryEntry{
		Tenant: c.tenant, BatchID: batchID, Ordinal: ordinal, Key: orig, Outcome: OutcomeDuplicate, Reason: h.reason, Detail: detail,
		RecordRef: h.ref, PackVersion: it.PackVersion, TraceID: it.TraceID, RecordedAt: c.now,
	}
}

func (c *opctx) logDelivery(e DeliveryEntry) DeliveryEntry {
	c.ledger = append(c.ledger, e)
	return e
}

func (c *opctx) flush() error {
	keys := make([]string, 0, len(c.dirty))
	for k := range c.dirty {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if c.isNew[k] {
			if err := c.tx.insertRecord(c.cache[k]); err != nil {
				return err
			}
		}
	}
	for _, k := range keys {
		if !c.isNew[k] {
			if err := c.tx.updateRecord(c.cache[k]); err != nil {
				return err
			}
		}
	}
	for _, v := range c.versions {
		if err := c.tx.insertVersion(v); err != nil {
			return err
		}
	}
	for _, h := range c.history {
		if err := c.tx.insertHistory(h); err != nil {
			return err
		}
	}
	for _, e := range c.ledger {
		if err := c.tx.insertLedger(e); err != nil {
			return err
		}
	}
	return nil
}

func (c *opctx) close(err error) (commit bool, ret error) {
	if err == nil {
		if ferr := c.flush(); ferr != nil {
			return false, ferr
		}
		return true, nil
	}
	var a interface{ keepAudit() bool }
	if errors.As(err, &a) && a.keepAudit() {
		if ferr := c.flush(); ferr != nil {
			return false, ferr
		}
		return true, err
	}
	return false, err
}

func totalsOf(recs []Record) []Total {
	type k struct{ e, d, u string }
	acc := map[k]*Total{}
	for i := range recs {
		r := &recs[i]
		if r.Disposition != DispAccepted || r.Kind != KindOccurred || r.Entity == "" || r.OccurredOn == "" || r.Value.Number == "" {
			continue
		}
		key := k{r.Entity, r.OccurredOn, r.Value.Unit}
		t := acc[key]
		if t == nil {
			t = &Total{Entity: r.Entity, OccurredOn: r.OccurredOn, Unit: r.Value.Unit, Number: "0"}
			acc[key] = t
		}
		if n, err := decimal.Add(t.Number, r.Value.Number); err == nil {
			t.Number = n
		}
		t.Count++
		t.Approx = t.Approx || r.Approx
	}
	out := make([]Total, 0, len(acc))
	for _, t := range acc {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Entity != b.Entity {
			return a.Entity < b.Entity
		}
		if a.OccurredOn != b.OccurredOn {
			return a.OccurredOn < b.OccurredOn
		}
		return a.Unit < b.Unit
	})
	return out
}

func deliverBatch(ctx context.Context, st Store, items []Item) (Receipt, error) {
	batch := uuid.NewString()
	entries := make([]DeliveryEntry, 0, len(items))
	for i, it := range items {
		if err := ctx.Err(); err != nil {
			return BuildReceipt(batch, entries), err
		}
		e, err := st.Deliver(ctx, batch, i+1, it)
		if err != nil {
			return BuildReceipt(batch, entries), fmt.Errorf("đơn vị thứ %d (%s): %w", i+1, it.Key, err)
		}
		entries = append(entries, e)
	}
	return BuildReceipt(batch, entries), nil
}

const maxAttempts = 8

func mergeLocks(a, b []lockRef) []lockRef {
	seen := map[lockRef]bool{}
	var out []lockRef
	for _, l := range append(append([]lockRef(nil), a...), b...) {
		if !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	return out
}

func retryOp(attempt func(want []lockRef) error) error {
	var want []lockRef
	for i := 0; i < maxAttempts; i++ {
		err := attempt(want)
		var rl *relockError
		switch {
		case errors.As(err, &rl):
			want = mergeLocks(want, rl.locks)
		case errors.Is(err, errKeyRace):
		default:
			return err
		}
	}
	return contracts.Errorf(contracts.FaultData, "thao tác bị bỏ và chạy lại quá "+strconv.Itoa(maxAttempts)+" lần vì va chạm khoá")
}
