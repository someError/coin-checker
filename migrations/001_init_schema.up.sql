-- migrations/001_init_schema.up.sql

CREATE TABLE crypto_prices (
    id BIGSERIAL PRIMARY KEY,
    symbol VARCHAR(10) NOT NULL,
    price DECIMAL(20, 8) NOT NULL,
    source VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индекс — это самое важное для производительности чтения
CREATE INDEX idx_prices_symbol_created_at ON crypto_prices(symbol, created_at DESC);