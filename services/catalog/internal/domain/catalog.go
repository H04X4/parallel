// Package domain — сущности и интерфейсы Catalog Service.
package domain

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Ошибки домена.
var (
	ErrNotFound     = errors.New("не найдено")
	ErrInvalidInput = errors.New("некорректные входные данные")
	ErrUpstream     = errors.New("внешний источник данных недоступен")
)

// Источники данных (честность — требование правил конкурса).
const (
	SourceLive = "live" // получено из внешнего API Пятёрочки
	SourceDemo = "demo" // явно помеченный демонстрационный каталог
)

// Store — магазин сети.
type Store struct {
	ID        string    `json:"id"`
	SapCode   string    `json:"sap_code"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	City      string    `json:"city"`
	Longitude *float64  `json:"longitude"`
	Latitude  *float64  `json:"latitude"`
	Source    string    `json:"source"`
	FetchedAt time.Time `json:"fetched_at"`
}

// Category — категория каталога магазина.
type Category struct {
	ID        string  `json:"id"`
	StoreID   string  `json:"store_id"`
	ParentID  *string `json:"parent_id"`
	Name      string  `json:"name"`
	SortOrder int     `json:"sort_order"`
	ImageURL  *string `json:"image_url"`
	Source    string  `json:"source"`
}

// Product — товар каталога.
type Product struct {
	ID              string  `json:"id"`
	StoreID         string  `json:"store_id"`
	PLU             string  `json:"plu"`
	Name            string  `json:"name"`
	CategoryID      string  `json:"category_id"`
	Brand           string  `json:"brand"`
	PriceKopecks    int     `json:"price_kopecks"`
	OldPriceKopecks *int    `json:"old_price_kopecks"`
	WeightG         *int    `json:"weight_g"`
	VolumeML        *int    `json:"volume_ml"`
	ImageURL        *string `json:"image_url"`
	Description     string  `json:"description"`
	// Purpose — роль товара в корзине; сохраняется при заменах.
	Purpose        string          `json:"purpose"`
	Attributes     json.RawMessage `json:"attributes"`
	Source         string          `json:"source"`
	PriceUpdatedAt time.Time       `json:"price_updated_at"`
}

// WeightOrVolume — вес с подменой объёма (для сопоставимости замен).
func (p Product) WeightOrVolume() int {
	if p.WeightG != nil && *p.WeightG > 0 {
		return *p.WeightG
	}
	if p.VolumeML != nil && *p.VolumeML > 0 {
		return *p.VolumeML
	}
	return 0
}

// Status — честный статус источника данных каталога.
type Status struct {
	Source     string     `json:"source"`
	LastSyncAt *time.Time `json:"last_sync_at"`
	Note       string     `json:"note"`
	Stores     int        `json:"stores"`
	Products   int        `json:"products"`
}

// PageResult — страница товаров.
type PageResult struct {
	Items  []Product `json:"items"`
	Total  int64     `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
	Source string    `json:"source"`
}

// Repository — контур хранения каталога.
type Repository interface {
	ListStores(city, q string, limit int) ([]Store, error)
	CountStores() (int64, error)
	FindStoreByID(id string) (*Store, error)

	ListCategories(storeID string) ([]Category, error)
	CountCategories(storeID string) (int64, error)

	ListProducts(storeID, categoryID, q, sort string, limit, offset int) ([]Product, error)
	CountProducts(storeID, categoryID, q string) (int64, error)
	CountAllProducts() (int64, error)
	FindProduct(storeID, productID string) (*Product, error)
	SearchProducts(storeID, q string, limit int) ([]Product, error)
	Substitutes(storeID string, orig Product, limit int) ([]Product, error)
	FindProductByBarcode(storeID, barcode string) (*Product, error)

	LastSyncAt() (*time.Time, error)
}

// UpstreamClient — клиент внешнего API Пятёрочки.
type UpstreamClient interface {
	Stores(ctx context.Context, city string) ([]Store, error)
	Categories(ctx context.Context, sapCode string) ([]Category, error)
	Products(ctx context.Context, sapCode, categoryID string, limit int) ([]Product, error)
}
