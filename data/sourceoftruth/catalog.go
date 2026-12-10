package sourceoftruth

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/decimal"
)

const (
	AggSum           = "sum"
	AggLast          = "last"
	OpAdd            = "add"
	OpSubtract       = "subtract"
	unknownAuthority = 1 << 20
)

type MetricDef struct {
	ID           string         `yaml:"id"`
	Label        string         `yaml:"label"`
	Unit         string         `yaml:"unit"`
	Aggregate    string         `yaml:"aggregate"`
	EntityTypes  []string       `yaml:"entity_types"`
	Sources      []SourceRank   `yaml:"sources"`
	Tolerance    string         `yaml:"tolerance"`
	Min          string         `yaml:"min"`
	Max          string         `yaml:"max"`
	authBySource map[string]int `yaml:"-"`
}

type SourceRank struct {
	Type      string   `yaml:"type"`
	Authority int      `yaml:"authority"`
	Label     string   `yaml:"label"`
	Aliases   []string `yaml:"aliases"`
}

func (c *Catalog) SourceLabel(metric, source string) string {
	if labels := c.sourceLabels[metric]; labels != nil {
		if label, ok := labels[source]; ok && label != "" {
			return label
		}
	}
	return source
}

type DerivedDef struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	Op    string `yaml:"op"`
	Left  string `yaml:"left"`
	Right string `yaml:"right"`
}

type Catalog struct {
	metrics      map[string]MetricDef
	derived      map[string]DerivedDef
	sourceLabels map[string]map[string]string
	metricIDs    []string
}

func Compile(metrics []MetricDef, derived []DerivedDef, unitKnown func(string) bool) (*Catalog, error) {
	var errs []string
	fail := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	c := &Catalog{
		metrics:      make(map[string]MetricDef, len(metrics)),
		derived:      make(map[string]DerivedDef, len(derived)),
		sourceLabels: make(map[string]map[string]string, len(metrics)),
		metricIDs:    make([]string, 0, len(metrics)),
	}

	for _, m := range metrics {
		if m.ID == "" {
			fail("chỉ số thiếu id: %+v", m)
			continue
		}
		if _, dup := c.metrics[m.ID]; dup {
			fail("chỉ số %s khai báo hai lần", m.ID)
		}
		if m.Unit == "" || !unitKnown(m.Unit) {
			fail("chỉ số %s: đơn vị %q chưa khai báo trong lexicon", m.ID, m.Unit)
		}
		if m.Aggregate == "" {
			m.Aggregate = AggSum
		}
		if m.Aggregate != AggSum && m.Aggregate != AggLast {
			fail("chỉ số %s: aggregate phải là %s hoặc %s, đang là %q", m.ID, AggSum, AggLast, m.Aggregate)
		}
		if len(m.Sources) == 0 {
			fail("chỉ số %s không có nguồn nào", m.ID)
		}
		m.authBySource = make(map[string]int, len(m.Sources))
		labels := make(map[string]string, len(m.Sources))
		for _, s := range m.Sources {
			if s.Type == "" || s.Authority < 1 {
				fail("chỉ số %s: nguồn %+v thiếu type hoặc authority < 1", m.ID, s)
			}
			if _, dup := m.authBySource[s.Type]; dup {
				fail("chỉ số %s: nguồn %s khai báo hai lần", m.ID, s.Type)
			}
			m.authBySource[s.Type] = s.Authority
			if s.Label != "" {
				labels[s.Type] = s.Label
			}
		}
		if m.Tolerance == "" {
			m.Tolerance = "0"
		}
		for _, field := range []struct{ name, val string }{{"tolerance", m.Tolerance}, {"min", m.Min}, {"max", m.Max}} {
			if field.val == "" {
				continue
			}
			if _, ok := decimal.Parse(field.val); !ok {
				fail("chỉ số %s: %s %q không phải số", m.ID, field.name, field.val)
			}
		}
		c.metrics[m.ID] = m
		c.sourceLabels[m.ID] = labels
		c.metricIDs = append(c.metricIDs, m.ID)
	}
	sort.Strings(c.metricIDs)

	for _, d := range derived {
		l, okL := c.metrics[d.Left]
		r, okR := c.metrics[d.Right]
		switch {
		case d.ID == "":
			fail("chỉ số dẫn xuất thiếu id: %+v", d)
		case d.Op != OpSubtract && d.Op != OpAdd:
			fail("chỉ số dẫn xuất %s: op phải là %s hoặc %s", d.ID, OpSubtract, OpAdd)
		case !okL || !okR:
			fail("chỉ số dẫn xuất %s: %s hoặc %s chưa khai báo", d.ID, d.Left, d.Right)
		case l.Unit != r.Unit:
			fail("chỉ số dẫn xuất %s: %s (%s) và %s (%s) khác đơn vị", d.ID, d.Left, l.Unit, d.Right, r.Unit)
		}
		c.derived[d.ID] = d
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("metrics không hợp lệ:\n  - %s", strings.Join(errs, "\n  - "))
	}
	return c, nil
}

func (d MetricDef) InRange(n string) error {
	if d.Min != "" {
		if c, err := decimal.Cmp(n, d.Min); err != nil || c < 0 {
			return fmt.Errorf("giá trị %s dưới miền %s của %s", n, d.Min, d.ID)
		}
	}
	if d.Max != "" {
		if c, err := decimal.Cmp(n, d.Max); err != nil || c > 0 {
			return fmt.Errorf("giá trị %s vượt miền %s của %s", n, d.Max, d.ID)
		}
	}
	return nil
}

func (c *Catalog) MetricIDs() []string {
	return slices.Clone(c.metricIDs)
}

func (c *Catalog) Metric(id string) (MetricDef, bool) {
	m, ok := c.metrics[id]
	return m, ok
}

func (c *Catalog) Derived(id string) (DerivedDef, bool) {
	d, ok := c.derived[id]
	return d, ok
}

func (m MetricDef) authorityOf(sourceType string) int {
	if m.authBySource != nil {
		if auth, ok := m.authBySource[sourceType]; ok {
			return auth
		}
		return unknownAuthority
	}
	for _, s := range m.Sources {
		if s.Type == sourceType {
			return s.Authority
		}
	}
	return unknownAuthority
}
