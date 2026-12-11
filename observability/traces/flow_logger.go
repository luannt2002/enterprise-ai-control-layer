package traces

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
)

type FlowLogger interface {
	Enabled() bool
	StageStart(traceID, stage string, detail map[string]any)
	StageEnd(traceID, stage string, durationMs int64, detail map[string]any)
	Decision(traceID, stage, outcome, reason string, detail map[string]any)
	DataPoint(traceID, stage, label string, value any)
}

type NoopFlowLogger struct{}

func (NoopFlowLogger) Enabled() bool                                           { return false }
func (NoopFlowLogger) StageStart(string, string, map[string]any)               {}
func (NoopFlowLogger) StageEnd(string, string, int64, map[string]any)          {}
func (NoopFlowLogger) Decision(string, string, string, string, map[string]any) {}
func (NoopFlowLogger) DataPoint(string, string, string, any)                   {}

type DevFlowLogger struct {
	mu      sync.Mutex
	w       io.Writer
	secrets map[string]string
}

func NewDevFlowLogger(w io.Writer) *DevFlowLogger {
	if w == nil {
		w = io.Discard
	}
	return &DevFlowLogger{w: w}
}

func (l *DevFlowLogger) WithSecrets(secrets map[string]string) *DevFlowLogger {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	l.secrets = secrets
	l.mu.Unlock()
	return l
}

func (l *DevFlowLogger) Enabled() bool { return l != nil }

func (l *DevFlowLogger) StageStart(traceID, stage string, detail map[string]any) {
	if l == nil {
		return
	}
	l.emit(traceID, stage, "START", 0, "", "", detail)
}

func (l *DevFlowLogger) StageEnd(traceID, stage string, durationMs int64, detail map[string]any) {
	if l == nil {
		return
	}
	l.emit(traceID, stage, "END", durationMs, "", "", detail)
}

func (l *DevFlowLogger) Decision(traceID, stage, outcome, reason string, detail map[string]any) {
	if l == nil {
		return
	}
	l.emit(traceID, stage, "DECISION", -1, outcome, reason, detail)
}

func (l *DevFlowLogger) DataPoint(traceID, stage, label string, value any) {
	if l == nil {
		return
	}
	l.emit(traceID, stage, "DATA", -1, label, "", map[string]any{"value": value})
}

func (l *DevFlowLogger) emit(traceID, stage, kind string, durationMs int64, tag, reason string, detail map[string]any) {
	if strings.TrimSpace(traceID) == "" {
		traceID = "-"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "[%s] [%s] %s", traceID, stage, kind)
	if kind == "END" {
		fmt.Fprintf(&sb, " (%dms)", durationMs)
	}
	if tag != "" {
		fmt.Fprintf(&sb, " %s", RedactTraceText(tag, l.secrets))
	}
	if reason != "" {
		fmt.Fprintf(&sb, " reason=%q", PrecutWhitespace(RedactTraceText(reason, l.secrets), 240))
	}
	if len(detail) > 0 {
		redacted := RedactDeep(detail, l.secrets)
		if b, err := json.Marshal(redacted); err == nil {
			fmt.Fprintf(&sb, " %s", PrecutWhitespace(string(b), 512))
		}
	}
	sb.WriteByte('\n')

	l.mu.Lock()
	_, _ = io.WriteString(l.w, sb.String())
	l.mu.Unlock()
}

type flowLoggerCtxKey struct{}
type traceIDCtxKey struct{}

func WithFlowLogger(ctx context.Context, fl FlowLogger) context.Context {
	if fl == nil {
		fl = NoopFlowLogger{}
	}
	return context.WithValue(ctx, flowLoggerCtxKey{}, fl)
}

func FlowLoggerFrom(ctx context.Context) FlowLogger {
	if ctx == nil {
		return NoopFlowLogger{}
	}
	if fl, ok := ctx.Value(flowLoggerCtxKey{}).(FlowLogger); ok && fl != nil {
		return fl
	}
	return NoopFlowLogger{}
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDCtxKey{}, strings.TrimSpace(traceID))
}

func TraceIDFrom(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(traceIDCtxKey{}).(string); ok {
		return id
	}
	return ""
}
