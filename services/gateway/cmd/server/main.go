// Command gateway — API Gateway: единая точка входа клиентского приложения.
//
// Отвечает за маршрутизацию к микросервисам, проверку JWT, проброс
// идентификатора пользователя (X-User-ID), rate limiting и CORS.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/H04X4/parallel/pkg/authn"
	"github.com/H04X4/parallel/pkg/config"
	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/pkg/logx"
	"github.com/H04X4/parallel/pkg/ratelimit"
)

// route — маршрут public API к внутреннему сервису.
type route struct {
	// prefix — путь после "/api/v1/" (напр. "auth").
	prefix string
	// target — базовый URL сервиса.
	target string
	// public — маршруты, не требующие JWT (auth-ручки, каталог).
	public bool
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gateway:", err)
		os.Exit(1)
	}
}

func run() error {
	port := config.GetInt("GATEWAY_PORT", 8080)
	log := logx.New(config.Get("GATEWAY_LOG_LEVEL", "info"))

	secret, err := config.MustRequire("JWT_SECRET")
	if err != nil {
		return err
	}
	tokens, err := authn.NewManager(secret,
		config.GetDuration("JWT_ACCESS_TTL", 15*time.Minute),
		config.GetDuration("JWT_REFRESH_TTL", 30*24*time.Hour))
	if err != nil {
		return err
	}

	routes := []route{
		{prefix: "auth", target: config.Get("AUTH_URL", "http://localhost:8081"), public: true},
		{prefix: "users", target: config.Get("USER_URL", "http://localhost:8082")},
		{prefix: "catalog", target: config.Get("CATALOG_URL", "http://localhost:8083"), public: true},
		{prefix: "baskets", target: config.Get("BASKET_URL", "http://localhost:8084")},
		{prefix: "optimize", target: config.Get("OPTIMIZATION_URL", "http://localhost:8085")},
		{prefix: "runs", target: config.Get("OPTIMIZATION_URL", "http://localhost:8085")},
		{prefix: "receipts", target: config.Get("RECEIPT_URL", "http://localhost:8086")},
		{prefix: "charity", target: config.Get("CHARITY_URL", "http://localhost:8087"), public: false},
		{prefix: "analytics", target: config.Get("ANALYTICS_URL", "http://localhost:8088")},
	}

	proxies := make(map[string]*httputil.ReverseProxy, len(routes))
	for _, rt := range routes {
		u, err := url.Parse(rt.target)
		if err != nil {
			return fmt.Errorf("некорректный URL сервиса %s: %w", rt.target, err)
		}
		p := httputil.NewSingleHostReverseProxy(u)
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 35 * time.Second
		p.Transport = transport
		originalDirector := p.Director
		p.Director = func(r *http.Request) {
			originalDirector(r)
			r.Header.Del("Origin")
			r.Header.Del("X-Forwarded-For")
		}
		p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
			logx.From(r.Context(), log).Error("upstream_error",
				"path", r.URL.Path, "target", rt.target, "error", e.Error())
			httpx.WriteError(w, httpx.ServiceUnavailable("сервис временно недоступен"))
		}
		proxies[rt.prefix] = p
	}

	// Ограничение частоты: 60 запросов/с на IP, burst 120.
	limiter := ratelimit.New(60, 120)
	// Отдельный, более строгий лимит на аутентификацию: 5 р/с.
	authLimiter := ratelimit.New(5, 10)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.HealthHandler("gateway"))

	if dir := config.Get("GATEWAY_WEB_DIR", ""); dir != "" {
		files := http.FileServer(http.Dir(dir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.Header().Set("Allow", "GET, HEAD")
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			files.ServeHTTP(w, r)
		})
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
		if path == r.URL.Path {
			httpx.WriteError(w, httpx.NotFound("маршрут не найден"))
			return
		}
		prefix := strings.SplitN(path, "/", 2)[0]

		var matched *route
		for i := range routes {
			if routes[i].prefix == prefix {
				matched = &routes[i]
				break
			}
		}
		if matched == nil {
			httpx.WriteError(w, httpx.NotFound("маршрут не найден"))
			return
		}

		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if !limiter.Allow(ip) {
			httpx.WriteError(w, httpx.TooMany("слишком много запросов"))
			return
		}

		r.Header.Del("X-User-ID")
		r.Header.Del("X-User-Guest")
		needAuth := !matched.public
		if matched.prefix == "auth" {
			switch path {
			case "auth/register", "auth/login", "auth/guest", "auth/refresh", "auth/logout":
				needAuth = r.Method != http.MethodPost
			default:
				needAuth = true
			}
		}
		if matched.prefix == "charity" && r.Method == http.MethodGet {
			needAuth = !(path == "charity/status" || path == "charity/history" ||
				path == "charity/needs" || strings.HasPrefix(path, "charity/needs/"))
		}

		if needAuth {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				httpx.WriteError(w, httpx.Unauthorized("отсутствует токен доступа"))
				return
			}
			claims, err := tokens.Parse(strings.TrimPrefix(header, "Bearer "))
			if err != nil || claims.TokenType != "access" {
				httpx.WriteError(w, httpx.Unauthorized("недействительный токен доступа"))
				return
			}
			r = r.WithContext(authn.WithClaims(r.Context(), claims))
			r.Header.Set("X-User-ID", claims.UserID)
			r.Header.Set("X-User-Guest", fmt.Sprintf("%t", claims.Guest))
		}

		if matched.prefix == "auth" && !needAuth && !authLimiter.Allow(ip) {
			httpx.WriteError(w, httpx.TooMany("слишком много попыток, попробуйте позже"))
			return
		}

		// Пробрасываем request id внутрь.
		if rid := w.Header().Get("X-Request-ID"); rid != "" {
			r.Header.Set("X-Request-ID", rid)
		}

		// Сервисы обслуживают пути вида /v1/... — восстанавливаем полный путь.
		r.URL.Path = "/v1/" + path
		r.URL.RawPath = ""
		proxies[prefix].ServeHTTP(w, r)
	})

	addr := net.JoinHostPort(config.Get("GATEWAY_HOST", "127.0.0.1"), fmt.Sprint(port))
	return httpx.NewServer(addr, log, mux).Run(context.Background())
}
