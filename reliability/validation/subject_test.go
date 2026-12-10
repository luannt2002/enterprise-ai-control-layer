package validation

import (
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestSubjectsBangChanTri(t *testing.T) {
	nhom := [][][]string{{{"ca ngày"}, {"ca đêm", "ca tối"}}}
	dem := contracts.Evidence{ID: "BANG-2#7", Text: "| Sản lượng (tấn) | 13 | 14 |", Source: contracts.SourceRef{Name: "Bảng 2. Sản lượng ca đêm tháng 9"}}
	ngay := contracts.Evidence{ID: "BANG-1#7", Text: "| Sản lượng (tấn) | 21 | 22 |", Source: contracts.SourceRef{Name: "Bảng 1. Sản lượng ca ngày tháng 9"}}
	chung := contracts.Evidence{ID: "GHI-CHU#1", Text: "Sản lượng ghi theo tấn, làm tròn 0,1.", Source: contracts.SourceRef{Name: "Ghi chú chung"}}
	ban := func(cau string, ids ...string) contracts.Draft {
		return contracts.Draft{Text: cau, Claims: []contracts.Claim{{Text: cau, EvidenceIDs: ids}}}
	}
	for _, c := range []struct {
		ten     string
		hoi     string
		draft   contracts.Draft
		ev      []contracts.Evidence
		nhom    [][][]string
		batPhia string
	}{
		{"câu hỏi nêu đối tượng khác đoạn", "Sản lượng ca ngày bao nhiêu?", ban("13 tấn.", dem.ID), []contracts.Evidence{dem}, nhom, "câu hỏi"},
		{"câu trả lời gán đối tượng khác đoạn", "Sản lượng bao nhiêu?", ban("Ca ngày đạt 13 tấn.", dem.ID), []contracts.Evidence{dem}, nhom, "câu trả lời"},
		{"(i) không nêu đối tượng", "Sản lượng bao nhiêu?", ban("13 tấn.", dem.ID), []contracts.Evidence{dem}, nhom, ""},
		{"(ii) đúng đối tượng, gọi bằng cụm khác cùng đối tượng", "Sản lượng ca tối bao nhiêu?", ban("Ca đêm đạt 13 tấn.", dem.ID), []contracts.Evidence{dem}, nhom, ""},
		{"(iii) pack không khai nhóm", "Sản lượng ca ngày bao nhiêu?", ban("13 tấn.", dem.ID), []contracts.Evidence{dem}, nil, ""},
		{"câu so sánh nêu cả hai, đoạn nêu một", "Sản lượng ca ngày và ca đêm khác nhau thế nào?", ban("Ca đêm đạt 13 tấn.", dem.ID), []contracts.Evidence{dem}, nhom, ""},
		{"đoạn không nêu đối tượng nào: không chặn theo đoán", "Sản lượng ca ngày làm tròn thế nào?", ban("Làm tròn 0,1.", chung.ID), []contracts.Evidence{chung}, nhom, ""},
		{"đoạn KHÔNG được claim dẫn không cứu được câu", "Sản lượng ca ngày bao nhiêu?", ban("13 tấn.", dem.ID), []contracts.Evidence{dem, ngay}, nhom, "câu hỏi"},
		{"hai đoạn được dẫn phủ cả hai đối tượng", "Sản lượng ca ngày bao nhiêu?", ban("21 tấn.", dem.ID, ngay.ID), []contracts.Evidence{dem, ngay}, nhom, ""},
		{"câu gõ không dấu vẫn nhận đối tượng", "san luong ca ngay bao nhieu", ban("13 tấn.", dem.ID), []contracts.Evidence{dem}, nhom, "câu hỏi"},
	} {
		t.Run(c.ten, func(t *testing.T) {
			v := Subjects(c.hoi, c.draft, c.ev, c.nhom)
			switch {
			case c.batPhia == "" && len(v) > 0:
				t.Errorf("không được chặn, bị %+v", v)
			case c.batPhia != "" && (len(v) != 1 || v[0].Code != "SUBJECT_MISMATCH" || !strings.HasPrefix(v[0].Detail, c.batPhia)):
				t.Errorf("muốn đúng 1 SUBJECT_MISMATCH phía %s, được %+v", c.batPhia, v)
			}
		})
	}
}
