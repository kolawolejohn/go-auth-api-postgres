package db

import (
	"context"
	"fmt"
	"time"
)

func Migrate(ctx context.Context, pg *Postgres) error {
	if pg == nil || pg.Pool == nil {
		return fmt.Errorf("postgres pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := pg.Pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
    deleted       BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at    TIMESTAMPTZ
);
`)
	if err != nil {
		return fmt.Errorf("migrate users table failed: %w", err)
	}

	_, err = pg.Pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    action      TEXT        NOT NULL,
    actor_id    BIGINT,
    actor_role  TEXT,
    target_type TEXT        NOT NULL,
    target_id   TEXT        NOT NULL,
    metadata    JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL
);
`)
	if err != nil {
		return fmt.Errorf("migrate audit_logs table failed: %w", err)
	}

	return nil
}
