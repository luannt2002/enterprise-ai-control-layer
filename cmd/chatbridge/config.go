package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"
)

func endpoint(base, path, name string, errs *[]error) string {
	u, err := url.Parse(base)
	if base == "" || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		*errs = append(*errs, fmt.Errorf("%s%s phải là URL http(s) có host", envPrefix, name))
		return ""
	}
	return strings.TrimRight(base, "/") + path
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chatbridge: cấu hình sai:\n"+err.Error())
		os.Exit(2)
	}
	b := newBridge(cfg, log)
	if b.db, err = openChatDB(context.Background(), cfg.ChatDBURL); err != nil {
		fmt.Fprintln(os.Stderr, "chatbridge: CHAT_DB_URL:", err)
		os.Exit(2)
	}
	if b.db != nil {
		b.room = pgRoom{b.db}
	}
	if cfg.TurnLogDir != "" {
		if err := os.MkdirAll(cfg.TurnLogDir, 0o700); err != nil {
			fmt.Fprintln(os.Stderr, "chatbridge: TURN_LOG_DIR:", err)
			os.Exit(2)
		}
	}
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chatbridge:", err)
		os.Exit(1)
	}
	fmt.Printf("đang nghe %s (chế độ %s, phòng đi EAIS: %v, dự phòng model: %v, phòng đọc ảnh: %v, phòng đọc tệp: %v, ngữ cảnh DB chat: %v, lịch sử DB: %d tin, cửa sổ tệp phòng: %s, "+
		"effort tệp: %q, k kho: %d, lời dặn chuyên gia: %d ký tự, nhật ký lượt: %q)\n", ln.Addr(), cfg.Mode,
		slices.Sorted(maps.Keys(cfg.EAISRooms)), cfg.EAISFallbackLLM, slices.Sorted(maps.Keys(cfg.ImageRooms)), slices.Sorted(maps.Keys(cfg.FileRooms)), b.db != nil,
		cfg.HistoryDBMessages, cfg.FileRoomWindow, cfg.FileEffort, cfg.KhoK, len([]rune(cfg.ExpertPrompt)), cfg.TurnLogDir)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dropped := serve(ctx, b, ln, log)
	log.Info("đã dừng", "câu trả lời bị bỏ lúc tắt", dropped)
}

func serve(ctx context.Context, b *bridge, ln net.Listener, log *slog.Logger) int64 {
	srv := &http.Server{Handler: b.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	shut := make(chan struct{})
	go func() {
		<-ctx.Done()
		sctx, scancel := context.WithTimeout(context.Background(), shutdownHTTP)
		defer scancel()
		_ = srv.Shutdown(sctx)
		close(shut)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		log.Error("server dừng", "lỗi", err.Error())
		cancel()
	}
	<-shut
	return b.drain(shutdownGrace)
}
