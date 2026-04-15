# Service Catalog

A Go backend for managing a service catalog — list, search, create, update, and delete services and their versions.

## Tech Stack

| Category | Component | Technology |
|---|---|---|
| Language | Core Backend | Go |
| API Framework | Web/Routing | Echo |
| API Gateway | Auth/Rate Limit | Kong OSS (DB-less) |
| Communication | Protocols | REST/JSON |
| Documentation | API Spec | swaggo/swag (OpenAPI/Swagger) |
| AuthN | JWT Validation | Kong JWT Plugin |
| AuthZ | ACL Groups | Kong ACL Plugin |
| Rate Limiting | Throttling | Kong Rate Limiting Plugin |
| Database | Relational DB | PostgreSQL |
| ORM | Data Mapping | GORM |
| Caching | Performance | Redis |
| Logging | Structured Logs | Zap (Uber) |
| Infrastructure | Containerization | Docker |

## Project Structure

```
├── cmd/
│   ├── server/          # Main application entry point
│   └── seed/            # Database seed script
├── internal/
│   ├── cache/           # Redis caching layer
│   ├── config/          # Environment configuration
│   ├── handler/         # Echo HTTP handlers (REST)
│   ├── logger/          # Zap structured logging
│   ├── models/          # Domain models
│   ├── repository/      # GORM data access layer
│   └── service/         # Business logic layer
├── kong/                # Kong declarative config (auth, ACL, rate limit)
├── docs/                # Swagger generated docs
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## Quick Start

### Prerequisites
- Go 1.22+
- Docker & Docker Compose

### Run with Docker

```bash
# 1. Create .env from template and fill in secrets
cp .env.example .env
# Edit .env — set DB_PASSWORD and KONG_JWT_SECRET_* values
# Generate secrets: openssl rand -base64 48

# 2. Start PostgreSQL, Redis, Kong, and the app
make docker-up

# 3. Seed sample data
make seed

# Stop everything
make docker-down
```

### Run Locally

```bash
# Start dependencies (including Kong)
docker compose up -d postgres redis kong

# Run the server
make run

# Seed data
make seed
```

## Architecture

Kong OSS runs as a reverse proxy in front of the Echo app:

```
Client → Kong (:8000) → Echo App (:8080) → PostgreSQL / Redis
```

Kong handles JWT authentication, ACL-based authorization, and rate limiting via declarative config (`kong/kong.yml`). The Echo app is a pure business-logic service with no auth concerns.

## API Endpoints

### Auth (Public)

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/auth/register` | Register a new user (editor role by default) |
| `POST` | `/api/v1/auth/login` | Login and receive access + refresh tokens |
| `POST` | `/api/v1/auth/refresh` | Exchange refresh token for new token pair |

### Public (Read-Only)

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/services` | List services (search, sort, page) |
| `GET` | `/api/v1/services/:id` | Get a single service |
| `GET` | `/api/v1/services/:id/versions` | Get versions of a service |

### Protected (Kong JWT + ACL)

| Method | Path | ACL Groups | Description |
|---|---|---|---|
| `POST` | `/api/v1/services` | admin, editor | Create a service |
| `PUT` | `/api/v1/services/:id` | admin, editor | Update a service |
| `DELETE` | `/api/v1/services/:id` | admin, editor | Delete a service (soft delete) |
| `POST` | `/api/v1/services/:id/versions` | admin, editor | Add a version |

### Query Parameters (List)

| Param | Type | Description |
|---|---|---|
| `search` | string | Filter by name or description |
| `sort_by` | string | `name`, `created_at`, `updated_at` |
| `sort_dir` | string | `asc` or `desc` |
| `page` | int | Page number (default: 1) |
| `page_size` | int | Items per page (default: 12, max: 100) |

## Authentication & Authorization

The app generates JWT tokens; Kong validates them and enforces ACL authorization.

### How It Works

```
1. User registers:  POST /api/v1/auth/register → user stored in DB (editor role)
2. User logs in:    POST /api/v1/auth/login    → app returns access + refresh tokens
3. User calls API:  Authorization: Bearer <access_token>
4. Kong validates:  JWT signature + expiration + ACL group check
5. App processes:   business logic (if Kong allows the request)
```

### Token Details

| Token | Lifetime | Storage | Purpose |
|---|---|---|---|
| Access token | 15 minutes | Client only | API authentication via Kong |
| Refresh token | 7 days | Hashed in DB | Obtain new access token |

Refresh tokens use **rotation** — each use invalidates the old token and issues a new pair.

### Per-Role Secrets

Each role has a **unique JWT signing secret** shared between the app and Kong:

| Role | Kong Consumer Key | Secret Env Var |
|---|---|---|
| admin | `admin-key` | `KONG_JWT_SECRET_ADMIN` |
| editor | `editor-key` | `KONG_JWT_SECRET_EDITOR` |
| viewer | `viewer-key` | `KONG_JWT_SECRET_VIEWER` |

This prevents role escalation — a token signed with the editor secret will fail verification against the admin consumer.

### Usage Examples

```bash
# Register
curl -X POST http://localhost:8000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"<YOUR_PASSWORD>"}'

# Login
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"<YOUR_PASSWORD>"}'
# → {"access_token":"...","refresh_token":"...","expires_in":900,"token_type":"Bearer"}

# Use access token
curl -X POST http://localhost:8000/api/v1/services \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"My Service"}'

# Refresh tokens
curl -X POST http://localhost:8000/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

### Rate Limiting

| Endpoint | Limit |
|---|---|
| Global (all routes) | 100 req/min |
| Registration | 10 req/min |
| Login | 20 req/min |
| Token refresh | 30 req/min |
| Protected write routes | 30 req/min per consumer |

### Kong Admin API

Kong Admin API is available at `http://localhost:8001` for inspecting routes, consumers, and plugins.

## Testing

```bash
# Run all tests
make test

# With coverage
make test-cover
```

**Test coverage includes:**
- **Repository tests** — CRUD, pagination, search, sort, SQL injection protection (SQLite in-memory)
- **Service layer tests** — business logic with mocked repository
- **Handler tests** — HTTP handler unit tests with mocked service
- **Integration tests** — full request→response flow through all layers

## Database Management

### Fresh Start (Complete Reset)

**With Docker:**
```bash
# Remove container + volume (deletes all data)
docker compose down -v

# Start fresh
docker compose up -d postgres redis kong

# Reseed sample data
make seed
```

**Locally:**
```bash
# Drop and recreate database
psql -U postgres -c "DROP DATABASE IF EXISTS service_catalog;"
psql -U postgres -c "CREATE DATABASE service_catalog;"

# Reseed (schema auto-migrates)
make seed
```

### Verify Database State

```bash
# List all tables
docker compose exec postgres psql -U postgres -d service_catalog -c "\dt+"

# Count records
docker compose exec postgres psql -U postgres -d service_catalog -c "SELECT COUNT(*) FROM services;"

# View services
docker compose exec postgres psql -U postgres -d service_catalog -c "SELECT id, name, created_at FROM services LIMIT 5;"
```

### Schema Inspection

Schema is automatically created on application startup via GORM auto-migration. To inspect:

```bash
# View Service table schema
docker compose exec postgres psql -U postgres -d service_catalog -c "\d services"

# View Version table schema
docker compose exec postgres psql -U postgres -d service_catalog -c "\d versions"

# View all indices
docker compose exec postgres psql -U postgres -d service_catalog -c "\di"
```

## Swagger

```bash
# Generate docs (requires swag CLI)
go install github.com/swaggo/swag/cmd/swag@latest
make swagger
```

Then visit: http://localhost:8000/swagger/index.html

## Environment Variables

All secrets are **required** — the app will not start without them. Copy `.env.example` to `.env` and fill in values.

```bash
cp .env.example .env
# Generate strong secrets:
openssl rand -base64 48  # repeat for each secret
```

| Variable | Required | Description |
|---|---|---|
| `HTTP_PORT` | No (default: 8080) | HTTP server port |
| `DB_HOST` | No (default: localhost) | PostgreSQL host |
| `DB_PORT` | No (default: 5432) | PostgreSQL port |
| `DB_USER` | No (default: postgres) | Database user |
| `DB_PASSWORD` | **Yes** | Database password |
| `DB_NAME` | No (default: service_catalog) | Database name |
| `DB_SSLMODE` | No (default: disable) | SSL mode |
| `REDIS_ADDR` | No (default: localhost:6379) | Redis address |
| `KONG_JWT_SECRET_ADMIN` | **Yes** | JWT signing secret for admin consumer |
| `KONG_JWT_SECRET_EDITOR` | **Yes** | JWT signing secret for editor consumer |
| `KONG_JWT_SECRET_VIEWER` | **Yes** | JWT signing secret for viewer consumer |
