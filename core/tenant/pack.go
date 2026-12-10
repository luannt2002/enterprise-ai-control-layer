package tenant

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/router"
)

type metricsFile struct {
	Metrics []sourceoftruth.MetricDef  `yaml:"metrics"`
	Derived []sourceoftruth.DerivedDef `yaml:"derived"`
}

type intentsFile struct {
	UnmatchedRoute            string               `yaml:"unmatched_route"`
	UnmatchedTemplate         string               `yaml:"unmatched_template"`
	KnowledgeFallback         string               `yaml:"knowledge_fallback"`
	KnowledgeFallbackMinCover *float64             `yaml:"knowledge_fallback_min_cover"`
	NarrowParent              router.ParentType    `yaml:"narrow_parent"`
	ConfirmMarkers            []string             `yaml:"confirm_markers"`
	ClaimNeutralWords         []string             `yaml:"claim_neutral_words"`
	IgnorePhrases             []string             `yaml:"ignore_phrases"`
	DefaultTerms              []string             `yaml:"default_terms"`
	QuantityMarkers           []string             `yaml:"quantity_markers"`
	ComparisonMarkers         []string             `yaml:"comparison_markers"`
	DismissMarkers            []string             `yaml:"dismiss_markers"`
	PurposeMarkers            []string             `yaml:"purpose_markers"`
	NegationMarkers           []string             `yaml:"negation_markers"`
	ConditionMarkers          []string             `yaml:"condition_markers"`
	ConditionCloseMarkers     []string             `yaml:"condition_close_markers"`
	SourceVerbs               []string             `yaml:"source_verbs"`
	Intents                   []intent.Def         `yaml:"intents"`
	UnsupportedMeanings       []intent.Unsupported `yaml:"unsupported_meanings"`
	ExclusiveSubjects         [][][]string         `yaml:"exclusive_subjects"`
}

type Meta = meta.Meta

type Runtime struct {
	Meta              Meta
	PackVersion       string
	Location          *time.Location
	Normalizer        *normalization.Engine
	Metrics           *sourceoftruth.Catalog
	Intents           *intent.Set
	Router            router.Settings
	Policy            policy.Policy
	Templates         map[string]string
	ConfirmMarkers    []string
	ClaimNeutral      []string
	QuantityMarkers   []string
	KnowledgeFallback string
	KnowledgeMinCover *float64
	ExclusiveSubjects [][][]string
}

func (r *Runtime) Now() time.Time { return time.Now().In(r.Location) }

func Load(dir string) (*Runtime, error) {
	m, loc, problems, err := meta.Read(dir)
	if err != nil {
		return nil, err
	}

	var lex normalization.Lexicon
	if err := meta.DecodeStrict(filepath.Join(dir, "lexicon.yaml"), &lex); err != nil {
		problems = append(problems, err.Error())
	}
	engine, err := normalization.Compile(lex)
	if err != nil {
		problems = append(problems, "lexicon.yaml: "+err.Error())
	}

	rt := &Runtime{Meta: m, Location: loc, Normalizer: engine}
	if engine != nil {
		problems = append(problems, loadQuerySections(dir, rt)...)
	}

	version, err := meta.Hash(dir)
	if err != nil {
		problems = append(problems, err.Error())
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("pack %s không hợp lệ:\n  - %s", dir, strings.Join(problems, "\n  - "))
	}
	rt.PackVersion = version
	return rt, nil
}

func loadQuerySections(dir string, rt *Runtime) []string {
	var problems []string

	mf, mp := loadMetrics(dir, rt)
	problems = append(problems, mp...)

	inf, ip := loadIntents(dir, rt)
	problems = append(problems, ip...)

	if err := meta.DecodeStrict(filepath.Join(dir, "policy.yaml"), &rt.Policy); err != nil {
		problems = append(problems, err.Error())
	} else if err := rt.Policy.Validate(); err != nil {
		problems = append(problems, "policy.yaml: "+err.Error())
	} else {
		rt.Policy.Compile()
	}

	problems = append(problems, loadAndValidateTemplates(dir, rt, mf, inf)...)
	return problems
}

func loadMetrics(dir string, rt *Runtime) (metricsFile, []string) {
	var mf metricsFile
	var problems []string
	unitKnown := func(u string) bool { _, ok := rt.Normalizer.Unit(u); return ok }
	if err := meta.DecodeStrict(filepath.Join(dir, "metrics.yaml"), &mf); err != nil {
		problems = append(problems, err.Error())
	} else if cat, err := sourceoftruth.Compile(mf.Metrics, mf.Derived, unitKnown); err != nil {
		problems = append(problems, "metrics.yaml: "+err.Error())
	} else {
		rt.Metrics = cat
	}
	return mf, problems
}

func loadIntents(dir string, rt *Runtime) (intentsFile, []string) {
	var inf intentsFile
	var problems []string
	if err := meta.DecodeStrict(filepath.Join(dir, "intents.yaml"), &inf); err != nil {
		return inf, []string{err.Error()}
	}

	termKnown := func(t string) bool { _, ok := rt.Normalizer.Term(t); return ok }
	metricKnown := func(m string) bool {
		if rt.Metrics == nil {
			return false
		}
		_, ok1 := rt.Metrics.Metric(m)
		_, ok2 := rt.Metrics.Derived(m)
		return ok1 || ok2
	}

	if set, err := intent.Compile(inf.Intents, termKnown, metricKnown); err != nil {
		problems = append(problems, "intents.yaml: "+err.Error())
	} else {
		problems = append(problems, validateIntentRefs(rt, set, inf, termKnown)...)
		set.SetOptions(buildIntentOptions(rt, inf))
		rt.Intents = set
	}

	if r := contracts.RouteKind(inf.UnmatchedRoute); !r.Valid() {
		problems = append(problems, fmt.Sprintf("intents.yaml: unmatched_route %q không thuộc 12 route", inf.UnmatchedRoute))
	} else if !intent.Installed(r) {
		problems = append(problems, fmt.Sprintf("intents.yaml: unmatched_route %s chưa cài trong luồng hỏi", r))
	}
	if p := inf.NarrowParent; (p.Type == "") != (p.Label == "") || p.Type == contracts.NarrowByScope {
		problems = append(problems, fmt.Sprintf("intents.yaml: narrow_parent cần cả type và label, type khác %q (gặp %+v)", contracts.NarrowByScope, p))
	}
	if c := inf.KnowledgeFallbackMinCover; c != nil && !(*c >= 0 && *c <= 1) {
		problems = append(problems, fmt.Sprintf("intents.yaml: knowledge_fallback_min_cover %v phải trong [0, 1]", *c))
	} else if c != nil && inf.KnowledgeFallback == "" {
		problems = append(problems, "intents.yaml: knowledge_fallback_min_cover chỉ có nghĩa khi bật knowledge_fallback")
	}

	rt.Router = router.Settings{UnmatchedRoute: inf.UnmatchedRoute, UnmatchedTemplate: inf.UnmatchedTemplate, NarrowParent: inf.NarrowParent}
	rt.ConfirmMarkers = inf.ConfirmMarkers
	rt.ClaimNeutral = inf.ClaimNeutralWords
	rt.QuantityMarkers = inf.QuantityMarkers
	rt.KnowledgeFallback = inf.KnowledgeFallback
	rt.KnowledgeMinCover = inf.KnowledgeFallbackMinCover
	problems = append(problems, checkExclusiveSubjects(inf.ExclusiveSubjects)...)
	rt.ExclusiveSubjects = inf.ExclusiveSubjects
	return inf, problems
}

func validateIntentRefs(rt *Runtime, set *intent.Set, inf intentsFile, termKnown func(string) bool) []string {
	var problems []string
	for _, t := range inf.DefaultTerms {
		if !termKnown(t) {
			problems = append(problems, fmt.Sprintf("intents.yaml: default_terms %q chưa khai báo trong lexicon", t))
		}
	}
	for _, u := range inf.UnsupportedMeanings {
		if u.Name == "" || u.Template == "" || len(u.Cues) == 0 {
			problems = append(problems, fmt.Sprintf("intents.yaml: unsupported_meanings %q cần name, template và ít nhất một cụm (cues)", u.Name))
		}
		for _, sig := range u.Signals {
			if err := intent.ValidSignal(sig, func(dim string) bool { return len(rt.Normalizer.UnitsOf(dim)) > 0 }); err != nil {
				problems = append(problems, fmt.Sprintf("intents.yaml: unsupported_meanings %q: %v", u.Name, err))
			}
		}
	}
	if f := inf.KnowledgeFallback; f != "" {
		if d, ok := set.Def(f); !ok || contracts.RouteKind(d.Route) != contracts.RouteRAG {
			problems = append(problems, fmt.Sprintf("intents.yaml: knowledge_fallback %q không phải ý định route RAG của pack", f))
		}
	}
	return problems
}

func buildIntentOptions(rt *Runtime, inf intentsFile) intent.Options {
	return intent.Options{
		Unsupported:           inf.UnsupportedMeanings,
		IgnorePhrases:         append(append([]string(nil), inf.IgnorePhrases...), inf.ConfirmMarkers...),
		DefaultTerms:          inf.DefaultTerms,
		FocusMarkers:          inf.ConfirmMarkers,
		QuantityMarkers:       inf.QuantityMarkers,
		ComparisonMarkers:     inf.ComparisonMarkers,
		DismissMarkers:        inf.DismissMarkers,
		PurposeMarkers:        inf.PurposeMarkers,
		NegationMarkers:       inf.NegationMarkers,
		ConditionMarkers:      inf.ConditionMarkers,
		SourceVerbs:           inf.SourceVerbs,
		ConditionCloseMarkers: inf.ConditionCloseMarkers,
		SourceNames: func(metric string) []string {
			if rt.Metrics == nil {
				return nil
			}
			ids := rt.Metrics.MetricIDs()
			if metric != "" {
				ids = []string{metric}
			}
			var out []string
			for _, id := range ids {
				if m, ok := rt.Metrics.Metric(id); ok {
					for _, src := range m.Sources {
						if src.Label != "" {
							out = append(out, src.Label)
						}
						out = append(out, src.Aliases...)
					}
				}
			}
			return out
		},
		NeutralWords: inf.ClaimNeutralWords,
		QuantityFits: func(metric string, v contracts.Value) bool {
			def, ok := rt.Metrics.Metric(metric)
			if !ok {
				return false
			}
			if v.Unit == def.Unit {
				return true
			}
			_, err := rt.Normalizer.Convert(v, def.Unit)
			return err == nil
		},
		ValueInRange: func(metric string, v contracts.Value) bool {
			def, ok := rt.Metrics.Metric(metric)
			if !ok {
				return false
			}
			if v.Kind == contracts.ValueQuantity && v.Unit != def.Unit {
				c, err := rt.Normalizer.Convert(v, def.Unit)
				if err != nil {
					return false
				}
				v = c
			}
			return def.InRange(v.Number) == nil
		},
		DerivedOperands: func(id string) (string, string, bool) {
			d, ok := rt.Metrics.Derived(id)
			return d.Left, d.Right, ok
		},
		UnitAliases: func(dim string) []string {
			var out []string
			money := false
			for _, u := range rt.Normalizer.UnitsOf(dim) {
				out = append(out, u.Aliases...)
				money = money || u.Kind == "money"
			}
			if money {
				out = append(out, rt.Normalizer.MultiplierAliases("1000000")...)
			}
			return out
		},
		Measurable: func(t string) bool {
			d, ok := rt.Normalizer.Term(t)
			return ok && d.DefaultUnit != ""
		},
		Labels:            rt.Normalizer.LabelContext,
		NarrowParentLabel: inf.NarrowParent.Label,
	}
}
