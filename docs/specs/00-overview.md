# 00 — Overview

Gate: flash-sale ticketing backend. Sell 50,000 seats (40k reserved across 120 sections, 10k GA in 4 pools) to 400k users arriving in 60s, with **zero oversells and zero double charges**.

Source of truth: `docs/gate-ticketing-platform-task.pdf`. Idioms: `docs/Go API Practice Guide.pdf`.

## Rules
- **Test first.** Every invariant in task §4 gets a failing test before code. Untested = not done.
- **Fake clock.** Domain code never calls `time.Now()`; it takes a `clock.Clock`.
- **No `time.Sleep` in tests.** Use a barrier, a channel, the fake clock, or `eventually` (integration only).
- **`-race` everywhere.** `go vet ./... && go test -race ./...` before every commit.
- **Sentinel errors in the domain, HTTP codes only in `httpapi`.** Domain packages never import `net/http`.
- **The DB is the lock.** No Go mutex across a DB call.
- Money is `int64` cents.

## Stack
Go 1.24 (installed toolchain), stdlib `net/http` mux (switch to chi only when route groups are needed), pgx v5 (no ORM), Postgres 16, Redis 7, NATS JetStream, testcontainers-go, toxiproxy, k6.

## Layout
```
cmd/gate/main.go        wiring + ordered shutdown only, < 150 lines
internal/clock          Clock, Real, Fake
internal/inventory      Inventory interface, strategies, contract tests
internal/httpapi        handlers, routes, error envelope, golden tests
internal/testutil       TestMain container helpers (test-only imports)
migrations/             NNNN_name.up.sql, embedded
TESTS.md                task §4 row -> test function
```
Later packages (`idempotency`, `outbox`, `payment`, `queue`, `expiry`, `ticket`) arrive with their specs.

## Conventions decided up front
| Topic | Decision |
|-------|----------|
| Integration tests | `//go:build integration` tag; `make test-unit` runs without it |
| Strategy selection in tests | contract tests iterate a `map[string]func(*testing.T) Inventory` |
| Error envelope | `{"code","message","request_id"}`, see 03 |
| Fake clock API | `NewFake(t0)`, `Now()`, `After(d)`, `Advance(d)` |

## Make targets
`test`, `test-unit`, `test-int`, `lint` (vet + staticcheck), later `chaos`, `load`.

## Spec index
00 overview · 01 domain-schema · 02 inventory · 03 http-api · 04 idempotency · 05 orders-outbox · 06 payments · 07 waiting-room · 08 hold-expiry · 09 inventory-redis · 10 tickets-scan · 11 observability · 12 ops-drills
