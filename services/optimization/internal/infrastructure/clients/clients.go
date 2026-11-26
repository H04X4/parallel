// Package clients — HTTP-клиенты внутренних сервисов для Optimization Service.
package clients

import (
	"context"
	"fmt"

	"github.com/H04X4/parallel/pkg/svcclient"
	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// Basket — позиции корзины, полученные из Basket Service.
type Basket struct {
	ID      string              `json:"id"`
	UserID  string              `json:"user_id"`
	Title   string              `json:"title"`
	StoreID string              `json:"store_id"`
	Items   []domain.BasketItem `json:"items"`
	Origin  string              `json:"origin"`
}

// BasketClient — доступ к Basket Service.
type BasketClient interface {
	GetBasket(ctx context.Context, userID, basketID string) (*Basket, error)
}

// CatalogClient — доступ к Catalog Service (кандидаты на замену).
type CatalogClient interface {
	Substitutes(ctx context.Context, storeID, productID string, limit int) ([]domain.Product, error)
}

// EventEmitter — best-effort отправка событий в Analytics Service.
type EventEmitter interface {
	Emit(ctx context.Context, userID, eventType string, payload map[string]any)
}

// --- реализации на HTTP ------------------------------------------------------

// HTTPBasket — клиент Basket Service.
type HTTPBasket struct{ c *svcclient.Client }

// NewBasketClient создаёт клиент.
func NewBasketClient(url string) *HTTPBasket {
	return &HTTPBasket{c: svcclient.New(url, defaultTimeout, defaultRetries)}
}

// GetBasket загружает корзину пользователя.
func (h *HTTPBasket) GetBasket(ctx context.Context, userID, basketID string) (*Basket, error) {
	ctx = withUser(ctx, userID)
	var resp struct {
		Basket Basket `json:"basket"`
	}
	if err := h.c.Get(ctx, "/v1/baskets/"+basketID, &resp); err != nil {
		return nil, fmt.Errorf("загрузка корзины: %w", err)
	}
	return &resp.Basket, nil
}

// HTTPCatalog — клиент Catalog Service.
type HTTPCatalog struct{ c *svcclient.Client }

// NewCatalogClient создаёт клиент.
func NewCatalogClient(url string) *HTTPCatalog {
	return &HTTPCatalog{c: svcclient.New(url, defaultTimeout, defaultRetries)}
}

// Substitutes возвращает исходный товар и кандидатов на замену.
func (h *HTTPCatalog) Substitutes(ctx context.Context, storeID, productID string, limit int) ([]domain.Product, error) {
	var resp struct {
		Items []struct {
			domain.Product
			ID string `json:"id"`
		} `json:"items"`
	}
	path := fmt.Sprintf("/v1/catalog/stores/%s/products/%s/substitutes?limit=%d", storeID, productID, limit)
	if err := h.c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("поиск замен: %w", err)
	}
	items := make([]domain.Product, 0, len(resp.Items))
	for _, item := range resp.Items {
		item.Product.ProductID = item.ID
		if item.ID == "" {
			return nil, fmt.Errorf("каталог вернул товар без идентификатора")
		}
		items = append(items, item.Product)
	}
	if len(items) == 0 || items[0].ProductID != productID {
		return nil, fmt.Errorf("каталог не вернул исходный товар")
	}
	return items, nil
}

// HTTPEvents — отправка событий в Analytics (неблокирующе).
type HTTPEvents struct {
	url string
	c   *svcclient.Client
}

// NewEventEmitter создаёт отправитель событий.
func NewEventEmitter(url string) *HTTPEvents {
	if url == "" {
		return nil
	}
	return &HTTPEvents{url: url, c: svcclient.New(url, defaultTimeout, 0)}
}

// Emit отправляет событие best-effort: ошибка никогда не ломает основной
// сценарий (аналитика не должна влиять на результат расчёта).
func (h *HTTPEvents) Emit(ctx context.Context, userID, eventType string, payload map[string]any) {
	if h == nil || h.url == "" {
		return
	}
	go func() {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultTimeout)
		defer cancel()
		_ = h.c.Post(cctx, "/v1/analytics/events", map[string]any{
			"events": []map[string]any{{
				"type":    eventType,
				"payload": payload,
			}},
		}, nil)
	}()
}
