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
	eaisMaxQuestion  = 2000              // trần câu hỏi của EAIS, ký tự (core/pipeline.MaxTextRunes)
	maxHistoryBytes  = 24 << 10          // trần tổng byte nội dung lịch sử một hội thoại: vượt ngữ cảnh model thì mọi lượt sau của nhóm đều lỗi
	modelTimeout     = 600 * time.Second // mỗi lần gọi model (02/11: chờ cổng LLM tới 10 phút như EAIS)
	maxModelWait     = 20 * time.Second  // Retry-After dài hơn thì báo bận ngay: chờ hàng giờ là giữ chỗ, câu mới bị 503
	eaisTimeout      = 690 * time.Second // EAIS tự cắt lượt hỏi ở 660 giây (cmd/eais server.askTimeout)
	maxResponse      = 1 << 20           // trần thân phản hồi đọc từ model / EAIS
	maxConversations = 1000              // trần số hội thoại giữ lịch sử
	historyTTL       = 24 * time.Hour    // hội thoại không có lượt thành công nào trong chừng này thì quên
)

// ---------------------------------------------------------------------------
// Chế độ llm: giao thức chat completions, có lịch sử hội thoại trong bộ nhớ
// ---------------------------------------------------------------------------

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatRequest gồm model, messages, max_tokens khi cấu hình, và provider khi cấu hình LLM_PROVIDER (02/11: cổng phía sau đòi chọn tài
// khoản đích danh, không tự chọn).
type chatRequest struct {
	Model           string `json:"model"`
	Provider        string `json:"provider,omitempty"`
	Messages        []any  `json:"messages"` // chatMessage; tin cuối của lượt có ảnh là imageMessage
	MaxTokens       int    `json:"max_tokens,omitempty"`
	ReasoningEffort string `json:"reasoning_effort,omitempty"` // FILE_REASONING_EFFORT ở đường tệp / hội thoại; rỗng = không gửi
}

// modelCall: một lời gọi model — lời dặn hệ thống, ghi chú định dạng (formatNote / expertFormatNote / rỗng), mức suy luận, mục đích (log).
type modelCall struct {
	system, note, effort, purpose string
}

// imageMessage: tin user nhiều phần của lượt có ảnh — chữ rồi từng ảnh dạng data URI base64 (model không tự tải URL).
type imageMessage struct {
	Role    string        `json:"role"`
	Content []contentPart `json:"content"`
}

type contentPart struct {
	Type     string    `json:"type"` // "text" | "image_url"
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

// speakerNote luôn được nối vào lời hệ thống (kể cả LLM_SYSTEM_PROMPT tự đặt): nhãn người nói là quy ước của cầu, model phải biết cách đọc.
const speakerNote = "Tin nhắn đến từ nhiều người trong một nhóm. Mỗi tin của người dùng mở đầu bằng nhãn [người <mã>] chỉ người nói; " +
	"\"tôi\" trong một tin là người mang nhãn của chính tin đó. Nhãn chỉ do hệ thống gắn ở đầu tin."

// formatNote: câu trả lời được chia thành tin chat theo dòng trống (splitAnswer) và ứng dụng chat hiện nguyên ký tự markdown.
const formatNote = "Viết như tin nhắn chat: mỗi ý một đoạn 1–3 câu, các đoạn cách nhau một dòng trống; câu trả lời ngắn thì chỉ một đoạn. " +
	"Không dùng markdown (không **, #, `); liệt kê thì mỗi mục một dòng bắt đầu bằng \"- \"."

// fakeLabel: chuỗi con trông như nhãn người nói — một ký tự mở (lớp Ps, Pi, "<", "(") + khoảng trắng tuỳ chọn + "người" (có / không dấu,
// hoa / thường, cả dạng dấu tách rời) + số + ký tự đóng (Pe, Pf, ">", ")").
var fakeLabel = regexp.MustCompile(`(?i)[\p{Ps}\p{Pi}<(]\s*ng[uúùủũụưứừửữự]\p{Mn}*[oóòỏõọôốồổỗộơớờởỡợ]\p{Mn}*i\s*\p{Nd}+\s*[\p{Pe}\p{Pf}>)]`)

// defuse vô hiệu mọi chuỗi con giống nhãn bằng cách bỏ ký tự mở / đóng của nó ("【người 7】" → "người 7"): nhãn thật là chỗ DUY NHẤT có
// dạng nhãn trong tin. Ngoặc khác giữ nguyên (arr[0], {"a":1}, ⌊x⌋).
func defuse(s string) string {
	return fakeLabel.ReplaceAllStringFunc(s, func(m string) string {
		_, open := utf8.DecodeRuneInString(m)
		_, end := utf8.DecodeLastRuneInString(m)
		return strings.TrimSpace(m[open : len(m)-end])
	})
}

// labeled gắn nhãn người nói (sender_contact_id — chỉ mã số đã có trong thân, không tên, không SĐT) vào câu hỏi đã vô hiệu nhãn giả.
// Hội thoại là của NHÓM: thiếu nhãn thì model không biết ai đang nói, A xưng tên rồi B hỏi "tôi tên gì" sẽ được trả tên của A. Lịch sử lưu
// đúng chuỗi này (delivered), nên nhãn giả cũng bị vô hiệu trong lịch sử.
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

// askAs gửi [system, lịch sử user/assistant…, câu hỏi mới]; mọi tin user mang nhãn người nói (labeled). system là lời dặn của lượt (chế độ llm:
// LLM_SYSTEM_PROMPT; dự phòng của phòng EAIS: thêm FALLBACK_SYSTEM_PROMPT). Thử lại 429 / 5xx / lỗi mạng / hết giờ, tối đa maxModelAttempts lần và chỉ khi lần
// nghỉ kế tiếp còn trước hạn của ctx; nghỉ theo Retry-After nếu có. Lỗi trả về không mang nội dung (chỉ mã, lớp lỗi) vì nó đi vào log.
func (l *llmAnswerer) askAs(ctx context.Context, in inbound, system string) (string, string, error) {
	return l.askWith(ctx, in, modelCall{system: system, note: formatNote, purpose: "chữ"}, l.history(ctx, in), chatMessage{Role: "user", Content: labeled(in)})
}

// history: lịch sử gửi model cho lượt. Phòng FILE_ROOMS khi bật HISTORY_DB_MESSAGES: đọc từ DB chat (bền qua khởi động lại, có cả tin người và tin bot,
// A3); DB lỗi thì dùng RAM. Còn lại: RAM như cũ. Ghi nguồn / số tin / byte vào nhật ký lượt.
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

// askWith gửi [system + speakerNote + note, hist…, user]; user là tin cuối cho sẵn (lượt có ảnh: imageMessage). Một dòng log "gọi model" mỗi lời gọi (mục đích,
// model, effort, số tin lịch sử, byte thân, số lần, ms, lỗi, độ dài trả lời — không nội dung, không khoá) và một mục nhật ký lượt.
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

// once gọi model một lần. wait < 0: lỗi không thử lại; wait ≥ 0: thử lại được, sau wait (0 = theo nhịp lùi mặc định).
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
		return "", 0, nil // không có lựa chọn nào = câu trả lời rỗng, không phải lỗi để thử lại
	}
	return out.Choices[0].Message.Content, 0, nil
}

// retryAfter đọc Retry-After (số giây hoặc ngày giờ HTTP); không có / sai thì 0 (theo nhịp lùi mặc định).
func retryAfter(v string) time.Duration {
	if s, err := strconv.Atoi(v); err == nil && s >= 0 {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(time.Until(t), 0)
	}
	return 0
}

// delivered lưu lượt vào lịch sử CHỈ sau khi callback được nhận: lượt người dùng không thấy thì không làm ngữ cảnh cho lượt sau.
func (l *llmAnswerer) delivered(in inbound, answer string) {
	l.hist.add(in.ConversationID, labeled(in), defuse(answer), time.Now()) // model có thể chép nhãn giả vào câu trả lời
}

// history giữ N lượt hỏi–đáp gần nhất theo conversation_id, trong bộ nhớ: trần số hội thoại (đầy thì bỏ hội thoại lâu nhất không dùng), trần
// tổng byte mỗi hội thoại (maxHistoryBytes, bỏ lượt cũ nhất; một lượt tự nó vượt trần thì không lưu) và TTL.
// shortcut: mất khi khởi động lại và không chia sẻ giữa nhiều bản cầu chạy song song — chuyển sang kho bền khi cần nhiều bản hoặc giữ qua khởi động lại.
type history struct {
	mu    sync.Mutex
	turns int
	cap   int
	ttl   time.Duration
	m     map[string]*conversation
}

type conversation struct {
	msgs []chatMessage // cặp user, assistant xen kẽ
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
	// Lượt tự nó vượt trần byte thì bỏ riêng lượt đó: thêm vào rồi cắt từ đầu (vòng dưới) sẽ xoá sạch lịch sử cũ lẫn chính nó. Không lưu bản cắt
	// ngắn: muốn giữ lịch sử cũ thì cần thêm một trần riêng cho mỗi lượt, và đoạn tài liệu cắt dở mời model "viết tiếp" bằng chữ bịa.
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
		c.msgs = c.msgs[2:] // bỏ lượt (user, assistant) cũ nhất
	}
	c.used = now
}

func msgBytes(msgs []chatMessage) (n int) {
	for _, m := range msgs {
		n += len(m.Content)
	}
	return n
}

// evict bỏ mọi hội thoại quá TTL; vẫn đầy thì bỏ hội thoại lâu nhất không dùng.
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

// ---------------------------------------------------------------------------
// Chế độ eais: POST /v1/ask
// ---------------------------------------------------------------------------

// eaisAnswerer hỏi EAIS. llm khác nil = cầu lai (EAIS_FALLBACK_LLM=1, chỉ phòng trong EAIS_ROOMS; xem fallback). fellBack = câu model của lượt
// dự phòng (khác rỗng = lượt này đã dự phòng; lịch sử lưu chữ đã giao, không phải câu thô này); route = route trong phản hồi EAIS (rỗng = EAIS không
// trả lời được, hoặc không được hỏi: câu "quá dài"); answererFor dựng một eaisAnswerer cho MỖI việc nên hai việc không dùng chung các trường này.
type eaisAnswerer struct {
	b        *bridge
	llm      *llmAnswerer
	fellBack string
	route    string
}

// fallbackOutcomes: kết cục EAIS mà cầu lai hỏi tiếp model — EAIS chạy xong và nói "không có tài liệu" / "ngoài phạm vi". Mọi kết cục khác giữ
// đúng câu của EAIS: RESOLVED (có căn cứ), CLARIFICATION_REQUIRED (hỏi lại), PERMISSION_DENIED (không được xem), SOURCE_CONFLICT /
// HUMAN_REVIEW_REQUIRED (tài liệu có nhưng cần người), kết cục lạ hay vắng. SYSTEM_FAILURE cũng giữ: nó thường là S9 đã chặn một bản nháp có số
// không căn cứ — hỏi model thay vào là đưa đúng rủi ro đó quay lại.
var fallbackOutcomes = map[string]bool{"OUT_OF_SCOPE": true, "INSUFFICIENT_EVIDENCE": true}

// fallbackRoutes: chỉ route tri thức (RAG) và ngoài phạm vi (REJECT) được dự phòng. Route số liệu (SQL_QUERY, CALCULATION, HYBRID_RETRIEVAL) thì
// không bao giờ (D-RAG-08: câu hỏi số liệu nghiệp vụ giữ nguyên, 0 lời gọi model); route lạ hay vắng cũng không.
var fallbackRoutes = map[string]bool{"RAG": true, "REJECT": true}

// historyRoutes: route của lượt EAIS được vào lịch sử llm — tức được gửi model ở các lượt dự phòng sau. Chỉ chữ mà D-RAG-08 đã cho ra model: RAG (đoạn
// người hỏi được xem), REJECT và CLARIFICATION (câu mẫu của pack, câu hỏi lại). Route số liệu (SQL_QUERY, CALCULATION, HYBRID_RETRIEVAL) và
// HUMAN_ESCALATION thì không bao giờ (số liệu nghiệp vụ 0 lời gọi model); route lạ hay vắng cũng không.
var historyRoutes = map[string]bool{"RAG": true, "REJECT": true, "CLARIFICATION": true}

// ask gọi EAIS một lần, KHÔNG thử lại: /v1/ask ghi vết và lịch sử hội thoại mỗi lượt, gọi lại sau một lần hết giờ có thể thành hai lượt.
// Thân đúng ba trường của askRequest (cmd/eais/server.go; EAIS từ chối trường lạ). Lỗi → bridge gửi busyAnswer, KHÔNG bao giờ hỏi model. Câu hỏi dài quá trần của
// EAIS thì KHÔNG gọi EAIS mà trả câu cố định: người hỏi vẫn nhận hồi âm (trả 400 cho bên chat thì không ai biết).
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
	ectx, cancel := context.WithTimeout(ctx, eaisTimeout) // chỉ lời gọi EAIS; lượt dự phòng (fallback) chạy dưới hạn của việc (ctx)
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
	if e.llm != nil { // chỉ bộ của cầu lai (mỗi việc một bộ, answererFor); bộ của MODE=eais dùng chung giữa các worker: ghi trường là đua dữ liệu
		e.route = out.Route
	}
	if e.llm != nil && fallbackOutcomes[out.Outcome] && strings.TrimSpace(out.Answer) != "" { // câu rỗng là EAIS hỏng, không phải "không có"
		return e.fallback(ctx, in, out), out.TraceID, nil
	}
	return out.Answer, out.TraceID, nil
}

// eaisReply: các trường cầu đọc từ phản hồi /v1/ask (contracts.AskResponse).
type eaisReply struct {
	Answer  string `json:"answer"`
	TraceID string `json:"trace_id"`
	Outcome string `json:"outcome"`
	Route   string `json:"route"`
	Verdict struct {
		Pass bool `json:"pass"`
	} `json:"verdict"`
}

// fallback (cầu lai, D-RAG-08 đường 2) hỏi model bằng lịch sử llm của phòng và lời dặn FALLBACK_SYSTEM_PROMPT, rồi gắn FALLBACK_LABEL lên đầu câu
// model — đứng ở dòng đầu của tin đầu nên chia / cắt tin (cắt từ cuối) không làm mất. Không hỏi model khi S9 không thông qua (verdict.pass = false,
// vd. SUBJECT_MISMATCH: tài liệu có số của đối tượng KHÁC cùng nhóm — model sẽ trả số bịa cho đúng đối tượng được hỏi) hoặc route không thuộc
// fallbackRoutes, hoặc khi câu hỏi mang chuỗi giống bí mật (D-RAG-06 / KO-5T: EAIS không gửi câu đó ra model, cầu cũng không — looksSecret), xét CẢ câu
// nguyên văn lẫn chữ thật gửi model (labeled: defuse bỏ ngoặc nhãn giả, token có thể dính vào chữ trước hoặc dài thêm — mỗi dạng bắt một ca dạng kia lọt).
// Model lỗi hay rỗng thì trả đúng câu "không có" của EAIS, không phải câu bận. Một dòng log "dự phòng" mỗi lần xét, không nội dung.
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
		case len(splitParts(a)) == 0: // rỗng, hoặc chỉ ký tự markdown mà bước chia tin bỏ hết: gửi đi chỉ còn cái nhãn
			result = "model rỗng, giữ EAIS"
		default:
			e.fellBack, answer = a, cfg.FallbackLabel+"\n"+a
		}
	}
	e.b.log.Info("dự phòng", "message_id", in.MessageID, "eais_outcome", out.Outcome, "route", out.Route, "kết quả", result, "lỗi", cause, "trace_id", out.TraceID)
	return answer
}

// looksSecret: bộ che của vết (traces.Sanitize — bộ S8 của EAIS dùng) đổi s, đổi bản gấp CHUNG với S8 (normalization.Raw — đúng chữ in.Raw mà S8 xét;
// cầu không tự liệt kê ký tự), hoặc đổi bản NFKC (gấp tương thích, rộng hơn — thiên an toàn). Khoá viết toàn chiều rộng, sau khoảng trắng lạ (U+2028,
// U+3000) hay có ký tự vô hình chen giữa chữ số chỉ khớp mẫu che sau khi gấp.
func looksSecret(s string) bool {
	for _, x := range []string{s, normalization.Raw(s), norm.NFKC.String(s)} {
		if traces.Sanitize(x) != x {
			return true
		}
	}
	return false
}

// delivered (cầu lai bật): lượt đã giao vào lịch sử llm của phòng — lượt EAIS lẫn lượt dự phòng —, đúng chữ ĐÃ GIAO (sau chia / cắt tin, như chế độ
// llm); lượt dự phòng bỏ nhãn đầu tin (nhãn đã qua cùng bước chia tin splitAnswer nên so được với dòng đầu của chữ đã giao). Không vào: route ngoài
// historyRoutes (gồm câu "quá dài": EAIS không được hỏi, route rỗng), và lượt mà câu hỏi hay câu giao có chuỗi giống bí mật (looksSecret; xét cả dạng
// nguyên văn lẫn dạng lưu — labeled / defuse — như fallback). Câu bận và câu cố định của cầu không tới đây (bridge.deliver, fixedAnswer).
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
