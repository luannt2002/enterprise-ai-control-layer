package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	webhookPath = "/v1/hooks/chat-question"

	maxBody          = 256 << 10
	maxQuestionBytes = maxAnswerBytes
	maxRequestID     = 2048
	maxCallbackURL   = 2048
	maxIDDigits      = 32

	maxAnswerBytes = 16384

	maxAnswerParts = 10

	maxCallbackBody = 60 << 10

	maxHorizon = 24 * time.Hour

	maxAttachments   = 4
	maxAttachmentURL = 2048
	maxCaptionBytes  = 1024
	maxFileNameBytes = 1024
	maxMimeTypeBytes = 255

	maxKeyInError = 64
)

type inbound struct {
	RequestID       string
	CallbackURL     string
	Question        string
	ConversationID  string
	MessageID       string
	SenderContactID string
	SentAt          time.Time
	ExpiresAt       time.Time
	Attachments     []attachment
	Dropped         []string
	Context         []string
}

type attachment struct {
	MessageID, Kind, Relation, URL, MimeType, FileName, Caption, SentAt string
}

var attachmentFields = map[string]bool{"message_id": false, "kind": false, "relation": false, "url": false, "mime_type": false,
	"size_bytes": true, "width": true, "height": true, "file_name": false, "caption": false, "sent_at": false}

const recentWindow = 60 * time.Second

func (in inbound) imageURLs() []string {
	recentOK := refersToImage(in.Question) || callOnly(in.Question)
	type img struct {
		url string
		at  time.Time
	}
	var imgs []img
	for _, a := range in.Attachments {
		at, _ := time.Parse(time.RFC3339, a.SentAt)
		d := in.SentAt.Sub(at)
		if a.Kind == "image" && (a.Relation != "recent" || recentOK || !in.SentAt.IsZero() && d >= 0 && d <= recentWindow) {
			imgs = append(imgs, img{a.URL, at})
		}
	}
	slices.Reverse(imgs)
	slices.SortStableFunc(imgs, func(x, y img) int { return x.at.Compare(y.at) })
	var out []string
	for _, i := range imgs {
		out = append(out, i.url)
	}
	return out
}

type callbackBody struct {
	RequestID string   `json:"request_id"`
	Answers   []string `json:"answers"`
}

func decodeInbound(b []byte) (inbound, error) {
	var in inbound
	var sentAt, expiresAt string
	fields := map[string]*string{
		"request_id": &in.RequestID, "callback_url": &in.CallbackURL, "question": &in.Question,
		"conversation_id": &in.ConversationID, "message_id": &in.MessageID, "sender_contact_id": &in.SenderContactID,
		"sent_at": &sentAt, "expires_at": &expiresAt,
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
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
		if !ok && k != "attachments" {
			return in, fmt.Errorf("trường lạ %q", truncate(k, maxKeyInError))
		}
		if seen[k] {
			return in, fmt.Errorf("khoá trùng %q", k)
		}
		seen[k] = true
		if !ok {
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				return in, fmt.Errorf("JSON hỏng: %v", err)
			}
			in.Attachments, in.Dropped = parseAttachments(raw)
			continue
		}
		v, err := dec.Token()
		if err != nil {
			return in, fmt.Errorf("JSON hỏng: %v", err)
		}
		switch v := v.(type) {
		case string:
			*dst = v
		case nil:
		default:
			return in, fmt.Errorf("trường %q phải là chuỗi", k)
		}
	}
	if _, err := dec.Token(); err != nil {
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

func parseAttachments(raw json.RawMessage) (kept []attachment, dropped []string) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, _ := dec.Token(); t != json.Delim('[') {
		return nil, []string{"attachments không phải mảng: bỏ cả"}
	}
	for i := 0; dec.More(); i++ {
		if i == maxAttachments {
			return kept, append(dropped, fmt.Sprintf("quá %d phần tử: bỏ từ phần tử thứ %d", maxAttachments, maxAttachments+1))
		}
		var e json.RawMessage
		if dec.Decode(&e) != nil {
			break
		}
		a, err := decodeAttachment(e)
		if err == nil {
			err = a.validate()
		}
		if err != nil {
			dropped = append(dropped, fmt.Sprintf("[%d] %v", i, err))
			continue
		}
		kept = append(kept, a)
	}
	return kept, dropped
}

func decodeAttachment(raw json.RawMessage) (attachment, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return attachment{}, errors.New("phần tử không phải đối tượng JSON")
	}
	m := map[string]string{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return attachment{}, fmt.Errorf("JSON hỏng: %v", err)
		}
		k, _ := t.(string)
		num, known := attachmentFields[k]
		if !known {
			return attachment{}, fmt.Errorf("trường lạ %q", truncate(k, maxKeyInError))
		}
		if _, dup := m[k]; dup {
			return attachment{}, fmt.Errorf("khoá trùng %q", k)
		}
		v, err := dec.Token()
		if err != nil {
			return attachment{}, fmt.Errorf("JSON hỏng: %v", err)
		}
		switch v := v.(type) {
		case string:
			if num {
				return attachment{}, fmt.Errorf("%q phải là số nguyên ≥ 0", k)
			}
			m[k] = v
		case json.Number:
			if n, err := strconv.ParseInt(v.String(), 10, 64); !num || err != nil || n < 0 {
				return attachment{}, fmt.Errorf("%q sai kiểu (chuỗi, hoặc số nguyên ≥ 0 với size_bytes / width / height)", k)
			}
			m[k] = v.String()
		case nil:
			m[k] = ""
		default:
			return attachment{}, fmt.Errorf("%q không được là đối tượng / mảng", k)
		}
	}
	return attachment{MessageID: m["message_id"], Kind: m["kind"], Relation: m["relation"], URL: m["url"], MimeType: m["mime_type"],
		FileName: m["file_name"], Caption: m["caption"], SentAt: m["sent_at"]}, nil
}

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

func (a attachment) validate() error {
	switch {
	case !digits(a.MessageID):
		return fmt.Errorf("message_id phải là chuỗi 1–%d chữ số", maxIDDigits)
	case a.Kind != "image" && a.Kind != "file":
		return errors.New(`kind phải là "image" hoặc "file"`)
	case a.Relation != "self" && a.Relation != "quoted" && a.Relation != "recent":
		return errors.New(`relation phải là "self", "quoted" hoặc "recent"`)
	case len(a.URL) > maxAttachmentURL || !asciiOnly(a.URL) || !httpsURL(a.URL):
		return fmt.Errorf("url phải là URL https tuyệt đối, chỉ ký tự ASCII, có host, không userinfo, ≤ %d byte", maxAttachmentURL)
	case a.FileName != "" && a.Kind != "file":
		return errors.New("file_name chỉ đi với kind file")
	case len(a.Caption) > maxCaptionBytes || len(a.FileName) > maxFileNameBytes || len(a.MimeType) > maxMimeTypeBytes:
		return fmt.Errorf("caption / file_name dài quá %d byte, hoặc mime_type quá %d byte", maxCaptionBytes, maxMimeTypeBytes)
	}
	if _, err := time.Parse(time.RFC3339, a.SentAt); err != nil {
		return errors.New("sent_at thiếu hoặc không phải RFC3339")
	}
	return nil
}

func asciiOnly(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Opaque == "" && u.User == nil && u.Hostname() != ""
}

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

func clampAnswer(s string) string { return truncate(strings.TrimSpace(s), maxAnswerBytes) }

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := max(0, limit-len(ellipsis))
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strings.TrimSpace(s[:cut]) + ellipsis
}

func fitCallback(requestID string, answers []string) ([]byte, []string) {
	answers = slices.Clone(answers)
	for {
		body, _ := marshalJSON(callbackBody{RequestID: requestID, Answers: answers})
		over, i := len(body)-maxCallbackBody, len(answers)-1
		if over <= 0 {
			return body, answers
		}
		js, _ := marshalJSON(answers[i])
		size := len(js) - 2
		keep := len(answers[i]) * (size - over) / size
		switch {
		case keep > len(ellipsis):
			answers[i] = truncate(answers[i], keep)
		case i > 0:
			answers = answers[:i]
			answers[i-1] = truncate(answers[i-1]+ellipsis, maxAnswerBytes)
		default:
			return body, answers
		}
	}
}

var (
	paragraphBreak = regexp.MustCompile(`\n[ \t]*\n`)
	mdHeading      = regexp.MustCompile(`(?m)^#{1,6}[ \t]+`)
	mdBullet       = regexp.MustCompile(`(?m)^[ \t]*[*•][ \t]+`)
)

const headingRunes = 60

func splitAnswer(s string) []string {
	parts := splitParts(s)
	for i := range parts {
		parts[i] = clampAnswer(parts[i])
	}
	return parts
}

func cutCount(before, after []string) int {
	n := len(before) - len(after)
	for i := range after {
		if after[i] != before[i] {
			n++
		}
	}
	return n
}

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

const callTag = "@bot"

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

var leadingJunk = regexp.MustCompile(`^(?:[\s,;:.!?…]|\(\)|\[\]|\{\})+`)

func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_'
}

var callWords = regexp.MustCompile(`^(?:ơi(?: ơi)?|alo+|a lô|ê|nè)$`)

func callOnly(q string) bool {
	w := strings.Join(strings.FieldsFunc(norm.NFC.String(strings.ToLower(q)), func(r rune) bool { return !wordRune(r) || r == '_' }), " ")
	return w == "" || callWords.MatchString(w)
}

var (
	imagePrev = map[string]bool{"như": true, "trong": true, "xem": true, "ở": true, "theo": true, "cái": true, "tấm": true, "bức": true}
	imageNext = map[string]bool{"trên": true, "này": true, "dưới": true, "đó": true, "kèm": true, "bên": true, "vừa": true, "có": true, "thì": true,
		"em": true, "anh": true, "chị": true, "mình": true, "nha": true, "nhé": true, "ạ": true, "gửi": true, "giúp": true}
)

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
	apart := func(a, b int) bool { return strings.Trim(q[a:b], " \t") != "" }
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
