// Package application — сценарии Catalog Service: честный статус источника,
// чтение каталога, поиск, подбор сопоставимых замен, live-синхронизация.
package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/H04X4/parallel/services/catalog/internal/domain"
)

// StorePersister — операции записи каталога (для live-синхронизации).
type StorePersister interface {
	PublishLiveSnapshot(ctx context.Context, store domain.Store, categories []domain.Category, products []domain.Product) error
	CountLiveProducts() (int64, error)
}

// Service — прикладной слой каталога.
type Service struct {
	repo    domain.Repository
	persist StorePersister
}

func NewService(repo domain.Repository, persist StorePersister) *Service {
	return &Service{repo: repo, persist: persist}
}

// ImportSnapshot loads the nearest store and atomically publishes its catalog.
func (s *Service) ImportSnapshot(ctx context.Context, upstream domain.UpstreamClient) error {
	stores, err := upstream.Stores(ctx, "")
	if err != nil {
		return err
	}
	if len(stores) == 0 {
		return errors.New("источник не вернул магазин")
	}
	return s.syncStore(ctx, upstream, stores[0])
}

func (s *Service) syncStore(ctx context.Context, upstream domain.UpstreamClient, store domain.Store) error {
	categories, err := upstream.Categories(ctx, store.SapCode)
	if err != nil {
		return err
	}
	if len(categories) == 0 || len(categories) > 180 {
		return errors.New("некорректный объём списка категорий источника")
	}
	parents := make(map[string]bool)
	for _, category := range categories {
		if category.ParentID != nil {
			parents[*category.ParentID] = true
		}
	}
	timer := time.NewTicker(500 * time.Millisecond)
	defer timer.Stop()
	seen := make(map[string]bool)
	products := make([]domain.Product, 0)
	for _, category := range categories {
		if parents[category.ID] {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
		items, err := upstream.Products(ctx, store.SapCode, category.ID, 499)
		if err != nil {
			return fmt.Errorf("категория %q: %w", category.Name, err)
		}
		for _, item := range items {
			if seen[item.PLU] {
				continue
			}
			seen[item.PLU] = true
			item.CategoryID = category.ID
			item.Purpose = InferPurpose(item.Name, category.Name)
			if item.Purpose == "" {
				item.Purpose = "other"
			}
			products = append(products, item)
		}
	}
	if len(products) == 0 {
		return errors.New("источник не вернул доступных штучных товаров")
	}
	return s.persist.PublishLiveSnapshot(ctx, store, categories, products)
}

// Status — честный статус источника данных.
func (s *Service) Status(_ context.Context) (domain.Status, error) {
	stores, err := s.repo.CountStores()
	if err != nil {
		return domain.Status{}, err
	}
	products, err := s.repo.CountAllProducts()
	if err != nil {
		return domain.Status{}, err
	}
	last, err := s.repo.LastSyncAt()
	if err != nil {
		return domain.Status{}, err
	}

	live, err := s.persist.CountLiveProducts()
	if err != nil {
		return domain.Status{}, err
	}
	src := domain.SourceDemo
	if live > 0 && last != nil {
		src = domain.SourceLive
	}
	note := "Демонстрационный каталог из PostgreSQL"
	if src == domain.SourceLive {
		note = "В PostgreSQL сохранён снимок каталога Пятёрочки"
	}

	if products == 0 {
		note = "каталог пуст"
	}
	return domain.Status{
		Source: src, LastSyncAt: last, Note: note,
		Stores: int(stores), Products: int(products),
	}, nil
}

// ListStores — магазины.
func (s *Service) ListStores(city, q string, limit int) ([]domain.Store, error) {
	return s.repo.ListStores(strings.TrimSpace(city), strings.TrimSpace(q), limit)
}

// Store — магазин по идентификатору.
func (s *Service) Store(id string) (*domain.Store, error) {
	return s.repo.FindStoreByID(id)
}

// Categories — категории магазина.
func (s *Service) Categories(storeID string) ([]domain.Category, error) {
	if _, err := s.repo.FindStoreByID(storeID); err != nil {
		return nil, err
	}
	return s.repo.ListCategories(storeID)
}

// Products — страница товаров.
func (s *Service) Products(storeID, categoryID, q, sort string, limit, offset int) (domain.PageResult, error) {
	store, err := s.repo.FindStoreByID(storeID)
	if err != nil {
		return domain.PageResult{}, err
	}
	sort = normalizeSort(sort)
	items, err := s.repo.ListProducts(storeID, categoryID, q, sort, limit, offset)
	if err != nil {
		return domain.PageResult{}, err
	}
	total, err := s.repo.CountProducts(storeID, categoryID, q)
	if err != nil {
		return domain.PageResult{}, err
	}
	return domain.PageResult{
		Items: items, Total: total, Limit: limit, Offset: offset, Source: store.Source,
	}, nil
}

func firstID(items []domain.Product) string {
	if len(items) == 0 {
		return ""
	}
	return items[0].ID
}

func normalizeSort(s string) string {
	switch s {
	case "price_asc", "price_desc":
		return s
	default:
		return "price_asc"
	}
}

// Product — товар.
func (s *Service) Product(storeID, productID string) (*domain.Product, error) {
	return s.repo.FindProduct(storeID, productID)
}

// Search — поиск товаров.
func (s *Service) Search(storeID, q string, limit int) ([]domain.Product, string, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, "", fmt.Errorf("%w: пустой поисковый запрос", domain.ErrInvalidInput)
	}
	items, err := s.repo.SearchProducts(storeID, q, limit)
	if err != nil {
		return nil, "", err
	}
	src := domain.SourceDemo
	if len(items) > 0 {
		src = items[0].Source
	}
	return items, src, nil
}

// Substitutes — кандидаты на замену. Первым элементом всегда идёт исходный
// товар (items[0]) — так фронтенд может показать «было → стало».
func (s *Service) Substitutes(storeID, productID string, limit int) ([]domain.Product, string, error) {
	orig, err := s.repo.FindProduct(storeID, productID)
	if err != nil {
		return nil, "", err
	}
	cands, err := s.repo.Substitutes(storeID, *orig, limit)
	if err != nil {
		return nil, "", err
	}
	out := append([]domain.Product{*orig}, cands...)
	src := orig.Source
	if len(cands) > 0 {
		src = cands[0].Source
	}
	return out, src, nil
}

// Barcode — поиск товара по штрихкоду.
func (s *Service) Barcode(storeID, barcode string) (*domain.Product, error) {
	barcode = strings.TrimSpace(barcode)
	if barcode == "" {
		return nil, fmt.Errorf("%w: пустой штрихкод", domain.ErrInvalidInput)
	}
	return s.repo.FindProductByBarcode(storeID, barcode)
}

// purposeHints — эвристика назначения товара по ключевым словам.
// Используется только при live-синхронизации (в демо-каталоге purpose задан явно).
var purposeHints = []struct {
	words   []string
	purpose string
}{
	{[]string{"молоко", "сливки", "сгущён", "сгущен"}, "milk"},
	{[]string{"кефир", "ряженка", "йогурт", "творог", "сметан"}, "yogurt"},
	{[]string{"сыр"}, "cheese"},
	{[]string{"масло сливочное", "маргарин"}, "butter"},
	{[]string{"хлеб", "батон", "лаваш", "булоч"}, "bread"},
	{[]string{"кури", "филе", "голень", "фарш", "свинин", "говядин", "котлет", "сосиск", "сардельк", "колбас"}, "meat"},
	{[]string{"рыб", "сельд", "минтай", "кревет", "горбуш", "тунец", "сайр"}, "fish"},
	{[]string{"консерв", "тушён", "тушен"}, "canned"},
	{[]string{"огур", "томат", "картоф", "морков", "лук", "капуст", "перец", "свёкл", "свекл"}, "vegetable"},
	{[]string{"яблок", "банан", "апельсин", "груша", "виноград", "ягод"}, "fruit"},
	{[]string{"греч", "рис", "овсян", "овсян", "пшено", "горох", "хлопья", "мюсл"}, "grain"},
	{[]string{"макарон", "спагетти", "рожк", "лапш"}, "pasta"},
	{[]string{"сок", "вода", "лимонад", "кола", "морс", "напит"}, "beverage"},
	{[]string{"кофе"}, "coffee"},
	{[]string{"чай"}, "tea"},
	{[]string{"чипс", "сухар", "сушки", "печень", "вафр", "пряник", "батончик"}, "snack"},
	{[]string{"шоколад", "конфет"}, "sweets"},
	{[]string{"морожен", "пельмен", "заморож"}, "frozen"},
	{[]string{"стирк", "посуд", "средство", "губк"}, "household"},
	{[]string{"зубн", "щётк", "щетк", "шампун", "гель для душа", "салфетк"}, "hygiene"},
	{[]string{"яйц"}, "other"},
	{[]string{"мука", "сахар", "соль"}, "other"},
}

// InferPurpose определяет назначение товара по его названию и категории.
// Детерминированная эвристика: перебор подсказок в фиксированном порядке.
func InferPurpose(name, category string) string {
	text := strings.ToLower(name + " " + category)
	for _, h := range purposeHints {
		for _, w := range h.words {
			if strings.Contains(text, w) {
				return h.purpose
			}
		}
	}
	return "other"
}
