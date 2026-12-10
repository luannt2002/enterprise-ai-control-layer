package winrun

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
)

func fileHash(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func checkG1(path, tenantID string, res ingestion.Result) (int, []string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, err
	}
	var m manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return 0, nil, err
	}
	obs := map[string]ingestion.Observation{}
	for _, o := range res.Observations {
		obs[o.Key] = o
	}
	quar := map[string]ingestion.Quarantine{}
	for _, q := range res.Quarantined {
		quar[q.Key] = q
	}
	var problems []string
	seen := map[string]bool{}
	total := 0
	for _, r := range m.Records {
		if r.Tenant != tenantID {
			continue
		}
		total++
		seen[r.Key] = true
		switch r.Expect {
		case "observation":
			o, ok := obs[r.Key]
			if !ok {
				why := "không có"
				if q, isQ := quar[r.Key]; isQ {
					why = "bị cách ly: " + q.Reason + " — " + q.Detail
				}
				problems = append(problems, fmt.Sprintf("%s: muốn quan sát, %s", r.Key, why))
				continue
			}
			if o.Entity != r.Entity || o.Metric != r.Semantic || o.Source != r.Source || o.On.Format("2006-01-02") != r.On || !decimal.Equal(o.Value.Number, r.ValueL) {
				problems = append(problems, fmt.Sprintf("%s: được %s/%s/%s/%s/%s, muốn %s/%s/%s/%s/%s", r.Key,
					o.Entity, o.Metric, o.Source, o.On.Format("2006-01-02"), o.Value.Number, r.Entity, r.Semantic, r.Source, r.On, r.ValueL))
			} else if o.Value.Approx != r.Approx {
				problems = append(problems, fmt.Sprintf("%s: %s được %v, muốn %v", r.Key, G1ApproxMark, o.Value.Approx, r.Approx))
			}
		case "quarantine":
			q, ok := quar[r.Key]
			if !ok || q.Reason != r.Reason {
				problems = append(problems, fmt.Sprintf("%s: muốn cách ly %s, được %+v (là quan sát: %v)", r.Key, r.Reason, q, obs[r.Key].Key != ""))
			}
		}
	}
	for k := range obs {
		if !seen[k] {
			problems = append(problems, k+": quan sát THỪA, manifest không có")
		}
	}
	for k := range quar {
		if !seen[k] {
			problems = append(problems, k+": cách ly THỪA, manifest không có")
		}
	}
	sort.Strings(problems)
	return total, problems, nil
}
