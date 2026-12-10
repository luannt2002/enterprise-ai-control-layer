package traces_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func sha12(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:12]
}

func head80(s string) string {
	if r := []rune(s); len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

func draftLine(prefix, how, text string) string {
	return fmt.Sprintf("%sbản nháp %s: %d ký tự · băm %s · đầu %s", prefix, how, utf8.RuneCountInString(text), sha12(text), contracts.Quote(head80(text)))
}

const sopBody = "1. Khi lượng xuất kho và lượng tiêu thụ đo được lệch quá dung sai, tổ trưởng kho lập biên bản đối soát trong vòng 24 giờ."

func TestTraceS8ExportDraftRouteMetrics(t *testing.T) {
	turn := realTurn(t, realAsk(t), person("director", ""), "EX-03 hôm nay được cấp bao nhiêu lít dầu?")
	ans := turn.Response.Answer
	if utf8.RuneCountInString(ans) <= 80 {
		t.Fatalf("tiền đề: câu trả lời phải dài hơn 80 ký tự để đoạn đầu bị cắt, được %q", ans)
	}
	s8 := stepOf(t, traces.NewRecord(turn).Steps, "S8")
	if want := draftLine("", "dựng bằng mẫu câu metric_total (không gọi model)", ans); !strings.Contains(s8.Reason, want) {
		t.Errorf("S8 phải ghi bản nháp như được sinh:\n  muốn: %s\n  được: %s", want, s8.Reason)
	}

	if !strings.Contains(s8.Reason, "không cần model") || s8.Decision != "mẫu câu của tenant metric_total" || traces.IsNotRecorded(s8.Reason) {
		t.Errorf("S8: %+v", s8)
	}
}

func TestTraceS8ExportDraftRouteTemplate(t *testing.T) {
	a := realAsk(t)
	for _, c := range []struct {
		name string
		pr   contracts.Principal
		q    string
	}{
		{"từ chối vì ngoài phạm vi", person("site_engineer", "PRJ-B"), "EX-03 hôm nay được cấp bao nhiêu dầu?"},
		{"hỏi lại vì bí danh mơ hồ", person("director", ""), "Máy 03 hôm nay được cấp bao nhiêu dầu?"},
		{"chuyển người vì nguồn ngang thẩm quyền", person("director", ""), "DZ-03 hôm nay được cấp bao nhiêu dầu?"},
	} {
		t.Run(c.name, func(t *testing.T) {
			turn := realTurn(t, a, c.pr, c.q)
			s8 := stepOf(t, traces.NewRecord(turn).Steps, "S8")
			want := draftLine("", "dựng bằng mẫu câu "+turn.Plan.Template+" (không gọi model)", turn.Response.Answer)
			if !strings.Contains(s8.Reason, want) {
				t.Errorf("S8 phải ghi bản nháp như được sinh:\n  muốn: %s\n  được: %s", want, s8.Reason)
			}
		})
	}

	short := realTurn(t, a, person("site_engineer", "PRJ-B"), "EX-03 hôm nay được cấp bao nhiêu dầu?").Response.Answer
	if utf8.RuneCountInString(short) > 80 || strings.Contains(draftLine("", "x", short), "…") {
		t.Fatalf("tiền đề: câu từ chối phải ngắn hơn 80 ký tự: %q", short)
	}
}

func TestTraceS8ExportDraftRouteKnowledge(t *testing.T) {
	turn := realTurn(t, realAsk(t), person("director", ""), "Quy trình xử lý chênh lệch nhiên liệu là gì?")
	if !strings.Contains(turn.Response.Answer, sopBody) {
		t.Fatalf("tiền đề: câu giao phải chứa bản nháp %q, được %q", sopBody, turn.Response.Answer)
	}
	s8 := stepOf(t, traces.NewRecord(turn).Steps, "S8")
	if want := draftLine("", "do model extractive diễn đạt", sopBody); s8.Decision != "model diễn đạt" || s8.Reason != want {
		t.Errorf("S8 của route tri thức:\n  muốn: %s\n  được: %s (%s)", want, s8.Reason, s8.Decision)
	}
	if slices.ContainsFunc(s8.Rejected, traces.IsNotRecorded) {
		t.Errorf("S8 còn chỗ trống ở phương án bị loại: %q", s8.Rejected)
	}
}

func TestTraceS8ExportDraftHybrid(t *testing.T) {
	turn := realTurn(t, realAsk(t), person("director", ""), "EX-03 hôm nay được cấp bao nhiêu dầu, và theo quy trình thì khi lệch phải làm gì?")
	if turn.Plan.Route != contracts.RouteHybrid || turn.Decision.Outcome != "RESOLVED" {
		t.Fatalf("tiền đề: route %s outcome %s", turn.Plan.Route, turn.Decision.Outcome)
	}
	ans := turn.Response.Answer
	metricPart, _, _ := strings.Cut(ans, " Trích văn bản quy trình")
	s8 := stepOf(t, traces.NewRecord(turn).Steps, "S8")
	for _, want := range []string{
		draftLine("số liệu: ", "dựng bằng mẫu câu metric_total (không gọi model)", metricPart),
		draftLine("tri thức: ", "do model extractive diễn đạt", sopBody),
	} {
		if !strings.Contains(s8.Reason, want) {
			t.Errorf("S8 HYBRID thiếu dòng:\n  %s\ntrong:\n  %s", want, s8.Reason)
		}
	}
}

func TestTraceS8SecretVatViaForTrimBlocked(t *testing.T) {
	const secret = "sk-abcdefghij0123456789zzzz"
	body := "Quy trình xử lý chênh lệch nhiên liệu: " + strings.Repeat("ab ", 9) + "mã kho " + secret + " dùng cho kho."
	if at := utf8.RuneCountInString(body[:strings.Index(body, "sk-")]); at < 70 || at > 76 {
		t.Fatalf("tiền đề: bí mật phải bắt đầu quanh ký tự 73 của bản nháp để chỗ cắt 80 rơi giữa nó, được %d", at)
	}
	a := askDocs(t, sopDoc("SOP-FUEL-07", "Quy trình xử lý chênh lệch nhiên liệu", body))
	turn := realTurn(t, a, person("director", ""), "Quy trình xử lý chênh lệch nhiên liệu là gì?")
	s8 := stepOf(t, traces.NewRecord(turn).Steps, "S8")
	if !strings.Contains(s8.Reason, "bản nháp do model extractive diễn đạt") {
		t.Fatalf("tiền đề: S8 phải ghi bản nháp: %q", s8.Reason)
	}
	for _, frag := range []string{"abcd", "sk-ab", secret} {
		if strings.Contains(s8.Reason, frag) {
			t.Errorf("mảnh bí mật %q lọt vào dòng S8: %s", frag, s8.Reason)
		}
	}

	if !strings.Contains(s8.Reason, "mã kho "+traces.Masked[:7]) {
		t.Errorf("chỗ bí mật phải thành %s (bị cắt ở ký tự 80): %s", traces.Masked, s8.Reason)
	}
}

func TestTraceS8PatternThatOfQueryConfirm(t *testing.T) {
	a := realAsk(t)
	for _, c := range []struct{ q, tmpl string }{
		{"EX-03 hôm nay được cấp 3850 L đúng không?", "confirm_yes"},
		{"EX-03 hôm nay được cấp 4000 L đúng không?", "confirm_no"},
		{"EX-03 được cấp 3850 L đúng không?", "WITHHELD"},
	} {
		turn := realTurn(t, a, person("director", ""), c.q)
		tmpl := c.tmpl
		if tmpl == "WITHHELD" {
			tmpl = turn.Plan.Template + " + confirm_withheld"
		}
		s8 := stepOf(t, traces.NewRecord(turn).Steps, "S8")
		if want := draftLine("", "dựng bằng mẫu câu "+tmpl+" (không gọi model)", turn.Response.Answer); !strings.Contains(s8.Reason, want) {
			t.Errorf("%q: S8 phải nói mẫu thật %q:\n  muốn: %s\n  được: %s", c.q, tmpl, want, s8.Reason)
		}
	}
}
