package ingestion

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"golang.org/x/text/unicode/norm"
)

const resendWindow = 60 * time.Minute

type Deduplicator struct {
	ResendWindow time.Duration
	seen         map[string]bool
	fps          map[string]string
}

func NewDeduplicator(window time.Duration) *Deduplicator {
	if window <= 0 {
		window = resendWindow
	}
	return &Deduplicator{
		ResendWindow: window,
		seen:         map[string]bool{},
		fps:          map[string]string{},
	}
}

func (d *Deduplicator) MarkKey(key string) bool {
	if d.seen[key] {
		return true
	}
	d.seen[key] = true
	return false
}

func (d *Deduplicator) CheckTR2(sourceType string, day time.Time, recordID, content, key string) (string, bool) {
	normContent := normalizeText(content)
	var b strings.Builder
	b.Grow(len(sourceType) + 10 + len(recordID) + len(normContent) + 3)
	b.WriteString(sourceType)
	b.WriteByte(0)
	b.WriteString(day.Format(time.DateOnly))
	b.WriteByte(0)
	b.WriteString(recordID)
	b.WriteByte(0)
	b.WriteString(normContent)
	fp := b.String()
	if first, dup := d.fps[fp]; dup {
		return first, true
	}
	d.fps[fp] = key
	return "", false
}

func (d *Deduplicator) ApplyTR3(res *Result) {
	window := d.ResendWindow
	if window <= 0 {
		window = resendWindow
	}
	type groupKey struct{ source, metric, entity, day, number, unit string }
	groups := map[groupKey][]int{}
	for i, o := range res.Observations {
		if o.SentAt.IsZero() {
			continue
		}
		n := o.Value.Number
		if c, ok := decimal.Canonical(n); ok {
			n = c
		}
		k := groupKey{o.Source, o.Metric, o.Entity, o.On.Format(time.DateOnly), n, o.Value.Unit}
		groups[k] = append(groups[k], i)
	}
	held := make([]bool, len(res.Observations))
	heldCount := 0
	for _, idx := range groups {
		if len(idx) < 2 {
			continue
		}
		sort.Slice(idx, func(a, b int) bool {
			x, y := res.Observations[idx[a]], res.Observations[idx[b]]
			if !x.SentAt.Equal(y.SentAt) {
				return x.SentAt.Before(y.SentAt)
			}
			return x.Key < y.Key
		})
		for j := 1; j < len(idx); j++ {
			prev, cur := res.Observations[idx[j-1]], res.Observations[idx[j]]
			if gap := cur.SentAt.Sub(prev.SentAt); gap <= window {
				held[idx[j]] = true
				heldCount++
				res.Quarantined = append(res.Quarantined, Quarantine{
					Key:    cur.Key,
					Tenant: cur.Tenant,
					Source: cur.Source,
					Reason: ReasonPossibleDuplicate,
					Detail: fmt.Sprintf("nghi gửi lại %s: cùng thực thể, ngày, lượng %s %s, gửi sau %s (≤ %s); chờ người xét, không cộng",
						prev.Key, cur.Value.Number, cur.Value.Unit, gap, window),
				})
			}
		}
	}
	if heldCount == 0 {
		return
	}
	kept := res.Observations[:0]
	for i, o := range res.Observations {
		if !held[i] {
			kept = append(kept, o)
		}
	}
	res.Observations = kept
}

func normalizeText(s string) string { return strings.Join(strings.Fields(norm.NFC.String(s)), " ") }
