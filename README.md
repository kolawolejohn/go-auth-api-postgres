# go-jwt-auth-api-postgres

Postgres-backed version of the `go-jwt-auth-api` project.

It mirrors the original MongoDB implementation but uses PostgreSQL and pgx, while keeping the same overall structure and HTTP API shape.

## Tech stack

- Go 1.25.x
- Gin HTTP framework
- PostgreSQL (via `github.com/jackc/pgx/v5/pgxpool`)
- JWT auth (`github.com/golang-jwt/jwt/v5`)
- Config via `.env` + `github.com/joho/godotenv`

## Project layout

- `cmd/api` – application entrypoint
- `internal/app` – app wiring (config, Postgres connection, migrations)
- `internal/config` – environment-based configuration
- `internal/db`
  - `postgres.go` – Postgres connection
  - `migrate.go` – simple startup migration for core tables
- `internal/http`
  - `router.go` – Gin router and HTTP wiring
  - `middleware/` – auth + role middleware
- `internal/auth` – register/login logic, JWT helpers and HTTP handlers
- `internal/user` – user model, Postgres repo, service and HTTP handlers

## Configuration

The app reads configuration from environment variables via `.env`.

Required variables:

- `POSTGRES_DSN` – Postgres connection string
- `JWT_SECRET` – secret for signing JWTs
- `PORT` – HTTP server port (e.g. `8080`)
- `REDIS_ADDR` – Redis address (reserved for future features like rate limiting)

Example `.env`:

```env
POSTGRES_DSN=postgres://postgres:12345678@localhost:5432/go_auth_pg?sslmode=disable
JWT_SECRET=super-secret-key-change-me
PORT=8080
REDIS_ADDR=localhost:6379
```

## Migrations

On startup, the app runs a simple migration that ensures the `users` table exists.

- Location: `internal/db/migrate.go`
- Called from: `internal/app/app.go` in `app.New`

You do **not** need a separate migration command right now; starting the API is enough.

## Running the API

From the project root:

```bash
go mod tidy
go run ./cmd/api
```

The server listens on:

```text
http://localhost:<PORT>
```

with `PORT` taken from the environment.

Basic health check:

```bash
curl http://localhost:8080/health
```

## API overview (Postgres version)

Base URL:

```text
/api/v1
```

### Auth

- `POST /auth/register`
  - Body: `{ "email": string, "password": string, "name": string }`
  - Response: `{ "token": string, "user": PublicUser }`

- `POST /auth/login`
  - Body: `{ "email": string, "password": string }`
  - Response: `{ "token": string, "user": PublicUser }`

The token is a JWT Bearer token:

```http
Authorization: Bearer <token>
```

### User (authenticated)

- `GET /users/me`
  - Returns the current authenticated user.

- `PATCH /users/me`
  - Body: `{ "name"?: string }`
  - Allows the user to update their own name.

### Admin – users

Requires an admin role (checked by middleware):

- `GET /admin/users`
  - Query params: `page`, `limit`
  - Returns paginated list of users (excluding soft-deleted users).

- `PATCH /admin/users/:id`
  - Body: `{ "name"?: string, "role"?: string }`
  - Updates user fields.

- `DELETE /admin/users/:id`
  - Soft-deletes the user (marks `deleted` and `deleted_at`).

## Notes

This Postgres-backed project is intended as a foundation to extend with:

- Additional modules (e.g. products)
- Observability (logging, metrics)
- Audit logging via an `audit_logs` table

so the core auth and user flows remain small and easy to reason about.

