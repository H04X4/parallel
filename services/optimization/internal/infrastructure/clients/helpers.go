package clients

import (
	"context"
	"time"

	"github.com/H04X4/parallel/pkg/svcclient"
)

// defaultTimeout — таймаут межсервисного вызова.
const defaultTimeout = 5 * time.Second

// defaultRetries — число повторов при 5xx/сетевых ошибках.
const defaultRetries = 2

type ctxKey struct{}

// withUser пробрасывает идентификатор пользователя в заголовок X-User-ID
// (так внутренние сервисы узнают, от чьего имени пришёл запрос — шлюз не
// участвует при межсервисных вызовах).
func withUser(ctx context.Context, userID string) context.Context {
	return svcclient.WithUserID(ctx, userID)
}

// UserIDFromCtx извлекает идентификатор, положенный withUser.
func UserIDFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return ""
}
