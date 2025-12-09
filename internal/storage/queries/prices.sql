-- name: CreatePrice :one
INSERT INTO crypto_prices (symbol, price, source, created_at)
VALUES ($1, $2, $3, NOW())
RETURNING id, created_at;

-- name: GetLastPrices :many
SELECT symbol, price, created_at, source
FROM crypto_prices
WHERE symbol = $1
ORDER BY created_at DESC
LIMIT $2;