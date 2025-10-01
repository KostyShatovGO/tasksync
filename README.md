# TaskSync

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/PostgreSQL-16-336791?logo=postgresql&logoColor=white" alt="Postgres">
  <img src="https://img.shields.io/badge/JWT-Auth-000000?logo=jsonwebtokens&logoColor=white" alt="JWT">
  <a href="https://github.com/KostyShatovGO/tasksync/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-MIT-informational" alt="License"></a>
  <a href="https://github.com/KostyShatovGO/tasksync/actions/workflows/ci.yml"><img src="https://github.com/KostyShatovGO/tasksync/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
</p>

A clean, production-ready REST backend for task management. Secure auth with JWT, layered architecture, migrations, tests, and Docker setup.

### Why it stands out
- **Pragmatic architecture**: config -> db -> repositories -> services -> handlers.
- **Security**: bcrypt password hashing, stateless JWT, scoped task access.
- **Operational maturity**: migrations with goose, healthful timeouts, graceful shutdown.
- **Developer UX**: minimal deps, fast build, clear tests, Docker-first.

## Tech Stack
- **Language**: Go 1.24
- **Framework**: chi router
- **DB**: PostgreSQL (pgx pool)
- **Auth**: JWT (HS256), bcrypt
- **Migrations**: goose
- **Testing**: testify, httptest

## Quickstart

### 1) Run with Docker (recommended)
```bash
# from repo root
docker compose up --build
# API -> http://localhost:8080
```

### 2) Run locally
```bash
# 1) Start Postgres (Docker)
docker compose up -d db

# 2) Configure env (copy and adjust)
# Windows PowerShell
Copy-Item .env.example .env
# Linux/macOS
# cp .env.example .env

# 3) Run the app (migrations auto-run)
go run ./cmd/tasksync
```

### 3) Run tests
```bash
go test ./...
```

## Configuration (.env)
```env
APP_ENV=development
HTTP_PORT=8080
JWT_SECRET=dev-secret-change-me
DATABASE_URL=postgres://postgres:postgres@localhost:5432/tasksync?sslmode=disable
DB_MIGRATIONS_DIR=migrations
DB_MIGRATE_UP=true
```

- In Docker, `DATABASE_URL` is preset to `postgres://postgres:postgres@db:5432/tasksync?sslmode=disable`.

## API Overview
Base URL: `http://localhost:8080/api`

### Auth
- POST `/register` – create user
- POST `/login` – returns `{ token }`

### Tasks (Authorization: `Bearer <token>`) 
- POST `/tasks` – create task
- GET `/tasks` – list my tasks
- GET `/tasks/{id}` – get by id
- PUT `/tasks/{id}` – update
- DELETE `/tasks/{id}` – delete

### Example Requests
```bash
# Register
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"email":"me@example.com","password":"secret"}'

# Login -> capture token
TOKEN=$(curl -s -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"me@example.com","password":"secret"}' | jq -r .token)

# Create a task
curl -X POST http://localhost:8080/api/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk","description":"2L","status":"todo"}'

# List tasks
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/tasks
```

## Project Structure
```
cmd/tasksync/           # app entrypoint
internal/config/        # env loader
internal/db/            # pgx pool, goose migrations
internal/models/        # domain models
internal/repositories/  # db access layer
internal/services/      # business logic
internal/http/          # handlers + middleware
migrations/             # SQL migrations (goose)
```

## Implementation Notes
- Passwords hashed via bcrypt; JWT `sub` contains numeric user id.
- All task queries are user-scoped.
- HTTP server has sane timeouts and graceful shutdown.
- Migrations run automatically at startup (`DB_MIGRATE_UP=true`).

## Development Tips
- Windows users without `make` can run commands directly with PowerShell:
  - Run app: `go run ./cmd/tasksync`
  - Tests: `go test ./...`
  - Compose: `docker compose up --build`
- Use `HTTPie` or `Bruno`/`Insomnia` for quick API testing.

## Roadmap
- Role-based access (admin/user)
- Pagination/filters for tasks
- OpenAPI spec + Swagger UI
- CI GitHub Actions workflow (lint/test/build)

## License
MIT — feel free to use for learning and production. PRs welcome!
