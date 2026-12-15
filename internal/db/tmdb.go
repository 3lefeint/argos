package db

import (
	"context"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func InitTimescale() error {
	dsn := os.Getenv("TIMESCALE_DSN")

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return err
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return err
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return err
	}

	Pool = pool
	return nil
}
func WritePrice(
	price float64,
	name string,
	category string,
	subcategory string,
	shop string,
	qty int,
) error {
	const query = `
		INSERT INTO prices (
			time,
			category,
			sub_category,
			product,
			qty,
			price
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := Pool.Exec(
		context.Background(),
		query,
		time.Now(),
		category,
		subcategory,
		name,
		qty,
		price,
	)
	return err
}
