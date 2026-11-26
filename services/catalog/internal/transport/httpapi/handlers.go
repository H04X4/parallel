// Package httpapi — HTTP-транспорт Catalog Service (публичный, без JWT).
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/services/catalog/internal/application"
	"github.com/H04X4/parallel/services/catalog/internal/domain"
)

// Handlers — обработчики каталога.
type Handlers struct {
	svc *application.Service
	log *slog.Logger
}

// NewHandlers создаёт обработчики.
func NewHandlers(svc *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, log: log}
}

// Router регистрирует маршруты каталога.
func (h *Handlers) Router() *httpx.Router {
	rt := httpx.HealthMux("catalog")

	rt.Handle("GET", "/v1/catalog/status", h.status)
	rt.Handle("GET", "/v1/catalog/stores", h.listStores)
	rt.Handle("GET", "/v1/catalog/stores/{id}", h.getStore)
	rt.Handle("GET", "/v1/catalog/stores/{storeId}/categories", h.categories)
	rt.Handle("GET", "/v1/catalog/stores/{storeId}/products", h.products)
	rt.Handle("GET", "/v1/catalog/stores/{storeId}/products/{id}", h.product)
	rt.Handle("GET", "/v1/catalog/stores/{storeId}/products/{id}/substitutes", h.substitutes)
	rt.Handle("GET", "/v1/catalog/stores/{storeId}/search", h.search)
	rt.Handle("GET", "/v1/catalog/stores/{storeId}/barcode/{barcode}", h.barcode)

	return rt
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, httpx.NotFound("не найдено"))
	case errors.Is(err, domain.ErrInvalidInput):
		httpx.WriteError(w, httpx.BadRequest("invalid_input", err.Error()))
	case errors.Is(err, domain.ErrUpstream):
		httpx.WriteError(w, httpx.ServiceUnavailable("внешний источник данных недоступен"))
	default:
		httpx.WriteError(w, httpx.Internal("ошибка каталога"))
	}
}

func (h *Handlers) status(w http.ResponseWriter, r *http.Request) error {
	st, err := h.svc.Status(r.Context())
	if err != nil {
		writeErr(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, st)
	return nil
}

func (h *Handlers) listStores(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	limit := atoiDefault(q.Get("limit"), 50)
	items, err := h.svc.ListStores(q.Get("city"), q.Get("q"), limit)
	if err != nil {
		writeErr(w, err)
		return nil
	}
	src := domain.SourceDemo
	if len(items) > 0 {
		src = items[0].Source
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "source": src})
	return nil
}

func (h *Handlers) getStore(w http.ResponseWriter, r *http.Request) error {
	store, err := h.svc.Store(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"store": store})
	return nil
}

func (h *Handlers) categories(w http.ResponseWriter, r *http.Request) error {
	items, err := h.svc.Categories(r.PathValue("storeId"))
	if err != nil {
		writeErr(w, err)
		return nil
	}
	src := domain.SourceDemo
	if len(items) > 0 {
		src = items[0].Source
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "source": src})
	return nil
}

func (h *Handlers) products(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	page, err := h.svc.Products(
		r.PathValue("storeId"),
		q.Get("category_id"),
		q.Get("q"),
		q.Get("sort"),
		atoiDefault(q.Get("limit"), 30),
		atoiDefault(q.Get("offset"), 0),
	)
	if err != nil {
		writeErr(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, page)
	return nil
}

func (h *Handlers) product(w http.ResponseWriter, r *http.Request) error {
	p, err := h.svc.Product(r.PathValue("storeId"), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"product": p})
	return nil
}

func (h *Handlers) substitutes(w http.ResponseWriter, r *http.Request) error {
	limit := atoiDefault(r.URL.Query().Get("limit"), 12)
	items, src, err := h.svc.Substitutes(r.PathValue("storeId"), r.PathValue("id"), limit)
	if err != nil {
		writeErr(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "source": src, "note": "items[0] — исходный товар",
	})
	return nil
}

func (h *Handlers) search(w http.ResponseWriter, r *http.Request) error {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := atoiDefault(r.URL.Query().Get("limit"), 30)
	items, src, err := h.svc.Search(r.PathValue("storeId"), q, limit)
	if err != nil {
		writeErr(w, err)
		return nil
	}
	if items == nil {
		items = []domain.Product{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "source": src, "query": q})
	return nil
}

func (h *Handlers) barcode(w http.ResponseWriter, r *http.Request) error {
	p, err := h.svc.Barcode(r.PathValue("storeId"), r.PathValue("barcode"))
	if err != nil {
		writeErr(w, err)
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"product": p})
	return nil
}

func atoiDefault(v string, def int) int {
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
}
