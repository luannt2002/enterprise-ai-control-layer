package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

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
