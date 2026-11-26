package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/H04X4/parallel/pkg/config"
	"github.com/H04X4/parallel/pkg/httpx"
	"github.com/H04X4/parallel/pkg/logx"
	"github.com/H04X4/parallel/pkg/pgxutil"
	"github.com/H04X4/parallel/pkg/svcclient"
	"github.com/H04X4/parallel/services/basket/internal/application"
	"github.com/H04X4/parallel/services/basket/internal/infrastructure/postgres"
	"github.com/H04X4/parallel/services/basket/internal/transport/httpapi"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "basket:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadService("basket", "BASKET")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxutil.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pgxutil.Migrate(ctx, pool, config.Get("BASKET_MIGRATIONS_DIR", "migrations/basket")); err != nil {
		return err
	}
	catalog := svcclient.New(config.Get("CATALOG_URL", "http://localhost:8083"), 4*time.Second, 1)
	service := application.New(postgres.New(pool), catalog)
	addr := net.JoinHostPort(config.Get("BASKET_HOST", "127.0.0.1"), fmt.Sprint(cfg.Port))
	return httpx.NewServer(addr, logx.New(cfg.LogLevel), httpapi.Router(service)).Run(context.Background())
}
