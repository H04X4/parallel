// Package pgxutil — работа с PostgreSQL: пул соединений и простой раннер
// SQL-миграций.
//
// Каждый микросервис владеет собственной базой данных и запускает только
// свои миграции из migrations/<service>/*.sql. Сервисы никогда не обращаются
// к таблицам друг друга напрямую — обмен только через HTTP-контракты.
package pgxutil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect создаёт пул соединений с базой данных.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("разбор DSN: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("создание пула: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping базы данных: %w", err)
	}
	return pool, nil
}

// Migrate применяет SQL-файлы из dir в лексикографическом порядке,
// записывая применённые версии в таблицу schema_migrations.
// Повторный запуск идемпотентен.
func Migrate(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("чтение каталога миграций %s: %w", dir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(565397359)"); err != nil {
			return fmt.Errorf("блокировка миграций: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS schema_migrations (
				version text PRIMARY KEY,
				applied_at timestamptz NOT NULL DEFAULT now()
			)`); err != nil {
			return fmt.Errorf("создание таблицы миграций: %w", err)
		}
		for _, name := range files {
			var applied bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", name).Scan(&applied); err != nil {
				return fmt.Errorf("проверка версии %s: %w", name, err)
			}
			if applied {
				continue
			}
			body, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return fmt.Errorf("чтение миграции %s: %w", name, err)
			}
			if _, err := tx.Exec(ctx, string(body)); err != nil {
				return fmt.Errorf("применение миграции %s: %w", name, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", name); err != nil {
				return fmt.Errorf("запись версии %s: %w", name, err)
			}
		}
		return nil
	})
}
