// Package application — сценарии использования Auth Service.
package application

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/H04X4/parallel/pkg/authn"
	"github.com/H04X4/parallel/pkg/crypt"
	"github.com/H04X4/parallel/services/auth/internal/domain"
)

// Service — прикладной слой Auth Service.
type Service struct {
	repo   domain.Repository
	tokens *authn.Manager
}

// NewService создаёт сервис аутентификации.
func NewService(repo domain.Repository, tokens *authn.Manager) *Service {
	return &Service{repo: repo, tokens: tokens}
}

// RegisterInput — вход регистрации.
type RegisterInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// PublicUser — безопасное представление пользователя для API.
type PublicUser struct {
	ID          string    `json:"id"`
	Email       *string   `json:"email,omitempty"`
	DisplayName string    `json:"display_name"`
	IsGuest     bool      `json:"is_guest"`
	CreatedAt   time.Time `json:"created_at"`
}

func public(u *domain.User) PublicUser {
	return PublicUser{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		IsGuest:     u.IsGuest,
		CreatedAt:   u.CreatedAt,
	}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) issuePair(u *domain.User) (domain.TokenPair, error) {
	return s.issueSession(u, s.repo.CreateRefreshSession)
}

func (s *Service) issueSession(u *domain.User, persist func(domain.RefreshSession) error) (domain.TokenPair, error) {
	access, err := s.tokens.IssueAccess(u.ID, u.IsGuest)
	if err != nil {
		return domain.TokenPair{}, err
	}
	refresh, err := s.tokens.IssueRefresh(u.ID, u.IsGuest)
	if err != nil {
		return domain.TokenPair{}, err
	}
	sess := domain.RefreshSession{
		UserID:    u.ID,
		TokenHash: hashToken(refresh),
		ExpiresAt: time.Now().Add(s.tokens.RefreshTTL()),
	}
	if err := persist(sess); err != nil {
		return domain.TokenPair{}, err
	}
	return domain.TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresAt:    time.Now().Add(s.tokens.AccessTTL()),
		TokenType:    "Bearer",
	}, nil
}

// validateEmail проверяет формат email.
func validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" || len(email) > 254 {
		return domain.ErrInvalidInput
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return domain.ErrInvalidInput
	}
	return nil
}

// validatePassword проверяет сложность пароля.
func validatePassword(p string) error {
	if len(p) < 8 {
		return errors.New("пароль должен содержать не менее 8 символов")
	}
	if len(p) > 128 {
		return errors.New("пароль слишком длинный")
	}
	return nil
}

// Register создаёт постоянного пользователя и выдаёт токены.
func (s *Service) Register(in RegisterInput) (PublicUser, domain.TokenPair, error) {
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	if err := validateEmail(in.Email); err != nil {
		return PublicUser{}, domain.TokenPair{}, errors.New("некорректный email")
	}
	if err := validatePassword(in.Password); err != nil {
		return PublicUser{}, domain.TokenPair{}, err
	}

	hash, err := crypt.HashPassword(in.Password)
	if err != nil {
		return PublicUser{}, domain.TokenPair{}, err
	}
	display := strings.TrimSpace(in.DisplayName)
	if display == "" {
		display = strings.SplitN(in.Email, "@", 2)[0]
	}

	user, err := s.repo.CreateUser(domain.User{
		Email:        &in.Email,
		PasswordHash: hash,
		DisplayName:  display,
	})
	if err != nil {
		if strings.Contains(err.Error(), "users_email_active_idx") {
			return PublicUser{}, domain.TokenPair{}, domain.ErrEmailTaken
		}
		return PublicUser{}, domain.TokenPair{}, err
	}

	pair, err := s.issuePair(&user)
	if err != nil {
		return PublicUser{}, domain.TokenPair{}, err
	}
	return public(&user), pair, nil
}

// Login аутентифицирует пользователя по email и паролю.
func (s *Service) Login(email, password string) (PublicUser, domain.TokenPair, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return PublicUser{}, domain.TokenPair{}, domain.ErrInvalidCreds
		}
		return PublicUser{}, domain.TokenPair{}, err
	}
	if user.PasswordHash == "" {
		return PublicUser{}, domain.TokenPair{}, domain.ErrInvalidCreds
	}
	ok, err := crypt.VerifyPassword(password, user.PasswordHash)
	if err != nil || !ok {
		return PublicUser{}, domain.TokenPair{}, domain.ErrInvalidCreds
	}

	pair, err := s.issuePair(user)
	if err != nil {
		return PublicUser{}, domain.TokenPair{}, err
	}
	return public(user), pair, nil
}

// Guest создаёт гостевой аккаунт (без пароля и email).
func (s *Service) Guest() (PublicUser, domain.TokenPair, error) {
	user, err := s.repo.CreateUser(domain.User{
		DisplayName: "Гость",
		IsGuest:     true,
	})
	if err != nil {
		return PublicUser{}, domain.TokenPair{}, err
	}
	pair, err := s.issuePair(&user)
	if err != nil {
		return PublicUser{}, domain.TokenPair{}, err
	}
	return public(&user), pair, nil
}

// Refresh выполняет ротацию refresh-токена: старый отзывается, выдаётся новый.
func (s *Service) Refresh(refreshToken string) (domain.TokenPair, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return domain.TokenPair{}, domain.ErrInvalidInput
	}
	sess, err := s.repo.FindRefreshSession(hashToken(refreshToken))
	if err != nil {
		return domain.TokenPair{}, domain.ErrInvalidCreds
	}
	if sess.RevokedAt != nil {
		// Токен уже использован — возможна кража, отзываем все сессии пользователя.
		_ = s.repo.RevokeAllUserSessions(sess.UserID)
		return domain.TokenPair{}, domain.ErrRevoked
	}
	if !time.Now().Before(sess.ExpiresAt) {
		return domain.TokenPair{}, domain.ErrInvalidCreds
	}

	user, err := s.repo.FindUserByID(sess.UserID)
	if err != nil {
		return domain.TokenPair{}, err
	}
	if user.Status != "active" {
		return domain.TokenPair{}, domain.ErrInvalidCreds
	}
	return s.issueSession(user, func(next domain.RefreshSession) error {
		return s.repo.RotateRefreshSession(sess.TokenHash, next)
	})
}

// Logout отзывает refresh-токен.
func (s *Service) Logout(refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return domain.ErrInvalidInput
	}
	return s.repo.RevokeRefreshSession(hashToken(refreshToken))
}

// Me возвращает профиль текущего пользователя.
func (s *Service) Me(userID string) (PublicUser, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return PublicUser{}, err
	}
	return public(user), nil
}

// DeleteMe полностью обезличивает пользователя (удаление персональных данных).
func (s *Service) DeleteMe(userID string) error {
	if err := s.repo.RevokeAllUserSessions(userID); err != nil {
		return err
	}
	return s.repo.SoftDeleteUser(userID)
}
