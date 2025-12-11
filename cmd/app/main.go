package main

import (
	"coin-checker/internal/domain"
	"coin-checker/internal/provider/coingeco"
	"coin-checker/internal/repository/postgress"
	"coin-checker/internal/service"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("Starting service...")

	// LOAD ENV
	if err := godotenv.Load(); err != nil {
		logger.Warn(".env not found")
	}

	dbURL := os.Getenv("DB_URL")

	if dbURL == "" {
		logger.Error("DB_URL IS NOT SET")
		os.Exit(1)
	}

	// APP CONTEXT
	appCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT)
	defer stop()

	// DB CONTEXT
	ctx, cancelDb := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelDb()

	// POOL CREATE
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		logger.Error("DB UNABLE CONNECT", "error", err)
		os.Exit(1)
	}

	defer func() {
		logger.Info("Closing DB connection pool...")
		pool.Close()
		logger.Info("DB connection pool closed")
	}()

	if err := pool.Ping(ctx); err != nil {
		logger.Error("Database ping failed", "error", err)
		os.Exit(1)
	}

	logger.Info("DB CONNECT SUCCESS")

	client := &http.Client{
		Timeout: time.Second * 3,
	}

	repo := postgress.NewPriceRepository(pool)

	// provider := mock.NewMockPriceProvider()
	provider := coingeco.NewCoingecoProvider(client)

	processor := service.NewCryptoProcessor(repo, provider, logger)

	coinsToFetch := []domain.SymbolType{"BTC", "LTC", "ETH"}

	// processor.GetPrices(ctx, coinsToFetch)
	processor.Start(appCtx, coinsToFetch, time.Millisecond*10000)

	logger.Info("Shutdown completed. Bye!")
}
