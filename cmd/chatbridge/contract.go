package main

// Hợp đồng webhook giữa ứng dụng chat và cầu. MỌI tên trường, giới hạn và luật định dạng của hợp đồng nằm ở tệp này: bên kia đổi hợp
// đồng thì chỉ sửa tệp này (và test của nó).
//
//   Vào:  POST /v1/hooks/chat-question, Authorization: Bearer <khoá chung>, Content-Type: application/json
//         {"request_id","callback_url","question","conversation_id","message_id","sender_contact_id","sent_at"?,"expires_at"}
//         cầu trả 202 khi ĐÃ NHẬN (chưa có câu trả lời). Mỗi chỗ thành viên tag bot trong question là đúng chữ callTag ("@bot").
//   Ra:   POST callback_url {"request_id": <nguyên văn>, "answers": [1..maxAnswerParts tin, mỗi tin 1..maxAnswerBytes byte]}, cả thân
//         ≤ maxCallbackBody byte, trước expires_at; 429 thì chờ max(Retry-After, nhịp lùi), 5xx / lỗi mạng thì nghỉ lùi, rồi gửi lại ĐÚNG
//         thân đó tới expires_at; 4xx khác thì thôi.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	webhookPath = "/v1/hooks/chat-question"
	// maxBody: trần thân webhook. Ca xấu nhất hợp lệ: câu hỏi maxQuestionBytes toàn ký tự điều khiển (JSON thoát \uXXXX, 6 byte mỗi byte)
	// cộng request_id, callback_url cũng thoát 6× ⇒ ~120 KiB.
	maxBody          = 128 << 10
	maxQuestionBytes = maxAnswerBytes // câu hỏi là một tin chat: không dài hơn trần tin của bên chat (byte UTF-8)
	maxRequestID     = 2048
	maxCallbackURL   = 2048
	maxIDDigits      = 32
	// maxAnswerBytes: trần answer của bên chat, tính bằng BYTE UTF-8 (bên chat kiểm len() SAU khi cắt khoảng trắng hai đầu; chữ Việt có dấu
	// tốn 2–3 byte). Quá trần bên chat từ chối, mà 4xx thì không gửi lại ⇒ mất câu trả lời; nên cầu tự cắt trước khi gửi (clampAnswer).
	maxAnswerBytes = 16384
	// maxAnswerParts: bên chat nhận 1..10 tin mỗi câu trả lời; một tin sai (rỗng, quá trần) là cả lô bị từ chối.
	maxAnswerParts = 10
	// maxCallbackBody: bên chat đọc thân callback tối đa 64 KiB (quá thì 400, mà 4xx không gửi lại ⇒ mất cả câu trả lời); chừa 4 KiB.
	maxCallbackBody = 60 << 10
	// maxHorizon: expires_at xa hơn bị từ chối. Giữ bộ nhớ chống trùng có hạn (mỗi request_id sống tới expires_at của nó).
	maxHorizon = 24 * time.Hour
)

// inbound là thân webhook (ứng dụng chat → cầu).
type inbound struct {
	RequestID       string // token có chữ ký của bên chat: gửi lại NGUYÊN VĂN, không bao giờ log
	CallbackURL     string
	Question        string
	ConversationID  string
	MessageID       string
	SenderContactID string
	SentAt          time.Time // có thể vắng (zero)
	ExpiresAt       time.Time
}

// callbackBody là thân POST callback_url (cầu → ứng dụng chat).
type callbackBody struct {
	RequestID string   `json:"request_id"`
	Answers   []string `json:"answers"`
}

// decodeInbound giải mã thân webhook một cách CHẶT: đúng một đối tượng JSON phẳng, mọi giá trị là chuỗi (null = vắng), trường lạ hay khoá
// trùng bị từ chối, không có gì thừa sau đối tượng. Tự duyệt token vì encoding/json lặng lẽ lấy giá trị SAU CÙNG của khoá trùng.
func decodeInbound(b []byte) (inbound, error) {
	var in inbound
	var sentAt, expiresAt string
	fields := map[string]*string{
		"request_id": &in.RequestID, "callback_url": &in.CallbackURL, "question": &in.Question,
		"conversation_id": &in.ConversationID, "message_id": &in.MessageID, "sender_contact_id": &in.SenderContactID,
		"sent_at": &sentAt, "expires_at": &expiresAt,
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return in, errors.New("thân phải là một đối tượng JSON")
	}
	seen := map[string]bool{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return in, fmt.Errorf("JSON hỏng: %v", err)
		}
		k, _ := t.(string)
		dst, ok := fields[k]
		if !ok {
			return in, fmt.Errorf("trường lạ %q", k)
		}
		if seen[k] {
			return in, fmt.Errorf("khoá trùng %q", k)
		}
		seen[k] = true
		v, err := dec.Token()
		if err != nil {
			return in, fmt.Errorf("JSON hỏng: %v", err)
		}
		switch v := v.(type) {
		case string:
			*dst = v
		case nil: // null = vắng
		default:
			return in, fmt.Errorf("trường %q phải là chuỗi", k)
		}
	}
	if _, err := dec.Token(); err != nil { // '}' đóng đối tượng
		return in, fmt.Errorf("JSON hỏng: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return in, errors.New("có nội dung thừa sau đối tượng JSON")
	}
	var err error
	if sentAt != "" {
		if in.SentAt, err = time.Parse(time.RFC3339, sentAt); err != nil {
			return in, errors.New("sent_at không phải RFC3339")
		}
	}
	if expiresAt != "" {
		if in.ExpiresAt, err = time.Parse(time.RFC3339, expiresAt); err != nil {
			return in, errors.New("expires_at không phải RFC3339")
		}
	}
	return in, nil
}

// validate kiểm luật của hợp đồng (trừ danh sách host callback — đó là cấu hình an ninh của cầu, xem bridge.callbackAllowed).
func (in inbound) validate(now time.Time) error {
	switch {
	case in.RequestID == "" || len(in.RequestID) > maxRequestID:
		return fmt.Errorf("request_id rỗng hoặc dài quá %d byte", maxRequestID)
	case in.CallbackURL == "" || len(in.CallbackURL) > maxCallbackURL:
		return fmt.Errorf("callback_url rỗng hoặc dài quá %d byte", maxCallbackURL)
	case strings.TrimSpace(in.Question) == "":
		return errors.New("question rỗng")
	case len(in.Question) > maxQuestionBytes:
		return fmt.Errorf("question dài quá %d byte", maxQuestionBytes)
	case !digits(in.ConversationID) || !digits(in.MessageID) || !digits(in.SenderContactID):
		return fmt.Errorf("conversation_id, message_id, sender_contact_id phải là chuỗi 1–%d chữ số", maxIDDigits)
	case in.ExpiresAt.IsZero():
		return errors.New("thiếu expires_at")
	case !now.Before(in.ExpiresAt):
		return errors.New("expires_at đã qua")
	case in.ExpiresAt.After(now.Add(maxHorizon)):
		return fmt.Errorf("expires_at xa quá %s", maxHorizon)
	}
	return nil
}

// digits: 1..maxIDDigits chữ số ASCII. Chặn "/" hay ".." lọt vào khoá hội thoại.
func digits(s string) bool {
	if s == "" || len(s) > maxIDDigits {
		return false
	}
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

const ellipsis = "…"

// clampAnswer cắt khoảng trắng hai đầu rồi giữ trong maxAnswerBytes BYTE (truncate).
func clampAnswer(s string) string { return truncate(strings.TrimSpace(s), maxAnswerBytes) }

// truncate: s dài quá limit (≥ 4) byte thì cắt ở ranh giới rune (không bao giờ giữa một rune) sao cho kết quả cộng "…" (3 byte) ≤ limit.
func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit - len(ellipsis)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strings.TrimSpace(s[:cut]) + ellipsis
}

// fitCallback dựng thân callback (đúng các byte sẽ gửi) và giữ nó ≤ maxCallbackBody bằng cách cắt TỪ CUỐI: tin cuối không còn gì đáng giữ
// thì bỏ (tin trước thành tin cuối, mang "…"), không thì cắt tin cuối theo tỉ lệ byte JSON còn thừa. Đo lại sau mỗi lần cắt (thoát JSON
// làm byte gửi đi dài hơn chữ). Vẫn 1..maxAnswerParts tin, không tin rỗng.
func fitCallback(requestID string, answers []string) ([]byte, []string) {
	answers = slices.Clone(answers)
	for {
		body, _ := marshalJSON(callbackBody{RequestID: requestID, Answers: answers}) // chỉ có chuỗi: không lỗi được
		over, i := len(body)-maxCallbackBody, len(answers)-1
		if over <= 0 {
			return body, answers
		}
		js, _ := marshalJSON(answers[i])
		size := len(js) - 2 // bỏ hai dấu nháy
		keep := len(answers[i]) * (size - over) / size
		switch {
		case keep > len(ellipsis):
			answers[i] = truncate(answers[i], keep)
		case i > 0:
			answers = answers[:i]
			answers[i-1] = truncate(answers[i-1]+ellipsis, maxAnswerBytes)
		default: // một tin, không cắt thêm được: không xảy ra với các trần hiện có (request_id ≤ 2048 byte)
			return body, answers
		}
	}
}

var (
	paragraphBreak = regexp.MustCompile(`\n[ \t]*\n`)
	mdHeading      = regexp.MustCompile(`(?m)^#{1,6}[ \t]+`)
	mdBullet       = regexp.MustCompile(`(?m)^[ \t]*[*•][ \t]+`)
)

// headingRunes: đoạn một dòng ngắn hơn chừng này mà không kết thúc bằng . ! … là tiêu đề / câu dẫn ("Cấu trúc cơ bản", "Xử lý như sau").
const headingRunes = 60

// splitAnswer = splitParts, rồi mỗi tin qua clampAnswer.
func splitAnswer(s string) []string {
	parts := splitParts(s)
	for i := range parts {
		parts[i] = clampAnswer(parts[i])
	}
	return parts
}

// cutCount: số tin bị trần byte (clampAnswer, fitCallback) cắt bớt hoặc bỏ — so các tin trước (splitParts) và sau khi áp trần.
func cutCount(before, after []string) int {
	n := len(before) - len(after)
	for i := range after {
		if after[i] != before[i] {
			n++
		}
	}
	return n
}

// splitParts chia câu trả lời thành các tin chat theo đoạn (ngăn bằng dòng trống), đúng thứ tự: bỏ markdown mà ứng dụng chat hiện nguyên ký tự
// (**, `, tiêu đề #; gạch đầu dòng * thành -), bỏ đoạn rỗng, tiêu đề đi cùng đoạn ngay sau, dư quá maxAnswerParts thì gộp dần cặp kề nhau
// ngắn nhất (các tin đều nhau, không dồn cả đuôi vào tin cuối). Chưa áp trần byte. Không có tin nào ⇒ nil (không có gì để gửi).
func splitParts(s string) []string {
	s = strings.NewReplacer("**", "", "`", "", "\x00", "").Replace(s)
	s = mdBullet.ReplaceAllString(mdHeading.ReplaceAllString(s, ""), "- ")
	var parts []string
	carry := ""
	for _, p := range paragraphBreak.Split(s, -1) {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		head := isHeading(p)
		if carry != "" {
			p = carry + "\n" + p
		}
		if carry = ""; head {
			carry = p
			continue
		}
		parts = append(parts, p)
	}
	if carry != "" {
		parts = append(parts, carry)
	}
	for len(parts) > maxAnswerParts {
		best := 0
		for i := 1; i < len(parts)-1; i++ {
			if len(parts[i])+len(parts[i+1]) < len(parts[best])+len(parts[best+1]) {
				best = i
			}
		}
		parts = slices.Replace(parts, best, best+2, parts[best]+"\n\n"+parts[best+1])
	}
	return parts
}

func isHeading(p string) bool {
	last, _ := utf8.DecodeLastRuneInString(p)
	return !strings.Contains(p, "\n") && utf8.RuneCountInString(p) <= headingRunes && !strings.ContainsRune(".!…", last)
}

// callTag: ứng dụng chat thay mỗi chỗ tag bot trong question bằng đúng chữ này. Đó là dấu GỌI, không phải nội dung: để nguyên thì chữ "bot" làm lệch
// truy hồi của EAIS ("@bot <câu>" ra đoạn lạc đề) và câu chỉ có tag rơi xuống model.
const callTag = "@bot"

// dropCallTag bỏ mọi callTag đứng thành token riêng — trước (xét chữ ĐÃ GIỮ, nên "@bot@bot" bỏ cả hai) và sau không dính chữ, số, dấu kết hợp hay "_":
// "@bota", "@botanic", "a@bot.vn" giữ nguyên — cùng khoảng trắng ngang ngay sau nó; rồi gộp khoảng trắng thừa trong từng dòng và cắt phần thừa ở đầu câu
// (leadingJunk: ", cho hỏi…" thành "cho hỏi…", "(@bot) hỏi" thành "hỏi"). Câu không có dấu gọi trả nguyên văn.
func dropCallTag(q string) string {
	var b strings.Builder
	dropped := false
	for i := 0; i < len(q); {
		before, _ := utf8.DecodeLastRuneInString(b.String())
		after, _ := utf8.DecodeRuneInString(q[min(i+len(callTag), len(q)):])
		if strings.HasPrefix(q[i:], callTag) && !wordRune(before) && !wordRune(after) {
			for i += len(callTag); i < len(q) && (q[i] == ' ' || q[i] == '\t'); i++ {
			}
			dropped = true
			continue
		}
		b.WriteByte(q[i])
		i++
	}
	if !dropped {
		return q
	}
	lines := strings.Split(b.String(), "\n")
	for i, l := range lines {
		lines[i] = strings.Join(strings.Fields(l), " ")
	}
	return leadingJunk.ReplaceAllString(strings.TrimSpace(strings.Join(lines, "\n")), "")
}

// leadingJunk: khoảng trắng, dấu ngắt câu và cặp ngoặc RỖNG còn lại ở đầu câu sau khi bỏ dấu gọi. Không cắt "-" (số âm) hay ngoặc có nội dung.
var leadingJunk = regexp.MustCompile(`^(?:[\s,;:.!?…]|\(\)|\[\]|\{\})+`)

func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_'
}

// callWords: thán từ gọi. Câu (đã bỏ dấu gọi) chỉ còn MỘT trong các cụm này — sau khi bỏ dấu câu, emoji, khoảng trắng — là chỉ gọi bot, không có gì
// để hỏi: ơi, ơi ơi, alo (cả alo kéo dài: aloo, alooo…), a lô, ê, nè. Giữ NGẮN: lời chào có nội dung ("chào bạn", "hello") vẫn là câu hỏi thường.
var callWords = regexp.MustCompile(`^(?:ơi(?: ơi)?|alo+|a lô|ê|nè)$`)

// callOnly: q (đã bỏ dấu gọi) rỗng sau khi bỏ mọi thứ không phải chữ / số, hoặc chỉ còn một thán từ gọi (callWords).
func callOnly(q string) bool {
	w := strings.Join(strings.FieldsFunc(norm.NFC.String(strings.ToLower(q)), func(r rune) bool { return !wordRune(r) || r == '_' }), " ")
	return w == "" || callWords.MatchString(w)
}

// imagePrev / imageNext: từ NGAY TRƯỚC / NGAY SAU "hình" / "ảnh" khiến nó là chữ trỏ tới ảnh kèm theo (refersToImage). Hai tập NGẮN, cố ý.
var (
	imagePrev = map[string]bool{"như": true, "trong": true, "xem": true, "ở": true, "theo": true, "cái": true, "tấm": true, "bức": true}
	imageNext = map[string]bool{"trên": true, "này": true, "dưới": true, "đó": true, "kèm": true, "bên": true, "vừa": true, "có": true, "thì": true,
		"em": true, "anh": true, "chị": true, "mình": true, "nha": true, "nhé": true, "ạ": true, "gửi": true, "giúp": true}
)

// refersToImage: phần chữ (đã bỏ dấu gọi) trỏ tới ảnh / hình kèm theo ("như hình trên", "trong ảnh có gì", "Ảnh này bị gì"). Payload chưa mang ảnh:
// hỏi kho hay model thì câu trả lời đoán nội dung ảnh (ca thật: trả lời bằng một công thức khác hẳn công thức trong ảnh). Tiếng Việt ghép theo âm tiết
// ("tình hình", "mô hình", "ảnh hưởng", "hình thành", "hình như" = có vẻ), nên "hình" / "ảnh" — CÓ DẤU, "anh" là đại từ — chỉ tính khi ĐỦ HAI phía: từ
// ngay trước thuộc imagePrev hoặc nó đứng đầu câu (không có từ trước, hay ngăn với từ trước bằng dấu câu / xuống dòng), VÀ từ ngay sau thuộc imageNext
// hoặc hết câu / dấu câu. Từ sau là số ("Ảnh 05" — tên tài liệu trong kho) hay từ khác thì không tính.
// shortcut: nhận diện bằng tách từ + hai tập từ ngắn, lọt cách viết khác ("em gửi ảnh") — nâng lên khi payload có attachments[].
func refersToImage(q string) bool {
	q = norm.NFC.String(strings.ToLower(q))
	type word struct {
		s          string
		start, end int
	}
	var ws []word
	start := -1
	for i, r := range q + " " {
		if wordRune(r) {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			ws, start = append(ws, word{q[start:i], start, i}), -1
		}
	}
	apart := func(a, b int) bool { return strings.Trim(q[a:b], " \t") != "" } // giữa hai từ có dấu câu / xuống dòng
	for i, w := range ws {
		if w.s != "hình" && w.s != "ảnh" {
			continue
		}
		prevOK := i == 0 || apart(ws[i-1].end, w.start) || imagePrev[ws[i-1].s]
		nextOK := i == len(ws)-1 || apart(w.end, ws[i+1].start) || imageNext[ws[i+1].s]
		if prevOK && nextOK {
			return true
		}
	}
	return false
}
