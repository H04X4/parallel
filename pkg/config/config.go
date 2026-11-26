// Package config загружает конфигурацию сервисов из переменных окружения.
//
// Секреты никогда не хранятся в репозитории: все чувствительные значения
// берутся только из окружения и имеют обязательный флаг (напр., JWT_SECRET).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ServiceConfig — базовая конфигурация каждого микросервиса.
type ServiceConfig struct {
	// Name — имя сервиса (используется в логах, метриках, health).
	Name string
	// Port — порт HTTP-сервера сервиса.
	Port int
	// DatabaseURL — DSN его собственной базы данных (изолированная БД).
	DatabaseURL string
	// LogLevel — debug|info|warn|error.
	LogLevel string
	// Environment — development|production.
	Environment string
	// ShutdownTimeout — таймаут graceful shutdown.
	ShutdownTimeout time.Duration
}

// LoadService читает базовые переменные окружения для сервиса.
// prefix, например "AUTH" → AUTH_PORT, AUTH_DATABASE_URL, AUTH_LOG_LEVEL.
func LoadService(name, prefix string) (ServiceConfig, error) {
	cfg := ServiceConfig{
		Name:            name,
		Port:            GetInt(prefix+"_PORT", 8080),
		DatabaseURL:     os.Getenv(prefix + "_DATABASE_URL"),
		LogLevel:        Get(prefix+"_LOG_LEVEL", "info"),
		Environment:     Get(prefix+"_ENV", "development"),
		ShutdownTimeout: GetDuration(prefix+"_SHUTDOWN_TIMEOUT", 10*time.Second),
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("%s: переменная %s_DATABASE_URL не задана", name, prefix)
	}
	return cfg, nil
}

// Get возвращает значение переменной или fallback.
func Get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// GetInt читает int-переменную.
func GetInt(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return n
}

// GetBool читает bool-переменную.
func GetBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

// GetDuration читает duration-переменную (напр. "10s").
func GetDuration(key string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

// MustRequire возвращает обязательную переменную или ошибку.
func MustRequire(key string) (string, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return "", fmt.Errorf("обязательная переменная окружения %s не задана", key)
	}
	return v, nil
}
