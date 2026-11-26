// Package postgres — персистентность Optimization Service (sqlc).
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

	"github.com/H04X4/parallel/services/optimization/internal/domain"
	"github.com/H04X4/parallel/services/optimization/internal/infrastructure/postgres/sqlc"
)

// Store — репозиторий запусков алгоритма.
type Store struct {
	q *sqlc.Queries
}

// NewStore создаёт репозиторий.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{q: sqlc.New(pool)} }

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

// SaveRun сохраняет результат запуска.
func (s *Store) SaveRun(userID, basketID, mode string, req domain.Request, run domain.Run) (string, time.Time, error) {
	uid, err := toUUID(userID)
	if err != nil {
		return "", time.Time{}, err
	}
	bid, err := toUUID(basketID)
	if err != nil {
		return "", time.Time{}, err
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("сериализация запроса: %w", err)
	}
	runJSON, err := json.Marshal(run)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("сериализация результата: %w", err)
	}
	row, err := s.q.SaveRun(context.Background(), sqlc.SaveRunParams{
		UserID:         uid,
		BasketID:       bid,
		Mode:           mode,
		Request:        reqJSON,
		Result:         runJSON,
		SavingsKopecks: int32(bestSavings(run)),
		Column7:        bestSavingsPct(run), // savings_pct (float8)
		Status:         run.Status,
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("сохранение запуска: %w", err)
	}
	return fromUUID(row.ID), row.CreatedAt.Time, nil
}

func bestSavings(run domain.Run) int {
	best := 0
	for _, v := range run.Variants {
		if v.SavingsKopecks > best {
			best = v.SavingsKopecks
		}
	}
	return best
}

func bestSavingsPct(run domain.Run) float64 {
	best := 0.0
	for _, v := range run.Variants {
		if v.SavingsPct > best {
			best = v.SavingsPct
		}
	}
	return best
}

// ListRuns — история запусков (без тяжёлого тела вариантов).
func (s *Store) ListRuns(userID string, basketID *string, limit int) ([]domain.Run, error) {
	uid, err := toUUID(userID)
	if err != nil {
		return nil, err
	}
	var bid pgtype.UUID
	if basketID != nil && *basketID != "" {
		if bid, err = toUUID(*basketID); err != nil {
			return nil, err
		}
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.q.ListRuns(context.Background(), sqlc.ListRunsParams{UserID: uid, Column2: bid, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("список запусков: %w", err)
	}
	out := make([]domain.Run, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Run{
			ID:        fromUUID(r.ID),
			UserID:    fromUUID(r.UserID),
			BasketID:  fromUUID(r.BasketID),
			Mode:      r.Mode,
			Status:    r.Status,
			CreatedAt: r.CreatedAt.Time,
		})
	}
	return out, nil
}

// FindRun — полный результат запуска.
func (s *Store) FindRun(userID, runID string) (*domain.Run, error) {
	uid, err := toUUID(userID)
	if err != nil {
		return nil, err
	}
	rid, err := toUUID(runID)
	if err != nil {
		return nil, err
	}
	row, err := s.q.FindRun(context.Background(), sqlc.FindRunParams{ID: rid, UserID: uid})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск запуска: %w", err)
	}
	var run domain.Run
	if err := json.Unmarshal(row.Result, &run); err != nil {
		return nil, fmt.Errorf("декодирование результата: %w", err)
	}
	run.ID = fromUUID(row.ID)
	run.UserID = fromUUID(row.UserID)
	run.BasketID = fromUUID(row.BasketID)
	run.CreatedAt = row.CreatedAt.Time
	return &run, nil
}

// SaveVariant сохраняет выбранный пользователем вариант.
func (s *Store) SaveVariant(run *domain.Run, label string, variant domain.Variant) (string, time.Time, error) {
	uid, err := toUUID(run.UserID)
	if err != nil {
		return "", time.Time{}, err
	}
	rid, err := toUUID(run.ID)
	if err != nil {
		return "", time.Time{}, err
	}
	bid, err := toUUID(run.BasketID)
	if err != nil {
		return "", time.Time{}, err
	}
	body, err := json.Marshal(variant)
	if err != nil {
		return "", time.Time{}, err
	}
	row, err := s.q.SaveVariant(context.Background(), sqlc.SaveVariantParams{
		RunID: rid, UserID: uid, BasketID: bid, Label: label, Variant: body,
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("сохранение варианта: %w", err)
	}
	return fromUUID(row.ID), row.CreatedAt.Time, nil
}

// ListSavedVariants — сохранённые варианты запуска.
func (s *Store) ListSavedVariants(userID, runID string) ([]domain.SavedVariant, error) {
	uid, err := toUUID(userID)
	if err != nil {
		return nil, err
	}
	rid, err := toUUID(runID)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListSavedVariants(context.Background(), sqlc.ListSavedVariantsParams{RunID: rid, UserID: uid})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SavedVariant, 0, len(rows))
	for _, r := range rows {
		var v domain.Variant
		if err := json.Unmarshal(r.Variant, &v); err != nil {
			continue
		}
		out = append(out, domain.SavedVariant{
			ID: fromUUID(r.ID), RunID: fromUUID(r.RunID), Label: r.Label,
			Variant: v, VariantKey: v.Key, CreatedAt: r.CreatedAt.Time,
		})
	}
	return out, nil
}
