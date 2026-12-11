package meta

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type Meta struct {
	ID                       string            `yaml:"id"`
	Tenant                   string            `yaml:"tenant"`
	Version                  string            `yaml:"version"`
	Language                 string            `yaml:"language"`
	Timezone                 string            `yaml:"timezone"`
	AnswerModel              bool              `yaml:"answer_model"`
	HybridRetrieval          bool              `yaml:"hybrid_retrieval"`
	KnowledgeK               int               `yaml:"knowledge_k"`
	WholeTables              bool              `yaml:"whole_tables"`
	TableSlots               int               `yaml:"table_slots"`
	AdjacentChunks           int               `yaml:"adjacent_chunks"`
	ReferencePrefixes        []string          `yaml:"reference_prefixes"`
	RerankThresholds         *RerankThresholds `yaml:"rerank_thresholds"`
	LexicalScoring           string            `yaml:"lexical_scoring"`
	BoostRules               []BoostRuleConfig `yaml:"boost_rules"`
	MaxContextTokens         int               `yaml:"max_context_tokens"`
	RetrievalCacheTTLSeconds int               `yaml:"retrieval_cache_ttl_seconds"`
	DLPProfile               string            `yaml:"dlp_profile"`
	CustomDLPPatterns        []DLPRuleConfig   `yaml:"custom_dlp_patterns"`
	NumberKinds              bool              `yaml:"number_kinds"`
	AnswerMode               string            `yaml:"answer_mode"`
	AnswerPrompt             string            `yaml:"answer_prompt"`
	Glossary                 map[string]string `yaml:"glossary"`
	Prompt                   *AnswerPrompt     `yaml:"-"`
}

const (
	ModeEvidenceOnly      = "chi_bang_chung"
	ModeEvidenceAndExpert = "bang_chung_va_kien_thuc_nghe"
)

func (m Meta) ExpertMode() bool { return m.AnswerMode == ModeEvidenceAndExpert }

type AnswerPrompt struct {
	Version       string `yaml:"version"`
	EffectiveFrom string `yaml:"effective_from"`
	Role          string `yaml:"role"`
}

type RerankThresholds struct {
	Model        string  `yaml:"model"`
	MinScore     float64 `yaml:"min_score"`
	ChunkFloor   float64 `yaml:"chunk_floor"`
	MinRatio     float64 `yaml:"min_ratio"`
	Calibration  string  `yaml:"calibration"`
	MinRawPeak   float64 `yaml:"min_raw_peak"`
	SigmoidScale float64 `yaml:"sigmoid_scale"`
	SigmoidBias  float64 `yaml:"sigmoid_bias"`
}

func Read(dir string) (m Meta, loc *time.Location, problems []string, err error) {
	if err := DecodeStrict(filepath.Join(dir, "pack.yaml"), &m); err != nil {
		return m, nil, nil, err
	}
	problems = append(problems, validateMetaFields(m)...)
	problems = append(problems, validateRerankThresholds(m)...)
	problems = append(problems, validateRAGConfig(m)...)
	problems = append(problems, validateAnswerMode(m)...)
	if m.AnswerPrompt != "" {
		if !m.AnswerModel {
			problems = append(problems, "pack.yaml: answer_prompt cần answer_model: true")
		}
		var pp []string
		m.Prompt, pp = readPrompt(dir, m.AnswerPrompt)
		problems = append(problems, pp...)
	}
	loc, lerr := time.LoadLocation(m.Timezone)
	if m.Timezone == "" || lerr != nil {
		problems = append(problems, fmt.Sprintf("pack.yaml: timezone %q không hợp lệ", m.Timezone))
	}
	return m, loc, problems, nil
}

func validateMetaFields(m Meta) []string {
	var problems []string
	if m.ID == "" || m.Tenant == "" || m.Version == "" {
		problems = append(problems, "pack.yaml thiếu id/tenant/version")
	}
	if m.Language == "" {
		problems = append(problems, "pack.yaml thiếu language")
	}
	if m.KnowledgeK < 0 || m.KnowledgeK > 12 {
		problems = append(problems, fmt.Sprintf("pack.yaml: knowledge_k %d ngoài 1..12 (0 = mặc định)", m.KnowledgeK))
	}
	if m.TableSlots < 0 || m.TableSlots > 8 {
		problems = append(problems, fmt.Sprintf("pack.yaml: table_slots %d ngoài 0..8", m.TableSlots))
	}
	if m.TableSlots > 0 && !m.WholeTables {
		problems = append(problems, "pack.yaml: table_slots cần whole_tables: true (bảng thêm vào là cả bảng)")
	}
	if m.AdjacentChunks < 0 || m.AdjacentChunks > 3 {
		problems = append(problems, fmt.Sprintf("pack.yaml: adjacent_chunks %d ngoài 0..3", m.AdjacentChunks))
	}
	return problems
}

func validateRerankThresholds(m Meta) []string {
	t := m.RerankThresholds
	if t == nil {
		return nil
	}
	switch {
	case !m.HybridRetrieval:
		return []string{"pack.yaml: rerank_thresholds cần hybrid_retrieval: true"}
	case strings.TrimSpace(t.Model) == "":
		return []string{"pack.yaml: rerank_thresholds.model trống (tên model xếp lại đã dùng để chọn ngưỡng)"}
	case !(t.MinScore > 0) || math.IsInf(t.MinScore, 0):
		return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.min_score %v phải là số > 0", t.MinScore)}
	case !(t.ChunkFloor >= 0 && t.ChunkFloor <= t.MinScore):
		return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.chunk_floor %v ngoài 0..min_score %v", t.ChunkFloor, t.MinScore)}
	case !(t.MinRatio >= 0 && t.MinRatio <= 1):
		return []string{fmt.Sprintf("pack.yaml: rerank_thresholds.min_ratio %v ngoài 0..1", t.MinRatio)}
	case t.MinRatio > 0 && t.ChunkFloor == 0:
		return []string{"pack.yaml: rerank_thresholds.min_ratio cần chunk_floor > 0 (sàn từng đoạn)"}
	default:
		return validateCalibration(t)
	}
}

func validateAnswerMode(m Meta) []string {
	switch m.AnswerMode {
	case "", ModeEvidenceOnly:
		return nil
	case ModeEvidenceAndExpert:
		var problems []string
		if !m.AnswerModel {
			problems = append(problems, "pack.yaml: answer_mode "+ModeEvidenceAndExpert+" cần answer_model: true (ý kiến thức nghề do model sinh câu viết)")
		}
		if m.NumberKinds {
			problems = append(problems, "pack.yaml: answer_mode "+ModeEvidenceAndExpert+" không dùng cùng number_kinds (chế độ này chỉ nhận số có trong bằng chứng)")
		}
		return problems
	default:
		return []string{fmt.Sprintf("pack.yaml: answer_mode %q không thuộc %s | %s", m.AnswerMode, ModeEvidenceOnly, ModeEvidenceAndExpert)}
	}
}

func readPrompt(dir, name string) (*AnswerPrompt, []string) {
	if filepath.Base(name) != name || !strings.HasSuffix(name, ".yaml") || name == "pack.yaml" {
		return nil, []string{fmt.Sprintf("pack.yaml: answer_prompt %q phải là tên một tệp .yaml nằm ngay trong thư mục pack (để băm vào pack_version)", name)}
	}
	var p AnswerPrompt
	if err := DecodeStrict(filepath.Join(dir, name), &p); err != nil {
		return nil, []string{"answer_prompt: " + err.Error()}
	}
	var problems []string
	if strings.TrimSpace(p.Version) == "" || strings.TrimSpace(p.Role) == "" {
		problems = append(problems, name+": lời dặn S8 cần version và role")
	}
	if _, err := time.Parse(time.DateOnly, p.EffectiveFrom); err != nil {
		problems = append(problems, fmt.Sprintf("%s: effective_from %q phải là ngày YYYY-MM-DD", name, p.EffectiveFrom))
	}
	return &p, problems
}

func DecodeStrict(path string, out any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s: tệp rỗng", path)
		}
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func Hash(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return "", err
		}
		h.Write([]byte(n))
		h.Write([]byte{0})
		h.Write(b)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}
