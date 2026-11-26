// Package authn — JWT-токены (access/refresh) и middleware аутентификации.
//
// Access-токен короткоживущий и передаётся в заголовке Authorization,
// refresh-токен — длиноживущий, хранится в БД auth-сервиса (серии ротации).
package authn

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/H04X4/parallel/pkg/httpx"
)

// Claims — полезная нагрузка access-токена.
type Claims struct {
	UserID    string   `json:"uid"`
	Guest     bool     `json:"guest,omitempty"`
	Roles     []string `json:"roles,omitempty"`
	TokenType string   `json:"typ"` // access | refresh
	jwt.RegisteredClaims
}

// Manager управляет выпуском и проверкой токенов.
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	issuer     string
}

// NewManager создаёт менеджер токенов.
func NewManager(secret string, accessTTL, refreshTTL time.Duration) (*Manager, error) {
	if len(secret) < 32 {
		return nil, errors.New("секрет JWT должен быть не короче 32 символов")
	}
	return &Manager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		issuer:     "parallel",
	}, nil
}

// AccessTTL возвращает срок жизни access-токена.
func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

// RefreshTTL возвращает срок жизни refresh-токена.
func (m *Manager) RefreshTTL() time.Duration { return m.refreshTTL }

// Issue выдаёт токен указанного типа для пользователя.
func (m *Manager) Issue(userID, tokenType string, guest bool, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		Guest:     guest,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        fmt.Sprintf("%d", now.UnixNano()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// IssueAccess выдаёт access-токен.
func (m *Manager) IssueAccess(userID string, guest bool) (string, error) {
	return m.Issue(userID, "access", guest, m.accessTTL)
}

// IssueRefresh выдаёт refresh-токен.
func (m *Manager) IssueRefresh(userID string, guest bool) (string, error) {
	return m.Issue(userID, "refresh", guest, m.refreshTTL)
}

// Parse проверяет подпись и срок действия токена.
func (m *Manager) Parse(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неожиданный алгоритм подписи: %v", t.Header["alg"])
		}
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("недействительный токен")
	}
	return claims, nil
}

type ctxKey struct{}

// WithClaims кладёт claims в контекст запроса.
func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}

// ClaimsFrom достаёт claims из контекста.
func ClaimsFrom(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(*Claims)
	return c, ok
}

// Middleware валидирует Authorization: Bearer <token> и кладёт claims в контекст.
func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			httpx.WriteError(w, httpx.Unauthorized("отсутствует заголовок Authorization"))
			return
		}
		raw := strings.TrimPrefix(header, "Bearer ")
		claims, err := m.Parse(raw)
		if err != nil || claims.TokenType != "access" {
			httpx.WriteError(w, httpx.Unauthorized("недействительный или просроченный токен"))
			return
		}
		next.ServeHTTP(w, r.WithContext(WithClaims(r.Context(), claims)))
	})
}

// UserID извлекает идентификатор пользователя из контекста.
func UserID(ctx context.Context) (string, bool) {
	c, ok := ClaimsFrom(ctx)
	if !ok {
		return "", false
	}
	return c.UserID, true
}
