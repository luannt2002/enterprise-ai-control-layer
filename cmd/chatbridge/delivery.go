package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (b *bridge) deliver(in inbound, a answerer, t *turnLog, body []byte, parts []string, cut int, outcome, cause, traceID string, start time.Time) {
	defer b.wg.Done()
	defer func() { <-b.sending }()
	defer func() {
		if p := recover(); p != nil {
			b.log.Error("panic trong deliver", "message_id", in.MessageID, "panic", p)
		}
	}()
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
