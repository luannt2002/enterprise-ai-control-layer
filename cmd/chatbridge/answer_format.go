package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/luannt2002/enterprise-ai-control-layer/data/normalization"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"golang.org/x/text/unicode/norm"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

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
