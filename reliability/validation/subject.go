package validation

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
)

// Subjects kiểm ĐỐI TƯỢNG của câu trả lời tri thức (S9, tất định): câu trả lời không được gán dữ kiện của đối tượng này cho đối tượng kia. Pack
// khai các nhóm đối tượng loại trừ nhau (groups: nhóm → đối tượng → các cụm gọi đối tượng đó). Với từng nhóm, đối tượng mà các đoạn được trích
// nêu (tên nguồn + chữ của đoạn, đoạn được claim dẫn) phải gồm ít nhất một đối tượng mà câu hỏi nêu, và ít nhất một đối tượng mà câu trả lời
// nêu. Không vi phạm khi:
//   - câu hỏi / câu trả lời không nêu đối tượng nào của nhóm (không có gì để lệch);
//   - đoạn được trích không nêu đối tượng nào của nhóm (không biết đoạn thuộc đối tượng nào — không chặn theo đoán);
//   - câu so sánh nêu hai đối tượng cùng nhóm mà đoạn nêu một trong hai.
//
// groups rỗng (pack không khai) = không kiểm. Từ vựng nằm ở pack; ở đây chỉ có cơ chế.
//
// shortcut: đoạn nêu CẢ HAI đối tượng (bảng so sánh, đoạn nhắc đối tượng kia) thì coi như khớp — số của đối tượng sai lấy từ đoạn đó không bị bắt;
// nâng lên kiểm theo hàng / cột khi gặp ca thật.
// shortcut: phía câu trả lời chỉ đòi GIAO NHAU với đối tượng của đoạn, không đòi là TẬP CON — câu nêu "A và B" mà đoạn chỉ nói A vẫn qua (phần B không có
// căn cứ); đòi tập con khi gặp ca thật nêu thêm đối tượng không có trong đoạn.
// shortcut: gộp MỌI đoạn được claim dẫn thành một nguồn, vì gateway model tạo một claim cho cả câu (không biết số nào từ đoạn nào) — một đoạn đúng đối
// tượng "che" đoạn sai đối tượng cùng được dẫn; tách theo claim khi gateway trả claim theo từng mệnh đề.
func Subjects(question string, draft contracts.Draft, ev []contracts.Evidence, groups [][][]string) []contracts.Violation {
	if len(groups) == 0 {
		return nil
	}
	cited := map[string]bool{}
	for _, c := range draft.Claims {
		for _, id := range c.EvidenceIDs {
			cited[id] = true
		}
	}
	var src strings.Builder
	for _, e := range ev {
		if cited[e.ID] {
			src.WriteString(e.Source.Name + "\n" + e.Text + "\n")
		}
	}
	var out []contracts.Violation
	for _, g := range groups {
		have := subjectsIn(src.String(), g)
		if len(have) == 0 {
			continue
		}
		for _, side := range []struct{ who, text string }{{"câu hỏi", question}, {"câu trả lời", draft.Text}} {
			said := subjectsIn(side.text, g)
			if len(said) > 0 && !shareSubject(said, have) {
				out = append(out, contracts.Violation{Validator: "knowledge_subject", Code: "SUBJECT_MISMATCH", Severity: contracts.SeverityS1,
					Detail: fmt.Sprintf("%s nêu %s mà đoạn được trích nêu %s — đối tượng khác cùng nhóm", side.who, quoted(said), quoted(have))})
			}
		}
	}
	return out
}

// subjectsIn trả các đối tượng của nhóm g mà text nêu: chỉ số đối tượng → cụm đầu tiên khớp (luật dấu và ranh giới từ của
// normalization.ContainsPhrase: gõ không dấu vẫn khớp, có dấu thì phải đúng dấu).
func subjectsIn(text string, g [][]string) map[int]string {
	out := map[int]string{}
	for i, phrases := range g {
		for _, p := range phrases {
			if normalization.ContainsPhrase(text, p) {
				out[i] = p
				break
			}
		}
	}
	return out
}

func shareSubject(a, b map[int]string) bool {
	for i := range a {
		if _, ok := b[i]; ok {
			return true
		}
	}
	return false
}

// quoted kê các cụm đã khớp theo thứ tự đối tượng trong nhóm (vết ổn định giữa các lượt).
func quoted(m map[int]string) string {
	var q []string
	for _, i := range slices.Sorted(maps.Keys(m)) {
		q = append(q, contracts.Quote(m[i]))
	}
	return strings.Join(q, ", ")
}
