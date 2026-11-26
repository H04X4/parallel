// Package postgres — реализация domain.Repository поверх sqlc-запросов.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/H04X4/parallel/services/auth/internal/domain"
	"github.com/H04X4/parallel/services/auth/internal/infrastructure/postgres/sqlc"
)

// Store — репозиторий пользователей и сессий.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

// NewStore создаёт репозиторий поверх пула соединений.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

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

func nullStr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

// passwordPtr возвращает nil для пустого хеша (гостевые аккаунты).
func passwordPtr(hash string) *string {
	if hash == "" {
		return nil
	}
	return &hash
}

// CreateUser создаёт пользователя.
func (s *Store) CreateUser(user domain.User) (domain.User, error) {
	row, err := s.q.CreateUser(context.Background(), sqlc.CreateUserParams{
		Email:        user.Email,
		Phone:        user.Phone,
		PasswordHash: passwordPtr(user.PasswordHash),
		DisplayName:  user.DisplayName,
		IsGuest:      user.IsGuest,
	})
	if err != nil {
		return domain.User{}, fmt.Errorf("создание пользователя: %w", err)
	}
	return domain.User{
		ID:          fromUUID(row.ID),
		Email:       row.Email,
		Phone:       row.Phone,
		DisplayName: row.DisplayName,
		IsGuest:     row.IsGuest,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

// FindUserByEmail находит активного пользователя по email.
func (s *Store) FindUserByEmail(email string) (*domain.User, error) {
	row, err := s.q.FindUserByEmail(context.Background(), email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск пользователя по email: %w", err)
	}
	hash := ""
	if row.PasswordHash != nil {
		hash = *row.PasswordHash
	}
	return &domain.User{
		ID:           fromUUID(row.ID),
		Email:        row.Email,
		Phone:        row.Phone,
		PasswordHash: hash,
		DisplayName:  row.DisplayName,
		IsGuest:      row.IsGuest,
		Status:       row.Status,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

// FindUserByID находит пользователя по идентификатору.
func (s *Store) FindUserByID(id string) (*domain.User, error) {
	uid, err := toUUID(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	row, err := s.q.FindUserByID(context.Background(), uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск пользователя по id: %w", err)
	}
	hash := ""
	if row.PasswordHash != nil {
		hash = *row.PasswordHash
	}
	return &domain.User{
		ID:           fromUUID(row.ID),
		Email:        row.Email,
		Phone:        row.Phone,
		PasswordHash: hash,
		DisplayName:  row.DisplayName,
		IsGuest:      row.IsGuest,
		Status:       row.Status,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

// SoftDeleteUser обезличивает пользователя (право на удаление данных).
func (s *Store) SoftDeleteUser(id string) error {
	uid, err := toUUID(id)
	if err != nil {
		return err
	}
	return s.q.SoftDeleteUser(context.Background(), uid)
}

// CreateRefreshSession сохраняет хеш refresh-токена.
func (s *Store) CreateRefreshSession(session domain.RefreshSession) error {
	return createRefreshSession(context.Background(), s.q, session)
}

func (s *Store) RotateRefreshSession(previousHash string, session domain.RefreshSession) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		count, err := q.RevokeActiveRefreshSession(ctx, previousHash)
		if err != nil {
			return err
		}
		if count != 1 {
			return domain.ErrRevoked
		}
		return createRefreshSession(ctx, q, session)
	})
}

func createRefreshSession(ctx context.Context, q *sqlc.Queries, session domain.RefreshSession) error {
	uid, err := toUUID(session.UserID)
	if err != nil {
		return err
	}
	_, err = q.CreateRefreshSession(ctx, sqlc.CreateRefreshSessionParams{
		UserID:    uid,
		TokenHash: session.TokenHash,
		UserAgent: "",
		Ip:        "",
		ExpiresAt: pgtype.Timestamptz{Time: session.ExpiresAt, Valid: true},
	})
	return err
}

// FindRefreshSession находит сессию по хешу токена.
func (s *Store) FindRefreshSession(tokenHash string) (*domain.RefreshSession, error) {
	row, err := s.q.FindRefreshSession(context.Background(), tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("поиск сессии: %w", err)
	}
	sess := &domain.RefreshSession{
		ID:        fromUUID(row.ID),
		UserID:    fromUUID(row.UserID),
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt.Time,
	}
	if row.RevokedAt.Valid {
		t := row.RevokedAt.Time
		sess.RevokedAt = &t
	}
	return sess, nil
}

// RevokeRefreshSession отзывает сессию.
func (s *Store) RevokeRefreshSession(tokenHash string) error {
	return s.q.RevokeRefreshSession(context.Background(), tokenHash)
}

// RevokeAllUserSessions отзывает все сессии пользователя.
func (s *Store) RevokeAllUserSessions(userID string) error {
	uid, err := toUUID(userID)
	if err != nil {
		return err
	}
	return s.q.RevokeAllUserSessions(context.Background(), uid)
}

// DeleteExpiredSessions чистит просроченные сессии.
func (s *Store) DeleteExpiredSessions() (int64, error) {
	err := s.q.DeleteExpiredSessions(context.Background())
	return 0, err
}

// Ping проверяет доступность базы.
func (s *Store) Ping(ctx context.Context) error {
	_, err := s.q.FindUserByID(ctx, pgtype.UUID{})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return nil
}

// Ensure interface compliance.
var _ domain.Repository = (*Store)(nil)

// Now — время (вынесено для тестируемости).
var Now = time.Now
