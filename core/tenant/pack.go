// Package tenant là Tenant Runtime: nạp pack của một tenant, kiểm TOÀN BỘ lúc khởi động
// (cấu hình hỏng thì không chạy), và đóng dấu phiên bản pack vào mọi lượt.
//
// Pack là nơi duy nhất chứa khác biệt giữa tenant (docs/01-architecture.md §8). Mỗi
// phần của pack do package sở hữu hành vi của nó định nghĩa kiểu và cách kiểm — package
// này chỉ ghép chúng lại.
package tenant

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/intent"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/router"
)

// metricsFile là metrics.yaml.
type metricsFile struct {
	Metrics []sourceoftruth.MetricDef  `yaml:"metrics"`
	Derived []sourceoftruth.DerivedDef `yaml:"derived"`
}

// intentsFile là intents.yaml: cấu hình router + danh sách ý định.
type intentsFile struct {
	UnmatchedRoute    string `yaml:"unmatched_route"`
	UnmatchedTemplate string `yaml:"unmatched_template"`
	// KnowledgeFallback: ý định tri thức (route RAG) mà dự phòng S4 chuyển câu sang khi luật không nhận ra ý định mà chỉ mục có đoạn
	// người hỏi được đọc (pipeline.KnowledgeProbe, D-RAG-03). Rỗng = tắt (mặc định).
	KnowledgeFallback string `yaml:"knowledge_fallback"`
	// KnowledgeFallbackMinCover: độ phủ tối thiểu của dự phòng S4 (pipeline.KnowledgeProbe.MinCover). Khai được giá trị, kể cả 0
	// (tắt luật phủ chữ khi đã có xếp lại); không khai = mặc định pipeline.ProbeMinCover. Con trỏ để phân biệt "khai 0" với "không khai".
	KnowledgeFallbackMinCover *float64 `yaml:"knowledge_fallback_min_cover"`
	// NarrowParent: kiểu thực thể cha để router gỡ bí danh mơ hồ theo ngữ cảnh ("máy 07 của dự án A"), kèm tên gọi trong vết (F-005).
	NarrowParent router.ParentType `yaml:"narrow_parent"`
	// ConfirmMarkers: cụm biến câu hỏi số liệu thành câu XÁC NHẬN một con số người dùng đưa ra
	// ("4k đúng không?"). Có khai thì phải có mẫu confirmTemplates.
	ConfirmMarkers []string `yaml:"confirm_markers"`
	// ClaimNeutralWords: từ KHÔNG mang nghĩa claim (lịch sự, trợ từ, trợ động từ) mà câu xác nhận được phép chứa mà vẫn phán quyết
	// (ADR-0009). Đây là danh sách CHO PHÉP: thiếu một từ chỉ làm câu mất phán quyết (an toàn), không bao giờ làm phán quyết sai.
	ClaimNeutralWords []string `yaml:"claim_neutral_words"`
	// IgnorePhrases, DefaultTerms: chính sách phân loại (xem intent.Options).
	IgnorePhrases []string `yaml:"ignore_phrases"`
	DefaultTerms  []string `yaml:"default_terms"`
	// QuantityMarkers: cụm cho biết câu hỏi đòi một LƯỢNG ("bao nhiêu"). Câu hỏi lượng nghiệp vụ
	// mà chỉ có tài liệu trả lời thì báo thiếu bằng chứng — tài liệu không phải nguồn của số liệu.
	QuantityMarkers []string `yaml:"quantity_markers"`
	// ComparisonMarkers: cụm so sánh hai nghĩa số liệu (xem intent.Options). Có khai thì phải có
	// mẫu compare_total.
	ComparisonMarkers []string `yaml:"comparison_markers"`
	// DismissMarkers: cụm cho biết mệnh đề bị bỏ qua (xem intent.Options.DismissMarkers).
	DismissMarkers []string `yaml:"dismiss_markers"`
	// PurposeMarkers: từ nối mở đoạn mục đích (xem intent.Options.PurposeMarkers). NegationMarkers: từ phủ định (xem intent.Options.NegationMarkers).
	PurposeMarkers  []string `yaml:"purpose_markers"`
	NegationMarkers []string `yaml:"negation_markers"`
	// ConditionMarkers: từ nối mở mệnh đề điều kiện (xem intent.Options.ConditionMarkers).
	ConditionMarkers []string `yaml:"condition_markers"`
	// ConditionCloseMarkers: từ đóng vế điều kiện (xem intent.Options.ConditionCloseMarkers).
	ConditionCloseMarkers []string `yaml:"condition_close_markers"`
	// SourceVerbs: động từ của nguồn (xem intent.Options.SourceVerbs).
	SourceVerbs []string     `yaml:"source_verbs"`
	Intents     []intent.Def `yaml:"intents"`
	// UnsupportedMeanings: các nghĩa hệ chưa hỗ trợ (tiền, dự báo, báo giá, cảnh báo, lệnh ghi, đánh giá): câu mang nghĩa đó được hỏi lại, nói rõ nghĩa nào
	// chưa hỗ trợ, thay vì trả theo chỉ số còn lại. Có khai thì phải có mẫu unsupported_meaning và mẫu riêng của từng nghĩa.
	UnsupportedMeanings []intent.Unsupported `yaml:"unsupported_meanings"`
	// ExclusiveSubjects: nhóm đối tượng loại trừ nhau cho kiểm đối tượng của câu trả lời tri thức ở S9 (validation.Subjects). Mỗi nhóm có ≥ 2
	// đối tượng, mỗi đối tượng là danh sách cụm gọi nó, ví dụ [[nghỉ phép năm], [nghỉ ốm]]. Vắng = không kiểm.
	ExclusiveSubjects [][][]string `yaml:"exclusive_subjects"`
}

// confirmTemplates là các mẫu câu cần có khi pack khai confirm_markers.
var confirmTemplates = []string{"confirm_yes", "confirm_no", "others_note", "approx_mark", "confirm_withheld"}

// knowledgeTemplates là các mẫu câu cần có khi pack có ý định route RAG (tài liệu không trả lời
// được: câu hỏi thuần tài liệu, và phần quy trình của câu HYBRID).
var knowledgeTemplates = []string{"no_knowledge", "hybrid_no_knowledge", "knowledge_version_conflict", "knowledge_no_effective",
	"hybrid_knowledge_version_conflict", "hybrid_knowledge_no_effective", "hybrid_knowledge_error"}

// expertTemplates là mẫu câu của chế độ bang_chung_va_kien_thuc_nghe (answer_mode): câu rào và nhãn là khuôn câu giao của pack, không cố định trong
// lõi. knowledge_expert bọc phần kiến thức nghề khi câu có ý từ tài liệu, knowledge_expert_only là cả câu khi không ý nào từ tài liệu; cả hai cần
// {procedure} và chữ ngoài {procedure} (nhãn — lõi không tự thêm nhãn nào).
var expertTemplates = []string{"knowledge_expert", "knowledge_expert_only"}

type templatesFile struct {
	Templates map[string]string `yaml:"templates"`
}

// requiredTemplates là các mẫu câu luồng hỏi luôn có thể cần — thiếu một cái là một
// nhánh của luồng không có lời để nói.
var requiredTemplates = []string{"clarify_intent", "clarify_missing", "forbidden", "fallback_unverified"}

// metricTemplates là các mẫu câu của luồng SỐ LIỆU: chỉ bắt buộc khi pack khai ít nhất một chỉ số — pack chỉ-tài-liệu không có nhánh
// nào nói chúng.
var metricTemplates = []string{"no_data", "needs_review", "approx_note", "conflict_note"}

// AllowedPlaceholders là các biến mẫu câu được phép dùng.
var AllowedPlaceholders = map[string]bool{
	"metric_label": true, "entity_name": true, "entity_key": true, "period": true,
	"value": true, "unit": true, "approx_note": true, "conflict_note": true, "assumption_note": true,
	"missing": true, "candidates": true, "options": true, "reason": true, "unsupported_note": true,
	"claimed": true, "others": true, "others_note": true,
	"conflicts": true, "conflict_more": true, "count": true,
	"title": true, "procedure": true,
	"left_label": true, "right_label": true, "left_value": true, "right_value": true,
}

// Meta là phần định danh của pack (pack.yaml) — ở core/tenant/meta, phần không phụ thuộc động cơ nào (F-029).
type Meta = meta.Meta

// Runtime là pack đã kiểm và biên dịch của một tenant. Dùng chung cho mọi lượt, chỉ đọc.
type Runtime struct {
	Meta Meta
	// PackVersion là băm nội dung mọi tệp YAML của pack — thứ thật sự quyết định hành vi.
	// Trường Version do người đặt có thể quên tăng; băm thì không.
	PackVersion string
	Location    *time.Location
	Normalizer  *normalization.Engine
	Metrics     *sourceoftruth.Catalog
	Intents     *intent.Set
	Router      router.Settings
	Policy      policy.Policy
	Templates   map[string]string
	// ConfirmMarkers: cụm biến câu hỏi số liệu thành câu xác nhận ("đúng không?").
	ConfirmMarkers []string
	// ClaimNeutral: từ trung tính mà câu xác nhận được chứa mà vẫn phán quyết (ADR-0009).
	ClaimNeutral []string
	// QuantityMarkers: cụm cho biết câu hỏi đòi một lượng ("bao nhiêu").
	QuantityMarkers []string
	// KnowledgeFallback: ý định tri thức của dự phòng S4 (knowledge_fallback ở intents.yaml); rỗng = tắt.
	KnowledgeFallback string
	// KnowledgeMinCover: độ phủ tối thiểu của dự phòng S4 (knowledge_fallback_min_cover ở intents.yaml); nil = pack không khai, dùng mặc định.
	KnowledgeMinCover *float64
	// ExclusiveSubjects: nhóm đối tượng loại trừ nhau (exclusive_subjects ở intents.yaml); rỗng = S9 không kiểm đối tượng.
	ExclusiveSubjects [][][]string
}

// Now trả thời điểm hiện tại theo múi giờ của tenant.
func (r *Runtime) Now() time.Time { return time.Now().In(r.Location) }

// Load nạp và kiểm pack trong thư mục dir. Trả lỗi gom đủ thông tin để sửa pack.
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

// loadQuerySections nạp các phần phục vụ luồng hỏi: chỉ số, ý định, mẫu câu, chính sách.
func loadQuerySections(dir string, rt *Runtime) []string {
	var problems []string
	unitKnown := func(u string) bool { _, ok := rt.Normalizer.Unit(u); return ok }
	termKnown := func(t string) bool { _, ok := rt.Normalizer.Term(t); return ok }

	var mf metricsFile
	if err := meta.DecodeStrict(filepath.Join(dir, "metrics.yaml"), &mf); err != nil {
		problems = append(problems, err.Error())
	} else if cat, err := sourceoftruth.Compile(mf.Metrics, mf.Derived, unitKnown); err != nil {
		problems = append(problems, "metrics.yaml: "+err.Error())
	} else {
		rt.Metrics = cat
	}
	metricKnown := func(m string) bool {
		if rt.Metrics == nil {
			return false
		}
		_, ok1 := rt.Metrics.Metric(m)
		_, ok2 := rt.Metrics.Derived(m)
		return ok1 || ok2
	}

	var inf intentsFile
	if err := meta.DecodeStrict(filepath.Join(dir, "intents.yaml"), &inf); err != nil {
		problems = append(problems, err.Error())
	} else {
		if set, err := intent.Compile(inf.Intents, termKnown, metricKnown); err != nil {
			problems = append(problems, "intents.yaml: "+err.Error())
		} else {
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
			set.SetOptions(intent.Options{
				Unsupported: inf.UnsupportedMeanings,
				// dấu xác nhận cũng là cụm bỏ qua: "đúng ko" gõ không dấu không phải "dùng"
				IgnorePhrases:     append(append([]string(nil), inf.IgnorePhrases...), inf.ConfirmMarkers...),
				DefaultTerms:      inf.DefaultTerms,
				FocusMarkers:      inf.ConfirmMarkers,
				QuantityMarkers:   inf.QuantityMarkers,
				ComparisonMarkers: inf.ComparisonMarkers,
				DismissMarkers:    inf.DismissMarkers,
				PurposeMarkers:    inf.PurposeMarkers,
				NegationMarkers:   inf.NegationMarkers,
				ConditionMarkers:  inf.ConditionMarkers,
				SourceVerbs:       inf.SourceVerbs,
				// từ đóng vế điều kiện ("thì", S4CS-02)
				ConditionCloseMarkers: inf.ConditionCloseMarkers,
				// tên nguồn cấp số liệu (nhãn + bí danh ở metrics.yaml) của một chỉ số; metric rỗng = mọi chỉ số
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
				// lượng đổi được sang đơn vị của chỉ số (đọc danh mục chỉ số lúc phân loại; danh mục nạp sau ý định)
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
				// số nằm trong miền một lần đo của chỉ số (số trần coi như đã ở đơn vị của chỉ số): tiền nói tắt "4 củ", "4,1 triệu" không còn bị hiểu là lít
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
					if money { // "bao nhiêu củ": hậu tố nhân cỡ triệu trở lên là cách nói số tiền
						out = append(out, rt.Normalizer.MultiplierAliases("1000000")...)
					}
					return out
				},
				Measurable: func(t string) bool {
					d, ok := rt.Normalizer.Term(t)
					return ok && d.DefaultUnit != ""
				},
				Labels: rt.Normalizer.LabelContext, // danh từ nhãn / đếm của lexicon pack (F-030)
				// tên gọi kiểu cha cho lời giải thích khe thiếu (F-005)
				NarrowParentLabel: inf.NarrowParent.Label,
			})
			rt.Intents = set
		}
		if r := contracts.RouteKind(inf.UnmatchedRoute); !r.Valid() {
			problems = append(problems, fmt.Sprintf("intents.yaml: unmatched_route %q không thuộc 12 route", inf.UnmatchedRoute))
		} else if !intent.Installed(r) {
			problems = append(problems, fmt.Sprintf("intents.yaml: unmatched_route %s chưa cài trong luồng hỏi (F-007)", r))
		}
		if p := inf.NarrowParent; (p.Type == "") != (p.Label == "") || p.Type == contracts.NarrowByScope {
			problems = append(problems, fmt.Sprintf("intents.yaml: narrow_parent cần cả type và label, type khác %q (gặp %+v)", contracts.NarrowByScope, p))
		}
		rt.Router = router.Settings{UnmatchedRoute: inf.UnmatchedRoute, UnmatchedTemplate: inf.UnmatchedTemplate, NarrowParent: inf.NarrowParent}
		rt.ConfirmMarkers = inf.ConfirmMarkers
		rt.ClaimNeutral = inf.ClaimNeutralWords
		rt.QuantityMarkers = inf.QuantityMarkers
		rt.KnowledgeFallback = inf.KnowledgeFallback
		rt.KnowledgeMinCover = inf.KnowledgeFallbackMinCover
		if c := inf.KnowledgeFallbackMinCover; c != nil && !(*c >= 0 && *c <= 1) { // tỉ lệ: khai nhầm 50 (thay 0.5) là chặn mọi câu, âm thầm
			problems = append(problems, fmt.Sprintf("intents.yaml: knowledge_fallback_min_cover %v phải trong [0, 1]", *c))
		} else if c != nil && inf.KnowledgeFallback == "" {
			problems = append(problems, "intents.yaml: knowledge_fallback_min_cover chỉ có nghĩa khi bật knowledge_fallback")
		}
		problems = append(problems, checkExclusiveSubjects(inf.ExclusiveSubjects)...)
		rt.ExclusiveSubjects = inf.ExclusiveSubjects
	}

	if err := meta.DecodeStrict(filepath.Join(dir, "policy.yaml"), &rt.Policy); err != nil {
		problems = append(problems, err.Error())
	} else if err := rt.Policy.Validate(); err != nil {
		problems = append(problems, "policy.yaml: "+err.Error())
	}

	var tf templatesFile
	if err := meta.DecodeStrict(filepath.Join(dir, "templates.yaml"), &tf); err != nil {
		problems = append(problems, err.Error())
		return problems
	}
	rt.Templates = tf.Templates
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
		// pack bật model sinh câu (answer_model, D-RAG-08): câu tri thức model viết ra bằng <mẫu>_model — thiếu thì mẫu gốc (có thể ghi "trích
		// nguyên văn") gắn lên chữ model viết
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
			case ok && strings.IndexFunc(strings.ReplaceAll(text, "{procedure}", ""), unicode.IsLetter) < 0: // nhãn là chữ của mẫu, ngoài {procedure}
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
	// Ý định khai câu giả định thì mọi mẫu câu trả lời số liệu của nó phải có chỗ cho câu đó: đổi mẫu mà quên {assumption_note} sẽ nuốt
	// nhãn giả định im lặng (D-OP-15 điều kiện (i)).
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
		// <mẫu>_model: mẫu cho câu model viết lại (luồng tri thức) — phải có mẫu gốc và phải chứa {procedure}, không thì câu giao mất phần trả lời
		if base, ok := strings.CutSuffix(name, "_model"); ok {
			if _, has := tf.Templates[base]; !has {
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s không có mẫu gốc %s", name, base))
			}
			if !strings.Contains(text, "{procedure}") {
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s thiếu {procedure}", name))
			}
		}
		for _, p := range placeholderNames(text) {
			if !AllowedPlaceholders[p] {
				problems = append(problems, fmt.Sprintf("templates.yaml: mẫu %s dùng biến lạ {%s}", name, p))
			}
		}
	}
	return problems
}

// checkExclusiveSubjects kiểm exclusive_subjects: nhóm ít hơn 2 đối tượng, đối tượng không có cụm, cụm rỗng đều là pack hỏng. Hai đối tượng cùng nhóm
// cũng không được có cụm trùng nhau, chỉ khác dấu (câu gõ không dấu khớp cả hai), hay cụm này chứa cụm kia ("ca ngày lễ" chứa "ca ngày"): đoạn nào nêu
// cụm dài cũng "nêu" luôn đối tượng kia — kiểm thành không bao giờ chặn.
func checkExclusiveSubjects(groups [][][]string) []string {
	var problems []string
	for gi, g := range groups {
		if len(g) < 2 {
			problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d cần ít nhất 2 đối tượng", gi+1))
		}
		for si, s := range g {
			if len(s) == 0 {
				problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d đối tượng %d không có cụm nào", gi+1, si+1))
			}
			for _, p := range s {
				if strings.TrimSpace(p) == "" {
					problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d đối tượng %d có cụm rỗng", gi+1, si+1))
					continue
				}
				for _, q := range slices.Concat(g[si+1:]...) {
					sameFold := normalization.Fold(normalization.NFC(p)) == normalization.Fold(normalization.NFC(q))
					if strings.TrimSpace(q) != "" && (sameFold || normalization.ContainsPhrase(p, q) || normalization.ContainsPhrase(q, p)) {
						problems = append(problems, fmt.Sprintf("intents.yaml: exclusive_subjects nhóm %d: cụm %q và %q của hai đối tượng trùng, chỉ khác dấu hay chứa nhau", gi+1, p, q))
					}
				}
			}
		}
	}
	return problems
}

// placeholderNames trả tên các biến {x} trong một mẫu câu.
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
