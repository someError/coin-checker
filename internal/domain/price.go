package domain

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

type SymbolType = string
type PriceValueType = decimal.Decimal

type Price struct {
	Symbol SymbolType
	Value  PriceValueType
	Source string
	Timestamp time.Time
}

type PriceRepository interface {
	Save(ctx context.Context, price Price) (id int, err error)
	GetHistory(ctx context.Context, symbol SymbolType, limit int32) ([]Price, error)
}

type PriceProvider interface {
	GetPriceValue(ctx context.Context, symbol SymbolType) (PriceValueType, error)
}