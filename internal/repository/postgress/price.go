package postgress

import (
	"coin-checker/internal/domain"
	"coin-checker/internal/storage"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ domain.PriceRepository = (*PriceRepository)(nil)

type PriceRepository struct {
	q *storage.Queries
}


func (repo *PriceRepository) GetHistory(ctx context.Context, symbol domain.SymbolType, limit int32) ([]domain.Price, error) {
	rows, err := repo.q.GetLastPrices(ctx, storage.GetLastPricesParams{
		Symbol: symbol,
		Limit:  limit,
	})

	if err != nil {
		return nil, err
	}

	prices := make([]domain.Price, len(rows))

	for i, row := range rows {
		prices[i] = domain.Price{
			Symbol:    row.Symbol,
			Value:     row.Price,
			Source:    row.Source,
			// Timestamp: row.CreatedAt.Time,
		}
	}

	return prices, nil
}

// Save implements domain.PriceRepository.
func (repo *PriceRepository) Save(ctx context.Context, price domain.Price) (id int, _err error) {
	row, err := repo.q.CreatePrice(ctx, storage.CreatePriceParams{
		Symbol: price.Symbol,
		Source: price.Source,
		Price: price.Value,
	})

	if (err != nil) {
		return 0, err
	}

	return int(row.ID), nil

}

func NewPriceRepository(db *pgxpool.Pool) *PriceRepository {
	return &PriceRepository{q: storage.New(db)}
}
