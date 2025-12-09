package service

import (
	"coin-checker/internal/domain"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type CryptoProcessor struct {
	repo     domain.PriceRepository
	provider domain.PriceProvider
	logger   *slog.Logger
}

func NewCryptoProcessor(
	repo domain.PriceRepository,
	provider domain.PriceProvider,
	logger *slog.Logger,
) *CryptoProcessor {
	return &CryptoProcessor{
		repo:     repo,
		provider: provider,
		logger:   logger,
	}
}

func (c *CryptoProcessor) GetPrices(ctx context.Context, symbols []domain.SymbolType) {
	var wg sync.WaitGroup

	for _, symbol := range symbols {
		wg.Add(1)

		go func(s domain.SymbolType) {
			defer wg.Done()

			err := c.FetchPrice(ctx, s)

			if err != nil {
				fmt.Printf("%v", err)
			}
		}(symbol)
	}

	wg.Wait()

}

func (c *CryptoProcessor) FetchPrice(ctx context.Context, symbol domain.SymbolType) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	priceValue, err := c.provider.GetPriceValue(ctx, symbol)

	// fmt.Println(priceValue, symbol)

	if err != nil {
		return err
	}

	result := domain.Price{
		Symbol:    symbol,
		Value:     priceValue,
		Source:    "unknown",
		Timestamp: time.Now(),
	}

	fmt.Println(result)

	id, err := c.repo.Save(ctx, result)

	if err != nil {
		return err
	}

	fmt.Printf("ID of %v - %v\n", symbol, id)

	return nil
}
