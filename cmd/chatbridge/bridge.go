package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

const busyAnswer = "Hệ thống AI đang bận, vui lòng thử lại sau."

const imageSecretAnswer = "Câu hỏi có chuỗi giống mật khẩu hoặc khoá truy cập nên em không gửi đi phân tích. Anh/chị bỏ phần đó rồi hỏi lại giúp em nhé."

const (
	callbackTimeout = 10 * time.Second
	sweepEvery      = time.Minute
	maxSeen         = 10000
	maxSending      = 256

	maxCallbackRetryAfter = time.Minute

	lastTryMargin = time.Second
)

type answerer interface {
	ask(ctx context.Context, in inbound) (answer, traceID string, err error)
	delivered(in inbound, answer string)
}

type fixedAnswer struct{ text, kind string }

func (f fixedAnswer) ask(context.Context, inbound) (string, string, error) { return f.text, "", nil }
func (fixedAnswer) delivered(inbound, string)                              {}

type bridge struct {
	cfg     config
	log     *slog.Logger
	client  *http.Client
	ans     answerer
	keyHash [32]byte

	queue chan inbound

	sending chan struct{}

	reserve       time.Duration
	retryBase     time.Duration
	retryMax      time.Duration
	retryAfterMax time.Duration
	lastTry       time.Duration
	seenMax       int
	img           *imageFetcher
	files         *fileFetcher
	db            *pgxpool.Pool
	room          roomStore
	turnMu        sync.Mutex
	imageSlots    chan struct{}

	base    context.Context
	stop    context.CancelFunc
	dropped atomic.Int64

	mu        sync.Mutex
	seen      map[string]time.Time
	lastSweep time.Time
	closed    bool
	wg        sync.WaitGroup
}

func newBridge(cfg config, log *slog.Logger) *bridge {
	b := &bridge{cfg: cfg, log: log, keyHash: sha256.Sum256([]byte(cfg.Key)), queue: make(chan inbound, cfg.QueueSize),
		sending: make(chan struct{}, maxSending), reserve: 5 * time.Second, retryBase: time.Second, retryMax: time.Minute,
		retryAfterMax: maxCallbackRetryAfter, lastTry: lastTryMargin, seenMax: maxSeen, seen: map[string]time.Time{},
		img: newImageFetcher(cfg.ImageHosts, int64(cfg.ImageMaxBytes)), files: newFileFetcher(cfg.FileHosts, int64(cfg.FileMaxBytes)), imageSlots: make(chan struct{}, cfg.ImageMaxInflight)}
	b.base, b.stop = context.WithCancel(context.Background())

	b.client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	switch cfg.Mode {
	case "eais":
		b.ans = &eaisAnswerer{b: b}
	default:
		b.ans = &llmAnswerer{b: b, hist: newHistory(cfg.HistoryTurns, maxConversations, historyTTL)}
	}
	for range cfg.MaxInflight {
		go b.worker()
	}
	return b
}

func (b *bridge) answererFor(in inbound) answerer {
	room := strings.TrimLeft(in.ConversationID, "0")
	var urls []string
	var files []attachment
	if b.cfg.ImageRooms[room] {
		urls = in.imageURLs()
	}
	if b.cfg.FileRooms[room] {
		files = in.fileAttachments()
	}

	convBy := ""
	if b.cfg.FileRooms[room] && b.cfg.FileRoomWindow > 0 && b.room != nil {
		convBy = backRefMatch(in.Question, len(urls)+len(files) > 0)
	}
	conv := convBy != ""
	if len(urls) > 0 || len(files) > 0 || conv {
		llm, _ := b.ans.(*llmAnswerer)
		a := &imageAnswerer{b: b, llm: llm, urls: urls, files: files, conv: conv, convBy: convBy}
		if len(urls)+len(files) == 0 {
			a.next = b.textAnswererFor(in)
		}
		return a
	}
	return b.textAnswererFor(in)
}

func (b *bridge) textAnswererFor(in inbound) answerer {
	if callOnly(in.Question) {
		return fixedAnswer{b.cfg.CallOnlyReply, "call_only"}
	}
	if refersToImage(in.Question) {
		return fixedAnswer{b.cfg.ImageRefReply, "image_ref"}
	}
	if b.cfg.EAISRooms[strings.TrimLeft(in.ConversationID, "0")] {
		e := &eaisAnswerer{b: b}
		if b.cfg.EAISFallbackLLM {
			e.llm, _ = b.ans.(*llmAnswerer)
		}
		return e
	}
	return b.ans
}

type imageAnswerer struct {
	b     *bridge
	llm   *llmAnswerer
	urls  []string
	files []attachment

	conv      bool
	convBy    string
	next      answerer
	delegated bool
	fromRoom  map[string]bool
	label     string
	ok        bool
}

const imageCodePrompt = "Bạn đọc ảnh để lấy mã. Liệt kê mọi mã nguyên liệu, mã sản phẩm, mã có chữ và số (vd. dạng AB-123, AB123) thấy trong các ảnh, " +
	"mỗi dòng một mã, không giải thích, không đánh số. Không thấy mã nào thì trả lời KHÔNG CÓ."

func (a *imageAnswerer) ask(ctx context.Context, in inbound) (string, string, error) {
	cfg, t := a.b.cfg, turnOf(ctx)
	if a.conv {
		a.roomFiles(ctx, in)
		if len(a.files)+len(a.urls) == 0 {
			a.delegated = true
			t.do(func(t *turnLog) {
				t.Path, t.Why = pathOf(a.next), fmt.Sprintf("câu trỏ ngược (cụm %q) nhưng không có tệp của người hỏi trong cửa sổ phòng: đi như câu thường", a.convBy)
			})
			a.b.log.Info("hội thoại", "message_id", in.MessageID, "kết quả", "không có tệp trong cửa sổ phòng, đi như câu thường")
			return a.next.ask(ctx, in)
		}
	}
	result, cause := "dùng model", ""
	var total, fetchMS int64
	fileRunes := 0
	defer func() {
		var hosts []string
		for _, raw := range a.urls {
			if u, err := url.Parse(raw); err == nil && !slices.Contains(hosts, u.Hostname()) {
				hosts = append(hosts, u.Hostname())
			}
		}
		a.b.log.Info("ảnh", "message_id", in.MessageID, "số ảnh", len(a.urls), "số tệp", len(a.files), "ký tự tệp", fileRunes, "host", strings.Join(hosts, ","),
			"tổng byte", total, "ms tải", fetchMS, "kết quả", result, "lỗi", cause)
		t.do(func(t *turnLog) {
			if t.Err == "" && cause != "" {
				t.Err = result + ": " + cause
			}
		})
	}()
	t.do(func(t *turnLog) {
		t.Path, t.Why = "ảnh", fmt.Sprintf("%d ảnh, %d tệp kèm", len(a.urls), len(a.files))
	})
	if looksSecret(in.Question) || looksSecret(labeled(in)) {
		result = "bỏ qua: câu có chuỗi giống bí mật"
		return imageSecretAnswer, "", nil
	}
	select {
	case a.b.imageSlots <- struct{}{}:
		defer func() { <-a.b.imageSlots }()
	default:
		result = "hết chỗ tải ảnh"
		return "", "", errors.New("hết chỗ tải ảnh (IMAGE_MAX_INFLIGHT)")
	}
	start := time.Now()
	uris, n, err := a.b.img.fetch(ctx, a.urls)
	total, fetchMS = n, time.Since(start).Milliseconds()
	t.do(func(t *turnLog) { t.Images = len(a.urls) })
	if err != nil {
		result, cause = "tải ảnh lỗi", err.Error()
		return cfg.ImageFailReply, "", nil
	}
	text, system, note, effort := labeled(in), cfg.SystemPrompt, formatNote, ""
	a.label = cfg.ImageLabel
	if len(in.Context) > 0 {
		text = "Các tin người hỏi gửi ngay trước (cũ → mới):\n" + defuse(strings.Join(in.Context, "\n")) + "\n\n" + text
	}
	if len(a.files) > 0 || a.conv {
		system, note, effort = cfg.ExpertPrompt, expertFormatNote, cfg.FileEffort
	}
	if len(a.urls) > 0 {
		system += " " + cfg.ImagePrompt
	}
	var fileTexts []string
	if len(a.files) > 0 {
		system, a.label = system+" "+cfg.FilePrompt, cfg.FileLabel
		t.do(func(t *turnLog) { t.Path = "tệp" })
		left := maxFileRunes
		for _, f := range a.files {
			b, err := a.b.files.get(ctx, f.URL)
			s := ""
			var imgs [][]byte
			if err == nil {
				total += int64(len(b))
				s, imgs, err = extractText(ctx, b)
			}
			if err == nil {
				uris, err = fileImageURIs(uris, imgs, int64(cfg.ImageMaxBytes))
			}
			tf := turnFile{Name: f.FileName, Bytes: len(b), Images: len(imgs), Source: f.Relation}
			if a.fromRoom[f.MessageID] {
				tf.Source = "cửa sổ phòng"
			}
			if err != nil {
				tf.Err = err.Error()
				t.do(func(t *turnLog) { t.Files = append(t.Files, tf) })
				if a.conv {
					a.b.log.Warn("tệp phòng", "message_id", in.MessageID, "kết quả", "bỏ tệp lỗi", "lỗi", err.Error())
					continue
				}
				result, cause = "đọc tệp lỗi", err.Error()
				return fmt.Sprintf(fileFailReply, f.FileName, err), "", nil
			}
			s, cut := truncateRunes(strings.TrimSpace(s), left)
			left -= utf8.RuneCountInString(s)
			tf.Runes = utf8.RuneCountInString(s)
			t.do(func(t *turnLog) { t.Files = append(t.Files, tf) })
			cutNote := ""
			if cut {
				cutNote = fmt.Sprintf(" — CHỈ %d ký tự đầu, phần sau bị cắt", utf8.RuneCountInString(s))
			}
			text += fmt.Sprintf("\n\n[TỆP «%s»%s]\n%s\n[HẾT TỆP]", f.FileName, cutNote, s)
			fileTexts = append(fileTexts, s)
		}
		fileRunes, fetchMS = maxFileRunes-left, time.Since(start).Milliseconds()
		t.stage("tải + rút tệp", start)
	}
	haystack := append([]string{in.Question, strings.Join(in.Context, "\n")}, fileTexts...)
	eaisRoom := cfg.EAISRooms[strings.TrimLeft(in.ConversationID, "0")]

	addKho := func(codes []string, label string, path string) {
		qs := khoQueries(in.Question, fileTexts, codes...)
		ks := time.Now()
		block, ids, failed := khoBlock(a.b.khoFetch(ctx, qs), maxKhoRunes)
		t.stage("tra kho", ks)
		t.do(func(t *turnLog) { t.Given = append(t.Given, givenLog{IDs: ids}) })
		a.b.log.Info("kho", "message_id", in.MessageID, "số câu tra", len(qs), "số đoạn", len(ids), "câu lỗi", failed, "ms", time.Since(ks).Milliseconds(),
			"đoạn", strings.Join(ids, ","))
		if len(ids) > 0 {
			text += block
			haystack = append(haystack, block)
			system, a.label = system+" "+cfg.FileKhoPrompt, label
			t.do(func(t *turnLog) { t.Path = path })
		}
	}
	switch {
	case a.conv:
		system += " " + defaultConvPrompt
		a.label = defaultConvLabel
		if len(a.files) > 0 {
			a.label = defaultConvFileLabel
		}
		t.do(func(t *turnLog) {
			t.Path, t.Why = "hội thoại", fmt.Sprintf("câu trỏ ngược / đối chiếu / đính chính (cụm %q), tệp người hỏi trong cửa sổ phòng", a.convBy)
		})
		if len(a.files) > 0 && eaisRoom {
			addKho(a.imageCodes(ctx, in, uris), defaultConvKhoLabel, "hội thoại + kho")
		}
	case len(a.files) > 0:
		var codes []string
		if eaisRoom {
			codes = a.imageCodes(ctx, in, uris)
		}
		exam := examQuestions(fileTexts)
		want, back := wantsAnswers(in.Question), refersBack(in.Question, true)
		if len(exam) >= 3 && len(exam) <= maxExamQuestions && want && !back {
			ans, err := a.perQuestion(ctx, in, exam, codes, eaisRoom, text, system, effort, uris, haystack)
			if result = "trả từng câu"; err != nil {
				result, cause = "trả từng câu: mọi câu lỗi", err.Error()
			}
			return ans, "", nil
		}
		if len(exam) > 0 {
			a.b.log.Info("từng câu", "message_id", in.MessageID, "kết quả", "không", "số câu", len(exam), "đòi trả lời", want, "trỏ ngược", back)
			t.do(func(t *turnLog) {
				t.Why += fmt.Sprintf("; không trả từng câu: %d câu đánh số (cần 3–%d), đòi trả lời=%v, trỏ ngược=%v", len(exam), maxExamQuestions, want, back)
			})
		}
		if eaisRoom {
			addKho(codes, cfg.FileKhoLabel, "tệp + kho")
		}
	}
	parts := []contentPart{{Type: "text", Text: text}}
	for _, u := range uris {
		parts = append(parts, contentPart{Type: "image_url", ImageURL: &imageURL{URL: u}})
	}
	hist := a.llm.history(ctx, in)
	for _, h := range hist {
		haystack = append(haystack, h.Content)
	}
	ms := time.Now()
	ans, _, err := a.llm.askWith(ctx, in, modelCall{system: system, note: note, effort: effort, purpose: "trả lời"}, hist, imageMessage{Role: "user", Content: parts})
	t.stage("gọi model", ms)
	switch ans = strings.TrimSpace(ans); {
	case err != nil:
		result, cause = "model lỗi", err.Error()
		return cfg.ImageFailReply, "", nil
	case len(splitParts(ans)) == 0:
		result = "model rỗng"
		return cfg.ImageFailReply, "", nil
	}
	a.ok = true
	if len(a.files) > 0 || a.conv {
		if nums := unverifiedNumbers(ans, haystack...); len(nums) > 0 {
			if note := unverifiedNote(nums, len(uris) > 0); note != "" {
				ans += "\n\n" + note
			}
			t.do(func(t *turnLog) { t.Unverified = nums })
		}
	}
	t.do(func(t *turnLog) { t.Label = a.label })
	return a.label + "\n" + ans, "", nil
}

func (a *imageAnswerer) roomFiles(ctx context.Context, in inbound) {
	start := time.Now()
	fs, err := a.b.room.files(ctx, in, a.b.cfg.FileRoomWindow)
	turnOf(ctx).stage("tệp phòng DB", start)
	cause := ""
	if err != nil {
		cause = err.Error()
	}
	a.fromRoom = map[string]bool{}
	for _, f := range fs {
		a.fromRoom[f.MessageID] = true
	}
	all := append(slices.Clone(a.files), fs...)
	slices.SortStableFunc(all, func(x, y attachment) int { return strings.Compare(y.SentAt, x.SentAt) })
	var keep []attachment
	var ids, names []string
	for _, f := range all {
		if len(keep) == maxAttachments || slices.Contains(ids, f.MessageID) || f.FileName != "" && slices.Contains(names, f.FileName) {
			continue
		}
		keep, ids, names = append(keep, f), append(ids, f.MessageID), append(names, f.FileName)
	}
	slices.Reverse(keep)
	a.b.log.Info("tệp phòng", "message_id", in.MessageID, "cụm trỏ ngược", a.convBy, "tệp kèm", len(a.files), "tệp DB", len(fs), "giữ", len(keep), "lỗi", cause, "ms", time.Since(start).Milliseconds())
	a.files = keep
}

func (a *imageAnswerer) imageCodes(ctx context.Context, in inbound, uris []string) []string {
	if len(uris) == 0 {
		return nil
	}
	effort := ""
	if a.b.cfg.FileEffort != "" {
		effort = "low"
	}
	parts := []contentPart{{Type: "text", Text: "Liệt kê mã thấy trong các ảnh sau, mỗi dòng một mã."}}
	for _, u := range uris {
		parts = append(parts, contentPart{Type: "image_url", ImageURL: &imageURL{URL: u}})
	}
	start := time.Now()
	ans, _, err := a.llm.askWith(ctx, in, modelCall{system: imageCodePrompt, effort: effort, purpose: "mã từ ảnh"}, nil, imageMessage{Role: "user", Content: parts})
	turnOf(ctx).stage("mã từ ảnh", start)
	if err != nil {
		a.b.log.Warn("mã từ ảnh", "message_id", in.MessageID, "lỗi", err.Error())
		return nil
	}
	codes := codesIn(ans)
	if len(codes) > maxKhoCodes {
		codes = codes[:maxKhoCodes]
	}
	a.b.log.Info("mã từ ảnh", "message_id", in.MessageID, "số ảnh", len(uris), "số mã", len(codes), "mã", strings.Join(codes, ","), "ms", time.Since(start).Milliseconds())
	turnOf(ctx).do(func(t *turnLog) { t.ImageCodes = codes })
	return codes
}

func (a *imageAnswerer) delivered(in inbound, answer string) {
	if a.delegated {
		a.next.delivered(in, answer)
		return
	}
	if !a.ok {
		return
	}
	answer = strings.TrimPrefix(answer, strings.Join(splitAnswer(a.label), "\n\n")+"\n")
	for _, s := range []string{in.Question, labeled(in), answer, defuse(answer)} {
		if looksSecret(s) {
			return
		}
	}
	a.llm.delivered(in, answer)
}

func (b *bridge) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST "+webhookPath, b.webhook)
	return mux
}

func (b *bridge) webhook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	status, msgID, reason := b.accept(w, r)
	b.log.Info("webhook", "status", status, "ms", time.Since(start).Milliseconds(), "message_id", msgID, "lý do", reason)
}

func (b *bridge) accept(w http.ResponseWriter, r *http.Request) (status int, msgID, reason string) {
	fail := func(code int, why string) (int, string, string) {
		writeJSON(w, code, map[string]string{"error": why})
		return code, msgID, why
	}
	if !b.authorized(r.Header.Get("Authorization")) {
		return fail(http.StatusUnauthorized, "thiếu hoặc sai khoá Bearer")
	}
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return fail(http.StatusUnsupportedMediaType, "Content-Type phải là application/json")
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		if errors.As(err, new(*http.MaxBytesError)) {
			return fail(http.StatusRequestEntityTooLarge, fmt.Sprintf("thân quá %d byte", maxBody))
		}
		return fail(http.StatusBadRequest, "không đọc được thân")
	}
	in, err := decodeInbound(body)
	if err != nil {
		return fail(http.StatusBadRequest, err.Error())
	}
	if err := in.validate(time.Now()); err != nil {
		return fail(http.StatusBadRequest, err.Error())
	}
	msgID = in.MessageID
	if err := b.callbackAllowed(in.CallbackURL); err != nil {
		return fail(http.StatusBadRequest, err.Error())
	}
	switch b.admit(in) {
	case admitQueueFull:
		return fail(http.StatusServiceUnavailable, "hàng đợi đầy, thử lại sau")
	case admitSeenFull:
		return fail(http.StatusServiceUnavailable, "bộ nhớ chống trùng đầy, thử lại sau")
	case admitClosed:
		return fail(http.StatusServiceUnavailable, "cầu đang tắt")
	case admitDuplicate:
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "duplicate"})
		return http.StatusAccepted, msgID, "request_id trùng, bỏ qua"
	}
	if len(in.Dropped) > 0 {
		b.log.Warn("tệp bị bỏ", "message_id", msgID, "số tệp giữ", len(in.Attachments), "lý do", strings.Join(in.Dropped, "; "))
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
	return http.StatusAccepted, msgID, ""
}

func (b *bridge) authorized(header string) bool {
	const scheme = "bearer "
	if len(header) <= len(scheme) || !strings.EqualFold(header[:len(scheme)], scheme) {
		return false
	}
	got := sha256.Sum256([]byte(header[len(scheme):]))
	return subtle.ConstantTimeCompare(got[:], b.keyHash[:]) == 1
}

func (b *bridge) callbackAllowed(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.User != nil || u.Host == "" {
		return errors.New("callback_url không hợp lệ (cần URL tuyệt đối, không userinfo)")
	}
	host, port := strings.ToLower(u.Hostname()), u.Port()
	switch {
	case u.Scheme == "https":
		if port == "" {
			port = "443"
		}
	case u.Scheme == "http" && isLoopbackIP(host):
		if port == "" {
			port = "80"
		}
	default:
		return errors.New("callback_url phải là https, hoặc http tới IP loopback (127.0.0.0/8, ::1)")
	}
	if !b.cfg.CallbackHosts[net.JoinHostPort(host, port)] {
		return errors.New("host:port của callback_url không nằm trong danh sách cho phép")
	}
	return nil
}

func isLoopbackIP(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type admitResult int

const (
	admitOK admitResult = iota
	admitDuplicate
	admitQueueFull
	admitSeenFull
	admitClosed
)

func (b *bridge) admit(in inbound) admitResult {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return admitClosed
	}
	now := time.Now()
	if len(b.seen) >= b.seenMax || now.Sub(b.lastSweep) > sweepEvery {
		for id, exp := range b.seen {
			if !now.Before(exp) {
				delete(b.seen, id)
			}
		}
		b.lastSweep = now
	}
	if _, dup := b.seen[in.RequestID]; dup {
		return admitDuplicate
	}
	if len(b.seen) >= b.seenMax {
		return admitSeenFull
	}
	b.wg.Add(1)
	select {
	case b.queue <- in:
	default:
		b.wg.Done()
		return admitQueueFull
	}
	b.seen[in.RequestID] = in.ExpiresAt
	return admitOK
}

func (b *bridge) worker() {
	for {
		select {
		case in := <-b.queue:
			b.process(in)
		case <-b.base.Done():
			for {
				select {
				case in := <-b.queue:
					b.drop(in)
				default:
					return
				}
			}
		}
	}
}

func (b *bridge) drop(in inbound) {
	b.dropped.Add(1)
	b.log.Warn("việc xong", "message_id", in.MessageID, "kết cục", "dropped_shutdown")
	b.writeTurn(newTurn(in, time.Now()), "dropped_shutdown", time.Now())
	b.wg.Done()
}

func (b *bridge) process(in inbound) {
	start := time.Now()
	if b.base.Err() != nil {
		b.drop(in)
		return
	}
	if !start.Before(in.ExpiresAt) {
		b.log.Warn("việc xong", "message_id", in.MessageID, "kết cục", "expired", "ms", 0)
		b.writeTurn(newTurn(in, start), "expired", start)
		b.wg.Done()
		return
	}
	in.Question = dropCallTag(in.Question)
	t := newTurn(in, start)
	ctx, cancel := context.WithDeadline(withTurn(b.base, t), in.ExpiresAt.Add(-b.reserve))
	es := time.Now()
	b.enrich(ctx, &in)
	t.stage("ngữ cảnh DB", es)
	if len(in.Attachments) == 0 && callOnly(in.Question) && len(in.Context) > 0 {
		in.Question = strings.Join(in.Context, "\n")
		t.do(func(t *turnLog) { t.Question = in.Question })
	}
	a := b.answererFor(in)
	t.do(func(t *turnLog) { t.Path = pathOf(a) })
	answer, traceID, err := a.ask(ctx, in)
	cancel()
	ra := a
	if ia, ok := a.(*imageAnswerer); ok && ia.delegated {
		ra = ia.next
	}
	t.do(func(t *turnLog) {
		if e, ok := ra.(*eaisAnswerer); ok && e.fellBack != "" {
			t.Path, t.Why = "eais → model dự phòng", strings.TrimPrefix(t.Why+"; EAIS trả lời không có tài liệu / ngoài phạm vi", "; ")
		}
		t.TraceID = traceID
		if err != nil {
			t.Err = err.Error()
		}
	})
	parts := splitAnswer(answer)
	outcome, cause := "answered", ""
	switch {
	case err != nil:
		parts, outcome, cause = []string{busyAnswer}, "busy", err.Error()
	case len(parts) == 0:
		b.log.Warn("việc xong", "message_id", in.MessageID, "kết cục", "empty", "ms", time.Since(start).Milliseconds(), "trace_id", traceID)
		b.writeTurn(t, "empty", start)
		b.wg.Done()
		return
	}
	body, parts := fitCallback(in.RequestID, parts)
	cut := 0
	if err == nil {
		cut = cutCount(splitParts(answer), parts)
	}

	select {
	case b.sending <- struct{}{}:
	case <-b.base.Done():
		b.dropped.Add(1)
		b.log.Warn("việc xong", "message_id", in.MessageID, "kết cục", "dropped_shutdown")
		b.writeTurn(t, "dropped_shutdown", start)
		b.wg.Done()
		return
	}
	go b.deliver(in, a, t, body, parts, cut, outcome, cause, traceID, start)
}

func pathOf(a answerer) string {
	switch a := a.(type) {
	case fixedAnswer:
		return "câu cố định " + a.kind
	case *eaisAnswerer:
		return "eais"
	case *llmAnswerer:
		return "llm"
	case *imageAnswerer:
		if a.conv {
			return "hội thoại"
		}
		return "ảnh"
	}
	return "?"
}

func (b *bridge) deliver(in inbound, a answerer, t *turnLog, body []byte, parts []string, cut int, outcome, cause, traceID string, start time.Time) {
	defer b.wg.Done()
	defer func() { <-b.sending }()
	status, attempts, cbErr := b.callback(in, body)
	if cbErr == nil && outcome == "answered" {
		a.delivered(in, strings.Join(parts, "\n\n"))
	}
	lv, cbCause, fixed := slog.LevelInfo, "", ""
	if f, ok := a.(fixedAnswer); ok {
		fixed = f.kind
	}
	if cbErr != nil || outcome != "answered" {
		lv = slog.LevelWarn
	}
	if cbErr != nil {
		cbCause = cbErr.Error()
	}
	if errors.Is(cbErr, errShutdown) {
		b.dropped.Add(1)
		outcome = "dropped_shutdown"
	}
	b.log.Log(context.Background(), lv, "việc xong", "message_id", in.MessageID, "kết cục", outcome, "số tin", len(parts), "tin_bị_cắt", cut, "lỗi trả lời", cause,
		"callback_status", status, "callback_lần", attempts, "lỗi callback", cbCause, "ms", time.Since(start).Milliseconds(), "trace_id", traceID, "câu_cố_định", fixed)
	t.do(func(t *turnLog) {
		t.Answer, t.Callback, t.Cut = strings.Join(parts, "\n\n"), status, cut
		if cbCause != "" {
			t.Err = strings.TrimPrefix(t.Err+"; callback: "+cbCause, "; ")
		}
	})
	b.writeTurn(t, outcome, start)
}

var (
	errExpired  = errors.New("đã qua expires_at, không gửi callback")
	errShutdown = errors.New("cầu đang tắt, bỏ câu trả lời")
)

func (b *bridge) callback(in inbound, body []byte) (status, attempts int, err error) {
	ctx, cancel := context.WithDeadline(b.base, in.ExpiresAt)
	defer cancel()
	stopped := func(cause error) error {
		if err == nil {
			return cause
		}
		return fmt.Errorf("%w; lần gửi cuối: %v", cause, err)
	}
	wait := b.retryBase
	var retry time.Duration
	for attempts = 1; ; attempts++ {
		if b.base.Err() != nil {
			return status, attempts - 1, stopped(errShutdown)
		}
		if !time.Now().Before(in.ExpiresAt) {
			return status, attempts - 1, stopped(errExpired)
		}
		status, retry, err = b.post(ctx, in.CallbackURL, body)
		switch {
		case err == nil && status/100 == 2:
			return status, attempts, nil
		case err == nil && status == http.StatusTooManyRequests:
			err = fmt.Errorf("callback trả 429")
		case err == nil && status < 500:
			return status, attempts, fmt.Errorf("callback trả %d, không thử lại", status)
		case err == nil:
			err = fmt.Errorf("callback trả %d", status)
		}
		next := wait
		if status == http.StatusTooManyRequests {
			next = min(max(retry, wait), b.retryAfterMax)
		}

		left := time.Until(in.ExpiresAt) - b.lastTry
		if left <= 0 {
			return status, attempts, stopped(errExpired)
		}
		next = min(next, left)
		if !sleep(ctx, next) {
			if b.base.Err() != nil {
				return status, attempts, stopped(errShutdown)
			}
			return status, attempts, stopped(errExpired)
		}
		wait = min(2*wait, b.retryMax)
	}
}

func (b *bridge) drain(grace time.Duration) int64 {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	done := make(chan struct{})
	go func() { b.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(grace):
		b.stop()
		<-done
	}
	return b.dropped.Load()
}

func (b *bridge) post(ctx context.Context, target string, body []byte) (int, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return 0, 0, errors.New("không dựng được yêu cầu callback")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		return 0, 0, netErr(err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	return resp.StatusCode, retryAfter(resp.Header.Get("Retry-After")), nil
}

func netErr(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

func marshalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
