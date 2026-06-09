# Architecture

## Overview

This backend follows a strict layered architecture. Each HTTP request flows through exactly four layers before touching the database. No layer skips another.

```
HTTP Request
     │
     ▼
┌─────────────┐
│   Router    │  routes/routes.go — maps method+path to a controller handler
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Controller  │  internal/controllers/ — binds input, calls service, writes response
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Service   │  internal/services/ — business logic, validation, error mapping
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Repository  │  internal/repositories/ — all DB access via GORM
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Database   │  PostgreSQL via gorm.DB
└─────────────┘
```

---

## Startup Flow

`cmd/server/main.go` bootstraps the app using `uber/fx`:

```
main()
  └── fx.New()
        ├── fx.Provide(config.New)          → *Config
        ├── fx.Provide(logger.New)          → *zap.Logger
        ├── fx.Provide(database.New)        → *gorm.DB
        ├── fx.Provide(NewUserRepository)   → UserRepository
        ├── fx.Provide(NewUserService)      → UserService
        ├── fx.Provide(NewUserController)   → *UserController
        ├── fx.Provide(server.New)          → *Server
        ├── fx.Invoke(runMigrations)        → runs AutoMigrate on boot
        └── fx.Invoke(startServer)          → registers lifecycle hooks
              ├── OnStart → go srv.Start()
              └── OnStop  → srv.Shutdown(ctx)
```

fx resolves the dependency graph automatically. Each constructor declares what it needs as parameters and what it produces as return values — no manual wiring.

---

## Layer Details

### Router (`internal/routes/routes.go`)

- Single `Register(router, Params)` function called by the server.
- Holds all route definitions for the entire app.
- Each resource has a private `registerXxxRoutes` function.
- The only file that knows about URL paths.

```
Register()
  ├── GET  /health
  └── /api/v1
        └── registerUserRoutes()
              ├── GET    /users
              ├── GET    /users/:id
              ├── POST   /users
              ├── PUT    /users/:id
              └── DELETE /users/:id
```

---

### Controller (`internal/controllers/`)

Responsible for the HTTP boundary only:

1. Bind and validate the request (`ShouldBindJSON`, `Param`, `Query`)
2. Call the service
3. Write the response via `pkg/response` helpers

Controllers never contain `if/else` business logic, never call repositories directly, and never construct GORM queries.

```go
func (ctrl *UserController) Create(c *gin.Context) {
    var input services.CreateUserInput
    c.ShouldBindJSON(&input)      // 1. bind
    user, err := ctrl.service.Create(input)  // 2. delegate
    response.Created(c, user)    // 3. respond
}
```

---

### Service (`internal/services/`)

Owns all business logic:

- Enforces rules (e.g. unique email check before insert)
- Orchestrates multiple repository calls if needed
- Maps ORM-level errors (`gorm.ErrRecordNotFound`) to domain errors
- Defines input DTOs used by controllers (`CreateUserInput`, `UpdateUserInput`)

Services never import `gin`, never write HTTP responses, and never build raw SQL.

---

### Repository (`internal/repositories/`)

The only layer that talks to the database:

- Always defined as an interface + a private implementing struct
- Methods map directly to DB operations: `FindAll`, `FindByID`, `Create`, `Update`, `Delete`
- No business logic — if the DB returns it, the repository returns it

The interface means services can be tested without a real DB by swapping in a mock.

```go
type UserRepository interface {
    FindAll() ([]models.User, error)
    FindByID(id uint) (*models.User, error)
    ...
}
```

---

### Model (`internal/models/`)

Plain GORM structs. No methods, no logic — just the shape of a DB table.

- Uses `gorm.DeletedAt` for soft deletes on every model
- Tags: `gorm:"..."` for DB constraints, `json:"..."` for serialization

---

## Shared Packages (`pkg/`)

### `pkg/response`

Uniform JSON envelope for all responses:

```json
{ "success": true,  "data": {...} }
{ "success": false, "error": "message" }
```

Helpers: `OK`, `Created`, `BadRequest`, `NotFound`, `InternalError`, `NoContent`

### `pkg/logger`

Builds a `*zap.Logger` from config — development mode uses colored console output, production uses JSON.

---

## Middleware (`internal/middleware/`)

Applied globally in `server.New` before any route:

| Middleware      | Purpose                                        |
| --------------- | ---------------------------------------------- |
| `RequestLogger` | Logs method, path, status, latency, IP via zap |
| `Recovery`      | Catches panics, logs them, returns 500 JSON    |

---

## Configuration (`internal/config/`)

Loaded once at startup via `godotenv`. All env vars have fallback defaults except DB credentials. The `DBConfig.DSN()` method assembles the GORM connection string.

---

## Database (`internal/database/`)

| File          | Purpose                                                |
| ------------- | ------------------------------------------------------ |
| `database.go` | Opens the GORM connection, sets connection pool limits |
| `migrate.go`  | Calls `db.AutoMigrate(...)` — add new models here      |

Migrations run automatically on every startup before the server accepts traffic.
