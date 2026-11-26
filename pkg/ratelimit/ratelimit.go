// Package ratelimit — распределённый по ключу token bucket (in-memory).
//
// Ограничение частоты запросов к внешним API и к публичным эндпоинтам
// gateway. Реализовано без Redis: счётчики живут в процессе сервиса.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	tokens   float64
	capacity float64
	rate     float64 // токенов в секунду
	updated  time.Time
}

// Limiter — набор bucket'ов по ключу.
type Limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	capacity  float64
	rate      float64
	ttl       time.Duration
	nextSweep time.Time
}

// New создаёт лимитер: rate запросов в секунду с burst = capacity.
func New(rate float64, capacity int) *Limiter {
	return &Limiter{
		buckets:  make(map[string]*bucket),
		capacity: float64(capacity),
		rate:     rate,
		ttl:      10 * time.Minute,
	}
}

// Allow возвращает true, если запрос в рамках лимита для ключа.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.capacity, capacity: l.capacity, rate: l.rate, updated: now}
		l.buckets[key] = b
	}
	// пополняем по прошедшему времени
	elapsed := now.Sub(b.updated).Seconds()
	b.tokens += elapsed * l.rate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	b.updated = now

	// периодическая уборка
	if !now.Before(l.nextSweep) {
		l.nextSweep = now.Add(time.Minute)
		for k, v := range l.buckets {
			if now.Sub(v.updated) > l.ttl {
				delete(l.buckets, k)
			}
		}
	}

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
