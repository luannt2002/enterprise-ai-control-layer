package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

func serveProd(parent context.Context, cfg config, addrFlag string, stdout, stderr io.Writer) int {
	flowCfg := LoadFlowLogConfig(ModeProd, os.Getenv)
	if err := flowCfg.Validate(); err != nil {
		fmt.Fprintln(stderr, "serve:", err)
		return 2
	}
	if cfg.Pack == "" {
		cfg.Pack = strings.TrimSpace(os.Getenv("EAIS_PACK"))
	}
	if cfg.Data == "" {
		cfg.Data = strings.TrimSpace(os.Getenv("EAIS_DATA"))
	}
	if cfg.Pack == "" || cfg.Data == "" {
		fmt.Fprintln(stderr, "serve: cần -pack/EAIS_PACK và -data/EAIS_DATA cho chế độ production")
		return 2
	}
	signingKey := os.Getenv("EAIS_SSO_SIGNING_KEY")
	issuer := strings.TrimSpace(os.Getenv("EAIS_SSO_ISSUER"))
	if issuer == "" {
		issuer = "eais-sso"
	}
	signer, err := auth.NewHS256Signer([]byte(signingKey), issuer, nil)
	if err != nil {
		fmt.Fprintln(stderr, "serve: khởi tạo JWT signer thất bại:", err)
		return 2
	}
	addr := strings.TrimSpace(addrFlag)
	if addr == "" {
		addr = strings.TrimSpace(os.Getenv("EAIS_LISTEN"))
	}
	if addr == "" {
		addr = ":8080"
	}

	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewJSONHandler(stderr, nil))
	st, ok := openStore(ctx, stderr)
	if !ok {
		return 1
	}
	defer st.Close()

	cfg.Answer = true
	a, err := newApp(cfg, st, log)
	if err != nil {
		fmt.Fprintln(stderr, "serve:", traces.Sanitize(err.Error()))
		return 1
	}
	sso, err := auth.NewDirectorySSOProvider(signer, st, st, nil)
	if err != nil {
		fmt.Fprintln(stderr, "serve: khởi tạo SSO provider thất bại:", err)
		return 1
	}
	srv := newServer(a, nil, log)
	srv.flowLog = flowCfg.NewLogger(io.Discard)
	srv.sso = sso
	srv.authenticator = auth.NewJWTAuthenticator(signer, st)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintln(stderr, "serve:", err)
		return 2
	}
	ectx, ecancel := context.WithTimeout(ctx, ingestTimeout)
	_, err = a.embed(ectx)
	ecancel()
	if err != nil {
		ln.Close()
		fmt.Fprintln(stderr, "serve:", traces.Sanitize(err.Error()))
		return 1
	}

	log.Info("khởi động máy chủ production", "addr", ln.Addr().String(), "tenant", a.tenantID(), "model", a.model.name, "code_version", buildRevision())
	fmt.Fprintf(stdout, "đang nghe http://%s\n", ln.Addr())
	hs := &http.Server{
		Handler:           srv.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
	done := make(chan error, 1)
	go func() { done <- hs.Serve(ln) }()
	select {
	case err := <-done:
		fmt.Fprintln(stderr, "serve:", err)
		return 1
	case <-ctx.Done():
	}
	shutCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := hs.Shutdown(shutCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(stderr, "serve: tắt chưa gọn:", err)
	}
	return 0
}
