# Design patterns in this project

This codebase demonstrates the design patterns that are genuinely idiomatic in
Go. The guiding idea is **program to interfaces, inject dependencies, and keep
each layer ignorant of the layers around it**. The `main.go` composition root is
the only file that knows every concrete type.

Layering (each layer depends only on the one below, through interfaces):

```
HTTP handlers (api)  ->  Service (business logic)  ->  Repositories (storage)
        |                        |
   middleware              strategy + observer
```

## 1. Repository pattern — `internal/repository/`

Storage lives behind small interfaces (`ExerciseRepository`, `WorkoutRepository`,
…). The service never sees a map, a mutex, or SQL — only these methods. Swapping
the in-memory store for SQLite or Postgres means writing new types that satisfy
the same interfaces; no business logic changes.

The interfaces are split per entity (**Interface Segregation**) so nothing
depends on methods it doesn't use.

## 2. Factory pattern — `internal/repository/factory.go`

`repository.New(backend)` returns the right `*Repositories` for the configured
backend. Callers ask for "the repositories" and never construct concrete types.
Adding a backend is a new `case`, not a change at every call site.

## 3. Strategy pattern — `internal/onerm/`

Estimating a one-rep max has several competing formulas (Epley, Brzycki,
Lombardi). Each is a type satisfying the `Formula` interface. The service holds
a `Formula` and calls `Estimate(...)` without knowing which one it got. The
choice is a config value (`ONERM_FORMULA`), resolved by the small `FromName`
factory.

## 4. Observer pattern — `internal/events/`

The service publishes domain events (`workout.logged`, `workout.pr`) through a
`Publisher` without knowing who listens. Subscribers register in `main.go` — for
example, one that logs personal records. New reactions (notifications,
achievements, analytics) are added by subscribing, never by editing the service.

Delivery is synchronous here; making it asynchronous is a one-line change inside
`Publish` (a goroutine or a channel) and no caller is affected.

## 5. Service layer + Dependency Injection — `internal/service/`

All business rules — validation, PR detection, stats — live in one layer between
handlers and repositories. Its dependencies (repositories, strategy, publisher)
arrive through the constructor `service.New(...)`. That injection is what makes
`service_test.go` able to test the logic with a real in-memory repo and a
recording subscriber, no HTTP server required.

## 6. Functional Options — `internal/api/server.go`

`NewServer(svc, opts ...Option)` configures the server with optional settings
like `WithLogger(...)`. Callers pass only what they need, and new options can be
added later without breaking existing calls or growing the constructor signature.

## 7. Middleware / Decorator — `internal/api/middleware.go`

Each middleware wraps a handler and returns a new one, layering behavior around
the request: `RequestID` -> `Logging` -> `Recovery` -> handler. `Chain` composes
them so the first listed runs outermost. Cross-cutting concerns stay out of the
handlers themselves.

## A note on restraint

Patterns are tools, not goals. Go culture prizes simplicity, so a few were
deliberately *not* used: no Singleton (globals hurt testability — dependencies
are injected instead), no abstract factories or deep inheritance (Go favors
composition), and no interface is defined until a real second implementation or
a test needs it. Reach for a pattern when it removes duplication or decouples
something that actually changes — not before.
