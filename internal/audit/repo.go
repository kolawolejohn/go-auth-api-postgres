package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go_auth_pg/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

type Entry struct {
	Action     string
	ActorID    *int64
	ActorRole  string
	TargetType string
	TargetID   string
	Metadata   map[string]any
}

func NewRepo(pg *db.Postgres) *Repo {
	return &Repo{pool: pg.Pool}
}

func (r *Repo) Log(ctx context.Context, e Entry) error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("audit repo not configured")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var metadataJSON []byte
	if e.Metadata != nil {
		b, err := json.Marshal(e.Metadata)
		if err != nil {
			return fmt.Errorf("marshal metadata failed: %w", err)
		}
		metadataJSON = b
	} else {
		metadataJSON = []byte("{}")
	}

	now := time.Now().UTC()

	query := `
INSERT INTO audit_logs (action, actor_id, actor_role, target_type, target_id, metadata, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`

	_, err := r.pool.Exec(ctx, query, e.Action, e.ActorID, e.ActorRole, e.TargetType, e.TargetID, metadataJSON, now)
	if err != nil {
		return fmt.Errorf("insert audit log failed: %w", err)
	}

	return nil
}

