// Package svcclient — HTTP-клиент для внутренних вызовов между
// микросервисами: таймауты, retry с exponential backoff
// и единый формат ошибок.
package svcclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client — HTTP-клиент внутреннего сервиса.
type Client struct {
	baseURL    string
	http       *http.Client
	maxRetries int
}

// New создаёт клиент с таймаутом и числом повторов.
func New(baseURL string, timeout time.Duration, maxRetries int) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	maxRetries = min(5, max(0, maxRetries))
	return &Client{
		baseURL:    baseURL,
		http:       &http.Client{Timeout: timeout},
		maxRetries: maxRetries,
	}
}

// APIError — ошибка ответа внутреннего сервиса.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("сервис вернул %d (%s): %s", e.Status, e.Code, e.Message)
}

// Do выполняет запрос с повторами при 5xx/сетевых ошибках.
// 4xx не повторяются — это детерминированные ошибки.
func (c *Client) Do(ctx context.Context, method, path string, body any, out any) error {
	var payload []byte
	var err error
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("сериализация запроса: %w", err)
		}
	}

	retries := c.maxRetries
	if method != http.MethodGet && method != http.MethodHead {
		retries = 0
	}
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * 200 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
		if err != nil {
			return fmt.Errorf("создание запроса: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		if rid, ok := ctx.Value(requestIDKey{}).(string); ok && rid != "" {
			req.Header.Set("X-Request-ID", rid)
		}
		if uid, ok := ctx.Value(userIDKey{}).(string); ok && uid != "" {
			// Внутренние вызовы передают пользователя явно — шлюз не участвует.
			req.Header.Set("X-User-ID", uid)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("внутренняя ошибка сервиса: %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode >= 400 {
			var env struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			_ = json.Unmarshal(data, &env)
			return &APIError{Status: resp.StatusCode, Code: env.Error.Code, Message: env.Error.Message}
		}

		if out != nil && len(data) > 0 {
			var env struct {
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(data, &env); err == nil && env.Data != nil {
				if err := json.Unmarshal(env.Data, out); err != nil {
					return fmt.Errorf("декодирование ответа: %w", err)
				}
				return nil
			}
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("декодирование ответа: %w", err)
			}
		}
		return nil
	}
	if lastErr == nil {
		lastErr = errors.New("неизвестная ошибка запроса")
	}
	return fmt.Errorf("запрос к %s не удался после %d попыток: %w", path, retries+1, lastErr)
}

// Get — GET-запрос.
func (c *Client) Get(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodGet, path, nil, out)
}

// Post — POST-запрос.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPost, path, body, out)
}

// Put — PUT-запрос.
func (c *Client) Put(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPut, path, body, out)
}

// Delete — DELETE-запрос.
func (c *Client) Delete(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodDelete, path, nil, out)
}

type requestIDKey struct{}
type userIDKey struct{}

// WithRequestID пробрасывает X-Request-ID в межсервисные вызовы.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// WithUserID пробрасывает X-User-ID в межсервисные вызовы.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}
