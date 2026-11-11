package main

// Lượt có tệp ở phòng EAIS: ngoài chữ tệp, cầu lấy đoạn tài liệu ĐÃ NẠP (EAIS POST /v1/evidence — cùng token, cùng quyền đọc như /v1/ask) cho từng
// câu hỏi trong tệp và câu gọi bot, rồi đưa model kèm tên nguồn. Không có bước này thì model chỉ thấy tệp và nói "tệp không có TDS" trong khi kho có.
// Lỗi / hết giờ ở một câu: bỏ câu đó, lượt vẫn đi tiếp với tệp (log số câu lỗi).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	maxKhoQueries   = 16     // trần số câu hỏi đem đi tra kho mỗi lượt
	maxKhoCodes     = 24     // trần số mã (nguyên liệu, sản phẩm) đem đi tra riêng — gồm mã model đọc từ ảnh (A1)
	maxKhoQueryLen  = 400    // ký tự mỗi câu tra
	maxKhoRunes     = 40_000 // trần ký tự đoạn kho đưa model mỗi lượt (mỗi lời gọi ở lượt từng câu)
	khoK            = 4      // số đoạn mỗi câu khi không đặt KHO_K
	khoParallel     = 2      // 4 làm dịch vụ xếp hạng phía sau EAIS trả 429 (đo 02/11: 3/23 câu lỗi)
	khoQueryTimeout = 90 * time.Second
)

// questionLine: dòng trong tệp là một câu hỏi — mở đầu "Câu 3" / "Question 3" / "3." / "3)", hoặc kết thúc bằng "?".
var questionLine = regexp.MustCompile(`(?i)^\s*((câu|cau|question|q)\s*\d+|\d+\s*[.):])|\?\s*$`)

// codeToken: mã trong câu hỏi — chữ + gạch + số ("MT-024", "MT – 024", "SG-120W"), chữ liền số ("W6169", "F45"), hoặc số trơn 4–5 chữ số ("2515").
// Tra riêng từng mã: câu hỏi dài nhắc nhiều mã thì tài liệu của từng mã (vd TDS) dễ rơi khỏi top k của cả câu.
var codeToken = regexp.MustCompile(`\b(?:[A-Za-z]{1,6}\s?[-–]\s?\d{2,5}[A-Za-z]?|[A-Za-z]{1,6}\d{2,5}[A-Za-z]?|\d{4,5})\b`)

// codesIn: các mã trong s (codeToken), chuẩn hoá "MT – 024" → "MT-024", chữ hoa, theo thứ tự, không trùng.
func codesIn(s string) []string {
	var out []string
	for _, c := range codeToken.FindAllString(s, -1) {
		if c = strings.ToUpper(strings.NewReplacer(" ", "", "–", "-").Replace(c)); !contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// normQuery: câu tra gọn khoảng trắng, cắt còn maxKhoQueryLen ký tự.
func normQuery(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxKhoQueryLen {
		s = string(r[:maxKhoQueryLen])
	}
	return s
}

// khoQueries: các MÃ nhắc trong câu gọi bot và các dòng câu hỏi (codesIn), rồi các mã thêm (extra — mã model đọc từ ảnh, A1), tối đa maxKhoCodes, đứng
// trước; rồi tới câu gọi bot (nếu có nội dung) và các dòng câu hỏi trong chữ tệp (questionLine) theo thứ tự; không trùng. Tệp không có dòng nào giống
// câu hỏi thì chỉ còn câu gọi bot và mã của nó (cộng mã thêm).
func khoQueries(question string, fileTexts []string, extra ...string) []string {
	var lines []string
	if !callOnly(question) {
		lines = append(lines, question)
	}
	for _, t := range fileTexts {
		for _, l := range strings.Split(t, "\n") {
			if questionLine.MatchString(l) {
				lines = append(lines, l)
			}
		}
	}
	var codes []string
	for _, c := range append(codesIn(strings.Join(lines, "\n")), extra...) {
		if len(codes) < maxKhoCodes && !contains(codes, c) {
			codes = append(codes, c)
		}
	}
	var out []string
	for _, l := range lines {
		if s := normQuery(l); utf8.RuneCountInString(s) >= 8 && len(out) < maxKhoQueries && !contains(out, s) { // < 8 ký tự: không đủ ý để tra
			out = append(out, s)
		}
	}
	return append(codes, out...)
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

type khoEvidence struct {
	ID         string  `json:"id"`
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	Source     struct {
		Name string `json:"name"`
	} `json:"source"`
}

// khoResult: kết quả tra một câu.
type khoResult struct {
	q   string
	ev  []khoEvidence
	err error
}

// khoFetch tra đoạn cho các câu qs (song song khoParallel, thử lại khi EAIS bận), k = KHO_K đoạn mỗi câu. Mỗi câu một dòng log "kho câu" (thứ tự,
// id:điểm từng đoạn, lỗi, ms — không chữ câu tra) và một mục nhật ký lượt (có chữ câu tra).
func (b *bridge) khoFetch(ctx context.Context, qs []string) []khoResult {
	res := make([]khoResult, len(qs))
	t := turnOf(ctx)
	sem := make(chan struct{}, khoParallel)
	var wg sync.WaitGroup
	for i, q := range qs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			start := time.Now()
			res[i].q = q
			tries := 0
			for _, wait := range khoRetry {
				tries++
				if res[i].ev, res[i].err = b.evidence(ctx, q); !errors.Is(res[i].err, errKhoBusy) || !sleep(ctx, wait) {
					break
				}
			}
			ms, hits, cause := time.Since(start).Milliseconds(), make([]string, 0, len(res[i].ev)), ""
			for _, e := range res[i].ev {
				hits = append(hits, fmt.Sprintf("%s:%.3f", e.ID, e.Confidence))
			}
			if res[i].err != nil {
				cause = res[i].err.Error()
			}
			b.log.Info("kho câu", "message_id", t.messageID(), "thứ tự", i+1, "số đoạn", len(hits), "đoạn", strings.Join(hits, ","), "lỗi", cause, "lần thử", tries, "ms", ms)
			t.do(func(t *turnLog) {
				t.Kho = append(t.Kho, khoLog{Query: q, Hits: hits, Err: cause, Tries: tries, MS: ms})
			})
		}()
	}
	wg.Wait()
	return res
}

// khoBlock dựng khối chữ đưa model từ kết quả tra, trong trần limit ký tự, CHIA ĐỀU theo câu: vòng 1 lấy đoạn hạng 1 của mọi câu, vòng 2 hạng 2…, bỏ
// trùng theo id — câu đứng sau vẫn có đoạn hạng cao nhất khi các câu đầu nhiều đoạn dài. In theo thứ tự câu rồi hạng. Trả khối, id các đoạn đã đưa (đúng thứ
// tự trong khối — nhật ký lượt dùng để biết model đã được đưa đoạn nào), số câu lỗi.
func khoBlock(rs []khoResult, limit int) (string, []string, int) {
	block := func(e khoEvidence) string {
		return fmt.Sprintf("\n\n[TÀI LIỆU KHO «%s» · %s]\n%s\n[HẾT ĐOẠN]", e.Source.Name, e.ID, strings.TrimSpace(e.Text))
	}
	seen := map[string]bool{}
	chosen := make([][]bool, len(rs))
	n, failed, left := 0, 0, limit
	for i, r := range rs {
		chosen[i] = make([]bool, len(r.ev))
		if r.err != nil {
			failed++
		}
	}
	for rank, more := 0, true; more; rank++ {
		more = false
		for i, r := range rs {
			if r.err != nil || rank >= len(r.ev) {
				continue
			}
			more = true
			e := r.ev[rank]
			if seen[e.ID] || strings.TrimSpace(e.Text) == "" {
				continue
			}
			if c := utf8.RuneCountInString(block(e)); c <= left {
				seen[e.ID], chosen[i][rank] = true, true
				left -= c
				n++
			}
		}
	}
	var sb strings.Builder
	ids := make([]string, 0, n)
	for i, r := range rs {
		for rank, e := range r.ev {
			if chosen[i][rank] {
				sb.WriteString(block(e))
				ids = append(ids, e.ID)
			}
		}
	}
	return sb.String(), ids, failed
}

// khoRetry: chờ trước mỗi lần thử lại khi EAIS bận (503 / 429 — thường là hạn mức dịch vụ phía sau); phần tử cuối không dùng. Biến để test đặt nhỏ.
var khoRetry = []time.Duration{3 * time.Second, 8 * time.Second, 0}

var errKhoBusy = errors.New("EAIS /v1/evidence bận (503 / 429)")

// evidence gọi EAIS POST /v1/evidence cho một câu. Lời lỗi không mang câu hỏi.
func (b *bridge) evidence(ctx context.Context, q string) ([]khoEvidence, error) {
	body, _ := json.Marshal(map[string]any{"text": q, "k": b.cfg.KhoK})
	ctx, cancel := context.WithTimeout(ctx, khoQueryTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.cfg.EAISEvidenceURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+b.cfg.EAISToken)
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, netErr(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusServiceUnavailable, http.StatusTooManyRequests:
		return nil, errKhoBusy
	default:
		return nil, fmt.Errorf("EAIS /v1/evidence trả %d", resp.StatusCode)
	}
	var out struct {
		Evidence []khoEvidence `json:"evidence"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("thân /v1/evidence hỏng: %v", err)
	}
	return out.Evidence, nil
}
