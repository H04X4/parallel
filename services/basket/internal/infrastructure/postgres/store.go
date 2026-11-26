package postgres

import (
	"context"
	"errors"
	"math"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/H04X4/parallel/services/basket/internal/domain"
	"github.com/H04X4/parallel/services/basket/internal/infrastructure/postgres/sqlc"
)

type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool, sqlc.New(pool)} }

func id(value uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: value, Valid: true} }

func optionalID(value *uuid.UUID) pgtype.UUID {
	if value == nil {
		return pgtype.UUID{}
	}
	return id(*value)
}

func pointer(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	result := uuid.UUID(value.Bytes)
	return &result
}

func numeric(qty float64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(int64(math.Round(qty * 1000))), Exp: -3, Valid: true}
}

func quantity(qty pgtype.Numeric) float64 {
	value, _ := qty.Float64Value()
	return value.Float64
}

func item(row sqlc.BasketItem) domain.Item {
	return domain.Item{ID: row.ID.Bytes, BasketID: row.BasketID.Bytes, ProductID: pointer(row.ProductID),
		Name: row.Name, Brand: row.Brand, Qty: quantity(row.Qty), Price: row.UnitPriceKopecks,
		Weight: row.WeightG, Locked: row.Locked, Order: row.SortOrder}
}

func basket(row sqlc.Basket) domain.Basket {
	return domain.Basket{ID: row.ID.Bytes, UserID: row.UserID.Bytes, StoreID: pointer(row.StoreID),
		Title: row.Title, Status: row.Status, Origin: row.Origin, LastMode: row.LastMode,
		Items: []domain.Item{}, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time}
}

func loadItems(ctx context.Context, q *sqlc.Queries, row sqlc.Basket) (domain.Basket, error) {
	b := basket(row)
	rows, err := q.ListItems(ctx, row.ID)
	if err != nil {
		return b, err
	}
	items := make([]domain.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, item(row))
	}
	b.SetItems(items)
	return b, nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func (s *Store) Create(ctx context.Context, user uuid.UUID, in domain.Create) (domain.Basket, error) {
	row, err := s.q.CreateBasket(ctx, sqlc.CreateBasketParams{UserID: id(user), Title: in.Title, StoreID: optionalID(in.StoreID), Origin: in.Origin})
	return basket(row), err
}

func (s *Store) List(ctx context.Context, user uuid.UUID) ([]domain.Basket, error) {
	rows, err := s.q.ListBaskets(ctx, id(user))
	if err != nil {
		return nil, err
	}
	out := make([]domain.Basket, 0, len(rows))
	for _, row := range rows {
		out = append(out, basket(row))
	}
	return out, nil
}

func (s *Store) Get(ctx context.Context, user, basketID uuid.UUID) (domain.Basket, error) {
	var out domain.Basket
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.FindBasket(ctx, sqlc.FindBasketParams{ID: id(basketID), UserID: id(user)})
		if err != nil {
			return notFound(err)
		}
		out, err = loadItems(ctx, q, row)
		return err
	})
	return out, err
}

func (s *Store) locked(ctx context.Context, user, basketID uuid.UUID, update func(*sqlc.Queries, sqlc.Basket) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.LockBasket(ctx, sqlc.LockBasketParams{ID: id(basketID), UserID: id(user)})
		if err != nil {
			return notFound(err)
		}
		return update(q, row)
	})
}

func (s *Store) Edit(ctx context.Context, user, basketID uuid.UUID, in domain.Edit) (domain.Basket, error) {
	var out domain.Basket
	err := s.locked(ctx, user, basketID, func(q *sqlc.Queries, row sqlc.Basket) error {
		if in.StoreID != nil && optionalID(in.StoreID) != row.StoreID {
			items, err := q.ListItems(ctx, row.ID)
			if err != nil {
				return err
			}
			if len(items) != 0 {
				return domain.ErrConflict
			}
		}
		params := sqlc.UpdateBasketParams{ID: row.ID, UserID: row.UserID, Column5: in.StoreID != nil,
			Column6: optionalID(in.StoreID), Column7: in.LastMode != nil, LastMode: in.LastMode}
		if in.Title != nil {
			params.Column3, params.Title = true, *in.Title
		}
		updated, err := q.UpdateBasket(ctx, params)
		if err != nil {
			return err
		}
		out, err = loadItems(ctx, q, updated)
		return err
	})
	return out, err
}

func (s *Store) Delete(ctx context.Context, user, basketID uuid.UUID) error {
	n, err := s.q.DeleteOwnedBasket(ctx, sqlc.DeleteOwnedBasketParams{ID: id(basketID), UserID: id(user)})
	if err == nil && n == 0 {
		return domain.ErrNotFound
	}
	return err
}

func (s *Store) Clone(ctx context.Context, user, basketID uuid.UUID) (domain.Basket, error) {
	var out domain.Basket
	err := s.locked(ctx, user, basketID, func(q *sqlc.Queries, row sqlc.Basket) error {
		cloned, err := q.CreateBasket(ctx, sqlc.CreateBasketParams{UserID: row.UserID, StoreID: row.StoreID, Title: row.Title, Origin: "saved"})
		if err != nil {
			return err
		}
		if err := q.CloneItems(ctx, sqlc.CloneItemsParams{TargetID: cloned.ID, SourceID: row.ID}); err != nil {
			return err
		}
		out, err = loadItems(ctx, q, cloned)
		return err
	})
	return out, err
}

func (s *Store) Add(ctx context.Context, user, basketID, storeID uuid.UUID, p domain.Product, qty float64) (domain.Item, error) {
	var out domain.Item
	err := s.locked(ctx, user, basketID, func(q *sqlc.Queries, parent sqlc.Basket) error {
		if parent.StoreID != id(storeID) {
			return domain.ErrConflict
		}
		rows, err := q.ListItems(ctx, parent.ID)
		if err != nil {
			return err
		}
		var existing sqlc.BasketItem
		var nextOrder int32
		for _, row := range rows {
			nextOrder = max(nextOrder, row.SortOrder+1)
			if row.ProductID == id(p.ID) {
				existing = row
			}
		}
		var changed sqlc.BasketItem
		if existing.ID.Valid {
			if quantity(existing.Qty)+qty > 1000 {
				return domain.ErrLimit
			}
			changed, err = q.AddItemQty(ctx, sqlc.AddItemQtyParams{ID: existing.ID, BasketID: parent.ID, Qty: numeric(qty)})
		} else {
			if len(rows) >= 40 {
				return domain.ErrLimit
			}
			changed, err = q.CreateItem(ctx, sqlc.CreateItemParams{BasketID: parent.ID, ProductID: id(p.ID),
				Name: p.Name, Brand: p.Brand, Qty: numeric(qty), UnitPriceKopecks: p.Price, WeightG: p.Weight, SortOrder: nextOrder})
		}
		if err != nil {
			return err
		}
		out = item(changed)
		return q.TouchBasket(ctx, parent.ID)
	})
	return out, err
}

func (s *Store) UpdateItem(ctx context.Context, user, basketID, itemID uuid.UUID, edit domain.ItemEdit) (domain.Item, error) {
	var out domain.Item
	err := s.locked(ctx, user, basketID, func(q *sqlc.Queries, parent sqlc.Basket) error {
		params := sqlc.UpdateItemParams{ID: id(itemID), BasketID: parent.ID}
		if edit.Qty != nil {
			params.Column3, params.Column4 = true, numeric(*edit.Qty)
		}
		if edit.Locked != nil {
			params.Column5, params.Locked = true, *edit.Locked
		}
		row, err := q.UpdateItem(ctx, params)
		if err != nil {
			return notFound(err)
		}
		out = item(row)
		return q.TouchBasket(ctx, parent.ID)
	})
	return out, err
}

func (s *Store) DeleteItem(ctx context.Context, user, basketID, itemID uuid.UUID) error {
	return s.locked(ctx, user, basketID, func(q *sqlc.Queries, parent sqlc.Basket) error {
		n, err := q.DeleteExistingItem(ctx, sqlc.DeleteExistingItemParams{ID: id(itemID), BasketID: parent.ID})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.ErrNotFound
		}
		return q.TouchBasket(ctx, parent.ID)
	})
}
