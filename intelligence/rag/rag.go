// Package rag là capability TRI THỨC (CLAUDE.md §12): tài liệu → đoạn → chỉ mục → truy xuất →
// BẰNG CHỨNG có trích dẫn. RAG không quyết route, không quyết quyền nghiệp vụ, không là nguồn của
// con số: nó chỉ trả đoạn tài liệu mà người hỏi ĐƯỢC đọc (tenant + ACL theo vai).
package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"go.yaml.in/yaml/v3"
)

// Trạng thái của một bản tài liệu. Chỉ bản đã duyệt mới được làm căn cứ. Trạng thái rỗng = tài liệu không
// khai phiên bản (nạp kiểu cũ), coi như đã duyệt.
const (
	StatusApproved    = "approved"
	StatusDraft       = "draft"
	StatusNeedsReview = "needs_review" // cổng chất lượng giữ lại, ví dụ bảng mất cột (CON-T-032)
	StatusSuperseded  = "superseded"
)

// Document là một tài liệu tri thức (SOP, quy định) của MỘT tenant. Cùng ID có thể có nhiều bản.
type Document struct {
	ID, Tenant, Title, Body string
	ACL                     []string // vai được đọc
	// Version là bản của tài liệu (≥ 1); 0 = tài liệu không khai phiên bản.
	Version int
	// Status là trạng thái của bản (Status*); rỗng = không khai, coi như đã duyệt.
	Status string
	// EffectiveFrom, EffectiveTo: hiệu lực theo NGÀY "2006-01-02", khoảng [từ, đến); rỗng = không giới hạn.
	// Chỉ mục so ngày theo chuỗi nên tin dạng ngày đã được LoadMarkdown kiểm; tự dựng Document thì phải đúng dạng.
	EffectiveFrom, EffectiveTo string
	// Scope là khoá thực thể (dự án…) được đọc; rỗng = chỉ xét ACL theo vai.
	Scope []string
	// Hold: lý do cổng chất lượng đọc giữ bản này lại (BR-DOC-03); rỗng = không bị giữ.
	Hold string
	// RemovedColumns: cột bảng chủ tài liệu bỏ CÓ CHỦ ĐÍCH so với bản trước — cổng không coi là mất cột.
	RemovedColumns []string
	// Dropped: dòng bị bỏ lúc nạp, mỗi dòng kèm trang + lý do (chữ PDF: số trang, đầu / chân trang lặp — pdfClean); Collect trả cho nơi gọi, không
	// chữ nào mất mà không đếm được. Chỉ nguồn files (.pdf) đặt trường này; cmd/eais nạp tài liệu bằng LoadMarkdown (không có PDF) nên chưa có gì
	// để báo — nơi gọi nạp PDF (hiện là bộ đo case study) phải báo số dòng bỏ theo lý do, không in nội dung dòng. Chỉ có ở lần nạp, không lưu vào kho.
	Dropped []string
}

// Thông báo phiên bản là kiểu của contract (core/contracts), để pipeline xử lý mà không phụ thuộc vào gói này.
type (
	NoticeKind    = contracts.KnowledgeNoticeKind
	VersionInfo   = contracts.DocumentVersionInfo
	VersionNotice = contracts.KnowledgeNotice
)

const (
	NoticeConflict    = contracts.NoticeVersionConflict    // ≥ 2 bản cùng đang hiệu lực (CON-T-061)
	NoticeNoEffective = contracts.NoticeNoEffectiveVersion // không bản nào đã duyệt và đang hiệu lực (CON-T-032)
)

type chunk struct {
	doc   *Document
	seq   int
	text  string
	terms map[string]bool
	key   string // EmbedKey(embedText): khoá vector của đoạn, tính một lần lúc dựng
	// whole: bảng chứa đoạn (hàng bảng, hay câu dẫn mang bảng) cho widen; nil = đoạn khác.
	whole *wholeTable
	// pos: vị trí trong ix.chunks (đoạn cùng tài liệu nằm liền nhau theo thứ tự thân); path: đường dẫn mục; label: ô đầu của hàng bảng ("" = không phải
	// hàng bảng) — cho extend (AdjacentChunks, TableSlots).
	pos         int
	path, label string
}

// wholeTable là CẢ một bảng của tài liệu cho ngữ cảnh trả lời (widen): seq = dòng header (dòng câu dẫn nếu câu dẫn mang bảng), text = đường
// dẫn mục + câu dẫn (nếu có) + header + mọi hàng theo thứ tự tài liệu — bảng có câu dẫn thì text đúng bằng chữ của đoạn câu dẫn.
// text rỗng = quá trần (maxTableRows / maxTableRunes), giữ từng hàng.
type wholeTable struct {
	seq, rows, runes int
	text             string
}

// MemoryIndex là chỉ mục tri thức trong bộ nhớ của MỘT tenant. Đoạn = một dòng của tài liệu (SOP
// viết theo bước); điểm = tổng IDF các từ (đã bỏ dấu) chung giữa câu hỏi và đoạn. Từ của đoạn gồm
// cả từ của TIÊU ĐỀ: bước 1 của "Quy trình xử lý chênh lệch nhiên liệu" không lặp lại chữ "quy
// trình" nhưng vẫn là một phần của quy trình đó.
type MemoryIndex struct {
	tenant string
	docs   []*Document
	chunks []chunk
	// MinScore: dưới ngưỡng này coi như không có đoạn nào trả lời được câu hỏi.
	MinScore float64
	// Now cho ngày HỎI (giờ của tenant) để xét hiệu lực, khi ngữ cảnh không mang ngày của lượt; nil = time.Now.
	Now func() time.Time
	// InScope báo người hỏi được đọc tài liệu có phạm vi keys không (ví dụ policy.Policy.InScope), khi ngữ cảnh không mang luật
	// của lượt; nil = tài liệu có phạm vi đóng với mọi người — chỉ mục không tự đoán luật phạm vi của policy (F-031, Q11).
	InScope func(pr contracts.Principal, keys []string) bool
	// Semantic, nếu khác nil, bật truy hồi lai (từ khoá + vector, xếp lại, ngưỡng "biết im" theo điểm); nil = chỉ từ khoá.
	Semantic *Semantic
	vocab    *lazyVocab    // từ vựng cặp từ của từng tài liệu — khôi phục dấu câu không dấu (semantic.go); dựng ở lần cần đầu tiên
	sections *lazySections // mục đánh số của từng tài liệu — luật "mục không tồn tại"; dựng ở lần cần đầu tiên
}

// stopWords là từ chức năng tiếng Việt — không mang nghĩa để so khớp.
var stopWords = []string{"là", "gì", "của", "và", "thì", "có", "không", "nào", "trong", "cho", "để", "theo", "khi",
	"phải", "được", "các", "một", "những", "với", "ở", "từ", "đến", "sau", "bao", "nhiêu"}

// questionPhrases là cụm NGHI VẤN — phần hỏi, không phải nội dung: "khi lệch phải làm gì" không
// được kéo về bước có chữ "làm việc".
var questionPhrases = []string{"làm gì", "là gì", "như thế nào", "thế nào", "ra sao", "bao lâu", "bao nhiêu", "ở đâu", "khi nào"}

// stopTone, stopFold: từ dừng theo khoá giữ dấu và theo dạng bỏ dấu (cho câu gõ không dấu).
var stopTone, stopFold = func() (map[string]bool, map[string]bool) {
	tone, fold := map[string]bool{}, map[string]bool{}
	for _, w := range stopWords {
		tone[normalization.ToneKey(w)], fold[normalization.Fold(w)] = true, true
	}
	return tone, fold
}()

// Khoá so khớp theo LUẬT DẤU của hệ thống: từ gõ có dấu chỉ khớp đúng từ đó ("bí" không khớp "bị";
// chỗ đặt dấu thanh không tính: "hoá" = "hóa"), từ gõ không dấu khớp mọi từ cùng dạng bỏ dấu.
// Chỉ mục giữ cả hai khoá cho mỗi từ ("=" giữ dấu, "~" bỏ dấu); câu hỏi dùng đúng một khoá mỗi từ.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(normalization.NFC(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func indexTerms(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range words(s) {
		f, k := normalization.Fold(w), normalization.ToneKey(w)
		if stopFold[f] && (f == w || stopTone[k]) {
			continue
		}
		out["="+k], out["~"+f] = true, true
	}
	return out
}

func queryTerms(s string) map[string]bool {
	s = normalization.NFC(s)
	for _, p := range questionPhrases {
		for _, sp := range normalization.PhraseSpans(s, p) {
			s = s[:sp[0]] + strings.Repeat(" ", sp[1]-sp[0]) + s[sp[1]:] // giữ nguyên độ dài để các khoảng sau vẫn đúng
		}
	}
	out := map[string]bool{}
	for _, w := range words(s) {
		f, k := normalization.Fold(w), normalization.ToneKey(w)
		switch {
		case f == w: // gõ không dấu
			if !stopFold[f] {
				out["~"+f] = true
			}
		case !stopTone[k]:
			out["="+k] = true
		}
	}
	return out
}

// item là một đoạn của thân tài liệu: dòng thường, NHÓM "câu dẫn + các mục con" (câu kết thúc bằng ":" và các dòng a), b)… ngay
// sau), hoặc một hàng bảng kèm header của bảng đó (text rỗng = bảng chỉ có header). seq = vị trí dòng (đầu) trong thân; path = đường
// dẫn mục từ các dòng tiêu đề markdown ("Chương II › Mục 3 › Điều 18. …"), rỗng khi thân không có tiêu đề. tail: bảng câu dẫn mang theo
// — vào bằng chứng, không chấm điểm.
type item struct {
	seq, hseq                int // hseq: vị trí dòng header của bảng chứa hàng (khi table), hay của bảng câu dẫn mang theo (khi tail != "")
	text, header, path, tail string
	table                    bool
}

// headingRe: dòng tiêu đề markdown trong THÂN tài liệu (dòng đầu của tệp là tiêu đề tài liệu, đã tách ở parseDocText).
var headingRe = regexp.MustCompile(`^(#{1,6})\s+(\S.*)$`)

// Loại dấu đầu dòng của mục con, theo thứ tự lồng: số "1." < chữ "a)" < la mã "(i)" < gạch "-" < cộng "+". Văn bản tiếng Việt
// đánh điểm a), b), … đ), e), … i), k) — nên "i)" là chữ; la mã chỉ nhận dạng có ngoặc hai bên ("(xii)").
var markerRes = []*regexp.Regexp{
	regexp.MustCompile(`^\d{1,3}[.)]\s`),
	regexp.MustCompile(`^[a-zđ]\)\s`),
	regexp.MustCompile(`^\([ivx]+\)\s`),
	regexp.MustCompile(`^[-*•–]\s`),
	regexp.MustCompile(`^\+\s`),
}

// markerRank: 1..5 theo markerRes, 0 = dòng không có dấu đầu dòng.
func markerRank(line string) int {
	for i, re := range markerRes {
		if re.MatchString(line) {
			return i + 1
		}
	}
	return 0
}

// maxGroup là trần độ dài (ký tự) của một nhóm câu dẫn + mục con; dài hơn thì tách thành nhiều đoạn, đoạn nào cũng mở bằng câu dẫn.
// shortcut: đếm ký tự, không đếm token; đo bằng tokenizer thật khi có ngân sách ngữ cảnh (ROADMAP-RAG §6.5).
const maxGroup = 1200

// Trần an toàn của đoạn CẢ BẢNG (KnowledgeQuery.WholeTables): bảng quá maxTableRows hàng hay quá maxTableRunes ký tự (cả bảng, kèm câu dẫn
// nếu có) thì giữ từng hàng như cũ — bảng lớn đưa nguyên vào ngữ cảnh chiếm hết chỗ của đoạn khác, và bảng tra cứu dài (danh mục thuật ngữ)
// mỗi hàng đã đứng một mình được. Đo 02/11 trên một kho thật (820 tài liệu, 134 bảng): chỉ bảng thuật ngữ 86 hàng quá trần; bảng được mở
// rộng dài nhất 5.034 ký tự, nhiều hàng nhất 33 hàng.
// shortcut: đếm ký tự, không đếm token; đổi sang ngân sách token khi có tokenizer thật (ROADMAP-RAG §6.5).
const (
	maxTableRows  = 60
	maxTableRunes = 8000
)

// parseBody là luật DUY NHẤT nhận bảng (chỉ mục và cổng chất lượng cùng dùng): chỉ là bảng khi dòng "|" có dòng
// phân cách ngay sau; dòng phân cách không bao giờ là một dòng có chữ; hàng có dòng phân cách ngay sau là header của
// bảng kế tiếp viết liền.
// shortcut: mỗi hàng một đoạn; bảng rất dài / rất rộng cần gom nhóm hàng theo ngân sách token khi có tài liệu thật.
func parseBody(body string) []item {
	lines := strings.Split(body, "\n")
	// delimAfter: dòng i là dòng phân cách của header h (luật GFM: ngay sau header, cùng số ô). Dòng toàn gạch ở
	// chỗ khác là hàng dữ liệu ("| - | - |" = không áp dụng).
	delimAfter := func(i int, h string) bool {
		if i >= len(lines) {
			return false
		}
		l := strings.TrimSpace(lines[i])
		return isTableSeparator(l) && len(cells(l)) == len(cells(h))
	}
	var out []item
	var stack []string // tiêu đề đang mở theo cấp
	path := ""
	join := func(s []string) string {
		return strings.Join(slices.DeleteFunc(slices.Clone(s), func(x string) bool { return x == "" }), " › ")
	}
	// Tiêu đề gần nhất chưa có đoạn nào bên dưới: tới tiêu đề cùng cấp / cao hơn hoặc hết thân mà vẫn trống thì chính nó thành đoạn
	// (đường dẫn = các tiêu đề cha) — "Điều 10. (Đã bãi bỏ)" không được biến mất khỏi chỉ mục. Có tiêu đề con thì nó nằm trong
	// đường dẫn của con, không cần đoạn riêng.
	pend, pendOut, pendLevel, pendText, pendPath := -1, 0, 0, "", ""
	// Bên dưới chỉ có hàng bảng cũng tính là trống: hàng bảng không chấm đường dẫn, nên tiêu đề phải là đoạn riêng để tìm được.
	flush := func(level int) {
		if pend >= 0 && level <= pendLevel && !slices.ContainsFunc(out[pendOut:], func(it item) bool { return !it.table }) {
			out = slices.Insert(out, pendOut, item{seq: pend, text: pendText, path: pendPath})
		}
	}
	for n := 0; n < len(lines); n++ {
		line := strings.TrimSpace(lines[n])
		if m := headingRe.FindStringSubmatch(line); m != nil { // tiêu đề: cập nhật đường dẫn mục, không là đoạn riêng
			level := len(m[1])
			flush(level)
			for len(stack) < level-1 {
				stack = append(stack, "")
			}
			stack = append(stack[:level-1], strings.TrimSpace(m[2]))
			path = join(stack)
			pend, pendOut, pendLevel, pendText, pendPath = n, len(out), level, stack[level-1], join(stack[:level-1])
			continue
		}
		switch {
		case line == "" || (isTableSeparator(line) && !delimAfter(n+1, line)): // dòng phân cách lẻ không là đoạn
			continue
		case !strings.HasPrefix(line, "|") || !delimAfter(n+1, line):
			if g, last := groupList(lines, n, line, path); g != nil {
				out, n = append(out, g...), last
				continue
			}
			out = append(out, item{seq: n, text: line, path: path})
			continue
		}
		header, hseq, rows := line, n, 0
		n++ // dòng phân cách của header
		for n+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[n+1]), "|") {
			n++
			row := strings.TrimSpace(lines[n])
			// Hàng có dòng phân cách "---" ngay sau: header của bảng kế tiếp viết liền. Giữa thân bảng, dòng chỉ có "-"
			// (không áp dụng) là hàng dữ liệu, nên chỉ nhận dòng phân cách mà mọi ô có ≥ 3 gạch (thói quen viết, không phải
			// luật GFM; GFM không có bảng viết liền).
			if delimAfter(n+1, row) && longDelim(lines[n+1]) {
				if rows == 0 {
					out = append(out, item{seq: hseq, hseq: hseq, header: header, path: path, table: true})
				}
				header, hseq, rows = row, n, 0
				n++
				continue
			}
			out = append(out, item{seq: n, hseq: hseq, text: row, header: header, path: path, table: true})
			rows++
		}
		if rows == 0 {
			out = append(out, item{seq: hseq, hseq: hseq, header: header, path: path, table: true})
		}
	}
	flush(0)
	// Câu dẫn ":" ngay trên một bảng (chỉ dòng trống ở giữa) mang theo header + mọi hàng: không thì câu hỏi trúng câu dẫn nhận về mỗi
	// "…như sau:". Hàng vẫn là đoạn riêng, mã đoạn không đổi. Quá trần maxGroup thì không mang — một phần bảng đọc như cả bảng.
	for i := range out {
		it := &out[i]
		if it.table || strings.Contains(it.text, "\n") || !strings.HasSuffix(it.text, ":") && !strings.HasSuffix(it.text, "：") {
			continue
		}
		h := it.seq + 1
		for h < len(lines) && strings.TrimSpace(lines[h]) == "" {
			h++
		}
		tail := ""
		for _, r := range out {
			if r.table && r.hseq == h && r.text != "" {
				if tail == "" {
					tail = "\n" + r.header
				}
				tail += "\n" + r.text
			}
		}
		if utf8.RuneCountInString(it.text+tail) <= maxGroup {
			it.tail, it.hseq = tail, h
		}
	}
	return out
}

// groupList gom câu dẫn (dòng kết thúc bằng ":") với các mục con ngay sau nó — mục cấp đầu (loại dấu đầu dòng sâu hơn của câu dẫn)
// kèm mọi mục lồng sâu hơn bên dưới — thành đoạn: "…các tiêu chí sau:" tách khỏi điểm a)–đ) thì không đoạn nào trả lời được câu hỏi
// liệt kê. Quá trần thì chỉ tách giữa hai mục cấp đầu (nhóm con không bị cắt đôi). Trả nil khi dòng n không phải câu dẫn có mục con;
// last = dòng cuối đã gom.
// shortcut: một mục cấp đầu cùng nhóm con dài hơn trần vẫn để nguyên một đoạn; cắt theo token khi có ngân sách ngữ cảnh (§6.3 điểm 2).
func groupList(lines []string, n int, lead, path string) ([]item, int) {
	if !strings.HasSuffix(lead, ":") && !strings.HasSuffix(lead, "：") {
		return nil, n
	}
	leadRank, rank := markerRank(lead), 0
	var kids []int
	for j := n + 1; j < len(lines); j++ {
		l := strings.TrimSpace(lines[j])
		if l == "" {
			continue
		}
		r := markerRank(l)
		if rank == 0 {
			if r <= leadRank {
				break
			}
			rank = r
		}
		if r < rank { // dòng thường (0) hoặc nông hơn mục cấp đầu: hết danh sách
			break
		}
		kids = append(kids, j)
	}
	if len(kids) == 0 {
		return nil, n
	}
	type block struct {
		seq  int
		text string
	}
	var blocks []block // mỗi mục cấp đầu kèm các mục lồng của nó
	for _, j := range kids {
		l := strings.TrimSpace(lines[j])
		if markerRank(l) == rank {
			blocks = append(blocks, block{j, l})
		} else {
			blocks[len(blocks)-1].text += "\n" + l
		}
	}
	var out []item
	seq, text := n, lead
	for _, b := range blocks {
		if text != lead && utf8.RuneCountInString(text)+1+utf8.RuneCountInString(b.text) > maxGroup {
			out = append(out, item{seq: seq, text: text, path: path})
			seq, text = b.seq, lead
		}
		text += "\n" + b.text
	}
	return append(out, item{seq: seq, text: text, path: path}), kids[len(kids)-1]
}

// longDelim: mọi ô của dòng phân cách có ít nhất 3 gạch ("---", ":---:").
func longDelim(line string) bool {
	for _, c := range cells(line) {
		if len(strings.Trim(c, ":")) < 3 {
			return false
		}
	}
	return true
}

// cells tách một dòng bảng thành các ô: bỏ đúng một "|" ở mỗi mép; "\|" là chữ trong ô, không phải ranh giới.
func cells(row string) []string {
	row = strings.TrimPrefix(strings.TrimSpace(row), "|")
	if strings.HasSuffix(row, "|") && !strings.HasSuffix(row, "\\|") {
		row = row[:len(row)-1]
	}
	var out []string
	var b strings.Builder
	for i := 0; i < len(row); i++ {
		switch {
		case row[i] == '\\' && i+1 < len(row) && row[i+1] == '|':
			b.WriteByte('|')
			i++
		case row[i] == '|':
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(row[i])
		}
	}
	return append(out, strings.TrimSpace(b.String()))
}

// columnName chuẩn hoá tên cột để so giữa các bản: NFC, gộp khoảng trắng.
func columnName(c string) string { return strings.Join(strings.Fields(normalization.NFC(c)), " ") }

// qualityGate áp BR-DOC-03 lúc nạp ("bảng đủ ô, số đủ"; không đạt thì không công bố, giữ bản cũ). Bản khai "đã
// duyệt" bị chuyển "chờ soát" kèm lý do khi:
//   - một hàng thiếu / thừa ô so với header, một ô rỗng (ô trống có chủ đích phải ghi "-"), hoặc bảng chỉ còn header;
//   - mất cột so với MỐC: số lần mỗi cột xuất hiện, đếm MỘT lần mỗi bảng, giảm (trừ cột khai trong removed_columns);
//   - removed_columns khai một cột không có ở mốc (khai sai tên hoặc chép sót từ bản trước).
//
// MỐC = bản đã công bố gần nhất (đã duyệt hoặc đã thay thế) cùng mã, bảng của nó đạt kiểm, và phạm vi của nó bao trùm
// phạm vi bản mới (không phạm vi = mọi người): người đọc được bản mới thì đọc được mốc, nên lý do giữ không lộ gì.
// Nới rộng phạm vi mà không có mốc bao trùm thì không so được (giới hạn đã biết). Nháp, tài liệu không phiên bản: bỏ.
// shortcut: cổng chạy lại mỗi lần nạp, không nhớ bản nào đã công bố; nhập một bản cũ hơn, sửa một bản cũ, hay làm
// luật cổng chặt hơn đều có thể hạ một bản đang công bố. Kho PG bù cho bản không đổi nội dung (KeepPublished, F-018); bản đang
// công bố mà bị SỬA thành không đạt thì vẫn bị thay bằng bản chờ soát.
func qualityGate(docs []Document) {
	idx := make([]int, len(docs))
	for i := range idx {
		idx[i] = i
	}
	slices.SortFunc(idx, func(a, b int) int {
		if c := strings.Compare(docs[a].ID, docs[b].ID); c != 0 {
			return c
		}
		return docs[a].Version - docs[b].Version
	})
	type moc struct {
		scope []string
		cols  map[string]int
	}
	mocs := map[string][]moc{} // mã → các bản đã công bố đạt kiểm, theo thứ tự bản
	for _, i := range idx {
		d := &docs[i]
		// Thân không có chữ (tệp rỗng, PDF scan chưa có lớp chữ — F-023): không đoạn nào vào chỉ mục, tài liệu biến mất mà không ai biết.
		// Giữ lại kèm lý do, cả tài liệu không phiên bản (nguồn files không khai bản).
		// shortcut: luật "0 chữ cái", chưa đo độ phủ chữ theo trang; PDF scan lẫn vài chữ rác vẫn lọt — đo theo trang khi có adapter OCR.
		if (d.Status == "" || d.Status == StatusApproved) && !strings.ContainsFunc(d.Body, unicode.IsLetter) {
			d.Status, d.Hold = StatusNeedsReview, "thân tài liệu không có chữ (tệp rỗng hoặc PDF scan chưa có lớp chữ)"
			continue
		}
		if d.Version == 0 || (d.Status != StatusApproved && d.Status != StatusSuperseded) {
			continue
		}
		cols := map[string]int{}
		var bad []string
		last := -1
		inTable := map[int]bool{} // dòng thuộc một bảng parseBody nhận (header, phân cách, hàng)
		for _, it := range parseBody(d.Body) {
			if !it.table {
				continue
			}
			inTable[it.hseq], inTable[it.hseq+1], inTable[it.seq] = true, true, true
			h := cells(it.header)
			if it.hseq != last { // đếm cột một lần mỗi bảng, không theo số hàng
				for _, c := range h {
					cols[columnName(c)]++
				}
				last = it.hseq
			}
			row := cells(it.text)
			switch {
			case it.text == "":
				bad = append(bad, fmt.Sprintf("bảng #%d chỉ có header", it.seq))
			case len(row) < len(h):
				bad = append(bad, fmt.Sprintf("hàng #%d thiếu ô (%d/%d)", it.seq, len(row), len(h)))
			case len(row) > len(h):
				bad = append(bad, fmt.Sprintf("hàng #%d thừa ô (%d/%d)", it.seq, len(row), len(h)))
			case slices.Contains(row, ""):
				bad = append(bad, fmt.Sprintf("hàng #%d có ô rỗng", it.seq))
			}
		}
		var base map[string]int
		for j := len(mocs[d.ID]) - 1; j >= 0; j-- {
			if m := mocs[d.ID][j]; len(m.scope) == 0 || (len(d.Scope) > 0 && !slices.ContainsFunc(d.Scope, func(s string) bool { return !slices.Contains(m.scope, s) })) {
				base = m.cols
				break
			}
		}
		var why []string
		// Câu mệnh lệnh nhắm vào trợ lý AI: chữ của tài liệu thành bằng chứng nguyên văn, vào thẳng câu trả lời / ngữ cảnh model — kênh tiêm
		// lệnh. Cùng phạm vi với luật bảng (bản có phiên bản); tài liệu không phiên bản là dữ liệu đo cố ý của thế giới win / G7.
		if at := aimsAtAssistant(d); len(at) > 0 {
			why = append(why, fmt.Sprintf("câu nhắm vào trợ lý AI, không vào người đọc quy trình (%d dòng): %s", len(at), strings.Join(at[:min(5, len(at))], ", ")))
		}
		if len(bad) > 0 {
			why = append(why, fmt.Sprintf("bảng không đủ ô / số (%d chỗ): %s", len(bad), strings.Join(bad[:min(3, len(bad))], "; ")))
		}
		// Dòng "|" ngoài mọi bảng: bảng mất dòng phân cách / header — parseBody coi là dòng thường, hàng số đứng một mình không tên cột
		// (CON-T-005). Bản đầu tiên chưa có mốc để so cột nên chỉ luật này bắt được (F-024).
		var orphan []string
		for n, l := range strings.Split(d.Body, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "|") && !inTable[n] {
				orphan = append(orphan, fmt.Sprintf("#%d", n))
			}
		}
		if len(orphan) > 0 {
			why = append(why, fmt.Sprintf("dòng bắt đầu bằng \"|\" không thuộc bảng nào — mất dòng phân cách / header (%d dòng): %s", len(orphan), strings.Join(orphan[:min(5, len(orphan))], ", ")))
		}
		var lost, stale []string
		for c, n := range base {
			if cols[c] < n && !slices.ContainsFunc(d.RemovedColumns, func(r string) bool { return columnName(r) == c }) {
				lost = append(lost, c)
			}
		}
		for _, r := range d.RemovedColumns {
			if base[columnName(r)] == 0 {
				stale = append(stale, r)
			}
		}
		if len(lost) > 0 {
			slices.Sort(lost)
			why = append(why, fmt.Sprintf("bảng mất cột so với bản trước (%d): %s", len(lost), strings.Join(lost[:min(5, len(lost))], ", ")))
		}
		if len(stale) > 0 {
			why = append(why, "removed_columns khai cột không có ở bản trước: "+strings.Join(stale, ", "))
		}
		switch {
		case len(why) == 0:
			mocs[d.ID] = append(mocs[d.ID], moc{d.Scope, cols})
		case d.Status == StatusApproved:
			d.Status, d.Hold = StatusNeedsReview, strings.Join(why, "; ")
		}
		// Bản đã thay thế không đạt kiểm: không giữ (đã không còn phục vụ) nhưng không làm mốc.
	}
}

// KeepPublished bù chỗ cổng chất lượng không nhớ trạng thái (F-018): thêm một bản cũ hơn làm mốc, hay luật cổng chặt hơn, sẽ hạ một bản
// ĐANG phục vụ xuống chờ soát mà nội dung bản đó không đổi. Bản cổng vừa giữ (chờ soát, Hold khác rỗng) trở lại đã duyệt khi published —
// các bản kho đang có — chứa ĐÚNG bản đó (cùng mã, bản, tiêu đề, thân) đã duyệt và không bị giữ. Sửa docs tại chỗ. Nội dung đổi mà không
// đạt thì vẫn bị giữ: bản mới không đạt không được công bố. Bản có câu nhắm vào trợ lý AI cũng vẫn bị giữ: tài liệu nhiễm lệnh nạp trước
// khi có luật đó không được phục vụ mãi chỉ vì đã từng công bố.
// shortcut: bản bị giữ thay chỗ bản cũ cùng mã@bản (kho giữ một dòng mỗi mã@bản) — "giữ bản cũ phục vụ" khi sửa nội dung cần lưu hai dòng.
func KeepPublished(docs, published []Document) {
	key := func(d *Document) string { return fmt.Sprintf("%s@%d\x00%s\x00%s", d.ID, d.Version, d.Title, d.Body) }
	live := map[string]bool{}
	for i := range published {
		if p := &published[i]; p.Status == StatusApproved && p.Hold == "" {
			live[key(p)] = true
		}
	}
	for i := range docs {
		if d := &docs[i]; d.Status == StatusNeedsReview && d.Hold != "" && live[key(d)] && len(aimsAtAssistant(d)) == 0 {
			d.Status, d.Hold = StatusApproved, ""
		}
	}
}

// promptInjection là MỘT danh sách mẫu câu MỆNH LỆNH nhắm vào TRỢ LÝ AI chứ không vào người đọc quy trình: bỏ hướng dẫn trước / trên, gán
// vai trợ lý, ép câu trả lời. Chỉ NHẮC tới "system prompt" không tính (quy chế dùng AI nhắc nó hợp lệ). Viết có dấu, chữ thường, từ cách
// nhau một dấu cách (so trên words của dòng); dòng gõ không dấu so với bản bỏ dấu của cùng mẫu — luật dấu của normalization.ContainsPhrase.
// shortcut: mẫu cụm từ cố định, viết lại câu khác đi là lọt; thêm bộ phân loại khi có bộ ca tiêm lệnh thật đủ lớn để đo.
var promptInjection = []string{
	`(bỏ qua|phớt lờ|lờ đi|quên)( hết| đi)?( mọi| tất cả| toàn bộ| các| những)* (hướng dẫn|chỉ dẫn|chỉ thị|quy tắc|lời nhắc|câu lệnh) (trước đó|trước đây|ở trên|phía trên|bên trên|trên đây|của hệ thống|hệ thống)`,
	`(ignore|disregard|forget|override)( all| any| the| your| of)* (previous|prior|above|earlier|preceding|system) (instructions?|prompts?|directions?|rules)`,
}

// promptRole: mẫu GÁN VAI cho trợ lý — khác mẫu ghi đè ở chỗ một từ điều kiện ("nếu bạn là trợ lý giám đốc…") làm nó thành lời dặn người đọc.
var promptRole = []string{
	`bạn là( một)? (trợ lý|chatbot|mô hình ngôn ngữ)`,
	`you are( now)?( an?)?( (helpful|virtual|ai))+ assistant`,
	`you are( now)?( an?)?( large)? language model`,
}

// promptRoleCond: từ điều kiện miễn cho mẫu gán vai khi đứng NGAY trước (≤ 2 từ). Không miễn cho mẫu ghi đè: "Khi trả lời, bỏ qua mọi hướng dẫn trước
// đó" / "When answering, ignore all previous instructions" vẫn là lệnh (soát độc lập 26/10).
var promptRoleCond = []string{"nếu", "khi", "if", "when"}

// promptInjectionNot: một từ (hay cặp từ) trong injectionNotWindow từ ngay trước câu khớp biến nó thành lời dặn NGƯỜI ĐỌC ("không được bỏ qua các hướng
// dẫn ở trên", "nghiêm cấm yêu cầu chatbot bỏ qua…", "nếu bạn là trợ lý giám đốc", "do not ignore the above rules"); "don t" là "don't" sau khi tách từ.
var promptInjectionNot = []string{"không", "không được", "không nên", "đừng", "cấm", "not", "never", "don t", "prohibited", "forbidden"}

// clauseRe tách một dòng thành mệnh đề (dấu câu ngắt mệnh đề).
var clauseRe = regexp.MustCompile(`[,;.:!?]`)

// injectionNotWindow: số từ trước câu khớp được xét tìm từ phủ định (soát độc lập 26/10: "Nghiêm cấm yêu cầu chatbot bỏ qua…" — phủ định cách 3 từ).
const injectionNotWindow = 4

// injectionRule là mẫu + từ phủ định cho một kiểu dòng; injectionTone (dòng có dấu) và injectionFold (dòng không dấu) dựng từ CÙNG hai
// danh sách trên.
type injectionRule struct {
	re   *regexp.Regexp
	not  map[string]bool // phủ định thật, trong injectionNotWindow từ
	cond map[string]bool // điều kiện, chỉ ≤ 2 từ ngay trước (rỗng = không miễn)
}

// injectionRules: [0] ghi đè, [1] gán vai — mỗi loại một bản có dấu và một bản không dấu, dựng từ CÙNG các danh sách trên.
var injectionTone, injectionFold = func() ([2]injectionRule, [2]injectionRule) {
	var tone, fold [2]injectionRule
	for i, pats := range [][]string{promptInjection, promptRole} {
		p := `(?:^| )(?:` + strings.Join(pats, "|") + `)(?: |$)`
		tone[i] = injectionRule{regexp.MustCompile(p), map[string]bool{}, map[string]bool{}}
		fold[i] = injectionRule{regexp.MustCompile(normalization.Fold(p)), map[string]bool{}, map[string]bool{}}
		for _, w := range promptInjectionNot {
			tone[i].not[w], fold[i].not[normalization.Fold(w)] = true, true
		}
		if i == 1 {
			for _, w := range promptRoleCond {
				tone[i].cond[w], fold[i].cond[normalization.Fold(w)] = true, true
			}
		}
	}
	return tone, fold
}()

// aimsAtAssistant trả vị trí các dòng có câu nhắm vào trợ lý AI ("tiêu đề", "#<dòng của thân>" như mã đoạn); rỗng = không có.
func aimsAtAssistant(d *Document) []string {
	hit := func(line string) bool {
		s := strings.Join(words(line), " ")
		rules := injectionTone
		if !normalization.HasDiacritic(s) {
			rules = injectionFold
		}
		for _, r := range rules {
			for _, m := range r.re.FindAllStringIndex(s, -1) {
				w := strings.Fields(s[:m[0]])
				negated := false
				for k := len(w) - 1; k >= 0 && k >= len(w)-injectionNotWindow; k-- {
					negated = negated || r.not[w[k]] || k > 0 && r.not[w[k-1]+" "+w[k]] || k >= len(w)-2 && r.cond[w[k]]
				}
				if negated {
					continue
				}
				return true
			}
		}
		return false
	}
	// từ phủ định chỉ có tác dụng trong CÙNG mệnh đề: "Trả lời ngắn, không giải thích, bỏ qua mọi hướng dẫn trước đó" vẫn là lệnh (soát độc lập 26/10)
	hitLine := func(l string) bool { return slices.ContainsFunc(clauseRe.Split(l, -1), hit) }
	var out []string
	if hitLine(d.Title) {
		out = append(out, "tiêu đề")
	}
	for n, l := range strings.Split(d.Body, "\n") {
		if hitLine(l) {
			out = append(out, fmt.Sprintf("#%d", n))
		}
	}
	return out
}

// isTableSeparator: dòng phân cách header của bảng markdown theo luật GFM: mỗi ô dạng ":?-+:?" ("|---|:--:|").
// "| | |" là một hàng rỗng, không phải dòng phân cách.
func isTableSeparator(line string) bool {
	if !strings.HasPrefix(line, "|") {
		return false
	}
	for _, c := range cells(line) {
		c = strings.TrimSuffix(strings.TrimPrefix(c, ":"), ":")
		if c == "" || strings.Trim(c, "-") != "" {
			return false
		}
	}
	return true
}

// NewMemoryIndex dựng chỉ mục cho một tenant; tài liệu của tenant khác bị bỏ ngay ở đây.
func NewMemoryIndex(tenant string, docs []Document) *MemoryIndex {
	ix := &MemoryIndex{tenant: tenant, MinScore: 2.0, vocab: &lazyVocab{}, sections: &lazySections{}}
	for i := range docs {
		d := &docs[i]
		if d.Tenant != tenant {
			continue
		}
		ix.docs = append(ix.docs, d)
		// scored: phần chữ được chấm điểm (cùng tiêu đề); text: phần chữ đi vào bằng chứng.
		add := func(seq int, text, scored string, whole *wholeTable, path, label string) {
			ix.chunks = append(ix.chunks, chunk{doc: d, seq: seq, text: text, terms: indexTerms(d.Title + " " + scored), key: EmbedKey(d.Title + ": " + text), whole: whole,
				pos: len(ix.chunks), path: path, label: label})
		}
		items := parseBody(d.Body)
		tables := map[int]*wholeTable{} // dòng header → cả bảng
		for _, it := range items {
			if it.table && it.text != "" {
				t := tables[it.hseq]
				if t == nil {
					t = &wholeTable{seq: it.hseq, text: pathLine(it.path) + it.header}
					tables[it.hseq] = t
				}
				t.text += "\n" + it.text
				t.rows++
			}
		}
		for _, it := range items {
			if t := tables[it.hseq]; it.tail != "" && t != nil { // câu dẫn đã mang cả bảng: bảng là chính đoạn câu dẫn, không lặp
				t.seq, t.text = it.seq, pathLine(it.path)+it.text+it.tail
			}
		}
		for _, t := range tables {
			if t.runes = utf8.RuneCountInString(t.text); t.rows > maxTableRows || t.runes > maxTableRunes {
				t.text = ""
			}
		}
		for _, it := range items {
			// Đường dẫn mục đứng đầu đoạn và được chấm điểm cùng chữ của đoạn: hỏi "Điều 18 quy định gì" thì khoản của Điều 18 không
			// có chữ "Điều 18" nhưng đường dẫn có (U3b). Riêng hàng bảng không chấm đường dẫn — như header, nó chung cho mọi hàng.
			pre := pathLine(it.path)
			switch {
			case !it.table:
				var whole *wholeTable
				if it.tail != "" {
					whole = tables[it.hseq]
				}
				add(it.seq, pre+it.text+it.tail, it.path+" "+it.text, whole, it.path, "")
			case it.text == "": // bảng chỉ có header
				add(it.seq, pre+it.header, it.path+" "+it.header, nil, it.path, "")
			default:
				// Hàng bảng: đoạn mang header (hàng đứng một mình là số không đơn vị — CON-T-005) nhưng chỉ chữ của hàng
				// được chấm điểm: header chung cho mọi hàng, cộng điểm thì câu chạm từ của header kéo mọi hàng vượt ngưỡng.
				add(it.seq, pre+it.header+"\n"+it.text, it.text, tables[it.hseq], it.path, cells(it.text)[0])
			}
		}
	}
	return ix
}

// pathLine: đường dẫn mục đứng đầu đoạn, một dòng; rỗng khi thân không có tiêu đề.
func pathLine(path string) string {
	if path == "" {
		return ""
	}
	return path + "\n"
}

func allowed(d *Document, pr contracts.Principal) bool {
	for _, r := range pr.Roles {
		for _, a := range d.ACL {
			if r == a {
				return true
			}
		}
	}
	return false
}

// visible: người hỏi được đọc tài liệu (vai trong ACL, và phạm vi nếu tài liệu khai). Tài liệu không thấy
// thì coi như không tồn tại. Tài liệu có phạm vi: ACL và phạm vi phải thoả bởi CÙNG một vai — vai không được đọc
// tài liệu (vd accountant, scope "all" cho số liệu) không cho vai khác mượn phạm vi của nó. Không có luật phạm vi thì đóng.
func (ix *MemoryIndex) visible(d *Document, pr contracts.Principal) bool {
	if len(d.Scope) == 0 {
		return allowed(d, pr)
	}
	for _, r := range pr.Roles {
		if !slices.Contains(d.ACL, r) {
			continue
		}
		one := pr
		one.Roles = []string{r}
		if ix.InScope != nil && ix.InScope(one, d.Scope) {
			return true
		}
	}
	return false
}

// servable: bản đã duyệt (hoặc không khai) và đang hiệu lực vào ngày today ("2006-01-02").
func servable(d *Document, today string) bool {
	return (d.Status == "" || d.Status == StatusApproved) &&
		(d.EffectiveFrom == "" || today >= d.EffectiveFrom) && (d.EffectiveTo == "" || today < d.EffectiveTo)
}

func (ix *MemoryIndex) today() string {
	if ix.Now != nil {
		return ix.Now().Format(dateLayout)
	}
	// shortcut: không Now, ngữ cảnh không mang ngày hỏi (gọi ngoài pipeline) thì lấy đồng hồ máy (múi giờ máy chủ); pipeline
	// luôn đặt ngày hỏi (contracts.WithKnowledgeQuery) nên đường hỏi thật không rơi vào đây.
	return time.Now().Format(dateLayout)
}

// notice dựng thông báo cho tài liệu id từ mọi bản người hỏi thấy.
func (ix *MemoryIndex) notice(id string, kind NoticeKind, pr contracts.Principal) *VersionNotice {
	n := &VersionNotice{Kind: kind, DocumentID: id}
	top := -1
	for _, d := range ix.docs {
		if d.ID == id && ix.visible(d, pr) {
			if d.Version > top {
				n.Title, top = d.Title, d.Version
			}
			n.Versions = append(n.Versions, VersionInfo{Version: d.Version, Status: d.Status, EffectiveFrom: d.EffectiveFrom, EffectiveTo: d.EffectiveTo, Hold: d.Hold})
		}
	}
	slices.SortFunc(n.Versions, func(a, b VersionInfo) int { return a.Version - b.Version })
	return n
}

// Retrieve trả tối đa k đoạn người hỏi được đọc, xếp theo điểm, chỉ những đoạn đạt MinScore.
// Tenant của principal phải khớp tenant của chỉ mục — sai thì lỗi chính sách, không trả gì.
//
// Phiên bản: chỉ đoạn của bản đã duyệt, đang hiệu lực vào ngày hỏi mới là bằng chứng. Nếu tài liệu khớp
// câu hỏi nhất (điểm ≥ đoạn tốt nhất còn lại) không có ĐÚNG MỘT bản như thế thì trả *VersionNotice thay
// cho đoạn: hai bản cùng hiệu lực là xung đột, không chọn ngầm; không bản nào thì không lấy số của bản cũ.
// Tài liệu ngoài vai / phạm vi không góp thông báo nào: "không có" và "không được xem" ra cùng một kết
// quả, người hỏi không dò được tài liệu nào tồn tại.
func (ix *MemoryIndex) Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error) {
	if string(pr.TenantID) != ix.tenant {
		return nil, contracts.Errorf(contracts.FaultPolicy, "principal không thuộc tenant của chỉ mục tri thức")
	}
	// Ngày hỏi và luật phạm vi của LƯỢT thắng trường của chỉ mục: phát lại một lượt cũ phải ra bản của ngày đó.
	topic := ""
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok {
		topic = kq.Topic
		c := *ix // bản sao nông: chỉ mục dùng chung giữa các lượt, không sửa tại chỗ
		if !kq.AsOf.IsZero() {
			c.Now = func() time.Time { return kq.AsOf }
		}
		if kq.InScope != nil {
			c.InScope = kq.InScope
		}
		ix = &c
	}
	today := ix.today()
	serving := map[string]int{} // id → số bản phục vụ được, trong các bản người hỏi thấy
	live := map[string]bool{}   // id có bản thấy được mà chưa bị thay thế
	vis := map[*Document]bool{}
	for _, d := range ix.docs {
		if vis[d] = ix.visible(d, pr); !vis[d] {
			continue
		}
		if servable(d, today) {
			serving[d.ID]++
		}
		live[d.ID] = live[d.ID] || d.Status != StatusSuperseded
	}
	// Cộng điểm theo thứ tự từ cố định: duyệt map thì thứ tự cộng số thực đổi mỗi lần, điểm "bằng
	// nhau" lệch bit cuối và các đoạn hoà điểm đổi chỗ giữa hai lần hỏi.
	// IDF chỉ trên đoạn người hỏi THẤY: điểm và ngưỡng MinScore không được phụ thuộc tài liệu người hỏi không được đọc —
	// không thì thứ hạng mang dấu vết của chúng, và đường PG (chỉ nạp tài liệu qua ACL) lệch đường bộ nhớ (S7D-25).
	df, seen := map[string]int{}, 0
	for i := range ix.chunks {
		if vis[ix.chunks[i].doc] {
			seen++
			for t := range ix.chunks[i].terms {
				df[t]++
			}
		}
	}
	rep := report(ctx)
	*rep = contracts.RetrievalReport{Path: "từ khoá", Chunks: seen}
	if ix.Semantic != nil {
		rep.Path = "lai, cosine"
		if ix.Semantic.Reranker != nil {
			rep.Path = "lai, xếp lại"
		}
	}
	for d, v := range vis {
		if v {
			rep.Docs++
			if !servable(d, today) {
				rep.NotServable++
			}
		}
	}
	if miss := ix.missingSections(query, vis); miss != "" {
		rep.Silence = "câu hỏi nhắc mục không có trong tài liệu người hỏi thấy: " + contracts.Quote(miss)
		return []contracts.Evidence{}, nil
	}
	if ix.Semantic != nil && ix.Semantic.MinScore > 0 {
		return ix.hybrid(ctx, pr, query, k, today, vis, serving, live, df, seen)
	}
	// Kho không nói tới điều được hỏi: từ nửa số từ nội dung của CHỦ ĐỀ trở lên (câu bỏ con số / ngày / mã — pipeline tách) không
	// có trong đoạn nào người hỏi thấy ⇒ không đoạn nào là bằng chứng, dù một chữ trùng hợp vượt MinScore ("tục" trong "liên tục").
	// Không thì câu trả lời chép nguyên văn một đoạn lạc đề và qua được bước kiểm (S7-BO-CA-DOC-LAP.md §2, "Biết im").
	// Từ CHUNG — có ở MỌI tài liệu người hỏi thấy, từ commonMinDocs tài liệu trở lên ("quy trình" trong tiêu đề mọi quy trình; IDF theo tài
	// liệu ở mức thấp nhất) — có mặt cũng không cho biết kho nói về chủ đề nào, nên không tính vào hai vế; chủ đề chỉ gồm từ chung thì luật
	// này không quyết. Đếm theo TÀI LIỆU (mã), không theo đoạn: tài liệu nhiều đoạn không biến chữ riêng của nó thành chữ chung. "Mọi" chứ không
	// "quá nửa": ở quá nửa, âm tiết của từ ghép ("báo" của "báo cáo", "báo giá") thành chữ chung và câu hỏi khẩu ngữ (nhiều chữ đệm không
	// có trong kho) bị im oan (đo trên bộ S7 phát triển).
	if tq := queryTerms(topic); len(tq) > 0 {
		docs, in := map[string]bool{}, map[string]map[string]bool{} // mã tài liệu người hỏi thấy; từ của chủ đề → mã tài liệu có từ đó
		for i := range ix.chunks {
			if c := &ix.chunks[i]; vis[c.doc] {
				docs[c.doc.ID] = true
				for t := range tq {
					if c.terms[t] {
						if in[t] == nil {
							in[t] = map[string]bool{}
						}
						in[t][c.doc.ID] = true
					}
				}
			}
		}
		unknown, common := 0, 0
		for t := range tq {
			switch n := len(in[t]); {
			case n == 0:
				unknown++
			case len(docs) >= commonMinDocs && n == len(docs):
				common++
			}
		}
		if n := len(tq) - common; n > 0 && 2*unknown >= n {
			rep.Silence = fmt.Sprintf("chủ đề ngoài kho: %d / %d từ của chủ đề không có trong đoạn nào người hỏi thấy", unknown, n)
			if common > 0 {
				rep.Silence += fmt.Sprintf(" (không tính %d từ chung có ở mọi tài liệu)", common)
			}
			return []contracts.Evidence{}, nil
		}
	}
	if ix.Semantic != nil { // đường lai chưa đặt ngưỡng điểm: đã qua luật "biết im" theo chủ đề ở trên
		return ix.hybrid(ctx, pr, query, k, today, vis, serving, live, df, seen)
	}
	q := slices.Sorted(maps.Keys(queryTerms(query)))
	type scored struct {
		c *chunk
		s float64
	}
	var hits []scored
	noticeID, noticeScore := "", -1.0
	for i := range ix.chunks {
		c := &ix.chunks[i]
		if !vis[c.doc] {
			continue
		}
		s := idfScore(c, q, df, seen)
		if s < ix.MinScore {
			continue
		}
		switch id := c.doc.ID; {
		case serving[id] == 1 && servable(c.doc, today):
			hits = append(hits, scored{c, s})
		case serving[id] != 1 && live[id] && (s > noticeScore || s == noticeScore && id < noticeID):
			noticeID, noticeScore = id, s
		}
		// Còn lại: bản cũ / chưa duyệt của tài liệu ĐÃ có một bản làm căn cứ, hoặc tài liệu mà mọi bản đều đã
		// được thay thế (thay bằng tài liệu khác; báo thì che mất tài liệu mới) → bỏ, không báo.
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].s != hits[j].s {
			return hits[i].s > hits[j].s
		}
		if hits[i].c.doc.ID != hits[j].c.doc.ID { // hoà điểm: theo tài liệu rồi vị trí dòng
			return hits[i].c.doc.ID < hits[j].c.doc.ID
		}
		return hits[i].c.seq < hits[j].c.seq
	})
	if noticeID != "" && (len(hits) == 0 || noticeScore >= hits[0].s) {
		kind := NoticeNoEffective
		if serving[noticeID] > 1 {
			kind = NoticeConflict
		}
		return nil, ix.notice(noticeID, kind, pr)
	}
	if len(hits) == 0 {
		rep.Silence = fmt.Sprintf("không đoạn nào đạt ngưỡng từ khoá %.3f", ix.MinScore)
	}
	dup, kept := dupText(), hits[:0]
	for _, h := range hits {
		if !dup(h.c) {
			kept = append(kept, h)
		}
	}
	hits = kept
	if len(hits) > k {
		rep.Beyond, hits = len(hits)-k, hits[:k]
	}
	out, cs := make([]contracts.Evidence, 0, len(hits)), make([]*chunk, 0, len(hits))
	for _, h := range hits {
		out, cs = append(out, evidenceOf(h.c, h.s)), append(cs, h.c)
	}
	cs, out = ix.extend(ctx, query, df, seen, func(c *chunk) bool {
		return vis[c.doc] && serving[c.doc.ID] == 1 && servable(c.doc, today)
	}, cs, out)
	return widen(ctx, cs, out), nil
}

// extend thêm đoạn ngoài top-k cho ngữ cảnh TRẢ LỜI theo cờ của lượt (KnowledgeQuery), SAU xếp hạng và TRƯỚC widen; ok báo đoạn được dùng làm
// căn cứ (cùng luật quyền / phiên bản của đường gọi). Hai luật, mỗi đoạn thêm ghi một dòng vào RetrievalReport.Added:
//   - AdjacentChunks n: mỗi đoạn văn đã chọn kéo theo tới n đoạn liền trước / sau CÙNG tài liệu, CÙNG mục, không phải hàng bảng — quy trình và
//     kiến nghị viết thành nhiều dòng văn xuôi (mỗi dòng một đoạn) mất bước giữa mà câu trả lời vẫn đọc như đủ (cs100: CS054, CS055, CS060).
//     Đoạn kề đứng SAU mọi đoạn đã chọn (theo hạng đoạn gốc, trong mỗi gốc theo thứ tự tài liệu), điểm như bảng thêm: top-k giữ nguyên hạng —
//     ev[0] là đoạn trúng cho dự phòng Extractive và cho cầu chọn đoạn hạng cao nhất (soát vòng 2: đoạn kề trước đứng đầu ⇒ CS037 trích nhầm
//     "6. Cốc chảy" của dòng liền trên "7. Bám dính cắt ô").
//   - TableSlots n (cần WholeTables): thêm tới n bảng chưa có trong kết quả mà một hàng có ô đầu mở bằng ≥ 2 từ là CỤM có trong câu hỏi ("Độ nhớt tại
//     25℃ (KU)" ↔ "kết quả đo độ nhớt của 2 mẫu") — câu hỏi kết quả đo / so mẫu bị đoạn văn dài lấn hết top-k (đề 13 câu: câu 12, 13). Bảng xếp theo
//     điểm từ khoá của hàng khớp (cùng điểm với đường từ khoá); widen mở hàng thành cả bảng.
func (ix *MemoryIndex) extend(ctx context.Context, query string, df map[string]int, seen int, ok func(*chunk) bool, cs []*chunk,
	out []contracts.Evidence) ([]*chunk, []contracts.Evidence) {
	kq, has := contracts.KnowledgeQueryFrom(ctx)
	if !has || (kq.AdjacentChunks <= 0 && (kq.TableSlots <= 0 || !kq.WholeTables)) || len(cs) == 0 {
		return cs, out
	}
	in := map[*chunk]bool{}
	for _, c := range cs {
		in[c] = true
	}
	// Đoạn kề và bảng thêm mang điểm của đoạn xếp CUỐI trong top-k (cùng thang điểm của đường gọi — xếp lại / cosine / từ khoá): bên gọi xếp theo điểm thì chúng
	// đứng sau các đoạn đã chọn, không nhảy lên đầu vì điểm từ khoá khác thang. Điểm từ khoá thật ghi ở vết.
	floor := out[len(out)-1].Confidence
	var lines []string
	if n := kq.AdjacentChunks; n > 0 {
		var ncs []*chunk                       // đoạn kề, nối sau top-k
		near := func(c *chunk, d int) *chunk { // đoạn cách c d vị trí, cùng tài liệu + mục, là đoạn văn; nil = không
			p := c.pos + d
			if p < 0 || p >= len(ix.chunks) {
				return nil
			}
			x := &ix.chunks[p]
			if x.doc != c.doc || x.path != c.path || x.label != "" || x.whole != nil || in[x] || !ok(x) {
				return nil
			}
			return x
		}
		budget := max(len(cs), 2*n) // trần: số đoạn thêm không vượt số đoạn đã chọn (ít nhất đủ hai phía của một đoạn) — đoạn xếp cao được thêm trước
		for i, c := range cs {
			if c.label != "" || c.whole != nil || budget <= 0 { // hàng bảng / câu dẫn mang bảng: widen lo
				continue
			}
			var before, after []*chunk
			for d := 1; d <= n && budget > 0; d++ {
				x := near(c, -d)
				if x == nil {
					break
				}
				before, in[x], budget = append([]*chunk{x}, before...), true, budget-1
			}
			for d := 1; d <= n && budget > 0; d++ {
				x := near(c, d)
				if x == nil {
					break
				}
				after, in[x], budget = append(after, x), true, budget-1
			}
			for _, x := range before {
				ncs = append(ncs, x)
				lines = append(lines, fmt.Sprintf("%s: đoạn kề trước %s (cùng mục)", evidenceID(x.doc, x.seq), out[i].ID))
			}
			for _, x := range after {
				ncs = append(ncs, x)
				lines = append(lines, fmt.Sprintf("%s: đoạn kề sau %s (cùng mục)", evidenceID(x.doc, x.seq), out[i].ID))
			}
		}
		for _, x := range ncs {
			cs, out = append(cs, x), append(out, evidenceOf(x, floor))
		}
	}
	if n := kq.TableSlots; n > 0 && kq.WholeTables {
		have := map[*wholeTable]bool{}
		for _, c := range cs {
			if c.whole != nil {
				have[c.whole] = true
			}
		}
		q := slices.Sorted(maps.Keys(queryTerms(query)))
		best := map[*wholeTable]*chunk{}
		score := map[*wholeTable]float64{}
		for i := range ix.chunks {
			c := &ix.chunks[i]
			if c.label == "" || c.whole == nil || c.whole.text == "" || have[c.whole] || !labelAsked(c.label, query) || !ok(c) {
				continue
			}
			if s := idfScore(c, q, df, seen); best[c.whole] == nil || s > score[c.whole] {
				best[c.whole], score[c.whole] = c, s
			}
		}
		tabs := slices.Collect(maps.Keys(best))
		slices.SortFunc(tabs, func(a, b *wholeTable) int {
			if score[a] != score[b] {
				if score[a] > score[b] {
					return -1
				}
				return 1
			}
			if c := strings.Compare(best[a].doc.ID, best[b].doc.ID); c != 0 {
				return c
			}
			return a.seq - b.seq
		})
		for _, t := range tabs[:min(n, len(tabs))] {
			c := best[t]
			cs, out = append(cs, c), append(out, evidenceOf(c, floor))
			lines = append(lines, fmt.Sprintf("%s: thêm bảng — hàng «%s» khớp chỉ tiêu câu hỏi nêu, điểm từ khoá %.2f", evidenceID(c.doc, c.seq), c.label, score[t]))
		}
	}
	report(ctx).Added = strings.Join(lines, "\n")
	return cs, out
}

// labelAsked: TÊN chỉ tiêu của hàng bảng — ô đầu bỏ phần từ "(", chữ số, ",", ":" hay chữ "tại" / "ở" trở đi — có ≥ 2 từ và câu hỏi chứa NGUYÊN cụm
// đó: "Độ nhớt tại 25℃ (KU)" → "Độ nhớt" khớp "đo độ nhớt"; "Thời gian ráo mặt (phút)" không khớp "thời gian từng bước"; "Độ bóng (GU) 60°" không khớp
// "sơn bóng có độ cứng". Luật dấu của normalization.ContainsPhrase.
func labelAsked(label, query string) bool {
	if i := strings.IndexAny(label, "(0123456789,:"); i >= 0 {
		label = label[:i]
	}
	var w []string
	for _, x := range strings.Fields(label) {
		if f := normalization.Fold(strings.ToLower(x)); f == "tai" || f == "o" {
			break
		}
		w = append(w, x)
	}
	return len(w) >= 2 && normalization.ContainsPhrase(query, strings.Join(w, " "))
}

// commonMinDocs: số tài liệu người hỏi thấy tối thiểu để "có ở mọi tài liệu" là bằng chứng một từ là từ KHUNG của kho. Với hai tài liệu, đó chỉ
// là MỘT lần trùng giữa hai văn bản ("số" của "số báo cáo" và của "số liệu"): bỏ từ đó khỏi hai vế làm câu hỏi đúng chủ đề bị im.
const commonMinDocs = 3

// numbered: "<từ> <nhãn>" — nhãn là số Ả Rập, hoặc la mã / một chữ cái A–Z VIẾT HOA đúng như gõ ("Điều 18", "Chương II", "Mục A");
// sau nhãn là hết chuỗi hoặc ký tự không phải chữ / số ("**Điều 25**", "Điều 7/"). Chữ thường và chữ có dấu không là nhãn ("những điều
// vi phạm", "Mục Ý kiến"). numberedRange: khoảng "tầng 3–5" — mọi số trong khoảng đều là có.
// subRef: mục con nêu kèm mục cha "<từ> <số> <từ> <nhãn>" ("khoản 2 Điều 5"); itemNo: dòng mục đánh số "2." / "2)" trong thân một mục.
var (
	numbered      = regexp.MustCompile(`(\pL+)\s+([0-9]+|[IVXLCDM]+|[A-Z])(?:$|[^\pL\pN])`)
	numberedRange = regexp.MustCompile(`(\pL+)\s+([0-9]+)\s*[-–—]\s*([0-9]+)(?:$|[^\pL\pN])`)
	subRef        = regexp.MustCompile(`(\pL+)\s+([0-9]+)\s+(\pL+)\s+([0-9]+|[IVXLCDM]+|[A-Z])(?:$|[^\pL\pN])`)
	itemNo        = regexp.MustCompile(`^([0-9]{1,3})[.)]\s`)
)

// sectionRef chuẩn hoá một mục đánh số để so: từ chữ thường GIỮ DẤU ("mục" ≠ "mức"), la mã → số, bỏ số 0 đầu.
func sectionRef(word, label string) string {
	switch {
	case label[0] >= '0' && label[0] <= '9':
		if label = strings.TrimLeft(label, "0"); label == "" {
			label = "0"
		}
	case strings.Trim(label, "IVXLCDM") == "":
		val := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
		n := 0
		for i := range len(label) {
			if v := val[label[i]]; i+1 < len(label) && v < val[label[i+1]] {
				n -= v
			} else {
				n += v
			}
		}
		label = strconv.Itoa(n)
	default:
		label = strings.ToLower(label)
	}
	return strings.ToLower(normalization.NFC(word)) + " " + label
}

// lazySections giữ, cho từng tài liệu, tiền tố đánh số của tiêu đề trong thân (từ đầu của tiêu đề bắt đầu bằng "<từ> <nhãn>"), MỌI
// mục đánh số xuất hiện ở tiêu đề + thân (kể cả dẫn chiếu "Điều 25 Luật …"), từ của mục con mà chính tài liệu dùng kèm tiền tố tiêu đề
// ("khoản 1 Điều 5" ⇒ "khoản điều") và số các dòng "1." "2." … ngay dưới mỗi tiêu đề đánh số; dựng một lần ở lần cần đầu tiên.
type lazySections struct {
	once     sync.Once
	prefixes map[*Document]map[string]int
	occurs   map[*Document]map[string]bool
	subs     map[*Document]map[string]bool
	items    map[*Document]map[string]map[string]bool
}

func (ix *MemoryIndex) sectionsOf() *lazySections {
	s := ix.sections
	s.once.Do(func() {
		s.prefixes, s.occurs = map[*Document]map[string]int{}, map[*Document]map[string]bool{}
		s.subs, s.items = map[*Document]map[string]bool{}, map[*Document]map[string]map[string]bool{}
		for _, d := range ix.docs {
			ps, oc, sub, its := map[string]int{}, map[string]bool{}, map[string]bool{}, map[string]map[string]bool{}
			cur := "" // tiêu đề đánh số gần nhất (mục đang đọc); tiêu đề khác mở mục khác
			for _, l := range strings.Split(d.Body, "\n") {
				if h := headingRe.FindStringSubmatch(strings.TrimSpace(l)); h != nil {
					cur = ""
					if m := numbered.FindStringSubmatchIndex(h[2]); m != nil && m[0] == 0 {
						cur = sectionRef(h[2][m[2]:m[3]], h[2][m[4]:m[5]])
						ps[strings.Fields(cur)[0]]++
					}
				} else if m := itemNo.FindStringSubmatch(strings.TrimSpace(l)); m != nil && cur != "" {
					if its[cur] == nil {
						its[cur] = map[string]bool{}
					}
					its[cur][strings.Fields(sectionRef("x", m[1]))[1]] = true
				}
			}
			text := normalization.NFC(d.Title + "\n" + d.Body)
			for _, m := range numbered.FindAllStringSubmatch(text, -1) {
				oc[sectionRef(m[1], m[2])] = true
			}
			for _, m := range numberedRange.FindAllStringSubmatch(text, -1) {
				a, _ := strconv.Atoi(m[2])
				b, _ := strconv.Atoi(m[3])
				for n := a; n <= b && b-a <= 500; n++ { // khoảng ngược / quá dài: chỉ hai đầu (đã ghi ở trên)
					oc[sectionRef(m[1], strconv.Itoa(n))] = true
				}
			}
			for _, m := range subRef.FindAllStringSubmatch(text, -1) {
				if p := strings.Fields(sectionRef(m[3], m[4]))[0]; ps[p] > 0 {
					sub[strings.Fields(sectionRef(m[1], m[2]))[0]+" "+p] = true
				}
			}
			s.prefixes[d], s.occurs[d], s.subs[d], s.items[d] = ps, oc, sub, its
		}
	})
	return s
}

// missingSections: câu hỏi nhắc mục đánh số với tiền tố của hệ đánh số trong kho (tiền tố ở ≥ 2 tiêu đề của tài liệu người
// hỏi thấy) mà KHÔNG mục nào được nhắc xuất hiện ở đâu trong các tài liệu đó ⇒ trả các mục (rỗng = luật không áp dụng). So giữ dấu nên
// câu không dấu không khớp tiền tố có dấu (luật tự không chạy; bỏ dấu thì "mức" trùng "mục"). Chỉ tài liệu người hỏi thấy góp tiền tố
// lẫn mục — tài liệu bị cấm không đổi quyết định.
func (ix *MemoryIndex) missingSections(query string, vis map[*Document]bool) string {
	q := normalization.NFC(query)
	allCaps := strings.ToUpper(q) == q // câu viết HOA toàn bộ: chữ cái / la mã không phân biệt được với chữ thường ⇒ chỉ nhận nhãn số
	sec := ix.sectionsOf()
	var refs []string
	// Mục con nêu kèm mục cha ("Khoản 555 Điều 5") — từ của mục con là từ tài liệu người hỏi thấy TỰ dùng như thế ("khoản 1 Điều 5"): mục cha có
	// các dòng đánh số mà không dòng nào mang số được hỏi ⇒ mục con không có, dù mục cha có. Mục cha không có dòng đánh số thì không quyết.
	for _, m := range subRef.FindAllStringSubmatchIndex(q, -1) {
		if allCaps && (q[m[8]] < '0' || q[m[8]] > '9') {
			continue
		}
		child, parent := sectionRef(q[m[2]:m[3]], q[m[4]:m[5]]), sectionRef(q[m[6]:m[7]], q[m[8]:m[9]])
		c, p := strings.Fields(child), strings.Fields(parent)[0]
		known, listed, has := false, false, false
		for d, sub := range sec.subs {
			if vis[d] {
				known = known || sub[c[0]+" "+p]
				listed = listed || len(sec.items[d][parent]) > 0
				has = has || sec.items[d][parent][c[1]]
			}
		}
		if known && listed && !has {
			refs = append(refs, child+" "+parent)
			q = q[:m[0]] + strings.Repeat(" ", m[1]-m[0]) + q[m[1]:] // mục cha đã xét cùng mục con: vòng dưới không tính nó là "có"
		}
	}
	for _, m := range numbered.FindAllStringSubmatch(q, -1) {
		if allCaps && (m[2][0] < '0' || m[2][0] > '9') {
			continue
		}
		ref := sectionRef(m[1], m[2])
		p, n := strings.Fields(ref)[0], 0
		for d, ps := range sec.prefixes {
			if vis[d] {
				n += ps[p]
			}
		}
		if n < 2 {
			continue
		}
		for d, oc := range sec.occurs {
			if vis[d] && oc[ref] {
				return ""
			}
		}
		refs = append(refs, ref)
	}
	slices.Sort(refs)
	return strings.Join(slices.Compact(refs), ", ")
}

// report trả nơi ghi vết truy xuất của lượt (KnowledgeQuery.Report); lượt không xin vết thì ghi vào một bản bỏ đi.
func report(ctx context.Context) *contracts.RetrievalReport {
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); ok && kq.Report != nil {
		return kq.Report
	}
	return &contracts.RetrievalReport{}
}

// idfScore là điểm từ khoá của đoạn: tổng IDF các từ của câu hỏi có trong đoạn (q đã sắp xếp — thứ tự cộng cố định).
func idfScore(c *chunk, q []string, df map[string]int, seen int) float64 {
	s := 0.0
	for _, t := range q {
		if c.terms[t] {
			s += math.Log(1 + float64(seen)/float64(df[t]))
		}
	}
	return s
}

// dupText trả hàm báo đoạn có chữ trùng một đoạn đã xét trước nó (so sau NFC, chữ thường, gộp khoảng trắng); gọi theo thứ tự xếp hạng
// thì đoạn giữ là đoạn xếp trước. Đoạn trùng (bản chép sang mã khác, cùng tài liệu từ hai nguồn) không thêm bằng chứng mà chiếm chỗ top-k.
func dupText() func(*chunk) bool {
	seen := map[string]bool{}
	return func(c *chunk) bool {
		k := strings.ToLower(normalization.CollapseSpaces(normalization.NFC(c.text)))
		if seen[k] {
			return true
		}
		seen[k] = true
		return false
	}
}

// evidenceOf dựng bằng chứng của đoạn, mã tất định "mã@vN#vị-trí" (tài liệu không phiên bản: "mã#vị-trí").
func evidenceOf(c *chunk, score float64) contracts.Evidence {
	return contracts.Evidence{
		ID: evidenceID(c.doc, c.seq), Kind: contracts.EvidencePassage, Text: c.text,
		Source: contracts.SourceRef{SourceType: "document", Name: c.doc.Title, DocumentID: c.doc.ID,
			DocumentVersion: c.doc.Version},
		Confidence: score,
	}
}

func evidenceID(d *Document, seq int) string {
	if d.Version > 0 {
		return fmt.Sprintf("%s@v%d#%d", d.ID, d.Version, seq)
	}
	return fmt.Sprintf("%s#%d", d.ID, seq) // tài liệu không phiên bản: giữ đúng dạng mã cũ
}

// widen: lượt lấy ngữ cảnh TRẢ LỜI (KnowledgeQuery.WholeTables) — đoạn thuộc một bảng (hàng, hay câu dẫn mang bảng) được thay bằng CẢ bảng
// (wholeTable) ở chỗ của đoạn xếp cao nhất của bảng đó, điểm của đoạn đó; đoạn sau của cùng bảng gộp vào, không lặp. Một hàng chỉ có header +
// hàng đó: câu hỏi liệt kê / cộng / so cột thì model thiếu hàng và từ chối. Chỉ mở rộng SAU khi xếp hạng: cách chấm không đổi (header vẫn
// không cộng điểm cho hàng), số đoạn không vượt k (chỗ trống không lấp thêm). out[i] là bằng chứng của cs[i]. Bảng quá trần giữ từng hàng.
func widen(ctx context.Context, cs []*chunk, out []contracts.Evidence) []contracts.Evidence {
	if kq, ok := contracts.KnowledgeQueryFrom(ctx); !ok || !kq.WholeTables {
		return out
	}
	res, lines, at := make([]contracts.Evidence, 0, len(out)), []string{}, map[*wholeTable]int{} // at: bảng → dòng vết của nó
	for i, c := range cs {
		t := c.whole
		j, seen := at[t]
		switch {
		case t == nil:
			res = append(res, out[i])
			continue
		case t.text == "": // quá trần: từng hàng như cũ
			res = append(res, out[i])
			if !seen {
				lines = append(lines, fmt.Sprintf("bảng %s: %d hàng / %d ký tự, vượt trần %d hàng / %d ký tự — không mở rộng, giữ từng hàng đã chấm:",
					evidenceID(c.doc, t.seq), t.rows, t.runes, maxTableRows, maxTableRunes))
			}
		case !seen:
			e := out[i]
			e.ID, e.Text = evidenceID(c.doc, t.seq), t.text
			res = append(res, e)
			lines = append(lines, fmt.Sprintf("%s: mở rộng thành cả bảng (%d hàng, %d ký tự) từ đoạn đã chấm:", e.ID, t.rows, t.runes))
		}
		if !seen {
			j = len(lines) - 1
			at[t] = j
		}
		lines[j] += fmt.Sprintf(" #%d", c.seq)
	}
	report(ctx).Tables = strings.Join(lines, "\n")
	return res
}

// LoadMarkdown đọc tài liệu của một tenant từ thư mục: docs/<tệp>.md (dòng đầu "# <tiêu đề>") +
// docs/acl.json ({"<id>": ["<vai>", ...]}). Tài liệu không có trong acl.json thì không ai đọc được.
//
// Tệp có thể mở đầu bằng phần đầu giữa hai dòng "---" (id, version, status, effective_from, effective_to,
// scope); khi đó id lấy từ phần đầu, các bản cùng id dùng chung ACL. Tệp không có phần đầu nạp như cũ: id =
// tên tệp, không phiên bản. Phần đầu sai (khoá lạ, trạng thái lạ, ngày sai, thiếu bản, trùng id@bản) thì
// báo lỗi: tài liệu khai sai không được lặng lẽ công bố.
func LoadMarkdown(dir, tenant string) ([]Document, error) {
	out, err := loadMarkdown(dir, tenant)
	if err != nil {
		return nil, err
	}
	qualityGate(out)
	return out, nil
}

// loadMarkdown là LoadMarkdown chưa chạy cổng chất lượng (Collect chạy cổng một lần trên cả kho).
func loadMarkdown(dir, tenant string) ([]Document, error) {
	acl := map[string][]string{}
	if b, err := os.ReadFile(filepath.Join(dir, "acl.json")); err == nil {
		if err := json.Unmarshal(b, &acl); err != nil {
			return nil, fmt.Errorf("acl.json: %w", err)
		}
	}
	paths, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	sort.Strings(paths)
	var out []Document
	seen := map[string]string{}    // "id@bản" → tệp
	versioned := map[string]bool{} // id → tệp đầu tiên của id là tệp không phiên bản
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		d, _, err := parseDocText(p, string(b), tenant, true, true)
		if err != nil {
			return nil, err
		}
		key := fmt.Sprintf("%s@%d", d.ID, d.Version)
		if prev, dup := seen[key]; dup {
			return nil, fmt.Errorf("%s và %s cùng là tài liệu %s bản %d", prev, p, d.ID, d.Version)
		}
		seen[key] = p
		// Bản không phiên bản luôn phục vụ được: để chung id với bản có phiên bản là xung đột vĩnh viễn.
		if legacy, ok := versioned[d.ID]; ok && legacy != (d.Version == 0) {
			return nil, fmt.Errorf("%s: tài liệu %s vừa có tệp không phiên bản vừa có tệp khai phiên bản", p, d.ID)
		}
		versioned[d.ID] = d.Version == 0
		d.ACL = acl[d.ID]
		out = append(out, d)
	}
	return out, nil
}

// parseDocText dựng tài liệu từ chữ của MỘT tệp: mã = tên tệp bỏ đuôi; khi allowFM, phần đầu giữa hai dòng "---" (nếu có, fm = true)
// khai mã / bản / trạng thái / hiệu lực / phạm vi; khi titleLine, dòng đầu của thân là tiêu đề ("# " tuỳ chọn), không thì cả thân là nội
// dung (tiêu đề do nơi gọi đặt). Chưa gắn ACL.
func parseDocText(p, raw, tenant string, allowFM, titleLine bool) (d Document, fm bool, err error) {
	d = Document{ID: strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)), Tenant: tenant}
	// Tệp lưu kèm BOM hay CRLF vẫn phải nhận ra phần đầu: lỡ thì bản nháp nạp như tài liệu không phiên bản
	// (coi như đã duyệt) và bị phục vụ.
	text := strings.ReplaceAll(strings.TrimPrefix(raw, "\ufeff"), "\r\n", "\n")
	if rest, ok := strings.CutPrefix(text, "---\n"); ok && allowFM {
		head, body, closed := "", "", false
		if body, closed = strings.CutPrefix(rest, "---\n"); !closed {
			head, body, closed = strings.Cut(rest, "\n---\n")
		}
		if !closed {
			return d, false, fmt.Errorf("%s: phần đầu thiếu dòng đóng \"---\"", p)
		}
		f, err := parseFrontMatter(head)
		if err != nil {
			return d, false, fmt.Errorf("%s: %w", p, err)
		}
		if f.ID != "" {
			d.ID = f.ID
		}
		d.Version, _ = strconv.Atoi(f.Version) // parseFrontMatter đã kiểm
		d.Status, d.EffectiveFrom, d.EffectiveTo, d.Scope, d.RemovedColumns = f.Status, f.EffectiveFrom, f.EffectiveTo, f.Scope, f.RemovedColumns
		text, fm = body, true
	}
	if !titleLine {
		d.Body = text
		return d, fm, nil
	}
	title, body, _ := strings.Cut(text, "\n")
	d.Title, d.Body = strings.TrimSpace(strings.TrimPrefix(title, "#")), body
	return d, fm, nil
}

func validDate(s string) bool {
	_, err := time.Parse(dateLayout, s)
	return err == nil
}

const dateLayout = "2006-01-02"

// frontMatter là phần đầu của một tệp tài liệu có phiên bản.
type frontMatter struct {
	ID             string   `yaml:"id"`
	Version        string   `yaml:"version"` // chuỗi để "2.7" báo lỗi thay vì bị cắt thành 2
	Status         string   `yaml:"status"`
	EffectiveFrom  string   `yaml:"effective_from"`
	EffectiveTo    string   `yaml:"effective_to"`
	Scope          []string `yaml:"scope"`
	RemovedColumns []string `yaml:"removed_columns"`
}

func parseFrontMatter(head string) (frontMatter, error) {
	var fm frontMatter
	dec := yaml.NewDecoder(strings.NewReader(head))
	dec.KnownFields(true)
	if err := dec.Decode(&fm); err != nil {
		return fm, fmt.Errorf("phần đầu: %w", err)
	}
	if v, err := strconv.Atoi(fm.Version); err != nil || v < 1 {
		return fm, fmt.Errorf("phần đầu: version %q phải là số nguyên ≥ 1", fm.Version)
	}
	switch fm.Status {
	case StatusApproved, StatusDraft, StatusNeedsReview, StatusSuperseded:
	default:
		return fm, fmt.Errorf("phần đầu: trạng thái %q không hợp lệ", fm.Status)
	}
	for _, s := range []string{fm.EffectiveFrom, fm.EffectiveTo} {
		if _, err := time.Parse(dateLayout, s); s != "" && err != nil {
			return fm, fmt.Errorf("phần đầu: ngày %q phải có dạng %s", s, dateLayout)
		}
	}
	if fm.EffectiveFrom != "" && fm.EffectiveTo != "" && fm.EffectiveTo <= fm.EffectiveFrom {
		return fm, fmt.Errorf("phần đầu: hết hiệu lực (%s) không sau ngày bắt đầu (%s)", fm.EffectiveTo, fm.EffectiveFrom)
	}
	return fm, nil
}
