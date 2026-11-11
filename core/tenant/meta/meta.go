// Package meta là phần CHUNG của việc nạp một pack (F-029): định danh pack (pack.yaml), đọc YAML chặt và băm nội dung pack. Nó không
// phụ thuộc động cơ nào (data/, intelligence/): pack chỉ-tài-liệu hay chỉ-lệnh cũng cần đúng phần này. Phần biên dịch cho động cơ QUERY
// (lexicon, chỉ số, ý định, mẫu câu) ở package tenant.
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

// Meta là pack.yaml: phần định danh của pack, cộng cờ bật theo pack của ứng dụng (AnswerModel, HybridRetrieval).
type Meta struct {
	ID       string `yaml:"id"`       // mã pack, ví dụ "construction"
	Tenant   string `yaml:"tenant"`   // slug tenant, ví dụ "abc-infra"
	Version  string `yaml:"version"`  // phiên bản do người viết pack đặt
	Language string `yaml:"language"` // ngôn ngữ trả lời, ví dụ "vi"
	Timezone string `yaml:"timezone"` // múi giờ IANA: "hôm nay" là ngày của tenant
	// AnswerModel: S8 sinh câu bằng model (vai ANSWER, D-RAG-08) thay cho trích nguyên văn — chỉ khi ứng dụng cũng đặt EAIS_ANSWER_*. Mặc định tắt.
	// Bật thì mẫu câu của mọi ý định tri thức phải có bản <mẫu>_model (kiểm ở package tenant).
	AnswerModel bool `yaml:"answer_model"`
	// HybridRetrieval: truy hồi lai — từ khoá + vector, xếp lại khi có vai RERANK (D-RAG-09) — thay cho chỉ từ khoá; chỉ khi ứng dụng cũng đặt
	// EAIS_EMBED_*. Mặc định tắt: bật là chữ tài liệu của tenant được gửi ra dịch vụ nhúng.
	HybridRetrieval bool `yaml:"hybrid_retrieval"`
	// KnowledgeK: số đoạn tài liệu tối đa đưa vào ngữ cảnh TRẢ LỜI của một lượt (S6 → S7 → S8); 0 = mặc định của lõi. 1..12. Các bước DÒ
	// (dự phòng S4, tách câu nhiều ý) không đổi theo khoá này. Nhiều đoạn hơn = câu trả lời đủ ý hơn, đổi lại ngữ cảnh dài hơn.
	KnowledgeK int `yaml:"knowledge_k"`
	// WholeTables: ngữ cảnh TRẢ LỜI chứa hàng bảng thì đưa CẢ BẢNG (câu liệt kê / cộng / so cột cần đủ hàng). Mặc định tắt: bảng tra định mức
	// nhiều đối tượng (vd CON-F-028 của construction) thì cả bảng làm model dễ đọc nhầm hàng mà S9 không chặn được — bật theo pack.
	WholeTables bool `yaml:"whole_tables"`
	// TableSlots: (cần whole_tables) thêm tối đa n bảng khớp chỉ tiêu câu hỏi nêu vào ngữ cảnh trả lời, ngoài top-k. 0..8, 0 = tắt.
	TableSlots int `yaml:"table_slots"`
	// AdjacentChunks: đoạn văn trúng thì thêm n đoạn liền trước / sau cùng mục (quy trình, kiến nghị viết thành nhiều dòng). 0..3, 0 = tắt.
	AdjacentChunks int `yaml:"adjacent_chunks"`
	// ReferencePrefixes: tiền tố mã tài liệu THAM KHẢO (không phải của người hỏi, vd đồ án nhóm khác). Đoạn của chúng mang nhãn ở tên nguồn của
	// /v1/evidence (pipeline.Evidence) và trong ngữ cảnh S8 của lượt /v1/ask. S9 chưa chặn theo nhãn (own_markers chưa qua soát). Rỗng = tắt.
	ReferencePrefixes []string `yaml:"reference_prefixes"`
	// RerankThresholds: ngưỡng của đường lai là DỮ LIỆU pack, chọn cho đúng một model xếp lại. nil (không khai) = như cũ: cổng "biết im" lấy
	// EAIS_RAG_MIN_SCORE, không sàn từng đoạn.
	RerankThresholds *RerankThresholds `yaml:"rerank_thresholds"`
	// NumberKinds: S9 của route tri thức kiểm số theo LOẠI (validation.TypedFidelity). Ngoài số có trong bằng chứng, câu trả lời được nhắc lại số
	// người hỏi gõ làm tiền đề của câu hỏi nội dung (cùng giá trị, đơn vị kể cả phần đuôi "m2", "độ C", và cụm hai phía; câu có dấu hiệu có / không ở
	// bất kỳ đâu thì không), số hiệu bảng / hình người hỏi gõ, và số TÍNH RA từ phép tính viết tường minh mà S9 tự tính lại khớp ("2 kg × 2 % = 40 g";
	// "=" đúng bằng, "≈" trong làm tròn; toán hạng có nguồn cùng đơn vị; kết quả không trùng toán hạng); loại số ghi ở vết S9. Mặc định tắt: mọi số
	// phải có trong bằng chứng (như cũ). Câu giao
	// CHƯA gắn nhãn loại cho người đọc ("số bạn đưa") — bật trước khi có nhãn là người đọc không tách được số của tài liệu với số họ tự đưa.
	NumberKinds bool `yaml:"number_kinds"`
	// AnswerMode: chế độ trả lời của route tri thức. "" / ModeEvidenceOnly (mặc định) = chỉ từ bằng chứng, không có thì im — như cũ.
	// ModeEvidenceAndExpert = model trả các ý có kiểu: từ bằng chứng (dẫn nguồn) hoặc kiến thức nghề (có nhãn, không mang số / mã / từ chỉ số); mọi số
	// của câu giao phải có trong bằng chứng; không có bằng chứng đạt thì trả lời bằng kiến thức nghề có nhãn. Câu hỏi mang số thì lượt đó vẫn chỉ bằng
	// chứng. Cần answer_model.
	AnswerMode string `yaml:"answer_mode"`
	// AnswerPrompt: tên tệp lời dặn S8 (YAML, nằm ngay trong thư mục pack nên Hash băm nó vào pack_version): version, effective_from, role.
	// Lời dặn của pack thay phần vai trò / văn phong; lõi giữ luật chung (chỉ bằng chứng hoặc ý có kiểu, chống chèn lệnh, khuôn JSON).
	// "" = lời dặn lõi y như cũ.
	AnswerPrompt string `yaml:"answer_prompt"`
	// Prompt: nội dung tệp AnswerPrompt đã kiểm (Read nạp); nil khi pack không khai.
	Prompt *AnswerPrompt `yaml:"-"`
}

// Chế độ trả lời (answer_mode).
const (
	ModeEvidenceOnly      = "chi_bang_chung"
	ModeEvidenceAndExpert = "bang_chung_va_kien_thuc_nghe"
)

// ExpertMode: pack chọn chế độ bang_chung_va_kien_thuc_nghe. Mặc định (không khai) là chỉ bằng chứng.
func (m Meta) ExpertMode() bool { return m.AnswerMode == ModeEvidenceAndExpert }

// AnswerPrompt là tệp lời dặn S8 của pack: vai trò / lời dặn của tenant, có phiên bản. effective_from chỉ để ghi vết (lõi không tự đổi lời dặn
// theo ngày).
type AnswerPrompt struct {
	Version       string `yaml:"version"`
	EffectiveFrom string `yaml:"effective_from"` // YYYY-MM-DD
	Role          string `yaml:"role"`
}

// RerankThresholds là ngưỡng đã hiệu chỉnh cho model xếp lại Model (cần hybrid_retrieval). Ứng dụng khởi động với model xếp lại khác Model
// (hay không có model xếp lại) thì lỗi cấu hình: ngưỡng của model này không có nghĩa với điểm của model khác.
type RerankThresholds struct {
	Model    string  `yaml:"model"`     // tên model xếp lại đã dùng để chọn ngưỡng — đúng bằng EAIS_RERANK_MODEL
	MinScore float64 `yaml:"min_score"` // cổng "biết im": điểm xếp lại của đoạn đầu; > 0
	// ChunkFloor: sàn cho TỪNG đoạn vào ngữ cảnh trả lời (k động); 0 / không khai = tắt (mặc định). 0..min_score: sàn cao hơn min_score là
	// cổng "biết im" thứ hai lên chính đoạn đầu.
	ChunkFloor float64 `yaml:"chunk_floor"`
	// MinRatio (cần chunk_floor): dừng nhận đoạn khi điểm < min_ratio × điểm đoạn đầu (tụt mạnh). 0..1, 0 = không xét.
	MinRatio float64 `yaml:"min_ratio"`
}

// Read đọc pack.yaml của thư mục dir. Lỗi đọc trả err; nội dung sai (thiếu trường, múi giờ hỏng) trả trong problems để người gọi gom
// cùng lỗi của các phần khác.
func Read(dir string) (m Meta, loc *time.Location, problems []string, err error) {
	if err := DecodeStrict(filepath.Join(dir, "pack.yaml"), &m); err != nil {
		return m, nil, nil, err
	}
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
	if t := m.RerankThresholds; t != nil {
		// !(x ≥ …): NaN (YAML .nan) cũng lỗi; .inf: IsInf ở min_score, vượt cận trên ở hai khoá kia
		switch {
		case !m.HybridRetrieval:
			problems = append(problems, "pack.yaml: rerank_thresholds cần hybrid_retrieval: true")
		case strings.TrimSpace(t.Model) == "":
			problems = append(problems, "pack.yaml: rerank_thresholds.model trống (tên model xếp lại đã dùng để chọn ngưỡng)")
		case !(t.MinScore > 0) || math.IsInf(t.MinScore, 0):
			problems = append(problems, fmt.Sprintf("pack.yaml: rerank_thresholds.min_score %v phải là số > 0", t.MinScore))
		case !(t.ChunkFloor >= 0 && t.ChunkFloor <= t.MinScore):
			problems = append(problems, fmt.Sprintf("pack.yaml: rerank_thresholds.chunk_floor %v ngoài 0..min_score %v", t.ChunkFloor, t.MinScore))
		case !(t.MinRatio >= 0 && t.MinRatio <= 1):
			problems = append(problems, fmt.Sprintf("pack.yaml: rerank_thresholds.min_ratio %v ngoài 0..1", t.MinRatio))
		case t.MinRatio > 0 && t.ChunkFloor == 0:
			problems = append(problems, "pack.yaml: rerank_thresholds.min_ratio cần chunk_floor > 0 (sàn từng đoạn)")
		}
	}
	switch m.AnswerMode {
	case "", ModeEvidenceOnly:
	case ModeEvidenceAndExpert:
		if !m.AnswerModel {
			problems = append(problems, "pack.yaml: answer_mode "+ModeEvidenceAndExpert+" cần answer_model: true (ý kiến thức nghề do model sinh câu viết)")
		}
		if m.NumberKinds { // number_kinds (bước 3, cờ tắt) nhận số không có trong bằng chứng; chế độ này chỉ nhận số của bằng chứng — không chạy chồng
			problems = append(problems, "pack.yaml: answer_mode "+ModeEvidenceAndExpert+" không dùng cùng number_kinds (chế độ này chỉ nhận số có trong bằng chứng)")
		}
	default:
		problems = append(problems, fmt.Sprintf("pack.yaml: answer_mode %q không thuộc %s | %s", m.AnswerMode, ModeEvidenceOnly, ModeEvidenceAndExpert))
	}
	if m.AnswerPrompt != "" {
		if !m.AnswerModel { // lời dặn chỉ đi tới model sinh câu: pack không bật thì tệp không bao giờ được dùng mà không ai biết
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

// readPrompt nạp tệp lời dặn S8 (answer_prompt): tên một tệp .yaml nằm NGAY trong thư mục pack — Hash chỉ băm *.yaml ở đó, tệp nơi khác thì đổi lời dặn
// mà pack_version không đổi — đủ version, effective_from (YYYY-MM-DD) và role.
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

// DecodeStrict đọc một tệp YAML và từ chối khoá lạ: gõ nhầm "default_unti" phải đỏ lúc
// khởi động, không được âm thầm thành giá trị rỗng.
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

// Hash băm mọi tệp .yaml trong thư mục theo thứ tự tên, kèm tên tệp.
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
