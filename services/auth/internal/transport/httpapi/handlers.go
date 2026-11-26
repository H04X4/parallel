// Package httpapi — HTTP-транспорт Auth Service.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/H04X4/parallel/pkg/authn"
	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/pkg/ratelimit"
	"github.com/H04X4/parallel/services/auth/internal/application"
	"github.com/H04X4/parallel/services/auth/internal/domain"
)

// Handlers — обработчики HTTP Auth Service.
type Handlers struct {
	svc    *application.Service
	tokens *authn.Manager
	log    *slog.Logger
	login  *ratelimit.Limiter
}

// NewHandlers создаёт обработчики.
func NewHandlers(svc *application.Service, tokens *authn.Manager, log *slog.Logger) *Handlers {
	return &Handlers{
		svc:    svc,
		tokens: tokens,
		log:    log,
		// Защита от перебора паролей: 5 попыток/с на ключ.
		login: ratelimit.New(5, 10),
	}
}

// Router регистрирует маршруты сервиса.
func (h *Handlers) Router() *httpx.Router {
	rt := httpx.HealthMux("auth")

	rt.Handle("POST", "/v1/auth/register", h.register)
	rt.Handle("POST", "/v1/auth/login", h.loginHandler)
	rt.Handle("POST", "/v1/auth/guest", h.guest)
	rt.Handle("POST", "/v1/auth/refresh", h.refresh)
	rt.Handle("POST", "/v1/auth/logout", h.logout)

	// Защищённые маршруты.
	auth := h.tokens.Middleware
	rt.HandleWith("GET", "/v1/auth/me", auth, h.me)
	rt.HandleWith("DELETE", "/v1/auth/me", auth, h.deleteMe)

	return rt
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCreds):
		httpx.WriteError(w, httpx.Unauthorized("неверный email или пароль"))
	case errors.Is(err, domain.ErrEmailTaken):
		httpx.WriteError(w, httpx.Conflict("email_taken", "пользователь с таким email уже существует"))
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, httpx.NotFound("пользователь не найден"))
	case errors.Is(err, domain.ErrRevoked):
		httpx.WriteError(w, httpx.Unauthorized("сессия отозвана, выполните вход повторно"))
	case errors.Is(err, domain.ErrInvalidInput):
		httpx.WriteError(w, httpx.BadRequest("invalid_input", err.Error()))
	default:
		httpx.WriteError(w, httpx.Internal("ошибка аутентификации"))
	}
}

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) error {
	var in application.RegisterInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	user, pair, err := h.svc.Register(in)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"user": user, "tokens": pair})
	return nil
}

func (h *Handlers) loginHandler(w http.ResponseWriter, r *http.Request) error {
	key := r.RemoteAddr
	if !h.login.Allow(key) {
		httpx.WriteError(w, httpx.TooMany("слишком много попыток входа, попробуйте позже"))
		return nil
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	user, pair, err := h.svc.Login(in.Email, in.Password)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": user, "tokens": pair})
	return nil
}

func (h *Handlers) guest(w http.ResponseWriter, _ *http.Request) error {
	user, pair, err := h.svc.Guest()
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"user": user, "tokens": pair})
	return nil
}

func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	pair, err := h.svc.Refresh(in.RefreshToken)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"tokens": pair})
	return nil
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := h.svc.Logout(in.RefreshToken); err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "logged_out"})
	return nil
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) error {
	userID, ok := authn.UserID(r.Context())
	if !ok {
		return httpx.Unauthorized("требуется аутентификация")
	}
	user, err := h.svc.Me(userID)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": user})
	return nil
}

func (h *Handlers) deleteMe(w http.ResponseWriter, r *http.Request) error {
	userID, ok := authn.UserID(r.Context())
	if !ok {
		return httpx.Unauthorized("требуется аутентификация")
	}
	if err := h.svc.DeleteMe(userID); err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "deleted"})
	return nil
}
