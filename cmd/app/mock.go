package main

import (
	"coin-checker/internal/domain"
	"context"
	"math/rand"
	"time"

	"github.com/shopspring/decimal"
)

var _ domain.PriceProvider = (*MockPriceProvider)(nil)

type MockPriceProvider struct{}

func (m *MockPriceProvider) GetPriceValue(ctx context.Context, symbol domain.SymbolType) (domain.PriceValueType, error) {
	select {
	case <-time.After(time.Millisecond * time.Duration(rand.Intn(500)+100)):
	case <-ctx.Done():
		return decimal.Zero, ctx.Err()
	}

	price := 1000.0 + rand.Float64()*(60000.0-1000.0)

	return decimal.NewFromFloat(price), nil

}

func NewMockPriceProvider() *MockPriceProvider {
	return &MockPriceProvider{}
}
