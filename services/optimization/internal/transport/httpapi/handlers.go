// Package httpapi — HTTP-транспорт Optimization Service.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/services/optimization/internal/application"
	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// Handlers — обработчики Optimization Service.
type Handlers struct {
	svc *application.Service
	log *slog.Logger
}

// NewHandlers создаёт обработчики.
func NewHandlers(svc *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, log: log}
}

// Router регистрирует маршруты сервиса.
func (h *Handlers) Router() *httpx.Router {
	rt := httpx.HealthMux("optimization")

	rt.Handle("POST", "/v1/optimize", h.withUser(h.optimize))
	rt.Handle("POST", "/v1/optimize/recompute", h.withUser(h.recompute))
	rt.Handle("GET", "/v1/runs", h.withUser(h.listRuns))
	rt.Handle("GET", "/v1/runs/{id}", h.withUser(h.getRun))
	rt.Handle("POST", "/v1/runs/{id}/save", h.withUser(h.saveVariant))
	rt.Handle("GET", "/v1/runs/{id}/saved", h.withUser(h.listSaved))

	return rt
}

// userID извлекает идентификатор, проставленный gateway (X-User-ID).
func userID(r *http.Request) (string, error) {
	id := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if id == "" {
		return "", httpx.Unauthorized("требуется аутентификация")
	}
	return id, nil
}

// withUser — middleware: маршруты доступны только аутентифицированным
// пользователям (идентификатор приходит от gateway после проверки JWT).
func (h *Handlers) withUser(next func(http.ResponseWriter, *http.Request, string) error) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		uid, err := userID(r)
		if err != nil {
			return err
		}
		return next(w, r, uid)
	}
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, httpx.NotFound("запуск не найден"))
	case errors.Is(err, domain.ErrEmptyBasket):
		httpx.WriteError(w, httpx.BadRequest("empty_basket", "корзина пуста — добавьте товары перед оптимизацией"))
	case errors.Is(err, domain.ErrInvalidInput):
		httpx.WriteError(w, httpx.BadRequest("invalid_input", err.Error()))
	case errors.Is(err, domain.ErrUpstreamDown):
		httpx.WriteError(w, httpx.ServiceUnavailable("каталог или корзина временно недоступны, попробуйте позже"))
	default:
		httpx.WriteError(w, httpx.Internal("не удалось выполнить оптимизацию"))
	}
}

func (h *Handlers) optimize(w http.ResponseWriter, r *http.Request, uid string) error {
	var in struct {
		BasketID       string              `json:"basket_id"`
		Mode           string              `json:"mode"`
		Goal           string              `json:"goal"`
		Constraints    domain.Constraints  `json:"constraints"`
		CandidateLimit int                 `json:"candidate_limit"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.BasketID) == "" {
		return httpx.BadRequest("invalid_input", "не указан basket_id")
	}
	run, err := h.svc.Optimize(r.Context(), uid, domain.Request{
		BasketID:       in.BasketID,
		Mode:           in.Mode,
		Goal:           in.Goal,
		Constraints:    in.Constraints,
		CandidateLimit: in.CandidateLimit,
	})
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"run": run})
	return nil
}

func (h *Handlers) recompute(w http.ResponseWriter, r *http.Request, uid string) error {
	var in struct {
		RunID            string   `json:"run_id"`
		LockedProductIDs []string `json:"locked_product_ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.RunID) == "" {
		return httpx.BadRequest("invalid_input", "не указан run_id")
	}
	run, err := h.svc.Recompute(r.Context(), uid, in.RunID, in.LockedProductIDs)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"run": run})
	return nil
}

func (h *Handlers) listRuns(w http.ResponseWriter, r *http.Request, uid string) error {
	q := r.URL.Query()
	var basketID *string
	if v := strings.TrimSpace(q.Get("basket_id")); v != "" {
		basketID = &v
	}
	limit := 20
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := h.svc.ListRuns(uid, basketID, limit)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	if items == nil {
		items = []domain.Run{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

func (h *Handlers) getRun(w http.ResponseWriter, r *http.Request, uid string) error {
	run, err := h.svc.GetRun(uid, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"run": run})
	return nil
}

func (h *Handlers) saveVariant(w http.ResponseWriter, r *http.Request, uid string) error {
	var in struct {
		Label       string `json:"label"`
		VariantKey  string `json:"variant_key"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	saved, err := h.svc.SaveVariant(uid, r.PathValue("id"), in.Label, in.VariantKey)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"saved": saved})
	return nil
}

func (h *Handlers) listSaved(w http.ResponseWriter, r *http.Request, uid string) error {
	items, err := h.svc.ListSaved(uid, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	if items == nil {
		items = []domain.SavedVariant{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}
