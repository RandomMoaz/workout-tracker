# workout-api

A small, dependency-free REST API in Go for logging workouts, planning routines,
tracking progress, and running interval timers — refactored into a clean layered
architecture that demonstrates idiomatic Go design patterns.

See **PATTERNS.md** for a walkthrough of every pattern and where it lives.

## Requirements

- Go 1.22 or newer

## Run it

```bash
go run .

# configuration via environment variables:
PORT=9000 ONERM_FORMULA=brzycki STORE=memory go run .
```

- `PORT` — HTTP port (default `8080`)
- `ONERM_FORMULA` — `epley` (default), `brzycki`, or `lombardi`
- `STORE` — repository backend, currently `memory`

The server seeds a few exercises and a Tabata timer so it's usable immediately.
Stop it with Ctrl+C (graceful shutdown).

## Run the tests

```bash
go test ./...
```

## Architecture

```
HTTP handlers (internal/api)
        v
Service layer (internal/service)   <- business logic, validation, PR detection
        v
Repositories (internal/repository) <- storage behind interfaces

supporting packages:
  internal/onerm    strategy: 1RM formulas
  internal/events   observer: domain events
  internal/config   environment configuration
  internal/models   domain types
```

Each layer depends only on the one below it, through interfaces. `main.go` is the
composition root that wires the concrete types together.

## Project layout

```
workout-api/
├── main.go                       # composition root (wires everything)
├── go.mod
├── README.md
├── PATTERNS.md                   # design-pattern walkthrough
└── internal/
    ├── config/config.go          # env-based configuration
    ├── models/models.go          # domain types
    ├── onerm/onerm.go            # STRATEGY: 1RM formulas
    ├── events/events.go          # OBSERVER: publisher/subscriber
    ├── repository/
    │   ├── repository.go         # REPOSITORY interfaces
    │   ├── memory.go             # generic in-memory implementation
    │   └── factory.go            # FACTORY + seed data
    ├── service/
    │   ├── service.go            # SERVICE LAYER + dependency injection
    │   └── service_test.go       # tests (no HTTP needed)
    └── api/
        ├── server.go             # FUNCTIONAL OPTIONS + routes + helpers
        ├── middleware.go         # DECORATOR: request-id, logging, recovery
        ├── exercises.go
        ├── workouts.go
        ├── routines.go
        ├── timers.go             # includes SSE live countdown
        └── stats.go
```

## Endpoints

| Method | Path                        | Description                          |
|--------|-----------------------------|--------------------------------------|
| GET    | /api/exercises              | list exercises                       |
| POST   | /api/exercises              | create                               |
| GET/PUT/DELETE | /api/exercises/{id} | get / update / delete                |
| GET    | /api/workouts               | list (newest first)                  |
| POST   | /api/workouts               | log a workout (validates, detects PRs)|
| GET/DELETE | /api/workouts/{id}      | get / delete                         |
| GET/POST | /api/routines             | list / create                        |
| GET/DELETE | /api/routines/{id}      | get / delete                         |
| GET/POST | /api/timers               | list / create presets                |
| DELETE | /api/timers/{id}            | delete                               |
| GET    | /api/timers/{id}/run        | live countdown via Server-Sent Events|
| GET    | /api/stats/volume           | daily training volume (chart-ready)  |
| GET    | /api/stats/exercises/{id}   | PRs + estimated 1RM (per strategy)   |
| GET    | /health                     | health check                         |

## Example

```bash
# Log a squat session — the server detects a personal record and logs it.
curl -X POST localhost:8080/api/workouts -d '{
  "sets": [{"exercise_id": 1, "reps": 5, "weight": 100}]
}'

# Personal records for the squat, computed with the configured formula.
curl localhost:8080/api/stats/exercises/1

# Watch a timer count down live.
curl -N localhost:8080/api/timers/1/run
```

## Where to take it next

Because every layer sits behind an interface, these extensions are localized:

1. **Persistence** — add a `sqlRepositories` type implementing the repository
   interfaces, then add a `case` to the factory. No service or handler changes.
2. **More event subscribers** — push notifications or achievement badges: just
   `Subscribe` in `main.go`.
3. **Auth & users** — add a middleware and scope workouts to a user.
4. **More tests** — the handlers are testable with `net/http/httptest`.
```
