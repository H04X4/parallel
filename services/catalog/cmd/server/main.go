// Command catalog — Catalog Service: магазины, категории, товары, замены.
//
// Источник данных честный: при недоступности внешнего API Пятёрочки
// (антибот-защита) сервис работает на явно помеченном демонстрационном
// каталоге (source='demo') и сообщает об этом в /v1/catalog/status.
package main

import (
	"context"
	"fmt"
	"math"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/H04X4/parallel/pkg/config"
	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/pkg/logx"
	"github.com/H04X4/parallel/pkg/pgxutil"
	"github.com/H04X4/parallel/services/catalog/internal/application"
	"github.com/H04X4/parallel/services/catalog/internal/infrastructure/postgres"
	"github.com/H04X4/parallel/services/catalog/internal/infrastructure/pyaterochka"
	"github.com/H04X4/parallel/services/catalog/internal/transport/httpapi"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "catalog:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadService("catalog", "CATALOG")
	if err != nil {
		return err
	}
	log := logx.New(cfg.LogLevel)
	log.Info("starting", "service", cfg.Name, "port", cfg.Port, "env", cfg.Environment)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxutil.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	migrationsDir := config.Get("CATALOG_MIGRATIONS_DIR", "migrations/catalog")
	if err := pgxutil.Migrate(ctx, pool, migrationsDir); err != nil {
		return fmt.Errorf("миграции: %w", err)
	}
	log.Info("migrations_applied", "dir", migrationsDir)

	store := postgres.NewStore(pool)

	svc := application.NewService(store, store)
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "import-snapshot" {
			return fmt.Errorf("ожидается команда import-snapshot или запуск без аргументов")
		}
		longitude, err := optionalCoordinate("CATALOG_LIVE_LONGITUDE", 180)
		if err != nil {
			return err
		}
		latitude, err := optionalCoordinate("CATALOG_LIVE_LATITUDE", 90)
		if err != nil {
			return err
		}
		if longitude == nil || latitude == nil {
			return fmt.Errorf("для импорта укажите CATALOG_LIVE_LONGITUDE и CATALOG_LIVE_LATITUDE")
		}
		importCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		if err := svc.ImportSnapshot(importCtx, pyaterochka.New(longitude, latitude)); err != nil {
			return fmt.Errorf("снимок не записан: %w", err)
		}
		log.Info("catalog_snapshot_imported")
		return nil
	}

	if err := postgres.SeedIfEmpty(ctx, pool, log); err != nil {
		return fmt.Errorf("seed каталога: %w", err)
	}

	handlers := httpapi.NewHandlers(svc, log)
	srv := httpx.NewServer(net.JoinHostPort(config.Get("CATALOG_HOST", "127.0.0.1"), fmt.Sprint(cfg.Port)), log, handlers.Router())
	return srv.Run(ctx)
}

func optionalCoordinate(key string, limit float64) (*float64, error) {
	input := os.Getenv(key)
	if input == "" {
		return nil, nil
	}
	value, err := strconv.ParseFloat(input, 64)
	if err != nil || math.IsNaN(value) || math.Abs(value) > limit {
		return nil, fmt.Errorf("некорректное значение %s", key)
	}
	return &value, nil
}
