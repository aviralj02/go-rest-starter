# Go REST Starter

A production-ready Go REST API starter with dependency injection, structured logging, and a clean layered architecture.

## Tech Stack

- **Go** with **uber/fx** for dependency injection
- **Gin** — HTTP router
- **GORM** — ORM
- **PostgreSQL**
- **Zap** — structured logging

## Getting Started

**1. Clone and install dependencies**

```bash
git clone <repo-url>
cd go-rest-starter
go mod download
```

**2. Configure environment**

```bash
cp .env.example .env
# Fill in your DB credentials
```

**3. Run**

```bash
go run ./cmd/server
```

Server starts on `http://localhost:8080`.

## API

Base path: `/api/v1`

| Method | Endpoint            | Description  |
| ------ | ------------------- | ------------ |
| GET    | `/health`           | Health check |
| GET    | `/api/v1/users`     | List users   |
| GET    | `/api/v1/users/:id` | Get user     |
| POST   | `/api/v1/users`     | Create user  |
| PUT    | `/api/v1/users/:id` | Update user  |
| DELETE | `/api/v1/users/:id` | Delete user  |

## Project Structure

```
cmd/server/       ← entrypoint
internal/
  config/         ← env config
  controllers/    ← HTTP handlers
  database/       ← DB connection + migrations
  middleware/     ← request logger, recovery
  models/         ← GORM models
  repositories/   ← DB access layer
  routes/         ← route registration
  services/       ← business logic
  server/         ← gin engine setup
pkg/
  logger/         ← zap setup
  response/       ← JSON response helpers
```

See [CLAUDE.md](./CLAUDE.md) for full architecture details and conventions.
