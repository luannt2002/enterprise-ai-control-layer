package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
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
