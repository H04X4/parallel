// Package domain — сущности и интерфейсы Auth Service.
package domain

import (
	"errors"
	"time"
)

// Ошибки домена.
var (
	ErrNotFound     = errors.New("пользователь не найден")
	ErrInvalidCreds = errors.New("неверный email или пароль")
	ErrEmailTaken   = errors.New("email уже занят")
	ErrInvalidInput = errors.New("некорректные входные данные")
	ErrRevoked      = errors.New("сессия отозвана")
)

// User — пользователь системы.
type User struct {
	ID           string    `json:"id"`
	Email        *string   `json:"email,omitempty"`
	Phone        *string   `json:"phone,omitempty"`
	PasswordHash string    `json:"-"`
	DisplayName  string    `json:"display_name"`
	IsGuest      bool      `json:"is_guest"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RefreshSession — сохранённая refresh-сессия (хранится только хеш токена).
type RefreshSession struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// TokenPair — пара токенов, возвращаемая клиенту.
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

// Repository — контур хранения Auth Service.
type Repository interface {
	CreateUser(user User) (User, error)
	FindUserByEmail(email string) (*User, error)
	FindUserByID(id string) (*User, error)
	SoftDeleteUser(id string) error
	CreateRefreshSession(session RefreshSession) error
	RotateRefreshSession(previousHash string, session RefreshSession) error
	FindRefreshSession(tokenHash string) (*RefreshSession, error)
	RevokeRefreshSession(tokenHash string) error
	RevokeAllUserSessions(userID string) error
	DeleteExpiredSessions() (int64, error)
}
