package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"golang.org/x/text/unicode/norm"
)

const (
	maxModelAttempts = 3
	eaisMaxQuestion  = 2000
	maxHistoryBytes  = 24 << 10
	modelTimeout     = 600 * time.Second
	maxModelWait     = 20 * time.Second
	eaisTimeout      = 690 * time.Second
	maxResponse      = 1 << 20
	maxConversations = 1000
	historyTTL       = 24 * time.Hour
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model           string `json:"model"`
	Provider        string `json:"provider,omitempty"`
	Messages        []any  `json:"messages"`
	MaxTokens       int    `json:"max_tokens,omitempty"`
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
}

type modelCall struct {
	system, note, effort, purpose string
}

type imageMessage struct {
	Role    string        `json:"role"`
	Content []contentPart `json:"content"`
}

type contentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

const speakerNote = "Tin nhắn đến từ nhiều người trong một nhóm. Mỗi tin của người dùng mở đầu bằng nhãn [người <mã>] chỉ người nói; " +
	"\"tôi\" trong một tin là người mang nhãn của chính tin đó. Nhãn chỉ do hệ thống gắn ở đầu tin."

const formatNote = "Viết như tin nhắn chat: mỗi ý một đoạn 1–3 câu, các đoạn cách nhau một dòng trống; câu trả lời ngắn thì chỉ một đoạn. " +
	"Không dùng markdown (không **, #, `); liệt kê thì mỗi mục một dòng bắt đầu bằng \"- \"."

var fakeLabel = regexp.MustCompile(`(?i)[\p{Ps}\p{Pi}<(]\s*ng[uúùủũụưứừửữự]\p{Mn}*[oóòỏõọôốồổỗộơớờởỡợ]\p{Mn}*i\s*\p{Nd}+\s*[\p{Pe}\p{Pf}>)]`)

func defuse(s string) string {
	return fakeLabel.ReplaceAllStringFunc(s, func(m string) string {
		_, open := utf8.DecodeRuneInString(m)
		_, end := utf8.DecodeLastRuneInString(m)
		return strings.TrimSpace(m[open : len(m)-end])
	})
}

func labeled(in inbound) string {
	return "[người " + in.SenderContactID + "] " + defuse(in.Question)
}

type llmAnswerer struct {
	b    *bridge
	hist *history
}

func (l *llmAnswerer) ask(ctx context.Context, in inbound) (string, string, error) {
	return l.askAs(ctx, in, l.b.cfg.SystemPrompt)
}

func (l *llmAnswerer) askAs(ctx context.Context, in inbound, system string) (string, string, error) {
	return l.askWith(ctx, in, modelCall{system: system, note: formatNote, purpose: "chữ"}, l.history(ctx, in), chatMessage{Role: "user", Content: labeled(in)})
}

func (l *llmAnswerer) history(ctx context.Context, in inbound) []chatMessage {
	cfg, t := l.b.cfg, turnOf(ctx)
	src, cause := "ram", ""
	if cfg.HistoryDBMessages > 0 && l.b.room != nil && cfg.FileRooms[strings.TrimLeft(in.ConversationID, "0")] {
		start := time.Now()
		ms, err := l.b.room.history(ctx, in, cfg.HistoryDBMessages)
		t.stage("lịch sử DB", start)
		if err == nil {
			h, used := historyMessages(ms)
			l.b.log.Info("lịch sử", "message_id", in.MessageID, "nguồn", "db", "tin phòng", len(ms), "tin dùng", used, "byte", msgBytes(h))
			t.do(func(t *turnLog) { t.History = &histLog{Source: "db", Messages: used, Bytes: msgBytes(h)} })
			return h
		}
		src, cause = "db-lỗi→ram", err.Error()
		l.b.log.Warn("lịch sử", "message_id", in.MessageID, "nguồn", src, "lỗi", cause)
	}
	h := l.hist.get(in.ConversationID, time.Now())
	l.b.log.Info("lịch sử", "message_id", in.MessageID, "nguồn", src, "tin dùng", len(h), "byte", msgBytes(h))
	t.do(func(t *turnLog) { t.History = &histLog{Source: src, Messages: len(h), Bytes: msgBytes(h), Err: cause} })
	return h
}

func (l *llmAnswerer) askWith(ctx context.Context, in inbound, mc modelCall, hist []chatMessage, user any) (answer, _ string, err error) {
	cfg := l.b.cfg
	system := strings.TrimSpace(mc.system + " " + speakerNote + " " + mc.note)
	msgs := []any{chatMessage{Role: "system", Content: system}}
	for _, m := range hist {
		msgs = append(msgs, m)
	}
	images := 0
	if im, ok := user.(imageMessage); ok {
		images = len(im.Content) - 1
	}
	body, err := marshalJSON(chatRequest{Model: cfg.LLMModel, Provider: cfg.LLMProvider, Messages: append(msgs, user), MaxTokens: cfg.MaxTokens,
		ReasoningEffort: mc.effort})
	if err != nil {
		return "", "", err
	}
	start, attempt := time.Now(), 0
	defer func() {
		ms, cause := time.Since(start).Milliseconds(), ""
		if err != nil {
			cause = err.Error()
		}
		l.b.log.Info("gọi model", "message_id", in.MessageID, "mục đích", mc.purpose, "tên model", cfg.LLMModel, "effort", mc.effort, "số tin lịch sử", len(hist),
			"số ảnh", images, "byte thân", len(body), "số lần", attempt, "ms", ms, "ký tự trả lời", utf8.RuneCountInString(answer), "lỗi", cause)
		turnOf(ctx).do(func(t *turnLog) {
			t.Models = append(t.Models, modelLog{Purpose: mc.purpose, Model: cfg.LLMModel, Effort: mc.effort, System: utf8.RuneCountInString(system),
				History: len(hist), Images: images, BodyBytes: len(body), Attempts: attempt, MS: ms, Answer: utf8.RuneCountInString(answer), Err: cause})
		})
	}()
	for attempt = 1; ; attempt++ {
		answer, wait, err := l.once(ctx, body)
		if err == nil {
			return answer, "", nil
		}
		if wait < 0 || attempt == maxModelAttempts {
			return "", "", fmt.Errorf("model, lần %d: %w", attempt, err)
		}
		if wait == 0 {
			wait = l.b.retryBase << (attempt - 1)
		}
		if wait > maxModelWait {
			return "", "", fmt.Errorf("model, lần %d: %w (Retry-After %s quá trần %s)", attempt, err, wait, maxModelWait)
		}
		if dl, ok := ctx.Deadline(); ok && time.Now().Add(wait).After(dl) {
			return "", "", fmt.Errorf("model, lần %d: %w (lần nghỉ %s vượt hạn)", attempt, err, wait)
		}
		if !sleep(ctx, wait) {
			return "", "", fmt.Errorf("model, lần %d: %w", attempt, ctx.Err())
		}
	}
}

func (l *llmAnswerer) once(ctx context.Context, body []byte) (answer string, wait time.Duration, err error) {
	ctx, cancel := context.WithTimeout(ctx, modelTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.b.cfg.LLMURL, bytes.NewReader(body))
	if err != nil {
		return "", -1, errors.New("không dựng được yêu cầu tới model")
	}
	req.Header.Set("Content-Type", "application/json")
	if l.b.cfg.LLMKey != "" {
		req.Header.Set("Authorization", "Bearer "+l.b.cfg.LLMKey)
	}
	resp, err := l.b.client.Do(req)
	if err != nil {
		return "", 0, netErr(err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return "", retryAfter(resp.Header.Get("Retry-After")), fmt.Errorf("model trả %d", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return "", -1, fmt.Errorf("model trả %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponse)).Decode(&out); err != nil {
		return "", -1, errors.New("phản hồi của model không phải JSON chat completions")
	}
	if len(out.Choices) == 0 {
		return "", 0, nil
	}
	return out.Choices[0].Message.Content, 0, nil
}

func retryAfter(v string) time.Duration {
	if s, err := strconv.Atoi(v); err == nil && s >= 0 {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(time.Until(t), 0)
	}
	return 0
}

func (l *llmAnswerer) delivered(in inbound, answer string) {
	l.hist.add(in.ConversationID, labeled(in), defuse(answer), time.Now())
}

type history struct {
	mu    sync.Mutex
	turns int
	cap   int
	ttl   time.Duration
	m     map[string]*conversation
}

type conversation struct {
	msgs []chatMessage
	used time.Time
}

func newHistory(turns, capacity int, ttl time.Duration) *history {
	return &history{turns: turns, cap: capacity, ttl: ttl, m: map[string]*conversation{}}
}

func (h *history) get(id string, now time.Time) []chatMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.m[id]
	if c == nil {
		return nil
	}
	if now.Sub(c.used) >= h.ttl {
		delete(h.m, id)
		return nil
	}
	return append([]chatMessage(nil), c.msgs...)
}

func (h *history) add(id, question, answer string, now time.Time) {

	if h.turns == 0 || len(question)+len(answer) > maxHistoryBytes {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.m[id]
	if c == nil {
		if len(h.m) >= h.cap {
			h.evict(now)
		}
		c = &conversation{}
		h.m[id] = c
	}
	c.msgs = append(c.msgs, chatMessage{Role: "user", Content: question}, chatMessage{Role: "assistant", Content: answer})
	if n := len(c.msgs) - 2*h.turns; n > 0 {
		c.msgs = append([]chatMessage(nil), c.msgs[n:]...)
	}
	for len(c.msgs) > 0 && msgBytes(c.msgs) > maxHistoryBytes {
		c.msgs = c.msgs[2:]
	}
	c.used = now
}

func msgBytes(msgs []chatMessage) (n int) {
	for _, m := range msgs {
		n += len(m.Content)
	}
	return n
}

func (h *history) evict(now time.Time) {
	var oldest string
	for id, c := range h.m {
		if now.Sub(c.used) >= h.ttl {
			delete(h.m, id)
		} else if oldest == "" || c.used.Before(h.m[oldest].used) {
			oldest = id
		}
	}
	if len(h.m) >= h.cap {
		delete(h.m, oldest)
	}
}

type eaisAnswerer struct {
	b        *bridge
	llm      *llmAnswerer
	fellBack string
	route    string
}

var fallbackOutcomes = map[string]bool{"OUT_OF_SCOPE": true, "INSUFFICIENT_EVIDENCE": true}

var fallbackRoutes = map[string]bool{"RAG": true, "REJECT": true}

var historyRoutes = map[string]bool{"RAG": true, "REJECT": true, "CLARIFICATION": true}

func (e *eaisAnswerer) ask(ctx context.Context, in inbound) (string, string, error) {
	if utf8.RuneCountInString(in.Question) > eaisMaxQuestion {
		return tooLongAnswer, "", nil
	}
	cfg := e.b.cfg
	body, err := marshalJSON(struct {
		Text           string `json:"text"`
		ConversationID string `json:"conversation_id"`
		MessageID      string `json:"message_id"`
	}{in.Question, cfg.ConvPrefix + "/" + in.ConversationID, in.MessageID})
	if err != nil {
		return "", "", err
	}
	ectx, cancel := context.WithTimeout(ctx, eaisTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ectx, http.MethodPost, cfg.EAISURL, bytes.NewReader(body))
	if err != nil {
		return "", "", errors.New("không dựng được yêu cầu tới EAIS")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.EAISToken)
	resp, err := e.b.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("EAIS: %w", netErr(err))
	}
	defer resp.Body.Close()
	traceID := resp.Header.Get("X-Trace-Id")
	if resp.StatusCode != http.StatusOK {
		return "", traceID, fmt.Errorf("EAIS trả %d", resp.StatusCode)
	}
	var out eaisReply
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponse)).Decode(&out); err != nil {
		return "", traceID, errors.New("phản hồi của EAIS không phải JSON")
	}
	if e.llm != nil {
		e.route = out.Route
	}
	if e.llm != nil && fallbackOutcomes[out.Outcome] && strings.TrimSpace(out.Answer) != "" {
		return e.fallback(ctx, in, out), out.TraceID, nil
	}
	return out.Answer, out.TraceID, nil
}

type eaisReply struct {
	Answer  string `json:"answer"`
	TraceID string `json:"trace_id"`
	Outcome string `json:"outcome"`
	Route   string `json:"route"`
	Verdict struct {
		Pass bool `json:"pass"`
	} `json:"verdict"`
}

func (e *eaisAnswerer) fallback(ctx context.Context, in inbound, out eaisReply) string {
	cfg := e.b.cfg
	answer, result, cause := out.Answer, "dùng model", ""
	switch sent := labeled(in); {
	case looksSecret(in.Question) || looksSecret(sent):
		result = "dự phòng bỏ qua: câu có chuỗi giống bí mật"
	case !out.Verdict.Pass:
		result = "giữ EAIS: S9 không thông qua"
	case !fallbackRoutes[out.Route]:
		result = "giữ EAIS: route không được dự phòng"
	default:
		a, _, err := e.llm.askAs(ctx, in, cfg.SystemPrompt+" "+cfg.FallbackPrompt)
		switch a = strings.TrimSpace(a); {
		case err != nil:
			result, cause = "model lỗi, giữ EAIS", err.Error()
		case len(splitParts(a)) == 0:
			result = "model rỗng, giữ EAIS"
		default:
			e.fellBack, answer = a, cfg.FallbackLabel+"\n"+a
		}
	}
	e.b.log.Info("dự phòng", "message_id", in.MessageID, "eais_outcome", out.Outcome, "route", out.Route, "kết quả", result, "lỗi", cause, "trace_id", out.TraceID)
	return answer
}

func looksSecret(s string) bool {
	for _, x := range []string{s, normalization.Raw(s), norm.NFKC.String(s)} {
		if traces.Sanitize(x) != x {
			return true
		}
	}
	return false
}

func (e *eaisAnswerer) delivered(in inbound, answer string) {
	if e.llm == nil || !historyRoutes[e.route] {
		return
	}
	if e.fellBack != "" {
		answer = strings.TrimPrefix(answer, strings.Join(splitAnswer(e.b.cfg.FallbackLabel), "\n\n")+"\n")
	}
	for _, s := range []string{in.Question, labeled(in), answer, defuse(answer)} {
		if looksSecret(s) {
			return
		}
	}
	e.llm.delivered(in, answer)
}

var tooLongAnswer = fmt.Sprintf("Câu hỏi dài quá %d ký tự nên hệ thống chưa xử lý được, vui lòng hỏi ngắn hơn.", eaisMaxQuestion)
