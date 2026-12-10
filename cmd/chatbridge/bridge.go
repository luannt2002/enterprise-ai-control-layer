package main

import (
	"context"
	"crypto/sha256"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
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
