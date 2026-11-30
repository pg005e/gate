# 03 — HTTP API (M1)

## Server
```go
type Server struct {
    inv   holder        // consumer-side interface: HoldSeats, HoldGA, Release
    clock clock.Clock
    log   *slog.Logger
}
func (s *Server) Routes() http.Handler
```
Middleware, outermost first: `Recover` (panic → 500) → `RequestID` (`X-Request-Id`, unexported ctx key) → `Logging`.
`http.Server` with ReadHeader 5s, Read 10s, Write 15s, Idle 60s. Shutdown on SIGTERM via `signal.NotifyContext`, 20s drain.

## Endpoints
| Method | Path | Body | Success |
|--------|------|------|---------|
| POST | `/holds` | `{"event_id", "seat_ids": [...]}` **or** `{"section_id", "qty"}` | 201 + hold |
| DELETE | `/holds/{id}` | — | 204 |
| GET | `/healthz` | — | 200 |

User id comes from a header (`X-User-Id`) until admission tokens (07) replace it.
Hold response: `{"id","status","expires_at","seat_ids"|"section_id"+"qty"}`.

## Decoding & validation
`decode[T]`: 1 MiB `MaxBytesReader`, `DisallowUnknownFields`, reject trailing data → `ErrBadRequest`.
`HoldRequest.Validate()` uses `errors.Join`: exactly one of seat_ids / (section_id, qty); qty 1..4; seat_ids non-empty, ≤ 10.

## Error envelope — the only error mapping (`httpapi/errors.go`)
`{"code": "...", "message": "...", "request_id": "..."}`
| Error | Status | code |
|-------|--------|------|
| `ErrBadRequest` | 400 | `bad_request` |
| `ErrSeatUnavailable`, `ErrInsufficientGA` | 409 | `unavailable` |
| `ErrNotOnSale` | 409 | `not_on_sale` |
| `ErrHoldNotActive` | 409 | `hold_not_active` |
| `context.DeadlineExceeded` | 503 + `Retry-After: 1` | `timeout` |
| anything else | 500 | `internal` (no internals leaked) |

## Tests (httptest, fake inventory, no port)
- Golden files in `testdata/*.json`, `-update` flag, `request_id` blanked by `normalise`:
  `TestCreateHold_Golden` — 201 seats, 201 GA, 400 unknown field, 400 both modes, 409 unavailable.
- `TestRecover_PanicReturns500` — envelope shape, server keeps serving.
