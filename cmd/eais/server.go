package main

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/ingestion"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxAskBody    = 64 << 10
	maxIngestBody = 1 << 10
	saveTimeout   = 5 * time.Second
	ingestTimeout = 15 * time.Minute
)

const maxCommandBody = 8 << 10

type counters struct {
	Unauthenticated atomic.Int64
	TraceSaveFailed atomic.Int64
	UsageSaveFailed atomic.Int64
	IngestDenied    atomic.Int64
	HostRejected    atomic.Int64
}

type server struct {
	app              *app
	st               store
	log              *slog.Logger
	principals       map[string]contracts.Principal
	authenticator    auth.Authenticator
	sso              auth.SSOProvider
	askTimeout       time.Duration
	hostGuard        bool
	inspectorEnabled bool
	cnt              counters
	metrics          *traces.TenantMetricsRegistry
	jobs             *ingestion.JobRegistry
	askLimiter       *slidingRateLimiter
	loginLimiter     *slidingRateLimiter
	trustedProxies   []*net.IPNet
	flowLog          traces.FlowLogger
	enterpriseCfg    EnterpriseRAGConfig
	failures         *traces.FailureRecorder
	tenantLockMu     sync.Mutex
	tenantIngestMu   map[contracts.TenantID]*sync.Mutex
}

func (s *server) tenantIngestMutex(tenant contracts.TenantID) *sync.Mutex {
	s.tenantLockMu.Lock()
	defer s.tenantLockMu.Unlock()
	if s.tenantIngestMu == nil {
		s.tenantIngestMu = make(map[contracts.TenantID]*sync.Mutex)
	}
	mu := s.tenantIngestMu[tenant]
	if mu == nil {
		mu = &sync.Mutex{}
		s.tenantIngestMu[tenant] = mu
	}
	return mu
}

func newServer(a *app, principals map[string]contracts.Principal, log *slog.Logger) *server {
	ecfg, err := LoadEnterpriseRAGConfig(os.Getenv)
	if err != nil && log != nil {
		log.Warn("invalid enterprise RAG config, using defaults", "err", err.Error())
	}
	var failures *traces.FailureRecorder
	if fwPath := os.Getenv("EAIS_FAILURE_FLYWHEEL_PATH"); fwPath != "" {
		rec, _, fErr := OpenFailureRecorderFromEnv(fwPath, a.dlp)
		if fErr != nil && log != nil {
			log.Warn("failed to initialize failure flywheel recorder", "err", fErr.Error())
		} else {
			failures = rec
		}
	}
	jobs := ingestion.NewJobRegistry(1024)
	if jobPath := strings.TrimSpace(os.Getenv("EAIS_JOBS_STATE_PATH")); jobPath != "" {
		if fStore, jErr := ingestion.NewFileJobStore(jobPath); jErr == nil {
			if pReg, pErr := ingestion.NewPersistentJobRegistry(1024, fStore); pErr == nil {
				jobs = pReg
			}
		} else if log != nil {
			log.Warn("failed to open persistent job store, falling back to memory", "err", jErr.Error())
		}
	}
	return &server{
		app:            a,
		st:             a.st,
		log:            log,
		principals:     principals,
		authenticator:  auth.NewStaticAuthenticator(principals),
		askTimeout:     660 * time.Second,
		metrics:        traces.NewTenantMetricsRegistry(2048),
		jobs:           jobs,
		askLimiter:     newSlidingRateLimiter(envRPM("EAIS_ASK_RPM", 120), time.Minute, 4096),
		loginLimiter:   newSlidingRateLimiter(envRPM("EAIS_LOGIN_RPM", 20), time.Minute, 4096),
		trustedProxies: parseTrustedProxies(os.Getenv("EAIS_TRUSTED_PROXIES")),
		enterpriseCfg:  ecfg,
		failures:       failures,
		flowLog:        traces.NoopFlowLogger{},
	}
}

func (s *server) withSSO(sso auth.SSOProvider, jwtAuth auth.Authenticator) *server {
	s.sso = sso
	s.authenticator = auth.NewTokenRouterAuthenticator(jwtAuth, s.authenticator)
	return s
}

type errBody struct {
	Error   string `json:"error"`
	Fault   string `json:"fault,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
}

const (
	maxEvidenceK     = 12
	defaultEvidenceK = 6
)

type evidenceRequest struct {
	Text string `json:"text"`
	K    int    `json:"k"`
}

type askRequest struct {
	Text           string `json:"text"`
	ConversationID string `json:"conversation_id"`
	MessageID      string `json:"message_id"`
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	if s.sso != nil {
		mux.HandleFunc("POST /v1/auth/sso/login", s.limitIP(s.loginLimiter, s.ssoLogin))
		mux.HandleFunc("POST /v1/auth/sso/delegate", s.authed(s.ssoDelegate))
		mux.HandleFunc("POST /v1/auth/sso/logout", s.authed(s.ssoLogout))
		mux.HandleFunc("GET /v1/auth/userinfo", s.authed(s.ssoUserInfo))
	}
	mux.HandleFunc("POST /v1/ask", s.authed(s.limitPrincipal(s.askLimiter, s.ask)))
	mux.HandleFunc("POST /v1/ask/stream", s.authed(s.limitPrincipal(s.askLimiter, s.askStream)))
	mux.HandleFunc("POST /v1/evidence", s.authed(s.limitPrincipal(s.askLimiter, s.evidence)))
	mux.HandleFunc("POST /v1/mcp", s.authed(s.limitPrincipal(s.askLimiter, s.mcpPost)))
	mux.HandleFunc("POST /v1/ingest", s.authed(s.ingest))
	mux.HandleFunc("POST /v1/ingest/upload", s.authed(s.uploadDocument))
	mux.HandleFunc("GET /v1/jobs/{id}", s.authed(s.jobGet))
	mux.HandleFunc("GET /v1/trace/{id}", s.authed(s.traceGet))
	mux.HandleFunc("GET /v1/metrics", s.authed(s.metricsGet))
	if s.inspectorEnabled {
		mux.HandleFunc("GET /debug/inspector", s.inspectorUI)
		mux.HandleFunc("POST /v1/inspect/ingest", s.authed(s.inspectIngest))
		mux.HandleFunc("POST /v1/inspect/evidence", s.authed(s.limitPrincipal(s.askLimiter, s.inspectEvidence)))
		mux.HandleFunc("POST /v1/inspect/verify", s.authed(s.inspectVerify))
	}

	for _, name := range s.app.tools.Names() {
		if p := s.app.cmds[name]; p != nil {
			mux.HandleFunc("POST /v1/commands/"+name, s.authed(s.command(p)))
		}
	}
	return s.logged(s.recoverPanic(s.guardHost(mux)))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				s.log.Error("panic trong HTTP handler", "path", r.URL.Path, "panic", p)
				writeJSON(w, http.StatusInternalServerError, errBody{Error: "lỗi hệ thống nội bộ", Fault: contracts.FaultCode})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *server) logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if s.flowLog != nil && s.flowLog.Enabled() {
			r = r.WithContext(traces.WithFlowLogger(r.Context(), s.flowLog))
		}
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if r.URL.Path == "/healthz" && sw.status == http.StatusOK {
			return
		}
		s.log.Info("yêu cầu", "method", r.Method, "path", r.URL.Path, "status", sw.status, "ms", time.Since(start).Milliseconds(), "trace_id", w.Header().Get("X-Trace-Id"))
	})
}

func (s *server) guardHost(next http.Handler) http.Handler {
	if !s.hostGuard {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopbackHost(r.Host) {
			s.cnt.HostRejected.Add(1)
			s.log.Warn("từ chối Host không phải loopback (chế độ dev)", "host", traces.Sanitize(r.Host), "remote", r.RemoteAddr)
			writeJSON(w, http.StatusForbidden, errBody{Error: "Host không phải loopback (chế độ dev)", Fault: contracts.FaultPolicy})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) authed(h func(http.ResponseWriter, *http.Request, contracts.Principal)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reason := "thiếu hoặc sai dạng tiêu đề Authorization"
		if tok, ok := auth.BearerToken(r.Header.Get("Authorization")); ok {
			if s.authenticator != nil {
				if pr, err := s.authenticator.Authenticate(r.Context(), tok); err == nil {
					if fl := traces.FlowLoggerFrom(r.Context()); fl.Enabled() {
						fl.Decision(traces.TraceIDFrom(r.Context()), "AUTH", "allow", "authenticated", map[string]any{
							"principal_id": pr.ID,
							"tenant":       pr.TenantID,
							"roles":        pr.Roles,
						})
					}
					h(w, r, pr.Clone())
					return
				} else {
					reason = err.Error()
				}
			}
		}
		if fl := traces.FlowLoggerFrom(r.Context()); fl.Enabled() {
			fl.Decision(traces.TraceIDFrom(r.Context()), "AUTH", "deny", reason, map[string]any{"path": r.URL.Path})
		}
		s.cnt.Unauthenticated.Add(1)
		s.log.Warn("chưa xác thực", "lý do", reason, "method", r.Method, "path", r.URL.Path, "remote", r.RemoteAddr)
		w.Header().Set("WWW-Authenticate", `Bearer realm="eais"`)
		writeJSON(w, http.StatusUnauthorized, errBody{Error: "chưa xác thực: cần tiêu đề Authorization: Bearer <token>", Fault: contracts.FaultPolicy})
	}
}

func (s *server) limitIP(lim *slidingRateLimiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ok, wait := lim.Allow(clientIPKey(r, s.trustedProxies)); !ok {
			writeRateLimited(w, wait)
			return
		}
		next(w, r)
	}
}

func (s *server) limitPrincipal(lim *slidingRateLimiter, next func(http.ResponseWriter, *http.Request, contracts.Principal)) func(http.ResponseWriter, *http.Request, contracts.Principal) {
	return func(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
		key := string(pr.TenantID) + "|" + pr.ID
		if ok, wait := lim.Allow(key); !ok {
			writeRateLimited(w, wait)
			return
		}
		next(w, r, pr)
	}
}
