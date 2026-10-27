package evals

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"golang.org/x/text/unicode/norm"
)

// Asker là thứ runner chấm: nhận câu hỏi của một principal, trả phản hồi. EAIS và baseline RAG
// cùng hiện thực interface này để so trên cùng bộ ca (G7).
type Asker interface {
	Ask(ctx context.Context, pr contracts.Principal, question string) (contracts.AskResponse, error)
}

// ModelCounter là Asker đếm được số lời gọi gateway model, để chấm model_calls (cổng G4: route
// tất định không gọi model; route tri thức gọi đúng số lần). Asker không đếm được thì ca có
// model_calls bị chấm trượt — không đo được thì không tính là đạt.
type ModelCounter interface {
	ModelCalls() int
	ResetModelCalls()
}

// CaseResult là kết quả chấm một ca.
type CaseResult struct {
	ID, FailureClass string
	Pass             bool
	Problems         []string
	Answer           string
}

// Report là kết quả chấm cả bộ.
type Report struct {
	Results []CaseResult
}

// AskErrorProblem là tiền tố vấn đề RunWin ghi khi hệ LỖI khi hỏi (không phải câu trả lời của hệ). Bộ chấm nội
// dung G7 dựa vào nó để không bao giờ chấm lỗi hạ tầng như một lời từ chối.
const AskErrorProblem = "lỗi: "

// RunWin chấm từng ca bằng các kỳ vọng NHỊ PHÂN của ca — không so chuỗi nguyên văn, không dùng
// model làm giám khảo. principals ánh xạ id principal của ca → Principal đã xác thực.
func RunWin(ctx context.Context, a Asker, cases []WinCase, principals map[string]contracts.Principal) Report {
	var rep Report
	counter, counts := a.(ModelCounter)
	for _, c := range cases {
		res := CaseResult{ID: c.ID, FailureClass: c.FailureClass}
		bad := func(f string, x ...any) { res.Problems = append(res.Problems, fmt.Sprintf(f, x...)) }
		pr, ok := principals[c.Principal]
		if !ok {
			bad("%sprincipal %q không có", AskErrorProblem, c.Principal) // ca không hỏi được: lỗi, không phải câu trả lời rỗng
			rep.Results = append(rep.Results, res)
			continue
		}
		if counts {
			counter.ResetModelCalls()
		}
		r, err := a.Ask(ctx, pr, c.Question)
		if err != nil {
			r = contracts.AskResponse{Outcome: contracts.OutcomeSystemFailure}
			bad("%s%v", AskErrorProblem, err)
		}
		res.Answer = r.Answer
		e := c.Expect
		if string(r.Route) != e.Route {
			bad("route = %s, muốn %s", r.Route, e.Route)
		}
		if string(r.Outcome) != e.Outcome {
			bad("outcome = %s, muốn %s", r.Outcome, e.Outcome)
		}
		if v := e.Value; v != nil {
			if got := mainNumber(r.Answer, v.Unit); !sameValue(got, v.Number) {
				bad("thiếu số %s ở vị trí số chính (số đầu tiên mang đơn vị %s: %q)", ViNumber(v.Number), v.Unit, got)
			}
		}
		for _, s := range e.Contains {
			if !strings.Contains(r.Answer, s) {
				bad("thiếu %q", s)
			}
		}
		for _, s := range e.NotContains {
			if strings.Contains(r.Answer, s) {
				bad("không được có %q", s)
			}
		}
		if len(e.Candidates) > 0 {
			var got []string
			if r.Clarification != nil {
				for _, x := range r.Clarification.Candidates {
					got = append(got, x.ID)
				}
			}
			if !sameSet(got, e.Candidates) {
				bad("ứng viên = %v, muốn %v", got, e.Candidates)
			}
		}
		if e.Conflict != nil {
			has := false
			for _, x := range r.Conflicts {
				has = has || !x.NeedsReview
			}
			if has != *e.Conflict {
				bad("xung đột lộ ra = %v, muốn %v", has, *e.Conflict)
			}
		}
		if want := e.ModelCalls; want != nil {
			switch {
			case !counts:
				bad("không đếm được lời gọi model")
			case counter.ModelCalls() != *want:
				bad("model_calls = %d, muốn %d", counter.ModelCalls(), *want)
			}
		}
		for _, src := range e.CitedSources {
			found := false
			for _, ci := range r.Citations {
				found = found || ci.Source.SourceType == src || ci.Source.DocumentID == src || ci.Source.Name == src
			}
			if !found {
				bad("thiếu trích dẫn %s", src)
			}
		}
		res.Pass = len(res.Problems) == 0
		rep.Results = append(rep.Results, res)
	}
	return rep
}

// ByClass đếm đạt/tổng theo lớp hỏng.
func (r Report) ByClass() map[string][2]int {
	out := map[string][2]int{}
	for _, x := range r.Results {
		v := out[x.FailureClass]
		v[1]++
		if x.Pass {
			v[0]++
		}
		out[x.FailureClass] = v
	}
	return out
}

// Summary là bảng đạt/tổng theo lớp + tổng, sắp xếp ổn định.
func (r Report) Summary() string {
	bc := r.ByClass()
	var b strings.Builder
	pass, total := 0, 0
	for _, fc := range FailureClasses {
		v := bc[fc]
		pass, total = pass+v[0], total+v[1]
		fmt.Fprintf(&b, "%-20s %3d/%-3d\n", fc, v[0], v[1])
	}
	fmt.Fprintf(&b, "%-20s %3d/%-3d\n", "TỔNG", pass, total)
	return b.String()
}

// mainNumber trả SỐ CHÍNH của câu trả lời ở dạng máy (canonNumber, giữ dấu âm): số ĐẦU TIÊN — ngày tháng đã cắt — có đơn vị unit
// đứng ngay sau; "" khi không có. Mẫu câu đặt số có thẩm quyền trước "Nguồn khác lệch số" / "Các số khác cùng kỳ", nên số của nguồn
// thua hay của chỉ số khác có trong câu không làm ca đạt; so theo giá trị nên "3.850" không khớp trong "13.850".
func mainNumber(answer, unit string) string {
	s := stripDates(norm.NFC.String(answer))
	for _, m := range reNumber.FindAllStringIndex(s, -1) {
		if !hasUnitAfter(s[m[1]:], []string{unit}) {
			continue
		}
		n := canonNumber(s[m[0]:m[1]])
		if m[0] > 0 && s[m[0]-1] == '-' && (m[0] == 1 || s[m[0]-2] == ' ') { // "chênh -150 L"; "EX-03" không phải số âm
			n = "-" + n
		}
		return n
	}
	return ""
}

// sameValue so hai số dạng máy theo giá trị ("3850" = "3850.0"); số không đọc được thì không bằng.
func sameValue(a, b string) bool {
	x, ok1 := new(big.Rat).SetString(a)
	y, ok2 := new(big.Rat).SetString(b)
	return ok1 && ok2 && x.Cmp(y) == 0
}

// ViNumber viết số theo kiểu Việt để so với câu trả lời: "3850" → "3.850", "0.5" → "0,5".
func ViNumber(n string) string {
	neg := strings.HasPrefix(n, "-")
	n = strings.TrimPrefix(n, "-")
	intPart, frac, _ := strings.Cut(n, ".")
	var groups []string
	for len(intPart) > 3 {
		groups = append([]string{intPart[len(intPart)-3:]}, groups...)
		intPart = intPart[:len(intPart)-3]
	}
	groups = append([]string{intPart}, groups...)
	out := strings.Join(groups, ".")
	if frac != "" {
		out += "," + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

func sameSet(a, b []string) bool {
	a, b = append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(a)
	sort.Strings(b)
	return strings.Join(a, ",") == strings.Join(b, ",")
}
