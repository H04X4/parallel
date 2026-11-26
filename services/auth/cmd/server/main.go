// Command auth — точка входа Auth Service.
//
// Сервис отвечает за регистрацию, вход, гостевой режим, refresh-токены
// и удаление персональных данных. Владеет базой parallel_auth.
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/H04X4/parallel/pkg/authn"
	"github.com/H04X4/parallel/pkg/config"
	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/pkg/logx"
	"github.com/H04X4/parallel/pkg/pgxutil"
	"github.com/H04X4/parallel/services/auth/internal/application"
	"github.com/H04X4/parallel/services/auth/internal/infrastructure/postgres"
	"github.com/H04X4/parallel/services/auth/internal/transport/httpapi"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "auth:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadService("auth", "AUTH")
	if err != nil {
		return err
	}
	log := logx.New(cfg.LogLevel)
	log.Info("starting", "service", cfg.Name, "port", cfg.Port, "env", cfg.Environment)

	secret, err := config.MustRequire("JWT_SECRET")
	if err != nil {
		return err
	}
	tokens, err := authn.NewManager(secret,
		config.GetDuration("JWT_ACCESS_TTL", 15*time.Minute),
		config.GetDuration("JWT_REFRESH_TTL", 30*24*time.Hour))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxutil.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	migrationsDir := config.Get("AUTH_MIGRATIONS_DIR", "migrations/auth")
	if err := pgxutil.Migrate(ctx, pool, migrationsDir); err != nil {
		return fmt.Errorf("миграции: %w", err)
	}
	log.Info("migrations_applied", "dir", migrationsDir)

	store := postgres.NewStore(pool)
	svc := application.NewService(store, tokens)
	handlers := httpapi.NewHandlers(svc, tokens, log)

	srv := httpx.NewServer(net.JoinHostPort(config.Get("AUTH_HOST", "127.0.0.1"), fmt.Sprint(cfg.Port)), log, handlers.Router())
	return srv.Run(ctx)
}
