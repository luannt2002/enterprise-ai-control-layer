package sourceoftruth

import (
	"context"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

type Observation struct {
	ID         string
	SourceType string
	SourceRef  string
	Raw        string
	ObservedAt time.Time
	ReportedBy string
	Note       string
}

type Fact struct {
	ID         string
	Metric     string
	EntityID   string
	OccurredOn time.Time
	Value      contracts.Value
	Source     Observation
}

type Store interface {
	Facts(ctx context.Context, metric string, entityIDs []string, from, to time.Time) ([]Fact, error)
}

type MetricQuery struct {
	Metric    string
	EntityIDs []string
	From, To  time.Time
}

type Result struct {
	Metric      string
	Total       *contracts.Value
	Approx      bool
	NeedsReview bool
	Evidence    []contracts.Evidence
	Conflicts   []contracts.Conflict
	UsedSources []string
}

type entityDayKey struct {
	entity string
	day    string
}

type sourceCandidate struct {
	source    string
	authority int
	value     string
	ids       []string
}

func (c *Catalog) Query(ctx context.Context, store Store, q MetricQuery) (Result, error) {
	def, ok := c.metrics[q.Metric]
	if !ok {
		return Result{}, contracts.Errorf(contracts.FaultCode, "chỉ số chưa khai báo: "+q.Metric)
	}
	facts, err := store.Facts(ctx, q.Metric, q.EntityIDs, q.From, q.To)
	if err != nil {
		return Result{}, contracts.Label(contracts.Infra("facts"), err)
	}
	res := Result{Metric: q.Metric}
	if len(facts) == 0 {
		return res, nil
	}

	keys, groups := groupFactsByEntityDay(facts)
	totalRat := new(big.Rat)
	lastByEntity := make(map[string]*big.Rat, len(keys))
	var used []string
	usedSources := make(map[string]bool, 4)

	for _, k := range keys {
		best, unresolved, err := reconcileGroup(&res, def, q.Metric, k, groups[k])
		if err != nil {
			return Result{}, err
		}
		if unresolved {
			res.NeedsReview = true
			continue
		}
		bv, ok := decimal.Parse(best.value)
		if !ok {
			return Result{}, contracts.Errorf(contracts.FaultData, "không phải số thập phân: "+best.value)
		}
		if def.Aggregate == AggLast {
			lastByEntity[k.entity] = bv
		} else {
			totalRat.Add(totalRat, bv)
		}
		used = append(used, best.ids...)
		usedSources[best.source] = true
	}

	if res.NeedsReview {
		return res, nil
	}
	if def.Aggregate == AggLast {
		totalRat = sumLastByEntity(lastByEntity)
	}
	finalizeQueryResult(&res, def, q, totalRat, used, usedSources)
	return res, nil
}

func groupFactsByEntityDay(facts []Fact) ([]entityDayKey, map[entityDayKey]map[string][]Fact) {
	groups := make(map[entityDayKey]map[string][]Fact)
	var keys []entityDayKey
	for _, f := range facts {
		k := entityDayKey{entity: f.EntityID, day: f.OccurredOn.Format("2006-01-02")}
		if groups[k] == nil {
			groups[k] = map[string][]Fact{}
			keys = append(keys, k)
		}
		groups[k][f.Source.SourceType] = append(groups[k][f.Source.SourceType], f)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].day != keys[j].day {
			return keys[i].day < keys[j].day
		}
		return keys[i].entity < keys[j].entity
	})
	return keys, groups
}

func reconcileGroup(res *Result, def MetricDef, metric string, k entityDayKey, bySource map[string][]Fact) (sourceCandidate, bool, error) {
	cands := make([]sourceCandidate, 0, len(bySource))
	for _, src := range slices.Sorted(maps.Keys(bySource)) {
		fs := bySource[src]
		v, ids, approx, err := aggregate(def, fs)
		if err != nil {
			return sourceCandidate{}, false, contracts.Label(contracts.FaultData, err)
		}
		if approx {
			res.Approx = true
		}
		cands = append(cands, sourceCandidate{src, def.authorityOf(src), v, ids})
		for _, f := range fs {
			res.Evidence = append(res.Evidence, factEvidence(def, f))
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].authority != cands[j].authority {
			return cands[i].authority < cands[j].authority
		}
		return cands[i].source < cands[j].source
	})

	best := cands[0]
	conflictKey := metric + "|" + k.entity + "|" + k.day
	unresolved := false
	for _, other := range cands[1:] {
		within, err := decimal.Within(best.value, other.value, def.Tolerance)
		if err != nil {
			return sourceCandidate{}, false, contracts.Label(contracts.FaultData, err)
		}
		if within {
			continue
		}
		conf := contracts.Conflict{
			Key:         conflictKey,
			EvidenceIDs: append(slices.Clone(best.ids), other.ids...),
			Policy:      "authority",
			Reason: fmt.Sprintf("%s=%s %s, %s=%s %s, lệch quá dung sai %s",
				best.source, best.value, def.Unit, other.source, other.value, def.Unit, def.Tolerance),
			Others: []contracts.SourceValue{{SourceType: other.source, Number: other.value, Unit: def.Unit, EvidenceIDs: other.ids}},
		}
		if other.authority == best.authority {
			conf.NeedsReview = true
			unresolved = true
		} else {
			conf.ChosenID = strings.Join(best.ids, ",")
		}
		res.Conflicts = append(res.Conflicts, conf)
	}
	return best, unresolved, nil
}

func sumLastByEntity(lastByEntity map[string]*big.Rat) *big.Rat {
	total := new(big.Rat)
	for _, ent := range slices.Sorted(maps.Keys(lastByEntity)) {
		total.Add(total, lastByEntity[ent])
	}
	return total
}

func finalizeQueryResult(res *Result, def MetricDef, q MetricQuery, totalRat *big.Rat, used []string, usedSources map[string]bool) {
	total := decimal.Format(totalRat)
	v := contracts.Value{Kind: contracts.ValueQuantity, Number: total, Unit: def.Unit, Approx: res.Approx}
	res.Total = &v
	res.UsedSources = slices.Sorted(maps.Keys(usedSources))
	res.Evidence = append(res.Evidence, contracts.Evidence{
		ID:      "calc:" + q.Metric,
		Kind:    contracts.EvidenceCalculation,
		Text:    fmt.Sprintf("%s = %s %s", def.Label, total, def.Unit),
		Values:  []contracts.Value{v},
		Source:  contracts.SourceRef{SourceType: "calculation", Name: def.Aggregate},
		Metric:  q.Metric,
		Period:  PeriodKey(q.From, q.To),
		Formula: def.Aggregate + "(" + strings.Join(used, ", ") + ")",
	})
}

func aggregate(def MetricDef, fs []Fact) (value string, ids []string, approx bool, err error) {
	sort.Slice(fs, func(i, j int) bool { return fs[i].Source.ObservedAt.Before(fs[j].Source.ObservedAt) })
	ids = make([]string, 0, len(fs))
	sum := new(big.Rat)
	var lastVal string
	for _, f := range fs {
		if f.Value.Unit != def.Unit {
			return "", nil, false, fmt.Errorf("fact %s đơn vị %s, chỉ số %s đòi %s", f.ID, f.Value.Unit, def.ID, def.Unit)
		}
		if f.Value.Approx {
			approx = true
		}
		ids = append(ids, "fact:"+f.ID)
		if def.Aggregate == AggLast {
			lastVal = f.Value.Number
			continue
		}
		n, ok := decimal.Parse(f.Value.Number)
		if !ok {
			return "", nil, false, fmt.Errorf("số không hợp lệ: %q", f.Value.Number)
		}
		sum.Add(sum, n)
	}
	if def.Aggregate == AggLast {
		if lastVal == "" {
			return "0", ids, approx, nil
		}
		return lastVal, ids, approx, nil
	}
	return decimal.Format(sum), ids, approx, nil
}

func factEvidence(def MetricDef, f Fact) contracts.Evidence {
	return contracts.Evidence{
		ID:   "fact:" + f.ID,
		Kind: contracts.EvidenceFact,
		Text: fmt.Sprintf("%s %s ngày %s: %s %s (nguồn %s %s)",
			def.Label, f.EntityID, f.OccurredOn.Format("02/01/2006"), f.Value.Number, f.Value.Unit, f.Source.SourceType, f.Source.SourceRef),
		Values:     []contracts.Value{f.Value},
		Source:     contracts.SourceRef{SourceID: f.Source.ID, SourceType: f.Source.SourceType, Name: f.Source.SourceRef},
		Authority:  def.authorityOf(f.Source.SourceType),
		ObservedAt: f.Source.ObservedAt,
		Confidence: 1,
		Subject:    f.EntityID,
		Metric:     def.ID,
		Period:     PeriodKey(f.OccurredOn, f.OccurredOn),
	}
}

func PeriodKey(from, to time.Time) string {
	f, t := from.Format(time.DateOnly), to.Format(time.DateOnly)
	if f == t {
		return f
	}
	return f + "/" + t
}

func (c *Catalog) Derive(ctx context.Context, store Store, id string, entityIDs []string, from, to time.Time) (Result, error) {
	d, ok := c.derived[id]
	if !ok {
		return Result{}, contracts.Errorf(contracts.FaultCode, "chỉ số dẫn xuất chưa khai báo: "+id)
	}
	return c.combine(ctx, store, id, d.Label, d.Op, d.Left, d.Right, entityIDs, from, to)
}

func CompareID(left, right string) string { return "compare:" + left + ":" + right }

func (c *Catalog) Compare(ctx context.Context, store Store, left, right string, entityIDs []string, from, to time.Time) (Result, error) {
	l, okL := c.metrics[left]
	r, okR := c.metrics[right]
	switch {
	case !okL || !okR:
		return Result{}, contracts.Errorf(contracts.FaultCode, "so hai chỉ số chưa khai báo: "+left+", "+right)
	case l.Unit != r.Unit:
		return Result{}, contracts.Errorf(contracts.FaultCode, "không so được hai chỉ số khác đơn vị: "+left+", "+right)
	}
	return c.combine(ctx, store, CompareID(left, right), l.Label+" − "+r.Label, OpSubtract, left, right, entityIDs, from, to)
}

func (c *Catalog) combine(ctx context.Context, store Store, id, label, opName, leftID, rightID string, entityIDs []string, from, to time.Time) (Result, error) {
	left, err := c.Query(ctx, store, MetricQuery{Metric: leftID, EntityIDs: entityIDs, From: from, To: to})
	if err != nil {
		return Result{}, err
	}
	right, err := c.Query(ctx, store, MetricQuery{Metric: rightID, EntityIDs: entityIDs, From: from, To: to})
	if err != nil {
		return Result{}, err
	}
	res := Result{
		Metric:      id,
		Approx:      left.Approx || right.Approx,
		NeedsReview: left.NeedsReview || right.NeedsReview,
		Evidence:    append(slices.Clone(left.Evidence), right.Evidence...),
		Conflicts:   append(slices.Clone(left.Conflicts), right.Conflicts...),
	}
	if res.NeedsReview || left.Total == nil || right.Total == nil || !slices.Equal(subjects(left.Evidence), subjects(right.Evidence)) {
		return res, nil
	}
	op, sym := decimal.Sub, "−"
	if opName == OpAdd {
		op, sym = decimal.Add, "+"
	}
	n, err := op(left.Total.Number, right.Total.Number)
	if err != nil {
		return Result{}, contracts.Label(contracts.FaultData, err)
	}
	v := contracts.Value{Kind: contracts.ValueQuantity, Number: n, Unit: left.Total.Unit, Approx: res.Approx}
	res.Total = &v
	res.Evidence = append(res.Evidence, contracts.Evidence{
		ID:      "calc:" + id,
		Kind:    contracts.EvidenceCalculation,
		Text:    fmt.Sprintf("%s = %s %s %s = %s %s", label, left.Total.Number, sym, right.Total.Number, n, v.Unit),
		Values:  []contracts.Value{v},
		Source:  contracts.SourceRef{SourceType: "calculation", Name: opName},
		Formula: fmt.Sprintf("calc:%s %s calc:%s", leftID, sym, rightID),
		Metric:  id,
		Period:  PeriodKey(from, to),
	})
	return res, nil
}

func subjects(ev []contracts.Evidence) []string {
	var out []string
	for _, e := range ev {
		if e.Kind == contracts.EvidenceFact {
			out = append(out, e.Subject)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

type MemoryStore []Fact

func (m MemoryStore) Facts(_ context.Context, metric string, entityIDs []string, from, to time.Time) ([]Fact, error) {
	allowed := make(map[string]bool, len(entityIDs))
	for _, id := range entityIDs {
		allowed[id] = true
	}
	var out []Fact
	for _, f := range m {
		if f.Metric != metric || (len(allowed) > 0 && !allowed[f.EntityID]) {
			continue
		}
		if f.OccurredOn.Before(from) || f.OccurredOn.After(to) {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}
