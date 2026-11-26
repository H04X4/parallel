// Command optimization — Optimization Service: ядро проекта.
//
// Сервис запускает детерминированный алгоритм многокритериальной
// оптимизации корзины, сохраняет историю запусков и отвечает за
// альтернативные «цифровые двойники» корзины.
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/H04X4/parallel/pkg/config"
	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/pkg/logx"
	"github.com/H04X4/parallel/pkg/pgxutil"
	"github.com/H04X4/parallel/services/optimization/internal/application"
	"github.com/H04X4/parallel/services/optimization/internal/infrastructure/clients"
	"github.com/H04X4/parallel/services/optimization/internal/infrastructure/postgres"
	"github.com/H04X4/parallel/services/optimization/internal/transport/httpapi"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "optimization:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadService("optimization", "OPTIMIZATION")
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

	migrationsDir := config.Get("OPTIMIZATION_MIGRATIONS_DIR", "migrations/optimization")
	if err := pgxutil.Migrate(ctx, pool, migrationsDir); err != nil {
		return fmt.Errorf("миграции: %w", err)
	}
	log.Info("migrations_applied", "dir", migrationsDir)

	basketURL := config.Get("BASKET_URL", "http://localhost:8084")
	catalogURL := config.Get("CATALOG_URL", "http://localhost:8083")
	analyticsURL := config.Get("ANALYTICS_URL", "")

	repo := postgres.NewStore(pool)
	baskets := clients.NewBasketClient(basketURL)
	catalog := clients.NewCatalogClient(catalogURL)
	var events clients.EventEmitter
	if analyticsURL != "" {
		events = clients.NewEventEmitter(analyticsURL)
	}

	svc := application.NewService(repo, baskets, catalog, events, log)
	handlers := httpapi.NewHandlers(svc, log)

	srv := httpx.NewServer(net.JoinHostPort(config.Get("OPTIMIZATION_HOST", "127.0.0.1"), fmt.Sprint(cfg.Port)), log, handlers.Router())
	return srv.Run(ctx)
}
