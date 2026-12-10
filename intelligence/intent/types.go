package intent

import (
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"slices"
	"sort"
	"strings"
)

type Def struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label"`
	Route string `yaml:"route"`

	Keywords []string `yaml:"keywords"`

	Terms []string `yaml:"terms"`

	MetricByTerm map[string]string `yaml:"metric_by_term"`
	Derived      string            `yaml:"derived"`
	Slots        []SlotDef         `yaml:"slots"`
	Priority     int               `yaml:"priority"`
	Template     string            `yaml:"template"`
	Capability   string            `yaml:"capability"`

	Weak bool `yaml:"weak"`

	Alone bool `yaml:"alone"`

	Assumption string `yaml:"assumption"`
}

type Unsupported struct {
	Name     string   `yaml:"name"`
	Template string   `yaml:"template"`
	Cues     []string `yaml:"cues"`

	WeakCues []string `yaml:"weak_cues"`

	NeedsValue bool `yaml:"needs_value"`

	Signals []string `yaml:"signals"`
}

type Options struct {
	Unsupported []Unsupported

	SourceVerbs []string

	SourceNames func(metric string) []string

	ConditionMarkers []string

	ConditionCloseMarkers []string

	NegationMarkers []string

	PurposeMarkers []string

	DismissMarkers []string

	IgnorePhrases []string

	DefaultTerms []string

	ComparisonMarkers []string

	FocusMarkers []string

	QuantityMarkers []string

	NeutralWords []string

	QuantityFits func(metric string, v contracts.Value) bool

	DerivedOperands func(derived string) (left, right string, ok bool)

	ValueInRange func(metric string, v contracts.Value) bool

	UnitAliases func(dimension string) []string

	Measurable func(term string) bool

	Labels func(raw string, start, end int) bool

	NarrowParentLabel string
}

func (s *Set) SetOptions(o Options) {
	s.opt, s.hit = o, nil
	if o.SourceNames == nil || len(o.SourceVerbs) == 0 {
		return
	}
	hit := slices.Clone(s.defs)
	for i, d := range hit {
		if d.Weak || len(d.MetricByTerm) == 0 {
			continue
		}
		var metrics []string
		for _, m := range d.MetricByTerm {
			if !slices.Contains(metrics, m) {
				metrics = append(metrics, m)
			}
		}
		sort.Strings(metrics)
		kw := slices.Clone(d.Keywords)
		for _, m := range metrics {
			for _, name := range o.SourceNames(m) {
				for _, verb := range o.SourceVerbs {
					if k := name + " " + verb; !slices.Contains(kw, k) {
						kw = append(kw, k)
					}
				}
			}
		}
		hit[i].Keywords = kw
	}
	s.hit = hit
}

func (s *Set) hitDefs() []Def {
	if s.hit != nil {
		return s.hit
	}
	return s.defs
}

type SlotDef struct {
	Name     string   `yaml:"name"`
	Label    string   `yaml:"label"`
	From     string   `yaml:"from"`
	Types    []string `yaml:"types"`
	Required bool     `yaml:"required"`

	Default string `yaml:"default"`
}

type Set struct {
	defs           []Def
	byName         map[string]Def
	metricKeywords []string
	weakKeywords   []string
	names          []string
	hit            []Def
	opt            Options
}

func Compile(defs []Def, termKnown, metricKnown func(string) bool) (*Set, error) {
	var errs []string
	fail := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	seen := map[string]bool{}
	for _, d := range defs {
		if d.Name == "" {
			fail("ý định thiếu name")
			continue
		}
		if seen[d.Name] {
			fail("ý định %s khai báo hai lần", d.Name)
		}
		seen[d.Name] = true
		if !contracts.RouteKind(d.Route).Valid() {
			fail("ý định %s: route %q không thuộc 12 route", d.Name, d.Route)
		} else if !Installed(contracts.RouteKind(d.Route)) {
			fail("ý định %s: route %s chưa cài trong luồng hỏi (đã cài: %s)", d.Name, d.Route, installedList())
		}
		if d.Capability == "" && !responseOnly(contracts.RouteKind(d.Route)) {

			fail("ý định %s: route %s chạm dữ liệu/model nhưng không khai capability", d.Name, d.Route)
		}
		if len(d.Keywords) == 0 {
			fail("ý định %s không có keywords nào — luật không thể khớp", d.Name)
		}
		for _, t := range d.Terms {
			if !termKnown(t) {
				fail("ý định %s: term %q chưa khai báo trong lexicon", d.Name, t)
			}
		}
		for t, m := range d.MetricByTerm {
			if !termKnown(t) {
				fail("ý định %s: metric_by_term dùng term %q chưa khai báo", d.Name, t)
			}
			if !metricKnown(m) {
				fail("ý định %s: chỉ số %q chưa khai báo trong metrics", d.Name, m)
			}
		}
		if d.Derived != "" && !metricKnown(d.Derived) {
			fail("ý định %s: chỉ số dẫn xuất %q chưa khai báo", d.Name, d.Derived)
		}
		for _, s := range d.Slots {
			if s.From != "entity" && s.From != "period" {
				fail("ý định %s: khe %s có from %q (chỉ nhận entity|period)", d.Name, s.Name, s.From)
			}
			if s.Default != "" && s.Default != "today" && s.Default != "this_month" {
				fail("ý định %s: khe %s default %q (chỉ nhận today|this_month)", d.Name, s.Name, s.Default)
			}
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("intents không hợp lệ:\n  - %s", strings.Join(errs, "\n  - "))
	}
	s := &Set{
		defs:   defs,
		byName: make(map[string]Def, len(defs)),
		names:  make([]string, 0, len(defs)),
	}
	for _, d := range defs {
		s.byName[d.Name] = d
		s.names = append(s.names, d.Name)
		if contracts.RouteKind(d.Route) == contracts.RouteSQLQuery && !d.Weak {
			s.metricKeywords = append(s.metricKeywords, d.Keywords...)
		}
		if d.Weak {
			s.weakKeywords = append(s.weakKeywords, d.Keywords...)
		}
	}
	return s, nil
}

func topPriority(defs []Def) []string {
	best := 0
	for i, d := range defs {
		if i == 0 || d.Priority > best {
			best = d.Priority
		}
	}
	var out []string
	for _, d := range defs {
		if d.Priority == best {
			out = append(out, d.Name)
		}
	}
	return out
}

func Installed(r contracts.RouteKind) bool { return r.Implemented() }

func installedList() string {
	names := make([]string, len(contracts.ImplementedRoutes))
	for i, r := range contracts.ImplementedRoutes {
		names[i] = string(r)
	}
	return strings.Join(names, ", ")
}

func responseOnly(r contracts.RouteKind) bool {
	return r == contracts.RouteClarification || r == contracts.RouteReject
}

func (s *Set) MetricKeywords() []string {
	return slices.Clone(s.metricKeywords)
}

func (s *Set) WeakKeywords() []string {
	return slices.Clone(s.weakKeywords)
}

func (s *Set) Names() []string {
	return slices.Clone(s.names)
}

func (s *Set) Def(name string) (Def, bool) {
	if s.byName != nil {
		d, ok := s.byName[name]
		return d, ok
	}
	for _, d := range s.defs {
		if d.Name == name {
			return d, true
		}
	}
	return Def{}, false
}

type Result struct {
	Intent contracts.Intent

	Ambiguous []string

	Candidates []contracts.EntityRef

	NeedTerm []string

	NeedMeaning []string

	Unsupported []Unsupported

	Mentioned []contracts.EntityRef

	Knowledge string

	Compare string

	Unclear Unclear

	Why Why
}

type Why struct {
	Reasons  []string
	Rejected []string

	Origins []Origin
}

type Origin struct {
	ID   string
	From string
	Note string
}

const (
	OriginS3 = "S3"
	OriginS4 = "S4"
)

func (w *Why) reason(format string, a ...any) {
	w.Reasons = append(w.Reasons, fmt.Sprintf(format, a...))
}
func (w *Why) reject(format string, a ...any) {
	w.Rejected = append(w.Rejected, fmt.Sprintf(format, a...))
}

func (w *Why) addOrigin(o Origin) {
	if !slices.ContainsFunc(w.Origins, func(x Origin) bool { return x.ID == o.ID }) {
		w.Origins = append(w.Origins, o)
	}
}

type Unclear struct {
	Entities []contracts.EntityRef

	Periods []contracts.Span

	Invalid []string
}

func (u Unclear) Any() bool { return len(u.Entities)+len(u.Periods)+len(u.Invalid) > 0 }
