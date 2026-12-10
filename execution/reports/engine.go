package reports

import (
	"errors"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"hash/fnv"
	"sort"
	"time"
)

var errKeyRace = errors.New("va chạm khoá duy nhất (tenant, unit_key)")

type versionRow struct {
	Key         string
	Version     int
	ContentHash string
	Fingerprint string
	Raw         string
	Snapshot    []byte
}

type txn interface {
	getRecord(key string) (*Record, error)

	lock(k int64) error
	versionsOf(key string) ([]versionRow, error)
	findByFingerprint(fp string) (string, error)
	slotRecords(entity, day string) ([]*Record, error)
	insertRecord(r *Record) error
	updateRecord(r *Record) error
	insertVersion(v versionRow) error
	insertHistory(h HistoryEntry) error
	insertLedger(e DeliveryEntry) error
}

type slotKey struct{ Entity, Day string }

func slotOf(r *Record) (slotKey, bool) {
	if r.Entity == "" || r.OccurredOn == "" {
		return slotKey{}, false
	}
	return slotKey{Entity: r.Entity, Day: r.OccurredOn}, true
}

func slotOfItem(it Item) (slotKey, bool) {
	if it.Entity == "" || it.OccurredOn == "" {
		return slotKey{}, false
	}
	return slotKey{Entity: it.Entity, Day: it.OccurredOn}, true
}

func slotLockKey(tenant string, s slotKey) int64 {
	h := fnv.New64a()
	h.Write([]byte("eais.reports.tr3:" + tenant + "\x00" + s.Entity + "\x00" + s.Day))
	return int64(h.Sum64())
}

func recordLockKey(tenant, key string) int64 {
	h := fnv.New64a()
	h.Write([]byte("eais.reports.rec:" + tenant + "\x00" + key))
	return int64(h.Sum64())
}

type lockRef struct {
	slot slotKey
	rec  string
}

func (c *opctx) lockKeyOf(l lockRef) int64 {
	if l.rec != "" {
		return recordLockKey(c.tenant, l.rec)
	}
	return slotLockKey(c.tenant, l.slot)
}

type relockError struct{ locks []lockRef }

func (e *relockError) Error() string {
	return "cần lấy khoá theo thứ tự tăng dần: chạy lại giao dịch"
}

type groupKey struct{ Entity, Kind, Day, Number, Unit string }

func groupOf(r *Record) groupKey {
	n := r.Value.Number
	if c, ok := decimal.Canonical(n); ok {
		n = c
	}
	return groupKey{Entity: r.Entity, Kind: string(r.Kind), Day: r.OccurredOn, Number: n, Unit: r.Value.Unit}
}

func inGroup(r *Record) bool {
	if r.SentAt.IsZero() || r.Entity == "" || r.OccurredOn == "" || r.Value.Number == "" {
		return false
	}
	return r.Disposition == DispAccepted || (r.Disposition == DispHeld && r.Reason == ReasonPossibleDuplicate)
}

func before(a, b *Record) bool {
	if !a.SentAt.Equal(b.SentAt) {
		return a.SentAt.Before(b.SentAt)
	}
	return a.Key < b.Key
}

type opctx struct {
	tenant string
	opt    Options
	tx     txn
	now    time.Time

	cache   map[string]*Record
	missing map[string]bool
	isNew   map[string]bool
	dirty   map[string]bool
	slots   map[slotKey]bool
	loaded  map[slotKey]bool

	locked  map[int64]bool
	held    []lockRef
	maxLock int64
	hasLock bool

	cause    string
	returned map[string]bool

	versions []versionRow
	history  []HistoryEntry
	ledger   []DeliveryEntry

	afterSlotRead func()
}

func newOpctx(tenant string, opt Options, tx txn) *opctx {
	return &opctx{
		tenant: tenant, opt: opt, tx: tx, now: opt.now(),
		cache: map[string]*Record{}, missing: map[string]bool{}, isNew: map[string]bool{}, dirty: map[string]bool{},
		slots: map[slotKey]bool{}, loaded: map[slotKey]bool{}, locked: map[int64]bool{}, returned: map[string]bool{},
	}
}

func (c *opctx) ensureLock(l lockRef) error {
	k := c.lockKeyOf(l)
	if c.locked[k] {
		return nil
	}
	if c.hasLock && k < c.maxLock {
		return &relockError{locks: append(append([]lockRef(nil), c.held...), l)}
	}
	if err := c.tx.lock(k); err != nil {
		return err
	}
	c.locked[k] = true
	c.held = append(c.held, l)
	c.maxLock, c.hasLock = k, true
	if l.rec != "" {
		if !c.dirty[l.rec] && !c.isNew[l.rec] {
			delete(c.cache, l.rec)
		}
		delete(c.missing, l.rec)
		return nil
	}
	for key, r := range c.cache {
		if c.dirty[key] || c.isNew[key] {
			continue
		}
		if rs, ok := slotOf(r); ok && rs == l.slot {
			delete(c.cache, key)
		}
	}
	return nil
}

func (c *opctx) ensureLocks(ls []lockRef) error {
	type pair struct {
		l lockRef
		k int64
	}
	var need []pair
	seen := map[int64]bool{}
	for _, l := range ls {
		k := c.lockKeyOf(l)
		if c.locked[k] || seen[k] {
			continue
		}
		seen[k] = true
		need = append(need, pair{l, k})
	}
	sort.Slice(need, func(i, j int) bool { return need[i].k < need[j].k })
	if len(need) > 0 && c.hasLock && need[0].k < c.maxLock {
		all := append([]lockRef(nil), c.held...)
		for _, p := range need {
			all = append(all, p.l)
		}
		return &relockError{locks: all}
	}
	for _, p := range need {
		if err := c.ensureLock(p.l); err != nil {
			return err
		}
	}
	return nil
}

func (c *opctx) getLocked(key string) (*Record, error) {
	if err := c.ensureLock(lockRef{rec: key}); err != nil {
		return nil, err
	}
	r, err := c.get(key)
	if err != nil || r == nil {
		return r, err
	}
	if s, ok := slotOf(r); ok {
		if err := c.ensureLock(lockRef{slot: s}); err != nil {
			return nil, err
		}
		return c.get(key)
	}
	return r, nil
}
