# LifeLog Backend

Backend Foundation and Initial Database Schema (Milestones 1–2) for LifeLog. This service uses Go's `net/http`, chi routing, PostgreSQL through `pgxpool`, raw SQL infrastructure, and structured JSON logging.

## Local setup

Requirements: Go 1.23+ and a reachable PostgreSQL server. The initial schema is provided as raw SQL migrations in `migrations/`.

1. Copy `.env.example` to `.env` and set `DATABASE_URL`.
2. Export the variables in `.env` in your shell (or use your preferred environment loader).
3. Start the service:

```bash
go run ./cmd/api
```

The server listens on `http://localhost:8080` by default. `GET /health` returns HTTP 200 when PostgreSQL is reachable and HTTP 503 otherwise.

Authentication endpoints:

```text
POST /api/v1/auth/register
POST /api/v1/auth/login
GET  /api/v1/auth/me
```

Account endpoints require authentication:

```text
GET    /api/v1/accounts
POST   /api/v1/accounts
GET    /api/v1/accounts/{id}
PUT    /api/v1/accounts/{id}
DELETE /api/v1/accounts/{id}
```

`DELETE /api/v1/accounts/{id}` safely deactivates the account by setting `is_active` to `false`; it does not remove account history.

Category endpoints require authentication:

```text
GET    /api/v1/categories
POST   /api/v1/categories
GET    /api/v1/categories/{id}
PUT    /api/v1/categories/{id}
DELETE /api/v1/categories/{id}
```

Categories are returned as a flat list with `parent_id`. Category deletion deactivates the record instead of removing it, preserving transaction references.

Transaction endpoints require authentication:

```text
GET    /api/v1/transactions
POST   /api/v1/transactions
GET    /api/v1/transactions/{id}
PUT    /api/v1/transactions/{id}
DELETE /api/v1/transactions/{id}
```

Milestone 6 accepts only `INCOME` and `EXPENSE`. Amounts are represented as decimal strings in JSON to preserve `NUMERIC(18,2)` precision. `TRANSFER` handling is reserved for Milestone 7.

Transfer endpoints require authentication:

```text
POST /api/v1/transfers
GET  /api/v1/transfers/{id}
```

A transfer is stored as one `TRANSFER` transaction row linking `account_id` (source) and `transfer_account_id` (destination). Creation locks and validates both active user-owned accounts and commits the insert atomically. Transfer update/delete endpoints are intentionally not exposed yet.

Budget endpoints require authentication:

```text
GET    /api/v1/budgets
POST   /api/v1/budgets
GET    /api/v1/budgets/{id}
PUT    /api/v1/budgets/{id}
DELETE /api/v1/budgets/{id}
GET    /api/v1/budgets/summary?year=2026&month=8
```

Budget usage is derived from monthly `EXPENSE` transactions by category. Transfers are excluded and `spent` is not stored.

Fitness measurement endpoints require authentication:

```text
GET    /api/v1/fitness/measurements
POST   /api/v1/fitness/measurements
GET    /api/v1/fitness/measurements/{id}
PUT    /api/v1/fitness/measurements/{id}
DELETE /api/v1/fitness/measurements/{id}
```

Measurements use decimal strings in JSON. The list response also includes current weight, starting weight, difference, and a basic recent trend.

Workout and running endpoints require authentication:

```text
GET    /api/v1/fitness/workouts?type=RUNNING&date_from=2026-08-01&date_to=2026-08-31
POST   /api/v1/fitness/workouts
GET    /api/v1/fitness/workouts/{id}
PUT    /api/v1/fitness/workouts/{id}
DELETE /api/v1/fitness/workouts/{id}
POST   /api/v1/fitness/workouts/{id}/sets
GET    /api/v1/fitness/exercises
POST   /api/v1/fitness/exercises
GET    /api/v1/fitness/running/summary?year=2026&month=8
```

Running pace is derived from duration and distance. The summary returns monthly distance and workout count plus all-time longest-run and eligible fastest-pace records.

## Database migrations

Migrations are intentionally plain SQL and are not executed automatically by the service. Apply them with an approved migration workflow against the intended database, in filename order:

```text
migrations/001_create_users.sql
migrations/002_create_accounts.sql
migrations/003_create_categories.sql
migrations/004_create_transactions.sql
migrations/005_add_initial_balance_to_accounts.sql
migrations/006_add_icon_to_categories.sql
migrations/007_create_budgets.sql
migrations/008_create_body_measurements.sql
migrations/009_create_workouts.sql
```

Review the SQL and confirm the target database before applying migrations. The application does not modify the database schema at startup.

## Environment variables

`PORT` defaults to `8080`. `DATABASE_URL` is required. `JWT_SECRET` is required and must be at least 32 characters; use a randomly generated secret in real environments. `JWT_EXPIRATION` defaults to `24h`. `DB_MAX_CONNS` defaults to `5`, `DB_MIN_CONNS` to `1`, `DB_MAX_CONN_LIFETIME` to `30m`, and `DB_MAX_CONN_IDLE_TIME` to `5m`. Pool defaults are intentionally conservative for a shared PostgreSQL server.

## Docker

```bash
docker build -t lifelog-backend .
docker run --rm -p 8080:8080 --env-file .env lifelog-backend
```
