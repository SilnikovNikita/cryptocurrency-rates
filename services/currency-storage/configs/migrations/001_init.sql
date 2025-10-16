CREATE TABLE currency_prices (
                                 id BIGSERIAL PRIMARY KEY,
                                 symbol VARCHAR(20) NOT NULL,
                                 price DECIMAL(20, 8) NOT NULL,
                                 timestamp TIMESTAMP WITH TIME ZONE NOT NULL,


                                 CONSTRAINT unique_symbol_timestamp UNIQUE (symbol, timestamp)
);

-- Критические индексы для производительности
CREATE INDEX idx_currency_prices_symbol_timestamp ON currency_prices (symbol, timestamp DESC);
CREATE INDEX idx_currency_prices_timestamp ON currency_prices (timestamp);
CREATE INDEX idx_currency_prices_symbol ON currency_prices (symbol);

CREATE TABLE currency_daily_stats (
                                      id BIGSERIAL PRIMARY KEY,
                                      symbol VARCHAR(20) NOT NULL,
                                      date DATE NOT NULL,
                                      min_price DECIMAL(20, 8) NOT NULL,
                                      max_price DECIMAL(20, 8) NOT NULL,


                                      CONSTRAINT unique_symbol_date UNIQUE (symbol, date)
);

CREATE INDEX idx_currency_daily_stats_symbol_date ON currency_daily_stats (symbol, date DESC);

