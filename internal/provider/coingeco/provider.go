package coingeco

import (
	"coin-checker/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/shopspring/decimal"
)

const baseURL = "https://api.coingecko.com/api/v3/simple"

var _ domain.PriceProvider = (*CoingecoProvider)(nil)

type CoingecoProvider struct {
	client *http.Client
}

// GetPriceValue implements domain.PriceProvider.
func (c *CoingecoProvider) GetPriceValue(
	ctx context.Context,
	symbol domain.SymbolType,
) (domain.PriceValueType, error) {

	coinId := ""

	switch symbol {
	case "BTC":
		coinId = "bitcoin"
	case "ETH":
		coinId = "ethereum"
	case "LTC":
		coinId = "litecoin"
	default:
		return decimal.Zero, fmt.Errorf("unsupported symbol: %s", symbol)
	}

	reqURL := fmt.Sprintf("%v/price?ids=%v&vs_currencies=usd", baseURL, coinId)

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to create request %v\n error: %v", reqURL, err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to execute request %v\n Error: %v", reqURL, err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return decimal.Zero, fmt.Errorf("API error: status code %d", res.StatusCode)
	}

	type Result = map[string]map[string]decimal.Decimal

	var result Result

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&result); err != nil {
		return decimal.Zero, fmt.Errorf("failed to decode response %v\n Error: %v", reqURL, err)
	}

	fmt.Println(result)

	coinPriceMap, ok := result[coinId]
	if !ok {
		return decimal.Zero, fmt.Errorf("coin is not find in response")
	}

	price, ok := coinPriceMap["usd"]
	if !ok {
		return decimal.Zero, fmt.Errorf("coin usd price is not find in response")
	}

	return price, nil
}

func NewCoingecoProvider(client *http.Client) *CoingecoProvider {
	return &CoingecoProvider{
		client: client,
	}
}
