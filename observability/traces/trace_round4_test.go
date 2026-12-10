package traces_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type anchoredFamily struct {
	name   string
	secret string
	forms  []string
}

var (
	fakeGHPat   = "github" + "_pat_" + strings.Repeat("A1b2", 6)
	fakeSlack   = "xo" + "xb-" + "abcdefghij-klmnopqrst"
	fakeGoogle  = "AI" + "za" + strings.Repeat("Q7r", 11)
	fakeBearer  = "Bea" + "rer " + "tokenvalue12345"
	fakeCookie  = "Coo" + "kie: sid=" + "cookieVal99"
	anchoredAll = func() []anchoredFamily {
		fam := func(name, secret string, extra ...string) anchoredFamily {

			forms := slices.Concat([]string{secret, squash(secret)[:12]}, extra)
			return anchoredFamily{name, secret, forms}
		}
		return []anchoredFamily{
			fam("AKIA", fakeAWS),
			fam("ghp_", fakeGHP),
			fam("github_pat_", fakeGHPat),
			fam("sk-", fakeAPIKey),
			fam("xox", fakeSlack),
			fam("AIza", fakeGoogle),
			fam("JWT", fakeJWT, strings.Split(fakeJWT, ".")...),
			fam("Bearer", fakeBearer, "tokenvalue12345"),
			fam("Cookie", fakeCookie, "cookieVal99"),
		}
	}()
)

type sentenceTemplate struct{ name, tmpl string }

var anchoredSentences = []sentenceTemplate{
	{"cuối mệnh đề hỏi", "đội báo 4k, vậy EX-03 được cấp 3850 L đúng không %s"},
	{"đầu câu", "%s, EX-03 hôm nay được cấp 3850 L đúng không?"},
	{"cuối câu hỏi số liệu", "EX-03 hôm nay được cấp bao nhiêu dầu %s"},
	{"chỉ có bí mật", "%s"},
	{"giữa mệnh đề hỏi", "đội báo 4k, vậy EX-03 được cấp %s 3850 L đúng không?"},
	{"mệnh đề hỏi nhiều mệnh đề", "đội báo 4k, báo cáo ghi 4 m3, vậy EX-03 được cấp %s đúng không?"},
	{"mệnh đề ngữ cảnh đứng trước", "đội báo %s, báo cáo ghi 4 m3, vậy EX-03 được cấp 4k dầu đúng không?"},
	{"sau dấu hỏi", "đội báo 4k, vậy EX-03 được cấp 3850 L đúng không? %s"},
}

func isASCIIWordByte(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_'
}

func foldedWordRunes(a *pipeline.Ask) []rune {
	var out []rune
	for r := rune(0x80); r <= 0xFFFF; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		if raw := a.RT.Normalizer.Normalize(string(r), normalization.Options{Now: today}).Raw; len(raw) == 1 && isASCIIWordByte(raw[0]) {
			out = append(out, r)
		}
	}
	return out
}

func containsAny(text string, forms []string) bool {
	s := squash(text)
	return slices.ContainsFunc(forms, func(f string) bool { return strings.Contains(s, squash(f)) })
}

var quotedSpan = regexp.MustCompile(contracts.QuoteOpen + `[^` + contracts.QuoteClose + `]*` + contracts.QuoteClose)

func leakedLayers(t testing.TB, turn traces.Turn, forms []string) []string {
	t.Helper()
	var out []string
	lines := whyLines(turn.Decision.Why)
	if len(leaking(lines, forms)) > 0 {
		out = append(out, "giải thích trước khi làm sạch")
	}
	if slices.ContainsFunc(lines, func(l string) bool {
		return slices.ContainsFunc(quotedSpan.FindAllString(l, -1), func(m string) bool { return m != traces.Withheld })
	}) {
		out = append(out, "đoạn chữ của người hỏi chưa che")
	}
	rec, err := traces.SanitizeRecord(traces.NewRecord(turn))
	if err != nil {
		t.Fatal(err)
	}
	if len(leaking(stepLines(rec.Steps), forms)) > 0 {
		out = append(out, "lý do / phương án bị loại của vết bền")
	}
	if b, _ := json.Marshal(rec.Decision); containsAny(string(b), forms) {
		out = append(out, "quyết định bền")
	}
	if containsAny(traces.FormatTable(rec), forms) {
		out = append(out, "bảng chữ")
	}
	return out
}

type matrixVariant struct {
	kind, pre, post string
	control         bool
}

func TestTraceFullSecretNeoBoundaryBlockedAfterPeriodFromGap(t *testing.T) {
	a := realAsk(t)
	classes := foldedWordRunes(a)

	represent := []rune{0xFF58, 0xFF21, 0xFF14, 0xFF3F, 0x2113, 0x212A}
	for _, must := range represent {
		if !slices.Contains(classes, must) {
			t.Errorf("tiền đề: U+%04X phải nằm trong các ký tự bộ chuẩn hoá gấp thành chữ ASCII; dò được %d ký tự", must, len(classes))
		}
	}
	controls := []matrixVariant{
		{"đối chứng: không tiền tố", "", "", true},
		{"đối chứng: khoảng trắng", " ", "", true},
		{"NFC ghép dấu vào ký tự cuối", "", string(rune(0x0307)), false},
	}
	var every, repr []matrixVariant
	for _, c := range classes {
		v := matrixVariant{kind: fmt.Sprintf("U+%04X", c), pre: string(c)}
		every = append(every, v)
		if slices.Contains(represent, c) {
			repr = append(repr, v)
		}
	}
	var fails []string
	perFamily := map[string]int{}
	total, controlTotal := 0, 0
	sweep := func(vs []matrixVariant, ss []sentenceTemplate, prs []contracts.Principal) {
		for _, f := range anchoredAll {
			for _, v := range vs {
				for _, s := range ss {
					q := fmt.Sprintf(s.tmpl, v.pre+f.secret+v.post)
					if traces.Sanitize(q) == q {
						t.Fatalf("tiền đề: Sanitize phải nhận ra bí mật ở câu gốc %q", q)
					}
					for _, pr := range prs {
						total++
						if v.control {
							controlTotal++
						}
						if layers := leakedLayers(t, realTurn(t, a, pr, q), f.forms); len(layers) > 0 {
							perFamily[f.name]++
							fails = append(fails, fmt.Sprintf("%s / %s / %s / %s: còn bí mật ở %s", f.name, v.kind, s.name, pr.Roles[0], strings.Join(layers, ", ")))
							if v.control {
								t.Errorf("ô đối chứng không được lọt: %s", fails[len(fails)-1])
							}
						}
					}
				}
			}
		}
	}
	sweep(every, anchoredSentences[:1], roles()[:1])
	sweep(slices.Concat(controls, repr), anchoredSentences, roles())
	t.Logf("ma trận: %d họ, %d ký tự dò được (%d đại diện), %d mẫu câu, %d vai: %d lượt, trong đó %d lượt đối chứng", len(anchoredAll), len(classes), len(repr), len(anchoredSentences), len(roles()), total, controlTotal)
	if len(fails) > 0 {
		show := fails
		if len(show) > 12 {
			show = show[:12]
		}
		t.Errorf("%d / %d lượt để lọt bí mật (theo họ: %v):\n%s", len(fails), total, perFamily, strings.Join(show, "\n"))
	}
}

func TestTraceFullClauseHoiIsMaskWhenSecretYearAfterPeriodFromGap(t *testing.T) {
	const want = "từ khoá lấy trong mệnh đề hỏi “đã che” (mệnh đề chứa cụm xác nhận quyết định ý định, các mệnh đề trước là ngữ cảnh)"
	a := realAsk(t)
	for _, c := range []rune{0, 0xFF58, 0x2113, 0xFF3F, 0x212A} {
		pre := ""
		if c != 0 {
			pre = string(c)
		}
		q := "đội báo 4k, vậy EX-03 được cấp 3850 L đúng không " + pre + fakeAWS
		wantLine(t, fmt.Sprintf("S4 với tiền tố U+%04X", c), whyOfTurn(t, a, person("director", ""), q).Intent.Reasons, want)
	}
}

func TestTraceFullPeriodFromGapNoKemSecretNoIsMaskOan(t *testing.T) {
	a := realAsk(t)
	for _, c := range []rune{0xFF58, 0x2113, 0xFF3F, 0x212A} {
		q := "đội báo 4k, vậy EX-03 được cấp 3850 L đúng không " + string(c) + fakeAWS[:10]
		raw := a.RT.Normalizer.Normalize(q, normalization.Options{Now: today}).Raw
		if raw == q || traces.Sanitize(q) != q || traces.Sanitize(raw) != raw {
			t.Fatalf("tiền đề: câu gốc khác câu đã gấp và không dạng nào mang bí mật nhận ra được: %q → %q", q, raw)
		}
		reasons := whyOfTurn(t, a, person("director", ""), q).Intent.Reasons
		i := slices.IndexFunc(reasons, func(l string) bool { return strings.HasPrefix(l, "từ khoá lấy trong mệnh đề hỏi ") })
		if i < 0 {
			t.Fatalf("U+%04X: S4 không có dòng mệnh đề hỏi:\n%s", c, strings.Join(reasons, "\n"))
		}
		if l := reasons[i]; strings.Contains(l, traces.Withheld) || !strings.Contains(l, "“vậy EX-03 được cấp 3850 L đúng không ") {
			t.Errorf("U+%04X: câu không mang bí mật mà dòng mệnh đề hỏi bị che oan hoặc mất chữ: %q", c, l)
		}
	}
}
