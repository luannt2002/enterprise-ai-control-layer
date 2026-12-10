package ingestion

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"go.yaml.in/yaml/v3"
)

const (
	ReasonMissingValue    = "missing_value"
	ReasonUnknownEntity   = "unknown_entity"
	ReasonAmbiguousEntity = "ambiguous_entity"
	ReasonOutOfRange      = "out_of_range"
	ReasonUnitDimension   = "unit_dimension"
	ReasonUnparseable     = "unparseable"
	ReasonDuplicate       = "duplicate"

	ReasonPossibleDuplicate = "possible_duplicate"

	ReasonPlanMessage = "plan_message"

	ReasonCorrectionMessage = "correction_message"
)

type FileSpec struct {
	Path   string `yaml:"path"`
	Format string `yaml:"format"`
	Sheet  string `yaml:"sheet"`

	Optional bool `yaml:"optional"`

	MaxBytes int64 `yaml:"max_bytes,omitempty"`

	LinePattern string `yaml:"line_pattern,omitempty"`

	HeaderLines int `yaml:"header_lines,omitempty"`
}

type SourceSpec struct {
	Type   string     `yaml:"type"`
	Metric string     `yaml:"metric"`
	Files  []FileSpec `yaml:"files"`

	Fields      map[string]string `yaml:"fields"`
	DefaultUnit string            `yaml:"default_unit"`

	EntityNamespace string `yaml:"entity_namespace"`
	FreeText        bool   `yaml:"free_text"`

	CarryEntity bool `yaml:"carry_entity"`
}

type EntityList struct {
	List        string `yaml:"list"`
	Type        string `yaml:"type"`
	ParentField string `yaml:"parent_field"`
}

type FreeTextEntity struct {
	Type  string `yaml:"type"`
	Label string `yaml:"label"`
}

type SourceMap struct {
	EntitiesFile string `yaml:"entities_file"`

	EntityLists    []EntityList   `yaml:"entity_lists"`
	FreeTextEntity FreeTextEntity `yaml:"free_text_entity"`
	Sources        []SourceSpec   `yaml:"sources"`

	ResendWindowMinutes int `yaml:"resend_window_minutes,omitempty"`

	PlanMarkers []string `yaml:"plan_markers,omitempty"`

	CorrectionMarkers []string `yaml:"correction_markers,omitempty"`
}

func (sm SourceMap) EffectiveResendWindow() time.Duration {
	if sm.ResendWindowMinutes > 0 {
		return time.Duration(sm.ResendWindowMinutes) * time.Minute
	}
	return resendWindow
}

func LoadSources(path string, rt *tenant.Runtime) (SourceMap, error) {
	var sm SourceMap
	b, err := os.ReadFile(path)
	if err != nil {
		return sm, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&sm); err != nil {
		return sm, fmt.Errorf("%s: %w", path, err)
	}
	var errs []string
	fail := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if sm.EntitiesFile == "" {
		fail("thiếu entities_file")
	}
	if len(sm.EntityLists) == 0 {
		fail("thiếu entity_lists (lược đồ danh mục của %s)", sm.EntitiesFile)
	}
	types, lists := map[string]bool{}, map[string]bool{}
	for _, l := range sm.EntityLists {
		if l.List == "" || l.Type == "" {
			fail("entity_lists: mỗi mảng cần list và type (gặp list %q, type %q)", l.List, l.Type)
		}
		if lists[l.List] {
			fail("entity_lists: mảng %s khai hai lần", l.List)
		}
		lists[l.List], types[l.Type] = true, true
	}
	freeText := false
	for _, s := range sm.Sources {
		def, ok := rt.Metrics.Metric(s.Metric)
		if !ok {
			fail("nguồn %s: chỉ số %q chưa khai báo", s.Type, s.Metric)
			continue
		}
		ranked := false
		for _, r := range def.Sources {
			ranked = ranked || r.Type == s.Type
		}
		if !ranked {
			fail("nguồn %s chưa có thẩm quyền trong chỉ số %s", s.Type, s.Metric)
		}
		if s.DefaultUnit != "" {
			if _, ok := rt.Normalizer.Unit(s.DefaultUnit); !ok {
				fail("nguồn %s: default_unit %q chưa khai báo trong lexicon", s.Type, s.DefaultUnit)
			}
		}
		if len(s.Files) == 0 {
			fail("nguồn %s không có tệp nào", s.Type)
		}
		pdfOnly := true
		for _, f := range s.Files {
			if !DefaultReaderRegistry.Has(f.Format) {
				fail("nguồn %s: định dạng %q không hỗ trợ", s.Type, f.Format)
			}
			if f.Format == "xlsx" && f.Sheet == "" {
				fail("nguồn %s: tệp xlsx %s thiếu sheet", s.Type, f.Path)
			}
			if f.LinePattern != "" {
				re, err := regexp.Compile(f.LinePattern)
				if err != nil {
					fail("nguồn %s: line_pattern không hợp lệ (%v)", s.Type, err)
				} else if re.NumSubexp() < 2 {
					fail("nguồn %s: line_pattern phải có ít nhất 2 nhóm bắt (record_id, text)", s.Type)
				}
			}
			pdfOnly = pdfOnly && f.Format == "pdf_lines"
		}
		freeText = freeText || pdfOnly || s.FreeText
		need := []string{"record_id", "entity", "date", "quantity"}
		switch {
		case pdfOnly:
			need = nil
		case s.FreeText:
			need = []string{"record_id", "text"}
		}
		for _, k := range need {
			if s.Fields[k] == "" {
				fail("nguồn %s thiếu ánh xạ trường %s", s.Type, k)
			}
		}
		if !s.FreeText && !pdfOnly && s.EntityNamespace == "" {
			fail("nguồn có cấu trúc %s phải khai entity_namespace", s.Type)
		}
	}
	if fe := sm.FreeTextEntity; freeText && (fe.Type == "" || fe.Label == "") {
		fail("có nguồn chữ tự do nhưng free_text_entity thiếu type hoặc label")
	} else if freeText && !types[fe.Type] {
		fail("free_text_entity: loại %q chưa khai trong entity_lists", fe.Type)
	}
	if len(errs) > 0 {
		return sm, fmt.Errorf("%s không hợp lệ:\n  - %s", path, strings.Join(errs, "\n  - "))
	}
	return sm, nil
}
