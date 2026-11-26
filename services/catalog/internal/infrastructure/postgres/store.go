// Package postgres — реализация domain.Repository поверх sqlc-запросов.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/H04X4/parallel/services/catalog/internal/domain"
	"github.com/H04X4/parallel/services/catalog/internal/infrastructure/postgres/sqlc"
)

// Store — репозиторий каталога.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

// NewStore создаёт репозиторий.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool, q: sqlc.New(pool)} }

func toUUID(s string) (pgtype.UUID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("некорректный UUID %q: %w", s, err)
	}
	return pgtype.UUID{Bytes: u, Valid: true}, nil
}

func fromUUID(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return uuid.UUID(u.Bytes).String()
}

func storeFromRow(r sqlc.ListStoresRow) domain.Store {
	return domain.Store{
		ID: fromUUID(r.ID), SapCode: r.SapCode, Name: r.Name, Address: r.Address,
		City: r.City, Longitude: r.Longitude, Latitude: r.Latitude,
		Source: r.Source, FetchedAt: r.FetchedAt.Time,
	}
}

func productFromRow(
	id, storeID pgtype.UUID, plu, name, categoryID, brand string,
	price int32, oldPrice *int32, weightG, volumeML *int32, imageURL *string,
	description, purpose string, attributes []byte, source string,
	priceUpdatedAt pgtype.Timestamptz,
) domain.Product {
	if len(attributes) == 0 {
		attributes = []byte("{}")
	}
	return domain.Product{
		ID: fromUUID(id), StoreID: fromUUID(storeID), PLU: plu, Name: name,
		CategoryID: categoryID, Brand: brand, PriceKopecks: int(price),
		OldPriceKopecks: intPtr(oldPrice), WeightG: intPtr(weightG),
		VolumeML: intPtr(volumeML), ImageURL: imageURL, Description: description,
		Purpose: purpose, Attributes: json.RawMessage(attributes), Source: source,
		PriceUpdatedAt: priceUpdatedAt.Time,
	}
}

func intPtr(v *int32) *int {
	if v == nil {
		return nil
	}
	n := int(*v)
	return &n
}

// ListStores — магазины с фильтрами по городу и поисковому запросу.
func (s *Store) ListStores(city, q string, limit int) ([]domain.Store, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.q.ListStores(context.Background(), sqlc.ListStoresParams{
		Column1: city, Column2: q, Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("список магазинов: %w", err)
	}
	out := make([]domain.Store, 0, len(rows))
	for _, r := range rows {
		out = append(out, storeFromRow(r))
	}
	return out, nil
}

// CountStores — общее число магазинов.
func (s *Store) CountStores() (int64, error) { return s.q.CountStores(context.Background()) }

// FindStoreByID — магазин по идентификатору.
func (s *Store) FindStoreByID(id string) (*domain.Store, error) {
	uid, err := toUUID(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	row, err := s.q.FindStoreByID(context.Background(), uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск магазина: %w", err)
	}
	return &domain.Store{
		ID: fromUUID(row.ID), SapCode: row.SapCode, Name: row.Name, Address: row.Address,
		City: row.City, Longitude: row.Longitude, Latitude: row.Latitude,
		Source: row.Source, FetchedAt: row.FetchedAt.Time,
	}, nil
}

// ListCategories — категории магазина.
func (s *Store) ListCategories(storeID string) ([]domain.Category, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	rows, err := s.q.ListCategories(context.Background(), uid)
	if err != nil {
		return nil, fmt.Errorf("список категорий: %w", err)
	}
	out := make([]domain.Category, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Category{
			ID: r.ID, StoreID: fromUUID(r.StoreID), ParentID: r.ParentID,
			Name: r.Name, SortOrder: int(r.SortOrder), ImageURL: r.ImageUrl, Source: r.Source,
		})
	}
	return out, nil
}

// CountCategories — число категорий магазина.
func (s *Store) CountCategories(storeID string) (int64, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return 0, domain.ErrNotFound
	}
	return s.q.CountCategoriesByStore(context.Background(), uid)
}

// ListProducts — страница товаров с фильтрами и сортировкой.
func (s *Store) ListProducts(storeID, categoryID, q, sort string, limit, offset int) ([]domain.Product, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.q.ListProducts(context.Background(), sqlc.ListProductsParams{
		StoreID: uid, Column2: categoryID, Column3: q, Column4: sort,
		Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("список товаров: %w", err)
	}
	out := make([]domain.Product, 0, len(rows))
	for _, r := range rows {
		out = append(out, productFromRow(r.ID, r.StoreID, r.Plu, r.Name, r.CategoryID, r.Brand,
			r.PriceKopecks, r.OldPriceKopecks, r.WeightG, r.VolumeMl, r.ImageUrl,
			r.Description, r.Purpose, r.Attributes, r.Source, r.PriceUpdatedAt))
	}
	return out, nil
}

// CountProducts — общее число товаров по фильтрам.
func (s *Store) CountProducts(storeID, categoryID, q string) (int64, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return 0, domain.ErrNotFound
	}
	return s.q.CountProducts(context.Background(), sqlc.CountProductsParams{
		StoreID: uid, Column2: categoryID, Column3: q,
	})
}

// FindProduct — товар магазина.
func (s *Store) FindProduct(storeID, productID string) (*domain.Product, error) {
	sid, err := toUUID(storeID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	pid, err := toUUID(productID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	row, err := s.q.FindProduct(context.Background(), sqlc.FindProductParams{ID: pid, StoreID: sid})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск товара: %w", err)
	}
	p := productFromRow(row.ID, row.StoreID, row.Plu, row.Name, row.CategoryID, row.Brand,
		row.PriceKopecks, row.OldPriceKopecks, row.WeightG, row.VolumeMl, row.ImageUrl,
		row.Description, row.Purpose, row.Attributes, row.Source, row.PriceUpdatedAt)
	return &p, nil
}

// SearchProducts — триграммный поиск по названию и бренду.
func (s *Store) SearchProducts(storeID, q string, limit int) ([]domain.Product, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.q.SearchProducts(context.Background(), sqlc.SearchProductsParams{
		StoreID: uid, Similarity: q, Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("поиск товаров: %w", err)
	}
	out := make([]domain.Product, 0, len(rows))
	for _, r := range rows {
		out = append(out, productFromRow(r.ID, r.StoreID, r.Plu, r.Name, r.CategoryID, r.Brand,
			r.PriceKopecks, r.OldPriceKopecks, r.WeightG, r.VolumeMl, r.ImageUrl,
			r.Description, r.Purpose, r.Attributes, r.Source, r.PriceUpdatedAt))
	}
	return out, nil
}

// Substitutes — сопоставимые товары: та же цель (purpose), сначала та же
// категория, ближе по цене.
func (s *Store) Substitutes(storeID string, orig domain.Product, limit int) ([]domain.Product, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	oid, err := toUUID(orig.ID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	if limit <= 0 || limit > 50 {
		limit = 12
	}
	rows, err := s.q.Substitutes(context.Background(), sqlc.SubstitutesParams{
		StoreID: uid, Purpose: orig.Purpose, ID: oid,
		CategoryID: orig.CategoryID, PriceKopecks: int32(orig.PriceKopecks), Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("поиск замен: %w", err)
	}
	out := make([]domain.Product, 0, len(rows))
	for _, r := range rows {
		out = append(out, productFromRow(r.ID, r.StoreID, r.Plu, r.Name, r.CategoryID, r.Brand,
			r.PriceKopecks, r.OldPriceKopecks, r.WeightG, r.VolumeMl, r.ImageUrl,
			r.Description, r.Purpose, r.Attributes, r.Source, r.PriceUpdatedAt))
	}
	return out, nil
}

// FindProductByBarcode — поиск по штрихкоду (attributes.barcode).
func (s *Store) FindProductByBarcode(storeID, barcode string) (*domain.Product, error) {
	uid, err := toUUID(storeID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	row, err := s.q.FindProductByBarcode(context.Background(),
		sqlc.FindProductByBarcodeParams{StoreID: uid, Column2: barcode})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск по штрихкоду: %w", err)
	}
	p := productFromRow(row.ID, row.StoreID, row.Plu, row.Name, row.CategoryID, row.Brand,
		row.PriceKopecks, row.OldPriceKopecks, row.WeightG, row.VolumeMl, row.ImageUrl,
		row.Description, row.Purpose, row.Attributes, row.Source, row.PriceUpdatedAt)
	return &p, nil
}

// LastSyncAt — время последнего успешного снимка каталога.
func (s *Store) LastSyncAt() (*time.Time, error) {
	t, err := s.q.LastSyncAt(context.Background())
	if err != nil {
		return nil, fmt.Errorf("время последней синхронизации: %w", err)
	}
	if !t.Valid {
		return nil, nil
	}
	v := t.Time
	return &v, nil
}

var _ domain.Repository = (*Store)(nil)

// ---------------------------------------------------------------------------
// Live-синхронизация с внешним источником
// ---------------------------------------------------------------------------

// PublishLiveSnapshot replaces a store's catalog only after all prices have arrived.
func (s *Store) PublishLiveSnapshot(ctx context.Context, store domain.Store, categories []domain.Category, products []domain.Product) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		writer := Store{q: s.q.WithTx(tx)}
		storeID, err := writer.prepareLiveStore(ctx, store)
		if err != nil {
			return err
		}
		for _, category := range categories {
			if err := writer.insertLiveCategory(ctx, storeID, category); err != nil {
				return err
			}
		}
		for _, product := range products {
			if err := writer.insertLiveProduct(ctx, storeID, product); err != nil {
				return err
			}
		}
		for _, snapshot := range []struct {
			kind    string
			records any
		}{{"categories", categories}, {"products", products}} {
			body, err := json.Marshal(snapshot.records)
			if err != nil {
				return err
			}
			if err := writer.q.SaveSnapshot(ctx, sqlc.SaveSnapshotParams{
				StoreID: storeID, Kind: snapshot.kind, Payload: body, Source: domain.SourceLive,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) prepareLiveStore(ctx context.Context, store domain.Store) (pgtype.UUID, error) {
	if store.ID == "" {
		return pgtype.UUID{}, fmt.Errorf("у магазина отсутствует id")
	}
	uid, err := toUUID(store.ID)
	if err != nil {
		return pgtype.UUID{}, err
	}
	if err := s.q.UpsertStoreLive(ctx, sqlc.UpsertStoreLiveParams{
		ID: uid, SapCode: store.SapCode, Name: store.Name, Address: store.Address,
		City: store.City, Longitude: store.Longitude, Latitude: store.Latitude,
	}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("upsert магазина: %w", err)
	}
	row, err := s.q.FindStoreBySap(ctx, store.SapCode)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("поиск магазина по sap_code: %w", err)
	}
	if err := s.q.DeleteProductsByStore(ctx, row.ID); err != nil {
		return pgtype.UUID{}, fmt.Errorf("очистка товаров: %w", err)
	}
	if err := s.q.DeleteCategoriesByStore(ctx, row.ID); err != nil {
		return pgtype.UUID{}, fmt.Errorf("очистка категорий: %w", err)
	}
	return row.ID, nil
}

func (s *Store) insertLiveCategory(ctx context.Context, sid pgtype.UUID, c domain.Category) error {
	return s.q.InsertCategory(ctx, sqlc.InsertCategoryParams{
		ID: c.ID, StoreID: sid, ParentID: c.ParentID, Name: c.Name,
		SortOrder: int32(c.SortOrder), ImageUrl: c.ImageURL, Source: domain.SourceLive,
	})
}

func (s *Store) insertLiveProduct(ctx context.Context, sid pgtype.UUID, p domain.Product) error {
	pid := uuid.NewSHA1(uuid.UUID(sid.Bytes), []byte(p.PLU))
	attrs := []byte(p.Attributes)
	if len(attrs) == 0 {
		attrs = []byte("{}")
	}
	return s.q.InsertProduct(ctx, sqlc.InsertProductParams{
		ID: pgtype.UUID{Bytes: pid, Valid: true}, StoreID: sid, Plu: p.PLU,
		Name: p.Name, CategoryID: p.CategoryID, Brand: p.Brand,
		PriceKopecks: int32(p.PriceKopecks), OldPriceKopecks: toI32(p.OldPriceKopecks),
		WeightG: toI32(p.WeightG), VolumeMl: toI32(p.VolumeML), ImageUrl: p.ImageURL,
		Description: p.Description, Purpose: p.Purpose, Attributes: attrs,
		Source: domain.SourceLive,
	})
}

// CountLiveProducts — число товаров, полученных из внешнего источника.
func (s *Store) CountLiveProducts() (int64, error) {
	return s.q.CountLiveProducts(context.Background())
}

// CountAllProducts — всего товаров в каталоге.
func (s *Store) CountAllProducts() (int64, error) {
	return s.q.CountAllProducts(context.Background())
}
