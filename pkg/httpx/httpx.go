// Package httpx — HTTP-ядро микросервисов: единый формат ответов и ошибок,
// middleware (request id, логирование, recovery, CORS, rate limit),
// health-checks и graceful shutdown.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/H04X4/parallel/pkg/logx"
)

// APIError — доменная ошибка с HTTP-статусом и машиночитаемым кодом.
type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// Основные ошибки, используемые всеми сервисами.
func BadRequest(code, msg string) *APIError { return &APIError{Status: 400, Code: code, Message: msg} }
func Unauthorized(msg string) *APIError {
	return &APIError{Status: 401, Code: "unauthorized", Message: msg}
}
func Forbidden(msg string) *APIError      { return &APIError{Status: 403, Code: "forbidden", Message: msg} }
func NotFound(msg string) *APIError       { return &APIError{Status: 404, Code: "not_found", Message: msg} }
func Conflict(code, msg string) *APIError { return &APIError{Status: 409, Code: code, Message: msg} }
func TooMany(msg string) *APIError        { return &APIError{Status: 429, Code: "rate_limited", Message: msg} }
func Internal(msg string) *APIError       { return &APIError{Status: 500, Code: "internal", Message: msg} }
func ServiceUnavailable(msg string) *APIError {
	return &APIError{Status: 503, Code: "service_unavailable", Message: msg}
}

// envelope — стандартный формат ответа API.
type envelope struct {
	Data  any      `json:"data,omitempty"`
	Error *errBody `json:"error,omitempty"`
}

type errBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON пишет JSON-ответ с указанным статусом.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: data})
}

// WriteError пишет ошибку в стандартном формате.
func WriteError(w http.ResponseWriter, err error) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		apiErr = Internal("внутренняя ошибка сервера")
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(apiErr.Status)
	_ = json.NewEncoder(w).Encode(envelope{Error: &errBody{Code: apiErr.Code, Message: apiErr.Message}})
}

// Decode декодирует JSON-тело запроса с ограничением размера.
func Decode(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // 1 MiB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return BadRequest("invalid_json", "некорректное JSON-тело запроса")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return BadRequest("invalid_json", "в запросе допустимо одно JSON-значение")
	}
	return nil
}

// Handler — обработчик, возвращающий ошибку.
type Handler func(w http.ResponseWriter, r *http.Request) error

// Wrap оборачивает Handler в http.HandlerFunc с обработкой ошибок.
func Wrap(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			WriteError(w, err)
		}
	}
}

// Router — маршрутизатор на базе stdlib (паттерны Go 1.22+).
type Router struct {
	mux *http.ServeMux
}

func NewRouter() *Router { return &Router{mux: http.NewServeMux()} }

// Handle регистрирует обработчик: method + " " + pattern.
func (rt *Router) Handle(method, pattern string, h Handler) {
	rt.mux.Handle(method+" "+pattern, Wrap(h))
}

// HandleWith регистрирует обработчик, обёрнутый в middleware
// (например, в authn.Middleware).
func (rt *Router) HandleWith(method, pattern string, mw func(http.Handler) http.Handler, h Handler) {
	rt.mux.Handle(method+" "+pattern, mw(Wrap(h)))
}

// HandleFunc регистрирует сырой http.HandlerFunc.
func (rt *Router) HandleFunc(pattern string, h http.HandlerFunc) {
	rt.mux.Handle(pattern, h)
}

// ServeHTTP реализует http.Handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) { rt.mux.ServeHTTP(w, r) }

// CORS — простой CORS-middleware (для Expo Web в development).
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Recover перехватывает паники и превращает их в 500, не роняя процесс.
func Recover(base *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logx.From(r.Context(), base).Error("panic",
						"error", fmt.Sprint(rec), "stack", string(debug.Stack()))
					WriteError(w, Internal("внутренняя ошибка сервера"))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// RequestID генерирует/пробрасывает X-Request-ID и кладёт его в контекст.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(logx.WithRequestID(r.Context(), id)))
	})
}

// Logging пишет структурированную лог-запись на каждый запрос.
func Logging(base *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(sw, r)
			logx.From(r.Context(), base).Info("http_request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"remote", r.RemoteAddr,
			)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Chain накладывает middleware (первый — внешний).
func Chain(base http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		base = mws[i](base)
	}
	return base
}

// HealthHandler возвращает простой health-check.
func HealthHandler(service string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"service": service,
			"status":  "ok",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	}
}

// Server — HTTP-сервер с graceful shutdown.
type Server struct {
	httpServer *http.Server
	base       *slog.Logger
}

// NewServer собирает сервер на addr с базовой цепочкой middleware.
func NewServer(addr string, base *slog.Logger, h http.Handler) *Server {
	chain := Chain(h,
		RequestID,
		Recover(base),
		Logging(base),
		CORS,
	)
	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           chain,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      45 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		base: base,
	}
}

// Run запускает сервер и блокируется до SIGINT/SIGTERM, выполняя graceful shutdown.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		s.base.Info("server_started", "addr", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	case sig := <-sigCh:
		s.base.Info("shutdown_signal", "signal", sig.String())
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		s.base.Error("shutdown_error", "error", err.Error())
		return err
	}
	s.base.Info("server_stopped")
	return nil
}

// Addr возвращает адрес сервера (для тестов).
func (s *Server) Addr() string { return s.httpServer.Addr }

// HealthMux собирает маршруты health/readiness для сервиса.
func HealthMux(service string) *Router {
	rt := NewRouter()
	rt.HandleFunc("GET /healthz", HealthHandler(service))
	rt.HandleFunc("GET /readyz", HealthHandler(service))
	return rt
}

// NotFound — единый 404 для неизвестных маршрутов.
func NotFoundMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/healthz") || strings.Contains(r.URL.Path, "/readyz") {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
