package main

import (
	"errors"
	"fmt"
	"golang.org/x/text/unicode/norm"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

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
