package db

import (
	"context"
	"fmt"

	"go_auth_pg/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	Pool *pgxpool.Pool
}

func Connect(ctx context.Context, cfg config.Config) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("postgres connection failed")
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres ping failed")
	}

	return &Postgres{
		Pool: pool,
	}, nil
}

func (p *Postgres) Close() error {
	if p.Pool == nil {
		return nil
	}

	p.Pool.Close()
	return nil
}

