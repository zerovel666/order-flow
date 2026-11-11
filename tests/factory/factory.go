package factory

import "github.com/jackc/pgx/v5/pgxpool"

type Factory struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Factory {
	return &Factory{pool: pool}
}
