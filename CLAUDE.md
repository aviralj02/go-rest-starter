# Go REST Starter

Go REST API starter using uber/fx (DI), Gin (HTTP), GORM (ORM), PostgreSQL.

## Stack

- **Language**: Go
- **DI**: `go.uber.org/fx`
- **HTTP**: `github.com/gin-gonic/gin`
- **ORM**: `gorm.io/gorm` + `gorm.io/driver/postgres`
- **Logger**: `go.uber.org/zap`
- **DB**: PostgreSQL

## Project Structure

```
cmd/server/main.go          ← fx app wiring, entrypoint
internal/
  config/config.go          ← env config (loaded via godotenv)
  database/
    database.go             ← gorm connection setup
    migrate.go              ← AutoMigrate, register new models here
  middleware/
    logger.go               ← zap request logger + panic recovery
  models/                   ← gorm structs, one file per resource
  repositories/             ← DB access layer, one file per resource
  services/                 ← business logic, one file per resource
  controllers/              ← gin handlers, one file per resource
  routes/
    routes.go               ← all route registration lives here
  server/server.go          ← gin engine setup, uses fx.In params
pkg/
  logger/logger.go          ← zap logger provider
  response/response.go      ← uniform JSON response helpers
```

## Layer Responsibilities

### models/
- Plain GORM structs with `json` and `gorm` tags.
- Soft delete via `gorm.DeletedAt`.
- No business logic.

### repositories/
- Always define an interface + a private struct implementing it.
- Only talks to `*gorm.DB`. No business logic, no HTTP concerns.
- Constructor: `NewXxxRepository(db *gorm.DB) XxxRepository`

### services/
- Called by controllers. Calls repositories.
- Owns all business logic: validation, error mapping, orchestration.
- Input/output DTOs (e.g. `CreateXxxInput`) defined in this file.
- Constructor: `NewXxxService(repo XxxRepository) XxxService`
- Map `gorm.ErrRecordNotFound` to a plain `errors.New("not found")` here — never leak ORM errors upward.

### controllers/
- Called by routes. Calls services.
- Only responsible for: binding request → calling service → writing response.
- No business logic, no direct DB access.
- Constructor: `NewXxxController(service XxxService) *XxxController`
- Use `pkg/response` helpers (`response.OK`, `response.BadRequest`, etc.) for all responses.

### routes/routes.go
- Single file where all routes are registered.
- `Register(router, Params)` is the entry point called by the server.
- Each resource gets its own private function: `registerXxxRoutes(rg, ctrl)`.
- When adding a new resource: add its controller to `Params`, add a `registerXxxRoutes` call in `Register`.

### server/server.go
- Sets up gin engine with middleware.
- Uses `fx.In` params struct — add new controllers here when wiring.
- Calls `routes.Register` — does not register any routes itself.

## Adding a New Resource (e.g. `client`)

1. `internal/models/client.go` — define `Client` struct
2. `internal/repositories/client_repository.go` — interface + impl
3. `internal/services/client_service.go` — business logic + DTOs
4. `internal/controllers/client_controller.go` — gin handlers
5. `internal/routes/routes.go` — add `ClientController` to `Params`, call `registerClientRoutes`
6. `internal/server/server.go` — add `ClientController *controllers.ClientController` to `Params`
7. `cmd/server/main.go` — add `repositories.NewClientRepository`, `services.NewClientService`, `controllers.NewClientController` to `fx.Provide`
8. `internal/database/migrate.go` — add `&models.Client{}` to `AutoMigrate`

## CLAUDE.md Maintenance

**This file must be kept up to date.** Any time a new directory or layer is introduced to the project, update this file before considering the task done:

- New `internal/` directory (e.g. `dto`, `events`, `jobs`, `mailer`) → add it to the Project Structure tree and add a `### dirname/` section under Layer Responsibilities describing what belongs there and what doesn't.
- New `pkg/` utility → add it to the Project Structure tree with a one-line description.
- New architectural convention (e.g. pagination pattern, auth middleware, error types) → add it to Conventions.
- New step required when adding a resource → update the "Adding a New Resource" checklist.

Never leave a new directory undocumented.

## Conventions

- All JSON responses use `pkg/response` helpers — never call `c.JSON` directly in controllers.
- Response shape: `{ "success": bool, "data": ..., "error": "..." }`
- Route prefix: `/api/v1/...`
- IDs are `uint`, parsed via `strconv.ParseUint` in controllers.
- `DB_SSLMODE=require` for Neon (never `disable` in production).
- fx providers must return `(T, error)` — fx handles shutdown on error.
- Never skip `go.uber.org/fx` lifecycle hooks for long-running goroutines (use `lc.Append`).

## Environment

Copy `.env.example` to `.env`. Required vars:

```
APP_ENV=development
APP_PORT=8080
DB_HOST=
DB_PORT=5432
DB_USER=
DB_PASSWORD=
DB_NAME=
DB_SSLMODE=require
```

## Running

```bash
go run ./cmd/server
```
