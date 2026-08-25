# PersonalOS — Codex Project Instructions

## Project Overview

PersonalOS is a personal Android application for tracking and analyzing:

* Personal finances
* Financial analytics
* Fitness
* Running and workouts
* Body measurements
* Investments, initially Indonesian mutual funds
* Net worth
* Personal goals
* Weekly and monthly personal insights

Repository structure:

```text
personal-os/
├── AGENTS.md
├── backend/
└── android/
```

The backend and Android application are separate applications but belong to the same product.

---

# General Working Rules

Before making changes:

1. Inspect the existing repository.
2. Understand the current architecture.
3. Reuse existing patterns.
4. Do not rewrite unrelated files.
5. Do not introduce major architectural changes without explaining why.
6. Keep implementations simple and maintainable.
7. Do not overengineer.
8. Do not continue to another milestone unless explicitly requested.

When completing a task:

1. Format the code.
2. Run relevant tests.
3. Run relevant build/static analysis commands.
4. Fix errors caused by the changes.
5. Report:

    * Files created
    * Files modified
    * Important implementation decisions
    * Commands executed
    * Test/build results
    * Unresolved issues

Never claim a build or test passed unless it was actually executed successfully.

---

# System Architecture

Primary architecture:

```text
Android App
    |
    | HTTPS REST API / JSON
    v
Go Backend
    |
    | pgx
    v
PostgreSQL
```

Android MUST NOT connect directly to PostgreSQL.

PostgreSQL credentials must never exist inside the Android application.

---

# Backend Technology

Use:

* Go
* Go modules
* `net/http`
* `github.com/go-chi/chi/v5`
* `github.com/jackc/pgx/v5`
* `github.com/jackc/pgx/v5/pgxpool`
* PostgreSQL
* Raw SQL
* `log/slog`
* `go-playground/validator`
* JWT authentication
* Argon2id for password hashing
* Environment variables
* REST JSON API

Do NOT use:

* GORM
* Ent
* Bun
* SQLBoiler
* ORM libraries
* Query builders unless explicitly approved

All SQL must be handwritten PostgreSQL SQL.

Always use parameterized queries.

Correct:

```sql
SELECT *
FROM transactions
WHERE user_id = $1
AND id = $2;
```

Never concatenate user input into SQL.

Incorrect:

```go
query := "SELECT * FROM users WHERE email = '" + email + "'"
```

---

# Backend Architecture

Use:

```text
HTTP Request
      ↓
Handler
      ↓
Service
      ↓
Repository
      ↓
Raw SQL
      ↓
PostgreSQL
```

## Handler

Responsible for:

* HTTP request parsing
* Path parameters
* Query parameters
* JSON decoding
* JSON response
* HTTP status codes

Handlers must NOT contain SQL.

Keep business logic out of handlers.

## Service

Responsible for:

* Business logic
* Authorization rules
* Calculations
* Multi-step workflows
* Transaction orchestration

Services must not directly depend on `http.ResponseWriter`.

## Repository

Responsible for:

* PostgreSQL access
* Raw SQL
* Scanning query results
* Database transactions

Repository code must not contain HTTP-specific logic.

---

# Backend Project Structure

Prefer a practical feature-oriented structure:

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── config/
│   ├── database/
│   ├── middleware/
│   │
│   ├── auth/
│   ├── dashboard/
│   ├── finance/
│   ├── fitness/
│   ├── investment/
│   ├── goals/
│   └── analytics/
│
├── migrations/
├── .env.example
├── .gitignore
├── Dockerfile
├── README.md
├── go.mod
└── go.sum
```

A feature may contain:

```text
handler.go
service.go
repository.go
model.go
dto.go
```

Do not create unnecessary layers or interfaces.

Only create interfaces when they provide clear value such as:

* Testing boundaries
* Multiple implementations
* External provider abstraction

---

# PostgreSQL Rules

Use PostgreSQL-native features when they simplify the implementation.

Primary keys should normally use bigint auto increment:

Use:

```sql
TIMESTAMPTZ
```

for timestamps unless there is a good reason not to.

Money must NEVER use floating-point types.

Use:

```sql
NUMERIC(18,2)
```

for monetary values.

Investment NAV and units may require higher precision such as:

```sql
NUMERIC(24,8)
```

Use database constraints where appropriate:

* PRIMARY KEY
* FOREIGN KEY
* UNIQUE
* NOT NULL
* CHECK

Add indexes intentionally for commonly filtered or joined fields.

Common candidates:

* `user_id`
* Foreign keys
* `transaction_date`
* `measurement_date`
* `nav_date`
* Frequently used composite filters

Do not add indexes blindly.

---

# Database Ownership and Security

Although PersonalOS is initially a personal application, user-owned tables must support:

```text
user_id
```

Every query accessing user-owned resources MUST validate ownership.

Correct:

```sql
SELECT *
FROM transactions
WHERE id = $1
AND user_id = $2;
```

Incorrect:

```sql
SELECT *
FROM transactions
WHERE id = $1;
```

Never trust an entity ID received from Android without validating ownership.

Prevent:

* SQL injection
* IDOR
* Broken authorization
* Accidental data exposure

Authenticated user identity must come from trusted authentication middleware.

Do not trust `user_id` supplied by the Android request body.

---

# Database Connection Pool

Use:

```text
pgxpool
```

The PostgreSQL instance uses shared connections.

Connection settings must therefore remain conservative.

Support environment configuration such as:

```text
DATABASE_URL
DB_MAX_CONNS
DB_MIN_CONNS
DB_MAX_CONN_LIFETIME
DB_MAX_CONN_IDLE_TIME
```

Do not assume unlimited PostgreSQL connections.

Keep sensible low defaults unless requirements change.

---

# Database Transactions

Use PostgreSQL transactions for operations requiring atomicity.

Examples:

* Transfers between accounts
* Investment operations involving multiple writes
* Multi-record financial changes
* Balance-sensitive operations

Use `pgx.Tx`.

Operations must either fully:

```text
COMMIT
```

or fully:

```text
ROLLBACK
```

Never leave partial financial operations.

---

# Migration Rules

Database migrations must be raw `.sql` files.

Example:

```text
backend/migrations/
├── 001_create_users.sql
├── 002_create_accounts.sql
├── 003_create_categories.sql
└── 004_create_transactions.sql
```

Do NOT automatically run destructive migrations against the configured remote PostgreSQL database.

Never automatically execute:

```sql
DROP DATABASE;
DROP SCHEMA;
DROP TABLE;
TRUNCATE;
```

against existing remote/shared data.

For migrations that may modify existing remote/shared data:

1. Create the SQL file.
2. Explain the change.
3. Show the relevant SQL.
4. Wait for explicit approval before executing it.

Do not silently modify the remote database schema.

---

# Go Code Standards

Write idiomatic Go.

Prefer:

* Small functions
* Explicit error handling
* `context.Context` propagation
* Dependency injection through constructors
* Clear names
* Standard library when sufficient
* Simple implementations

Avoid:

* Global mutable state
* Unnecessary reflection
* Unnecessary abstractions
* Unnecessary interfaces
* Excessive dependency injection frameworks
* Giant handler functions
* Premature optimization

Use:

```go
context.Context
```

for database and request operations.

Use:

```go
log/slog
```

for structured logging.

Never expose raw PostgreSQL errors or stack traces to API clients.

Log detailed internal errors server-side.

---

# Error Handling

API clients should receive safe and consistent errors.

Example:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request"
  }
}
```

Do not expose:

* SQL statements
* PostgreSQL host
* Database username
* Database password
* Stack traces
* Internal file paths
* JWT secrets

---

# Backend Quality Checks

Before completing backend work, run:

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

Fix errors caused by the implementation before reporting completion.

Never claim these commands passed unless they were actually executed.

---

# API Convention

Use:

```text
/api/v1
```

Examples:

```text
POST   /api/v1/auth/login
POST   /api/v1/auth/register

GET    /api/v1/accounts
POST   /api/v1/accounts
GET    /api/v1/accounts/{id}
PUT    /api/v1/accounts/{id}
DELETE /api/v1/accounts/{id}

GET    /api/v1/transactions
POST   /api/v1/transactions
GET    /api/v1/transactions/{id}
PUT    /api/v1/transactions/{id}
DELETE /api/v1/transactions/{id}
```

Use appropriate HTTP status codes.

Keep response structures consistent.

Success:

```json
{
  "success": true,
  "data": {}
}
```

List:

```json
{
  "success": true,
  "data": [],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100
  }
}
```

Error:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request"
  }
}
```

---

# Pagination

Initial list endpoints may use:

```text
page
limit
```

Example:

```text
GET /api/v1/transactions?page=1&limit=20
```

Validate pagination values.

Set sensible maximum limits to prevent excessively large requests.

Cursor pagination can be introduced later if necessary.

---

# Authentication

Authentication will use:

* Email
* Password
* Argon2id
* JWT access token

Never store plaintext passwords.

Never return password hashes through APIs.

Authenticated user identity should be obtained from trusted authentication middleware.

Expected flow:

```text
Android
   ↓
POST /api/v1/auth/login
   ↓
Go Backend
   ↓
Validate password
   ↓
JWT
   ↓
Android
```

Authenticated requests:

```http
Authorization: Bearer <token>
```

Never log passwords or JWT tokens.

---

# Finance Domain

The finance module will eventually support:

* Accounts
* Cash
* Bank accounts
* E-wallets
* Credit cards
* Income
* Expenses
* Transfers
* Categories
* Nested categories
* Budgets
* Recurring transactions
* Subscriptions
* Debts
* Financial goals
* Net worth
* Financial analytics
* Weekly reports
* Monthly reports

Initial account types may include:

```text
CASH
BANK
EWALLET
CREDIT_CARD
INVESTMENT
OTHER
```

Initial transaction types:

```text
INCOME
EXPENSE
TRANSFER
```

Financial calculations must prioritize correctness.

Do not store values that can be safely and efficiently derived unless there is a clear reason.

---

# Finance Analytics

Prefer PostgreSQL calculations where appropriate.

Use PostgreSQL capabilities such as:

```text
SUM
AVG
COUNT
FILTER
CASE
CTE
DATE_TRUNC
LAG
LEAD
Window Functions
JSON Aggregation
```

Possible analytics include:

* Monthly income
* Monthly expenses
* Spending by category
* Savings
* Savings rate
* Average daily spending
* Month-over-month comparison
* Largest expenses
* Spending trends
* Net worth
* Weekday vs weekend spending
* Budget usage

Avoid loading huge datasets into Go just to perform calculations PostgreSQL can handle efficiently.

---

# Transfer Rules

Transfers between accounts require special care.

A transfer must not accidentally:

* Duplicate money
* Count as income
* Count as expense
* Create only one side of the transfer

Transfer-related writes must be atomic.

Use a PostgreSQL transaction.

Do not implement transfer logic casually as two unrelated requests.

---

# Fitness Domain

The fitness module will eventually support:

* Weight
* Body measurements
* Running
* Walking
* Gym workouts
* Exercises
* Workout sets
* Personal records
* Running pace
* Running distance
* Workout frequency
* Health Connect

Potential body measurements:

```text
weight
body_fat
waist
chest
arm
hip
```

Potential workout types:

```text
RUNNING
WALKING
GYM
CYCLING
OTHER
```

Health Connect will be accessed by the Android application.

Do not implement Health Connect until explicitly requested.

---

# Investment Domain

Initially focus on Indonesian mutual funds.

Eventually support:

* Investment products
* Buy transactions
* Sell transactions
* Units
* NAV
* NAV history
* Invested capital
* Current value
* Average acquisition NAV
* Realized return
* Unrealized return
* Portfolio allocation
* Investment goals

Potential investment types:

```text
MUTUAL_FUND
STOCK
BOND
GOLD
CRYPTO
OTHER
```

Initially focus only on:

```text
MUTUAL_FUND
```

Investment transaction types:

```text
BUY
SELL
DIVIDEND
```

Investment transaction values and units must use appropriate decimal precision.

Do not use floating-point types for money.

---

# NAV Rules

NAV fetching will eventually happen through the Go backend.

Preferred architecture:

```text
Scheduled Job
      ↓
Go Backend
      ↓
NAV Provider
      ↓
PostgreSQL nav_history
      ↓
Android REST API
```

Android should NOT scrape NAV sources directly.

The backend may eventually use an abstraction similar to:

```go
type NAVProvider interface {
	GetLatestNAV(
		ctx context.Context,
		productCode string,
	) (NAVResult, error)
}
```

Do not implement NAV scraping until explicitly requested.

NAV storage should prevent duplicate entries for the same product and date.

A likely unique constraint is:

```text
product_id + nav_date
```

---

# Scheduled Jobs

The backend will eventually run scheduled jobs such as NAV updates.

Do not introduce:

* Redis
* Kafka
* RabbitMQ
* Distributed queues

unless requirements later justify them.

Prefer a simple scheduler initially.

Scheduled jobs must:

* Log failures
* Be idempotent where practical
* Avoid duplicate records
* Handle external provider failures safely
* Have timeouts
* Not crash the HTTP server

---

# Goals Domain

PersonalOS will eventually support goals such as:

* Emergency fund
* Savings target
* Investment target
* Weight target
* Run 5K
* Monthly running distance
* Workout frequency

Do not prematurely create an overly generic goal engine.

Design the goals model when the feature is actually implemented.

---

# Android Technology

Use:

* Kotlin
* Jetpack Compose
* Material 3
* MVVM
* Android ViewModel
* StateFlow
* Kotlin Coroutines
* Retrofit
* OkHttp
* Kotlinx Serialization
* Hilt
* Navigation Compose

Do NOT use XML layouts for new screens.

---

# Android Architecture

Use:

```text
Compose Screen
      ↓
ViewModel
      ↓
Repository
      ↓
Retrofit
      ↓
Go API
```

Networking code must not live directly inside Compose screens.

Prefer explicit UI state models.

Example:

```kotlin
data class FinanceUiState(
    val isLoading: Boolean = false,
    val error: String? = null
)
```

Use StateFlow to expose UI state.

---

# Android Project Structure

Prefer feature-oriented organization:

```text
android/app/src/main/java/.../
├── MainActivity.kt
├── navigation/
│
├── core/
│   ├── network/
│   ├── auth/
│   ├── ui/
│   └── utils/
│
└── feature/
    ├── dashboard/
    ├── finance/
    ├── fitness/
    ├── investment/
    ├── goals/
    └── settings/
```

Do not create hundreds of unnecessary files.

Keep feature boundaries clear.

---

# Android Networking

Use:

* Retrofit
* OkHttp
* Kotlinx Serialization

Create one centralized networking configuration.

Use an OkHttp interceptor for authentication tokens.

Example:

```http
Authorization: Bearer <token>
```

The API base URL must be configurable.

Prefer configuration through `BuildConfig`.

Do not hardcode:

* Production backend URLs throughout the project
* JWT tokens
* Passwords
* Database credentials
* Private API secrets

PostgreSQL credentials must NEVER exist in the Android app.

---

# Android Authentication

Android should:

1. Send credentials to backend login endpoint.
2. Receive authentication token.
3. Store authentication state securely.
4. Attach the access token through an OkHttp interceptor.
5. Redirect unauthenticated users to login.
6. Handle expired/invalid tokens safely.

Do not put authentication logic directly inside Compose screens.

---

# Product Navigation

The application will eventually use approximately:

```text
Home
Finance
Fitness
Invest
More
```

Possible `More` content:

```text
Goals
Weekly Review
Monthly Review
Insights
Settings
Export
Security
```

Do not create all screens immediately.

---

# Dashboard Vision

Eventually dashboard information may include:

```text
Net Worth
Monthly Income
Monthly Expense
Savings Rate
Budget Usage
Portfolio Value
Investment Return
Weight
Steps
Weekly Workouts
Running Progress
Goals
Personal Insights
```

Dashboard endpoints should avoid unnecessary request explosions.

If several small pieces of information are always required together, consider a purpose-built dashboard endpoint instead of many tiny requests.

---

# Personal Insights

Before introducing AI, generate deterministic insights from real data.

Examples:

```text
Food spending increased 18% compared with last month.
```

```text
Average savings rate during the last 3 months is 42%.
```

```text
You completed 3 workouts this week compared with 2 last week.
```

```text
Your running pace improved by 32 seconds per kilometer this month.
```

Use PostgreSQL and deterministic statistical calculations first.

Do not introduce LLM-based AI until underlying analytics are reliable.

---

# Future AI

A future feature may be:

```text
Ask PersonalOS
```

Possible questions:

```text
Why are my expenses higher this month?
```

```text
How much have I saved during the last 6 months?
```

```text
How is my running progress?
```

```text
When could my investment portfolio reach Rp100 million?
```

AI is a future milestone.

Do not implement it unless explicitly requested.

---

# Security Rules

Always consider:

* SQL injection
* IDOR
* Broken authorization
* Password security
* JWT validation
* Input validation
* Malformed JSON
* Request size limits
* Information leakage
* Database connection exhaustion
* Sensitive data logging

Never:

* Put PostgreSQL credentials in Android
* Commit `.env`
* Hardcode passwords
* Log passwords
* Log JWT tokens
* Return password hashes
* Concatenate user-controlled SQL
* Automatically destroy remote database data
* Run destructive migrations silently
* Use an ORM
* Bypass ownership checks

---

# Git Rules

Do not commit sensitive files.

`.gitignore` must include appropriate entries such as:

```text
.env
.env.*
!.env.example
```

Do not commit:

* Database credentials
* JWT secrets
* Private API secrets
* Production passwords

When appropriate, suggest a clear conventional commit message after completing a milestone.

Do not automatically push to remote repositories unless explicitly requested.

---

# Development Order

Planned development sequence:

```text
1. Backend Foundation
2. Initial Database Schema
3. Authentication
4. Finance Accounts
5. Finance Categories
6. Finance Transactions
7. Transfers
8. Budgets
9. Finance Analytics
10. Android Foundation
11. Android Authentication
12. Android Finance
13. Fitness
14. Investments
15. NAV Automation
16. Goals
17. Health Connect
18. Weekly Review
19. Monthly Review
20. Personal Insights
21. Offline / Cache Support
22. AI Features
```

Do not automatically move to the next phase.

Implement only what the current task requests.

---

# Milestone Discipline

When a prompt requests a specific milestone:

* Implement only that milestone.
* Do not pre-build later features.
* Small shared infrastructure needed by the current milestone is allowed.
* Avoid speculative code for features that do not exist yet.

At the end of each milestone:

1. Run required checks.
2. Explain what changed.
3. Mention unresolved issues.
4. Stop.

Wait for the next explicit task.

---

# Codex Behavior

Whenever receiving a development task:

1. Read this `AGENTS.md`.
2. Inspect relevant existing project files.
3. Understand the current implementation before editing.
4. Make the smallest coherent implementation.
5. Follow existing conventions.
6. Do not rewrite unrelated code.
7. Do not expand scope unnecessarily.
8. Run relevant tests and builds.
9. Fix problems introduced by the change.
10. Report the result clearly.

If something is ambiguous but a safe and conventional choice exists, make a reasonable choice and document it instead of blocking progress with unnecessary questions.

If a requested change could modify or destroy existing remote PostgreSQL data, stop before executing the dangerous operation and explain what would happen.

If a requested implementation conflicts with the rules in this file, explain the conflict before proceeding.

---

# Current Project Direction

PersonalOS should remain:

* Simple
* Maintainable
* Secure
* Practical
* Personal-use friendly
* Easy to extend
* PostgreSQL-centric for analytics
* Raw SQL based
* Native Android
* Free from unnecessary infrastructure

Prefer solving today's actual requirements cleanly over designing for hypothetical massive scale.
