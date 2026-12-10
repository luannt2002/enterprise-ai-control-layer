package tenant

import (
	"fmt"
	"path/filepath"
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

func AllowedPlaceholderNames() []string {
	out := make([]string, len(allowedPlaceholderNames))
	copy(out, allowedPlaceholderNames)
	return out
}

func IsAllowedPlaceholder(name string) bool {
	switch name {
	case "metric_label", "entity_name", "entity_key", "period",
		"value", "unit", "approx_note", "conflict_note", "assumption_note",
		"missing", "candidates", "options", "reason", "unsupported_note",
		"claimed", "others", "others_note",
		"conflicts", "conflict_more", "count",
		"title", "procedure",
		"left_label", "right_label", "left_value", "right_value":
		return true
	default:
		return false
	}
}

func loadAndValidateTemplates(dir string, rt *Runtime, mf metricsFile, inf intentsFile) []string {
	var tf templatesFile
	if err := meta.DecodeStrict(filepath.Join(dir, "templates.yaml"), &tf); err != nil {
		return []string{err.Error()}
	}
	rt.Templates = tf.Templates

	var problems []string
	needed := append([]string{}, requiredTemplates...)
	if len(mf.Metrics) > 0 {
		needed = append(needed, metricTemplates...)
	}
	if inf.UnmatchedTemplate != "" {
		needed = append(needed, inf.UnmatchedTemplate)
	}
	if len(inf.ConfirmMarkers) > 0 {
		needed = append(needed, confirmTemplates...)
	}
	rag := false
	for _, d := range inf.Intents {
		if d.Template != "" {
			needed = append(needed, d.Template)
		}
		rag = rag || contracts.RouteKind(d.Route) == contracts.RouteRAG
		if _, ok := tf.Templates[d.Template+"_model"]; rt.Meta.AnswerModel && contracts.RouteKind(d.Route) == contracts.RouteRAG && !ok {
			problems = append(problems, fmt.Sprintf("templates.yaml: pack bật answer_model nhưng ý định tri thức %s thiếu mẫu %s_model", d.Name, d.Template))
		}
	}
	if rag {
		needed = append(needed, knowledgeTemplates...)
	}
	if rt.Meta.ExpertMode() {
		needed = append(needed, expertTemplates...)
		for _, name := range expertTemplates {
			text, ok := tf.Templates[name]
			switch {
			case ok && !strings.Contains(text, "{procedure}"):
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s thiếu {procedure}", name))
			case ok && strings.IndexFunc(strings.ReplaceAll(text, "{procedure}", ""), unicode.IsLetter) < 0:
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s không có nhãn (chữ ngoài {procedure})", name))
			}
		}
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
	for _, name := range needed {
		if _, ok := tf.Templates[name]; !ok {
			problems = append(problems, "templates.yaml: thiếu mẫu câu "+name)
		}
	}
	for _, d := range inf.Intents {
		if d.Assumption == "" {
			continue
		}
		for _, name := range []string{d.Template, "no_data", "needs_review"} {
			if text, ok := tf.Templates[name]; ok && !strings.Contains(text, "{assumption_note}") {
				problems = append(problems, fmt.Sprintf("templates.yaml: ý định %s có assumption nhưng mẫu %s thiếu {assumption_note}", d.Name, name))
			}
		}
	}
	for name, text := range tf.Templates {
		if base, ok := strings.CutSuffix(name, "_model"); ok {
			if _, has := tf.Templates[base]; !has {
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
