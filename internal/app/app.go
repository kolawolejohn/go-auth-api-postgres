package app

import (
	"context"
	"fmt"

	"go_auth_pg/internal/config"
	"go_auth_pg/internal/db"

	"go.uber.org/zap"
)

type App struct {
	Config   config.Config
	Postgres *db.Postgres
	Logger   *zap.Logger
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	pg, err := db.Connect(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if err := db.Migrate(ctx, pg); err != nil {
		return nil, fmt.Errorf("migration failed")
	}

	return &App{
		Config:   cfg,
		Postgres: pg,
	}, nil
}

func (a *App) Close(ctx context.Context) error {
	if a.Postgres != nil {
		if err := a.Postgres.Close(); err != nil {
			return fmt.Errorf("failed to close postgres connection")
		}
	}

	return nil
}
