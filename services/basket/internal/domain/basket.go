package domain

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("корзина, магазин или товар не найдены")
	ErrInvalid  = errors.New("проверьте параметры корзины")
	ErrConflict = errors.New("сменить магазин можно только в пустой корзине")
	ErrLimit    = errors.New("достигнут лимит корзины: 40 позиций или 1000 единиц товара")
	ErrCatalog  = errors.New("каталог временно недоступен")
)

type Item struct {
	ID        uuid.UUID  `json:"id"`
	BasketID  uuid.UUID  `json:"basket_id"`
	ProductID *uuid.UUID `json:"product_id"`
	Name      string     `json:"name"`
	Brand     string     `json:"brand"`
	Qty       float64    `json:"qty"`
	Price     *int32     `json:"unit_price_kopecks"`
	Weight    *int32     `json:"weight_g"`
	Locked    bool       `json:"locked"`
	Order     int32      `json:"sort_order"`
}

type Totals struct {
	Price     int64   `json:"total_kopecks"`
	Weight    int64   `json:"weight_g"`
	Quantity  float64 `json:"items_count"`
	Positions int     `json:"positions_count"`
}

type Basket struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	StoreID   *uuid.UUID `json:"store_id"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	Origin    string     `json:"origin"`
	LastMode  *string    `json:"last_mode"`
	Items     []Item     `json:"items"`
	Totals    Totals     `json:"totals"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (b *Basket) SetItems(items []Item) {
	b.Items = items
	b.Totals = Totals{Positions: len(items)}
	for _, item := range items {
		b.Totals.Quantity += item.Qty
		if item.Price != nil {
			b.Totals.Price += int64(math.Round(float64(*item.Price) * item.Qty))
		}
		if item.Weight != nil {
			b.Totals.Weight += int64(math.Round(float64(*item.Weight) * item.Qty))
		}
	}
	b.Totals.Quantity = math.Round(b.Totals.Quantity*1000) / 1000
}

type Create struct {
	Title   string     `json:"title"`
	StoreID *uuid.UUID `json:"store_id"`
	Origin  string     `json:"origin"`
}

type Edit struct {
	Title    *string    `json:"title"`
	StoreID  *uuid.UUID `json:"store_id"`
	LastMode *string    `json:"last_mode"`
}

type Product struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Brand  string    `json:"brand"`
	Price  *int32    `json:"price_kopecks"`
	Weight *int32    `json:"weight_g"`
}

type ItemEdit struct {
	Qty    *float64 `json:"qty"`
	Locked *bool    `json:"locked"`
}

type Repository interface {
	Create(context.Context, uuid.UUID, Create) (Basket, error)
	List(context.Context, uuid.UUID) ([]Basket, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (Basket, error)
	Edit(context.Context, uuid.UUID, uuid.UUID, Edit) (Basket, error)
	Delete(context.Context, uuid.UUID, uuid.UUID) error
	Clone(context.Context, uuid.UUID, uuid.UUID) (Basket, error)
	Add(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, Product, float64) (Item, error)
	UpdateItem(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, ItemEdit) (Item, error)
	DeleteItem(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}
