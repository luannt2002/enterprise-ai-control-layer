package tenant

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
)

type templatesFile struct {
	Templates map[string]string `yaml:"templates"`
}

var (
	requiredTemplates  = []string{"clarify_intent", "clarify_missing", "forbidden", "fallback_unverified"}
	metricTemplates    = []string{"no_data", "needs_review", "approx_note", "conflict_note"}
	confirmTemplates   = []string{"confirm_yes", "confirm_no", "others_note", "approx_mark", "confirm_withheld"}
	knowledgeTemplates = []string{
		"no_knowledge", "hybrid_no_knowledge", "knowledge_version_conflict", "knowledge_no_effective",
		"hybrid_knowledge_version_conflict", "hybrid_knowledge_no_effective", "hybrid_knowledge_error",
	}
	expertTemplates = []string{"knowledge_expert", "knowledge_expert_only"}
)

var allowedPlaceholderNames = []string{
	"metric_label", "entity_name", "entity_key", "period",
	"value", "unit", "approx_note", "conflict_note", "assumption_note",
	"missing", "candidates", "options", "reason", "unsupported_note",
	"claimed", "others", "others_note",
	"conflicts", "conflict_more", "count",
	"title", "procedure",
	"left_label", "right_label", "left_value", "right_value",
}

var allowedPlaceholderSet = func() map[string]struct{} {
	m := make(map[string]struct{}, len(allowedPlaceholderNames))
	for _, name := range allowedPlaceholderNames {
		m[name] = struct{}{}
	}
	return m
}()

func AllowedPlaceholderNames() []string {
	return slices.Clone(allowedPlaceholderNames)
}

func IsAllowedPlaceholder(name string) bool {
	_, ok := allowedPlaceholderSet[name]
	return ok
}

func loadAndValidateTemplates(dir string, rt *Runtime, mf metricsFile, inf intentsFile) []string {
	var tf templatesFile
	if err := meta.DecodeStrict(filepath.Join(dir, "templates.yaml"), &tf); err != nil {
		return []string{err.Error()}
	}
	rt.Templates = tf.Templates

	needed, problems := collectRequiredTemplates(rt, tf.Templates, mf, inf)
	for _, name := range needed {
		if _, ok := tf.Templates[name]; !ok {
			problems = append(problems, "templates.yaml: thiếu mẫu câu "+name)
		}
	}
	if rt.Meta.ExpertMode() {
		problems = append(problems, validateExpertTemplates(tf.Templates)...)
	}
	problems = append(problems, validateAssumptionTemplates(tf.Templates, inf)...)
	problems = append(problems, validateTemplateBodies(tf.Templates)...)
	return problems
}

func collectRequiredTemplates(rt *Runtime, tpls map[string]string, mf metricsFile, inf intentsFile) ([]string, []string) {
	var problems []string
	needed := slices.Clone(requiredTemplates)
	if len(mf.Metrics) > 0 {
		needed = append(needed, metricTemplates...)
	}
	if inf.UnmatchedTemplate != "" {
		needed = append(needed, inf.UnmatchedTemplate)
	}
	if len(inf.ConfirmMarkers) > 0 {
		needed = append(needed, confirmTemplates...)
	}
	hasRAG := false
	for _, d := range inf.Intents {
		if d.Template != "" {
			needed = append(needed, d.Template)
		}
		if contracts.RouteKind(d.Route) == contracts.RouteRAG {
			hasRAG = true
			if rt.Meta.AnswerModel {
				if _, ok := tpls[d.Template+"_model"]; !ok {
					problems = append(problems, fmt.Sprintf("templates.yaml: pack bật answer_model nhưng ý định tri thức %s thiếu mẫu %s_model", d.Name, d.Template))
				}
			}
		}
	}
	if hasRAG {
		needed = append(needed, knowledgeTemplates...)
	}
	if rt.Meta.ExpertMode() {
		needed = append(needed, expertTemplates...)
	}
	if len(inf.ComparisonMarkers) > 0 {
		needed = append(needed, "compare_total")
	}
	if len(inf.UnsupportedMeanings) > 0 {
		needed = append(needed, "unsupported_meaning")
		for _, u := range inf.UnsupportedMeanings {
			needed = append(needed, u.Template)
		}
	}
	return needed, problems
}

func validateExpertTemplates(tpls map[string]string) []string {
	var problems []string
	for _, name := range expertTemplates {
		text, ok := tpls[name]
		if !ok {
			continue
		}
		if !strings.Contains(text, "{procedure}") {
			problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s thiếu {procedure}", name))
		} else if strings.IndexFunc(strings.ReplaceAll(text, "{procedure}", ""), unicode.IsLetter) < 0 {
			problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s không có nhãn (chữ ngoài {procedure})", name))
		}
	}
	return problems
}

func validateAssumptionTemplates(tpls map[string]string, inf intentsFile) []string {
	var problems []string
	for _, d := range inf.Intents {
		if d.Assumption == "" {
			continue
		}
		for _, name := range []string{d.Template, "no_data", "needs_review"} {
			if text, ok := tpls[name]; ok && !strings.Contains(text, "{assumption_note}") {
				problems = append(problems, fmt.Sprintf("templates.yaml: ý định %s có assumption nhưng mẫu %s thiếu {assumption_note}", d.Name, name))
			}
		}
	}
	return problems
}

func validateTemplateBodies(tpls map[string]string) []string {
	var problems []string
	for name, text := range tpls {
		if base, ok := strings.CutSuffix(name, "_model"); ok {
			if _, has := tpls[base]; !has {
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s không có mẫu gốc %s", name, base))
			}
			if !strings.Contains(text, "{procedure}") {
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s thiếu {procedure}", name))
			}
		}
		for _, p := range placeholderNames(text) {
			if !IsAllowedPlaceholder(p) {
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s dùng biến lạ {%s}", name, p))
			}
		}
	}
	return problems
}

func placeholderNames(text string) []string {
	var out []string
	for {
		i := strings.Index(text, "{")
		if i < 0 {
			return out
		}
		j := strings.Index(text[i:], "}")
		if j < 0 {
			return out
		}
		out = append(out, text[i+1:i+j])
		text = text[i+j+1:]
	}
}
