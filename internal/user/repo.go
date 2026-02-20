package user

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go_auth_pg/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

var (
	ErrNotFound  = errors.New("user not found")
	ErrInvalidID = errors.New("invalid user id")
)

func NewRepo(pg *db.Postgres) *Repo {
	return &Repo{pool: pg.Pool}
}

func (r *Repo) FindByEmail(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	query := `
SELECT id, name, email, password_hash, role, created_at, updated_at, deleted, deleted_at
FROM users
WHERE email = $1 AND deleted = false
LIMIT 1
`

	var u User

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.Deleted,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("find by email failed: %w", err)
	}

	return u, nil
}

func (r *Repo) FindByID(ctx context.Context, id string) (User, error) {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return User{}, ErrInvalidID
	}

	query := `
SELECT id, name, email, password_hash, role, created_at, updated_at, deleted, deleted_at
FROM users
WHERE id = $1 AND deleted = false
LIMIT 1
`

	var u User

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = r.pool.QueryRow(ctx, query, parsedID).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.Deleted,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("find by id failed: %w", err)
	}

	return u, nil
}

func (r *Repo) Create(ctx context.Context, user User) (User, error) {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now
	user.Deleted = false
	user.DeletedAt = nil

	query := `
INSERT INTO users (name, email, password_hash, role, created_at, updated_at, deleted, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id
`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := r.pool.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
		user.Deleted,
		user.DeletedAt,
	).Scan(&user.ID)
	if err != nil {
		return User{}, fmt.Errorf("user insertion failed: %w", err)
	}

	return user, nil
}

func (r *Repo) List(ctx context.Context, page int64, limit int64) ([]User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	countQuery := `
SELECT COUNT(*)
FROM users
WHERE deleted = false
`

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users failed: %w", err)
	}

	offset := (page - 1) * limit

	query := `
SELECT id, name, email, password_hash, role, created_at, updated_at, deleted, deleted_at
FROM users
WHERE deleted = false
ORDER BY id
LIMIT $1 OFFSET $2
`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users failed: %w", err)
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.PasswordHash,
			&u.Role,
			&u.CreatedAt,
			&u.UpdatedAt,
			&u.Deleted,
			&u.DeletedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan user failed: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return users, total, nil
}

func (r *Repo) Update(ctx context.Context, id string, input UserUpdateInput) (User, error) {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return User{}, ErrInvalidID
	}

	setParts := []string{}
	args := []interface{}{}
	argPos := 1

	if input.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argPos))
		args = append(args, *input.Name)
		argPos++
	}
	if input.Role != nil {
		setParts = append(setParts, fmt.Sprintf("role = $%d", argPos))
		args = append(args, *input.Role)
		argPos++
	}

	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argPos))
	now := time.Now().UTC()
	args = append(args, now)
	argPos++

	if len(setParts) == 0 {
		return r.FindByID(ctx, id)
	}

	query := fmt.Sprintf(`
UPDATE users
SET %s
WHERE id = $%d AND deleted = false
RETURNING id, name, email, password_hash, role, created_at, updated_at, deleted, deleted_at
`, strings.Join(setParts, ", "), argPos)

	args = append(args, parsedID)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var u User

	err = r.pool.QueryRow(ctx, query, args...).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.Deleted,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("update user failed: %w", err)
	}

	return u, nil
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return ErrInvalidID
	}

	now := time.Now().UTC()

	query := `
UPDATE users
SET deleted = true, deleted_at = $1, updated_at = $1
WHERE id = $2 AND deleted = false
`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := r.pool.Exec(ctx, query, now, parsedID)
	if err != nil {
		return fmt.Errorf("soft delete user failed: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
