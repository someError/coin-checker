package main

import (
	// "coin-checker/cmd/mock"
	"coin-checker/internal/domain"
	"coin-checker/internal/repository/postgress"
	"coin-checker/internal/service"
	"context"
	"log/slog"
	"os"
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// POOL CREATE
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		logger.Error("DB UNABLE CONNECT", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Error("Database ping failed", "error", err)
		os.Exit(1)
	}

	logger.Info("DB CONNECT SUCCESS")

	repo := postgress.NewPriceRepository(pool)
	mockProvider := NewMockPriceProvider()

	processor := service.NewCryptoProcessor(repo, mockProvider, logger)

	coinsToFetch := []domain.SymbolType{"BTC", "LTC", "ETH"}

	processor.GetPrices(ctx, coinsToFetch)

}
