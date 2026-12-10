package intent

import (
	"fmt"
	"slices"
	"sort"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type Def struct {
	Name         string            `yaml:"name"`
	Label        string            `yaml:"label"`
	Route        string            `yaml:"route"`
	Keywords     []string          `yaml:"keywords"`
	Terms        []string          `yaml:"terms"`
	MetricByTerm map[string]string `yaml:"metric_by_term"`
	Derived      string            `yaml:"derived"`
	Slots        []SlotDef         `yaml:"slots"`
	Priority     int               `yaml:"priority"`
	Template     string            `yaml:"template"`
	Capability   string            `yaml:"capability"`
	Weak         bool              `yaml:"weak"`
	Alone        bool              `yaml:"alone"`
	Assumption   string            `yaml:"assumption"`
}

type Unsupported struct {
	Name       string   `yaml:"name"`
	Template   string   `yaml:"template"`
	Cues       []string `yaml:"cues"`
	WeakCues   []string `yaml:"weak_cues"`
	NeedsValue bool     `yaml:"needs_value"`
	Signals    []string `yaml:"signals"`
}

type Options struct {
	Unsupported           []Unsupported
	SourceVerbs           []string
	SourceNames           func(metric string) []string
	ConditionMarkers      []string
	ConditionCloseMarkers []string
	NegationMarkers       []string
	PurposeMarkers        []string
	DismissMarkers        []string
	IgnorePhrases         []string
	DefaultTerms          []string
	ComparisonMarkers     []string
	FocusMarkers          []string
	QuantityMarkers       []string
	NeutralWords          []string
	QuantityFits          func(metric string, v contracts.Value) bool
	DerivedOperands       func(derived string) (left, right string, ok bool)
	ValueInRange          func(metric string, v contracts.Value) bool
	UnitAliases           func(dimension string) []string
	Measurable            func(term string) bool
	Labels                func(raw string, start, end int) bool
	NarrowParentLabel     string
}

func (s *Set) SetOptions(o Options) {
	if s == nil {
		return
	}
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
		seenKw := make(map[string]struct{}, len(kw))
		for _, k := range kw {
			seenKw[k] = struct{}{}
		}
		for _, m := range metrics {
			for _, name := range o.SourceNames(m) {
				for _, verb := range o.SourceVerbs {
					k := name + " " + verb
					if _, dup := seenKw[k]; !dup {
						seenKw[k] = struct{}{}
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
	Default  string   `yaml:"default"`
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

type Result struct {
	Intent      contracts.Intent
	Ambiguous   []string
	Candidates  []contracts.EntityRef
	NeedTerm    []string
	NeedMeaning []string
	Unsupported []Unsupported
	Mentioned   []contracts.EntityRef
	Knowledge   string
	Compare     string
	Unclear     Unclear
	Why         Why
}

type Why struct {
	Reasons  []string
	Rejected []string
	Origins  []Origin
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
	Periods  []contracts.Span
	Invalid  []string
}

func (u Unclear) Any() bool { return len(u.Entities)+len(u.Periods)+len(u.Invalid) > 0 }
