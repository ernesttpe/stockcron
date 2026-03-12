package db

import (
	"database/sql"
	"fmt"

	"ernmodlab.com/stockcron/internal/fetcher"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const schema = `
CREATE TABLE IF NOT EXISTS stock_prices (
	id         SERIAL PRIMARY KEY,
	ticker     TEXT        NOT NULL,
	close      REAL        NOT NULL,
	currency   TEXT,
	fetched_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_stock_prices_ticker_time
	ON stock_prices (ticker, fetched_at DESC);
`

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate db: %w", err)
	}
	return db, nil
}

func InsertQuotes(db *sql.DB, quotes []fetcher.Quote) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO stock_prices (ticker, close, currency) VALUES ($1, $2, $3)`)
	if err != nil {
		return fmt.Errorf("prepare stmt: %w", err)
	}
	defer stmt.Close()

	for _, q := range quotes {
		if _, err := stmt.Exec(q.Ticker, q.Price, q.Currency); err != nil {
			return fmt.Errorf("insert %s: %w", q.Ticker, err)
		}
	}
	return tx.Commit()
}

// GetClosePrices returns the last n close prices for ticker, newest first.
func GetClosePrices(db *sql.DB, ticker string, n int) ([]float64, error) {
	rows, err := db.Query(
		`SELECT close FROM stock_prices WHERE ticker = $1 ORDER BY fetched_at DESC LIMIT $2`,
		ticker, n,
	)
	if err != nil {
		return nil, fmt.Errorf("query closes for %s: %w", ticker, err)
	}
	defer rows.Close()

	var prices []float64
	for rows.Next() {
		var p float64
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		prices = append(prices, p)
	}
	return prices, rows.Err()
}
