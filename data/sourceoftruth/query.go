package sourceoftruth

import (
	"context"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"maps"
	"math/big"
	"slices"
	"sort"
	"strings"
	"time"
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
	approx    bool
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
		cands = append(cands, sourceCandidate{src, def.authorityOf(src), v, ids, approx})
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
	if best.approx {
		res.Approx = true
	}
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
			if other.approx {
				res.Approx = true
			}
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
