package main

// Đề nhiều câu (A5): tệp có ≥ 3 dòng "Câu N" và câu gọi bot đòi trả lời ⇒ mỗi câu một lời gọi model (cùng tệp + ảnh, đoạn kho của chính câu đó + mã), gộp
// mỗi câu một khối "Câu N. …". Một lượt cho 13 câu ra ~365 ký tự / câu, đáp án chuẩn ~930 (02/11). Câu trỏ ngược / đối chiếu / đính chính (refersBack) đi
// đường hội thoại (A4).

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	perQuestionParallel = 3  // lời gọi model cùng lúc ở lượt từng câu
	maxExamQuestions    = 20 // đề dài hơn thì trả một lượt như cũ: mỗi câu một lời gọi là quá nhiều, và 10 tin / callback không chứa nổi
)

// numberedLine: dòng câu hỏi đánh số "Câu 3" / "Cau 3" / "Question 3".
var numberedLine = regexp.MustCompile(`(?i)^\s*(?:câu|cau|question)\s*(\d+)`)

type examQ struct{ n, line string }

// examQuestions: các câu đánh số trong chữ tệp, theo thứ tự; số trùng (đề chép lặp "Câu 12") chỉ giữ lần đầu.
func examQuestions(fileTexts []string) []examQ {
	var out []examQ
	seen := map[string]bool{}
	for _, t := range fileTexts {
		for _, l := range strings.Split(t, "\n") {
			if m := numberedLine.FindStringSubmatch(l); m != nil && !seen[m[1]] {
				seen[m[1]] = true
				out = append(out, examQ{m[1], strings.TrimSpace(l)})
			}
		}
	}
	return out
}

// answerAsk: câu gọi bot đòi trả lời các câu trong tệp.
var answerAsk = regexp.MustCompile(`(?i)trả lời|giải thích|phân tích|giải đáp|:\s*$`)

func wantsAnswers(q string) bool { return callOnly(q) || answerAsk.MatchString(norm.NFC.String(q)) }

// backRefStrong / backRefWeak: câu nhắc lại hội thoại / tệp trước. Ca thật 02/11: "đối với câu 1 MT 902 là MT- 822", "so sánh 2 kết quả của bạn và đáp án ở
// file mình", "đối chiếu với câu trả lời trước đó". Cụm yếu (nhắc "file" / "tệp" / "đáp án" / "câu N") chỉ tính khi lượt KHÔNG kèm tệp: "trả lời câu
// trong file này" kèm tệp là đề mới. Chữ thường, NFC.
// shortcut: nhận diện bằng cụm từ — lọt cách nói khác ("thế giờ tôi cần làm gì"); câu đó vẫn có lịch sử phòng ở lượt dự phòng.
var (
	backRefStrong = regexp.MustCompile(`đối chiếu|trước đó|lúc nãy|vừa rồi|câu trả lời (?:trước|cũ|của bạn|của em|vừa)|kết quả của (?:bạn|em)|đính chính|` +
		`sửa lại|làm lại|trả lời lại|phân tích lại`)
	backRefWeak = regexp.MustCompile(`đáp án|(?:^|[^\p{L}\p{N}])(?:file|tệp|câu\s*\d+)(?:$|[^\p{L}\p{N}])`)
)

func refersBack(q string, withFiles bool) bool { return backRefMatch(q, withFiles) != "" }

// backRefMatch: cụm trỏ ngược đã khớp (rỗng = không) — ghi vào log / nhật ký lượt để soát bắt nhầm ("làm lại lớp lót…" là câu kỹ thuật thường).
func backRefMatch(q string, withFiles bool) string {
	q = norm.NFC.String(strings.ToLower(q))
	if m := backRefStrong.FindString(q); m != "" || withFiles {
		return m
	}
	return backRefWeak.FindString(q)
}

// perQuestion trả từng câu: tra kho một lần cho mọi câu (phòng EAIS: dòng câu + mã trong dòng; mã từ ảnh và mã trong câu gọi bot là mã chung, chỉ vào
// câu liên quan — xem đoạn chọn mã chung bên dưới),
// rồi mỗi câu một lời gọi model (song song perQuestionParallel, không lịch sử: đề mới). Mỗi câu một khối không có dòng trống bên trong (bước chia tin coi
// là một tin), trong ngân sách byte chia đều từ trần callback; vượt thì cắt và GHI RÕ câu nào bị rút gọn. Câu lỗi có câu báo riêng; mọi câu lỗi ⇒
// IMAGE_FAIL_REPLY kèm lỗi (để dòng "ảnh" / nhật ký lượt ghi lỗi). Số chưa đối chiếu (A8) gom thành một dòng cuối.
func (a *imageAnswerer) perQuestion(ctx context.Context, in inbound, exam []examQ, codes []string, eaisRoom bool, text, system, effort string, uris []string,
	haystack []string) (string, error) {
	cfg, t := a.b.cfg, turnOf(ctx)
	t.do(func(t *turnLog) { t.Path, t.Why = "tệp-từng-câu", fmt.Sprintf("đề %d câu", len(exam)) })
	blocks := make([]string, len(exam))
	if eaisRoom {
		var shared []string // mã chung, khử trùng theo codeKey ("W6169" = "W-6169")
		for _, c := range append(codesIn(in.Question), codes...) {
			if !slices.ContainsFunc(shared, func(s string) bool { return codeKey(s) == codeKey(c) }) {
				shared = append(shared, c)
			}
		}
		own := make([][]string, len(exam))
		var all []string
		add := func(q string) {
			if q != "" && !slices.ContainsFunc(all, func(s string) bool { return s == q || isCode(q) && codeKey(s) == codeKey(q) }) {
				all = append(all, q)
			}
		}
		for i, q := range exam {
			own[i] = append([]string{normQuery(q.line)}, codesIn(q.line)...)
			for _, s := range own[i] {
				add(s)
			}
		}
		for _, s := range shared {
			add(s)
		}
		ks := time.Now()
		byQ := map[string]khoResult{}
		for _, r := range a.b.khoFetch(ctx, all) {
			byQ[r.q] = r
		}
		t.stage("tra kho", ks)
		for i := range exam {
			var rs []khoResult
			for _, q := range own[i] {
				rs = append(rs, byKey(byQ, q))
			}
			// Mã chung chỉ vào câu nó LIÊN QUAN, và chỉ tối đa 2 đoạn có nội dung của CHÍNH tài liệu mã: đưa mọi mã vào mọi câu làm mỗi câu nhận ~60
			// đoạn mà ≤ 6 của chính câu — model bỏ cả số đã có; lấy "hạng 1 thô" thì hay ra dòng "Nguồn:" hoặc đoạn của tài liệu khác.
			var kept, noDoc []string
			for _, c := range shared {
				if slices.ContainsFunc(own[i], func(s string) bool { return codeKey(s) == codeKey(c) }) {
					continue
				}
				if r := byKey(byQ, c); r.err == nil {
					switch ch := codeChunks(c, r.ev, 2); {
					case len(ch) == 0:
						noDoc = append(noDoc, c)
					case relatedTo(exam[i].line, ch[0]):
						rs = append(rs, khoResult{q: c, ev: ch})
						kept = append(kept, c)
					}
				}
			}
			var ids []string
			var failed int
			blocks[i], ids, failed = khoBlock(rs, maxKhoRunes)
			n := exam[i].n
			t.do(func(t *turnLog) { t.Given = append(t.Given, givenLog{Q: n, IDs: ids}) })
			a.b.log.Info("kho", "message_id", in.MessageID, "câu", n, "số câu tra", len(rs), "số đoạn", len(ids), "câu lỗi", failed, "mã chung giữ", strings.Join(kept, ","),
				"mã chung không có đoạn của tài liệu mã", strings.Join(noDoc, ","), "đoạn", strings.Join(ids, ","))
		}
	}
	reqJSON, _ := marshalJSON(in.RequestID)
	budget := min(maxAnswerBytes/2-256, (maxCallbackBody-len(reqJSON)-4096)/len(exam))
	answers := make([]string, len(exam))
	nums := make([][]string, len(exam))
	var trimmed []int
	var mu sync.Mutex
	failed, firstErr := 0, ""
	sem := make(chan struct{}, perQuestionParallel)
	var wg sync.WaitGroup
	ms := time.Now()
	for i, q := range exam {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			sys := system
			if blocks[i] != "" {
				sys += " " + cfg.FileKhoPrompt
			}
			sys += fmt.Sprintf(" Lượt này CHỈ trả lời câu %s trong tệp (dòng [CÂU CẦN TRẢ LỜI] cuối tin), mở đầu bằng \"Câu %s.\", đủ ý theo khuôn trên.", q.n, q.n)
			parts := []contentPart{{Type: "text", Text: text + blocks[i] + "\n\n[CÂU CẦN TRẢ LỜI] " + q.line}}
			for _, u := range uris {
				parts = append(parts, contentPart{Type: "image_url", ImageURL: &imageURL{URL: u}})
			}
			ans, _, err := a.llm.askWith(ctx, in, modelCall{system: sys, note: expertFormatNote, effort: effort, purpose: "câu " + q.n}, nil,
				imageMessage{Role: "user", Content: parts})
			if ans = strings.TrimSpace(ans); err != nil || len(splitParts(ans)) == 0 {
				msg := "model trả rỗng"
				if err != nil {
					msg = err.Error()
				}
				mu.Lock()
				if failed++; firstErr == "" {
					firstErr = "câu " + q.n + ": " + msg
				}
				mu.Unlock()
				answers[i] = fmt.Sprintf("Câu %s. Em chưa trả lời được câu này, anh/chị hỏi lại riêng câu %s giúp em.", q.n, q.n)
				return
			}
			// cắt cap: append chép mảng mới, các goroutine không ghi chung (go test -race bắt được)
			nums[i] = unverifiedNumbers(ans, append(haystack[:len(haystack):len(haystack)], blocks[i])...)
			ans = paragraphBreak.ReplaceAllString(ans, "\n") // một câu = một khối: bước chia tin không tách giữa câu
			if !strings.HasPrefix(strings.ToLower(ans), "câu "+q.n) {
				ans = "Câu " + q.n + ". " + ans
			}
			if js, _ := marshalJSON(ans); len(js) > budget {
				cut := fmt.Sprintf("\n(Câu %s bị rút gọn vì trần độ dài tin nhắn — hỏi riêng câu %s để xem đủ.)", q.n, q.n)
				// thoát JSON có thể dài gấp nhiều lần chữ (mỗi "\n" thêm 1 byte): cắt theo tỉ lệ rồi ĐO LẠI tới khi vừa; trừ thẳng phần thoát ra
				// giới hạn âm ⇒ truncate panic, sập cả cầu (soát 02/11)
				full, limit := ans, len(ans)
				for len(js) > budget && limit > 4 {
					limit = max(4, limit*budget/len(js)-1)
					ans = truncate(full, limit) + cut
					js, _ = marshalJSON(ans)
				}
				mu.Lock()
				trimmed = append(trimmed, i+1)
				mu.Unlock()
			}
			answers[i] = ans
		}()
	}
	wg.Wait()
	t.stage("gọi model", ms)
	a.b.log.Info("từng câu", "message_id", in.MessageID, "số câu", len(exam), "câu lỗi", failed, "lỗi đầu", firstErr, "câu rút gọn", len(trimmed),
		"ngân sách byte / câu", budget, "ms", time.Since(ms).Milliseconds())
	if failed == len(exam) {
		return cfg.ImageFailReply, fmt.Errorf("cả %d câu lỗi; %s", failed, firstErr)
	}
	a.ok = true
	var all []string
	for i, ns := range nums {
		if len(ns) > 0 {
			all = append(all, "câu "+exam[i].n+": "+strings.Join(ns, ", "))
		}
	}
	out := strings.Join(answers, "\n\n")
	if len(all) > 0 {
		if note := unverifiedNote(all, len(uris) > 0); note != "" {
			out += "\n\n" + note
		}
	}
	a.label = cfg.FileLabel
	if strings.Join(blocks, "") != "" {
		a.label = cfg.FileKhoLabel
	}
	t.do(func(t *turnLog) { t.Unverified, t.Trimmed, t.Label = all, trimmed, a.label })
	return a.label + "\n" + out, nil
}

// codeKey: khoá so mã — chữ hoa, bỏ gạch / khoảng trắng ("W6169" = "W-6169", "F45" = "F-45").
func codeKey(s string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", "–", "", " ", "").Replace(s))
}

// codeChunks: tối đa n đoạn (theo hạng) thuộc CHÍNH tài liệu của mã c (id tài liệu chứa mã) và có nội dung — bỏ dòng mở đầu "Nguồn: …" của tài liệu kho.
// shortcut: nhận "tài liệu của mã" qua id tài liệu và nhận dòng nguồn qua tiền tố "Nguồn:" (khuôn tài liệu kho hiện tại); đổi khi kho có danh mục mã
// gắn với tài liệu.
func codeChunks(c string, ev []khoEvidence, n int) []khoEvidence {
	key := codeKey(c)
	var out []khoEvidence
	for _, e := range ev {
		doc, _, _ := strings.Cut(e.ID, "@")
		doc, _, _ = strings.Cut(doc, "#") // tài liệu không phiên bản có id "mã#vị-trí": số vị trí không được khớp nhầm mã số trơn
		if strings.Contains(codeKey(doc), key) && !strings.HasPrefix(strings.TrimSpace(e.Text), "Nguồn:") {
			if out = append(out, e); len(out) == n {
				break
			}
		}
	}
	return out
}

// stopSyllables: âm tiết khung câu hỏi ("vì sao lại sử dụng kết hợp…") — bỏ khi so cụm hai âm tiết, kẻo câu nào cũng "liên quan" mọi tài liệu.
var stopSyllables = map[string]bool{"vì": true, "sao": true, "lại": true, "sử": true, "dụng": true, "kết": true, "hợp": true, "trong": true, "công": true,
	"thức": true, "của": true, "và": true, "còn": true, "thêm": true, "với": true, "như": true, "nào": true, "các": true, "những": true, "một": true,
	"này": true, "đó": true, "thì": true, "là": true, "có": true, "không": true, "được": true, "cho": true, "ở": true, "đối": true, "khi": true,
	"nghĩ": true, "đến": true, "rồi": true, "sau": true, "thành": true, "câu": true, "loại": true, "chất": true, "phải": true, "mà": true,
	"vừa": true, "hay": true, "ra": true, "gì": true, "nếu": true, "chỉ": true, "để": true, "tds": true, "sds": true}

// relatedTo: dòng câu hỏi q và TÊN tài liệu của đoạn e có chung một cụm hai âm tiết không thuộc khung câu hỏi ("tạo đặc", "phá bọt"), hoặc chung một
// từ Latin ≥ 2 ký tự ("wax", "acrylic", "ph", "dpm") — sau khi bỏ mã (tiền tố "mt" của "MT-024" không tính) và âm tiết Việt không dấu (asciiViet).
// CHỈ so với tên: thân đoạn đầu của mọi tài liệu cùng khuôn mang câu khuôn ("thẩm quyền cao hơn…", "tên đầy đủ…") khớp nhầm mọi câu. Chuẩn hoá NFC
// trước (docx có thể là NFD).
// shortcut: so chữ thô — không hiểu đồng nghĩa ("chất tạo màng" vs "trợ tạo màng", "chống lắng" của bột mờ vs "tạo đặc"); nâng lên khi có danh mục
// mã / chức năng của tenant.
func relatedTo(q string, e khoEvidence) bool {
	name := norm.NFC.String(strings.ToLower(e.Source.Name))
	ql := norm.NFC.String(strings.ToLower(q))
	strip := func(s string) string { return codeToken.ReplaceAllString(s, " ") }
	nameWords := latinWords(strip(name))
	for _, w := range latinWords(strip(ql)) {
		if contains(nameWords, w) {
			return true
		}
	}
	nb := syllableBigrams(strip(name)) // bỏ mã cả ở lối cụm hai âm tiết: "tds mt" của "TDS MT-245" không được khớp mọi tên "TDS MT-…"
	for b := range syllableBigrams(strip(ql)) {
		if nb[b] {
			return true
		}
	}
	return false
}

// asciiViet: âm tiết tiếng Việt không dấu hay gặp trong tên / câu, và tiền tố khuôn tên tài liệu ("tds") — không coi là từ Latin chung ("cao hơn"
// trong câu vs "cắt cao" trong tên TDS; "theo TDS" khớp mọi tên TDS).
// shortcut: danh sách gõ tay theo tên tài liệu kho hiện có; bổ sung khi nhật ký lượt thấy cặp mã–câu khớp nhầm.
var asciiViet = map[string]bool{"cao": true, "theo": true, "tan": true, "ko": true, "con": true, "ban": true, "to": true, "an": true, "nam": true,
	"em": true, "anh": true, "ta": true, "la": true, "va": true, "hay": true, "nay": true, "tai": true, "sau": true, "ra": true, "vao": true, "cho": true,
	"bao": true, "gian": true, "kho": true, "so": true, "bo": true, "mo": true, "hoa": true, "ho": true, "tds": true, "sds": true, "trung": true,
	"hai": true, "trang": true, "vi": true, "mang": true}

func syllableBigrams(s string) map[string]bool {
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) })
	out := map[string]bool{}
	for i := 0; i+1 < len(f); i++ {
		if !stopSyllables[f[i]] && !stopSyllables[f[i+1]] {
			out[f[i]+" "+f[i+1]] = true
		}
	}
	return out
}

func latinWords(s string) []string {
	var out []string
	// tách theo ranh giới chữ Unicode TRƯỚC rồi mới giữ từ toàn ASCII: tách theo ASCII sẽ chặt "tượng" thành "t", "ng" — mảnh chung với mọi câu
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		ascii := strings.IndexFunc(w, func(r rune) bool { return r >= utf8.RuneSelf }) < 0
		if ascii && len(w) >= 2 && strings.IndexFunc(w, unicode.IsLetter) >= 0 && !stopSyllables[w] && !asciiViet[w] {
			out = append(out, w)
		}
	}
	return out
}

// byKey: kết quả tra của q, hoặc của bản viết khác cùng codeKey (câu tra đã khử trùng theo mã).
func byKey(m map[string]khoResult, q string) khoResult {
	if r, ok := m[q]; ok {
		return r
	}
	for k, r := range m {
		if isCode(q) && codeKey(k) == codeKey(q) {
			return r
		}
	}
	return khoResult{q: q}
}

// isCode: cả chuỗi là một mã (codeToken), không phải dòng câu hỏi có chứa mã.
func isCode(s string) bool { return codeToken.FindString(s) == s }
