
BEGIN;
-- Удаляем только те записи, которые будем пересчитывать
DELETE FROM currency_daily_stats
WHERE date = p_date;

-- Вставляем обновленные данные
INSERT INTO currency_daily_stats (symbol, date, min_price, max_price)
SELECT
    symbol,
    p_date as date,
    MIN(price) as min_price,
    MAX(price) as max_price
FROM currency_prices
WHERE timestamp >= p_date
  AND timestamp < p_date + 1  -- Просто +1 для добавления дня
GROUP BY symbol;

RAISE NOTICE 'Daily stats updated for date: %', p_date;
END;
