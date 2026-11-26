// Package cache — in-memory TTL-кэш с ограничением размера.
//
// В проекте не используется Redis (решение команды: нативное развёртывание
// без Docker и без Redis), поэтому кэш живёт внутри процесса сервиса.
// Пакет потокобезопасен и подходит для кэширования каталога и ответов
// внешнего API.
package cache

import (
	"sync"
	"time"
)

type entry struct {
	value     any
	expiresAt time.Time
}

// Cache — потокобезопасный TTL-кэш.
type Cache struct {
	mu      sync.RWMutex
	items   map[string]entry
	maxSize int
	ttl     time.Duration
}

// New создаёт кэш с максимальным числом записей и TTL по умолчанию.
func New(maxSize int, ttl time.Duration) *Cache {
	return &Cache{
		items:   make(map[string]entry, maxSize),
		maxSize: maxSize,
		ttl:     ttl,
	}
}

// Set сохраняет значение на ttl (0 — TTL кэша по умолчанию).
func (c *Cache) Set(key string, value any, ttl time.Duration) {
	if ttl <= 0 {
		ttl = c.ttl
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) >= c.maxSize {
		c.evictExpiredLocked()
		if len(c.items) >= c.maxSize {
			// вытесняем произвольную запись, чтобы не расти бесконечно
			for k := range c.items {
				delete(c.items, k)
				break
			}
		}
	}
	c.items[key] = entry{value: value, expiresAt: time.Now().Add(ttl)}
}

// Get возвращает значение и true, если оно живо.
func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	e, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		c.Delete(key)
		return nil, false
	}
	return e.value, true
}

// Delete удаляет запись.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

// Len возвращает число записей (включая просроченные).
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// evictExpiredLocked чистит просроченные записи (вызывается под lock).
func (c *Cache) evictExpiredLocked() {
	now := time.Now()
	for k, e := range c.items {
		if now.After(e.expiresAt) {
			delete(c.items, k)
		}
	}
}
