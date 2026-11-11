// Package models là CỬA DUY NHẤT tới model (CLAUDE.md §30): pipeline không gọi thẳng provider nào.
// Đầu ra của model là ĐỀ XUẤT — luôn qua cổng kiểm S9 trước khi giao.
package models

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// Request là đầu vào một lượt sinh: câu hỏi + bằng chứng ĐÃ được hệ thống chọn và lọc quyền.
type Request struct {
	Question string
	Evidence []contracts.Evidence
	// Hybrid: phần tài liệu của câu HYBRID — câu mang cả vế số liệu nghiệp vụ. Model sinh câu của ứng dụng không nhận lượt này (D-RAG-08): nó trích
	// nguyên văn. Gateway của bộ đo không xét cờ.
	Hybrid bool
	// Secret: câu người hỏi gõ hoặc câu đưa model (Question — đã chuẩn hoá, có thể là câu viết lại) mang chuỗi mà bộ làm sạch vết nhận ra là bí mật.
	// Model sinh câu của ứng dụng không nhận lượt này (D-RAG-08); gateway của bộ đo không xét cờ.
	Secret bool
	// Expert: lượt đi chế độ trả lời bang_chung_va_kien_thuc_nghe của pack (câu hỏi không mang số) — model trả các ý có kiểu (contracts.Claim.Kind);
	// Evidence có thể rỗng (không có bằng chứng đạt: chỉ ý kiến thức nghề). false = chỉ bằng chứng (như cũ).
	Expert bool
	// Role: lời dặn vai trò của pack (answer_prompt); "" = lời dặn lõi như cũ.
	Role string
}

// Gateway sinh một bản nháp từ bằng chứng.
type Gateway interface {
	Generate(ctx context.Context, req Request) (contracts.Draft, error)
}

// Extractive là "model" TẤT ĐỊNH, không sáng tác: trả nguyên văn đoạn bằng chứng đứng đầu (truy
// xuất đã xếp theo mức liên quan). Dùng cho cổng G4/G5 (đo được, lặp lại được) và khi tenant chưa
// cấu hình model thật. Đếm số lần được gọi để cổng G4 chứng minh route tất định không gọi model.
type Extractive struct {
	mu    sync.Mutex
	calls int
}

// Generate trả đoạn bằng chứng đầu tiên, kèm claim trỏ về đúng bằng chứng đó; không có bằng
// chứng thì trả bản nháp rỗng (không claim — cổng kiểm sẽ chặn).
//
// Đoạn kế là PHẦN TIẾP của cùng một câu dẫn thì được nối theo, mỗi đoạn một claim: câu dẫn ":" có quá nhiều mục con bị cắt theo trần độ dài
// thành nhiều đoạn, đoạn nào cũng mở lại bằng câu dẫn — chép một đoạn là thiếu ý ("Điều 2 có bao nhiêu định nghĩa": 14 định nghĩa nằm ở 3
// đoạn). Phần tiếp = cùng tài liệu@bản, cùng các dòng đầu tới hết câu dẫn; đoạn nối bỏ các dòng đầu chung, phần còn lại nguyên văn. Không nối:
//   - hai khoản cùng điều — chung đường dẫn mục mà không chung câu dẫn: mỗi khoản là một ý riêng, hạng 2 không phải phần còn lại của hạng 1;
//   - phần tiếp mang lượng / tiền (Values do S7 điền): model này không biết chiều đo nào pack cấm lấy từ tài liệu, nối vào thì câu trả lời
//     đang đúng bị S9 chặn cả câu (QUANTITY_FROM_DOCUMENT). Bỏ phần tiếp thì câu trả lời NÓI RA (skippedNote): danh sách chỉ trích một phần
//     mà im lặng là để người đọc hiểu danh sách chỉ có các mục đã trích (P5).
//
// shortcut: lượng mà bộ chuẩn hoá không đọc ra (bộ đếm độc lập của S9 vẫn bắt) thì không thấy ở Values — nối vẫn có thể làm câu bị chặn;
// chặn hẳn cần S9 thử lại với đoạn đầu khi bản nháp nhiều claim bị loại (pipeline).
func (m *Extractive) Generate(_ context.Context, req Request) (contracts.Draft, error) {
	m.mu.Lock()
	m.calls++
	m.mu.Unlock()
	if len(req.Evidence) == 0 {
		return contracts.Draft{Model: "extractive", Verbatim: true}, nil
	}
	e := req.Evidence[0]
	d := contracts.Draft{Text: e.Text, Model: "extractive", Verbatim: true, Claims: []contracts.Claim{{Text: e.Text, EvidenceIDs: []string{e.ID}}}}
	head, skipped := strings.Split(e.Text, "\n"), false
	for _, x := range req.Evidence[1:] {
		lines, n := strings.Split(x.Text, "\n"), 0
		for n < len(head) && n < len(lines)-1 && lines[n] == head[n] {
			n++
		}
		rest := strings.Join(lines[n:], "\n")
		if n == 0 || !lead(lines[n-1]) || strings.TrimSpace(rest) == "" || x.Source.DocumentID != e.Source.DocumentID ||
			x.Source.DocumentVersion != e.Source.DocumentVersion {
			continue
		}
		if slices.ContainsFunc(x.Values, func(v contracts.Value) bool {
			return v.Kind == contracts.ValueQuantity || v.Kind == contracts.ValueMoney
		}) {
			skipped = true
			continue
		}
		d.Text += "\n" + rest
		d.Claims = append(d.Claims, contracts.Claim{Text: rest, EvidenceIDs: []string{x.ID}})
	}
	if skipped {
		d.Text += "\n" + skippedNote
	}
	return d, nil
}

// skippedNote: câu báo danh sách còn mục không trích. Không mang số (S9 kiểm mọi số của câu trả lời) và không phải claim — không trỏ bằng chứng nào.
const skippedNote = "(Còn mục khác của danh sách này bị bỏ qua vì mang số liệu không trích từ tài liệu được — xem nguyên văn tài liệu.)"

// lead: dòng là câu dẫn của một danh sách — kết thúc bằng dấu hai chấm.
func lead(l string) bool {
	l = strings.TrimSpace(l)
	return strings.HasSuffix(l, ":") || strings.HasSuffix(l, "：")
}

// Calls trả số lần đã gọi kể từ lần Reset gần nhất.
func (m *Extractive) Calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

// Reset đặt lại bộ đếm.
func (m *Extractive) Reset() {
	m.mu.Lock()
	m.calls = 0
	m.mu.Unlock()
}

// FromConfig chọn gateway theo cấu hình (không hard code provider). Provider chưa hỗ trợ là lỗi
// cấu hình — chặn lúc khởi động, không âm thầm rơi về model khác.
func FromConfig(provider string) (Gateway, error) {
	switch provider {
	case "", "extractive":
		return &Extractive{}, nil
	}
	return nil, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("provider model %q chưa được hỗ trợ", provider))
}
