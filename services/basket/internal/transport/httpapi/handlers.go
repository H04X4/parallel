package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/services/basket/internal/application"
	"github.com/H04X4/parallel/services/basket/internal/domain"
)

type endpoints struct{ service *application.Service }

func Router(s *application.Service) http.Handler {
	h := endpoints{s}
	rt := httpx.HealthMux("basket")
	rt.Handle("GET", "/v1/baskets", authenticated(h.list))
	rt.Handle("POST", "/v1/baskets", authenticated(h.create))
	rt.Handle("GET", "/v1/baskets/{id}", authenticated(h.get))
	rt.Handle("PATCH", "/v1/baskets/{id}", authenticated(h.edit))
	rt.Handle("DELETE", "/v1/baskets/{id}", authenticated(h.remove))
	rt.Handle("POST", "/v1/baskets/{id}/clone", authenticated(h.clone))
	rt.Handle("GET", "/v1/baskets/{id}/totals", authenticated(h.totals))
	rt.Handle("POST", "/v1/baskets/{id}/items", authenticated(h.addItem))
	rt.Handle("PATCH", "/v1/baskets/{id}/items/{itemId}", authenticated(h.updateItem))
	rt.Handle("DELETE", "/v1/baskets/{id}/items/{itemId}", authenticated(h.removeItem))
	return rt
}

type action func(http.ResponseWriter, *http.Request, uuid.UUID, uuid.UUID, uuid.UUID) error

func authenticated(run action) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		user, err := uuid.Parse(r.Header.Get("X-User-ID"))
		if err != nil || user == uuid.Nil {
			return httpx.Unauthorized("отсутствует идентификатор пользователя")
		}
		var basketID, itemID uuid.UUID
		if value := r.PathValue("id"); value != "" {
			basketID, err = uuid.Parse(value)
			if err != nil {
				return httpx.BadRequest("invalid_id", "некорректный идентификатор корзины")
			}
		}
		if value := r.PathValue("itemId"); value != "" {
			itemID, err = uuid.Parse(value)
			if err != nil {
				return httpx.BadRequest("invalid_id", "некорректный идентификатор позиции")
			}
		}
		return run(w, r, user, basketID, itemID)
	}
}

func respond(w http.ResponseWriter, code int, key string, value any, err error) error {
	switch {
	case err == nil:
		if key != "" {
			value = map[string]any{key: value}
		}
		httpx.WriteJSON(w, code, value)
		return nil
	case errors.Is(err, domain.ErrInvalid):
		return httpx.BadRequest("invalid_basket", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NotFound(err.Error())
	case errors.Is(err, domain.ErrConflict):
		return httpx.Conflict("store_conflict", err.Error())
	case errors.Is(err, domain.ErrLimit):
		return httpx.Conflict("basket_limit", err.Error())
	case errors.Is(err, domain.ErrCatalog):
		return httpx.ServiceUnavailable(err.Error())
	default:
		return err
	}
}

func (h endpoints) list(w http.ResponseWriter, r *http.Request, user, _, _ uuid.UUID) error {
	items, err := h.service.List(r.Context(), user)
	return respond(w, 200, "items", items, err)
}

func (h endpoints) create(w http.ResponseWriter, r *http.Request, user, _, _ uuid.UUID) error {
	var in domain.Create
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	value, err := h.service.Create(r.Context(), user, in)
	return respond(w, 201, "basket", value, err)
}

func (h endpoints) get(w http.ResponseWriter, r *http.Request, user, id, _ uuid.UUID) error {
	value, err := h.service.Get(r.Context(), user, id)
	return respond(w, 200, "basket", value, err)
}

func (h endpoints) edit(w http.ResponseWriter, r *http.Request, user, id, _ uuid.UUID) error {
	var in domain.Edit
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	value, err := h.service.Edit(r.Context(), user, id, in)
	return respond(w, 200, "basket", value, err)
}

func (h endpoints) remove(w http.ResponseWriter, r *http.Request, user, id, _ uuid.UUID) error {
	return respond(w, 200, "status", "ok", h.service.Delete(r.Context(), user, id))
}

func (h endpoints) clone(w http.ResponseWriter, r *http.Request, user, id, _ uuid.UUID) error {
	value, err := h.service.Clone(r.Context(), user, id)
	return respond(w, 201, "basket", value, err)
}

func (h endpoints) totals(w http.ResponseWriter, r *http.Request, user, id, _ uuid.UUID) error {
	value, err := h.service.Get(r.Context(), user, id)
	return respond(w, 200, "", value.Totals, err)
}

func (h endpoints) addItem(w http.ResponseWriter, r *http.Request, user, id, _ uuid.UUID) error {
	in := struct {
		ProductID uuid.UUID `json:"product_id"`
		Qty       float64   `json:"qty"`
	}{Qty: 1}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	value, err := h.service.AddProduct(r.Context(), user, id, in.ProductID, in.Qty)
	return respond(w, 201, "item", value, err)
}

func (h endpoints) updateItem(w http.ResponseWriter, r *http.Request, user, id, itemID uuid.UUID) error {
	var in domain.ItemEdit
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	value, err := h.service.UpdateItem(r.Context(), user, id, itemID, in)
	return respond(w, 200, "item", value, err)
}

func (h endpoints) removeItem(w http.ResponseWriter, r *http.Request, user, id, itemID uuid.UUID) error {
	return respond(w, 200, "status", "ok", h.service.DeleteItem(r.Context(), user, id, itemID))
}
