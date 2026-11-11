package pipeline

import (
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// ReferenceLabel mở đầu tên nguồn của đoạn thuộc tài liệu THAM KHẢO (pack reference_prefixes): model đọc "(nguồn: …)" của từng đoạn (models), câu giao
// "Theo <tên nguồn>" cũng mang nhãn — người hỏi thấy ngay số đó không phải của mình (cs100: CS012, CS025, CS033, CS039 gán số đồ án nhóm khác cho đồ án
// của người hỏi mà không nhãn nào cảnh báo).
const ReferenceLabel = "TÀI LIỆU THAM KHẢO, không phải của người hỏi — "

// isReference: mã tài liệu mở bằng một tiền tố tham khảo của pack.
func (a *Ask) isReference(docID string) bool {
	for _, p := range a.RT.Meta.ReferencePrefixes {
		if p != "" && strings.HasPrefix(docID, p) {
			return true
		}
	}
	return false
}

// labelReferences gắn ReferenceLabel vào tên nguồn của đoạn tham khảo (bản sao, không sửa slice của chỉ mục). Pack không khai tiền tố: trả nguyên.
func (a *Ask) labelReferences(ev []contracts.Evidence) []contracts.Evidence {
	if len(a.RT.Meta.ReferencePrefixes) == 0 || len(ev) == 0 {
		return ev
	}
	out := make([]contracts.Evidence, len(ev))
	for i, e := range ev {
		if a.isReference(e.Source.DocumentID) && !strings.HasPrefix(e.Source.Name, ReferenceLabel) {
			e.Source.Name = ReferenceLabel + e.Source.Name
		}
		out[i] = e
	}
	return out
}
