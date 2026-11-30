# 01 — Domain & Schema (M1)

Entities needed for milestone 1. Orders, payments, tickets, admission and outbox payload details come with their own specs; the `outbox` table is created now because holds write to it.

## Clock (`internal/clock`)
```go
type Clock interface {
    Now() time.Time
    After(d time.Duration) <-chan time.Time
}
```
`Fake.Advance(d)` fires every waiter with `at <= now`, delivering outside the lock.
**Test:** `TestFake_AdvanceFiresWaiters` — waiters at 1s/5s; advance 2s → only first fires.

## Tables (`migrations/0001_init.up.sql`)
| Table | Columns | Constraints |
|-------|---------|-------------|
| `events` | id, venue_id, on_sale_at, status | status ∈ draft/scheduled/on_sale/closed |
| `sections` | id, event_id, kind, capacity, price_cents | kind ∈ reserved/ga; capacity > 0 |
| `seats` | id, section_id, event_id, row, number, hold_id NULL, ticket_id NULL | NOT (hold_id AND ticket_id both set) |
| `ga_pools` | section_id PK, available | `CHECK (available >= 0)` |
| `holds` | id, user_id, event_id, section_id NULL, qty NULL, created_at, expires_at, status | status ∈ active/expired/converted/released; `CHECK (expires_at - created_at = '8 min')` |
| `hold_seats` | hold_id, seat_id | PK (hold_id, seat_id) |
| `outbox` | id bigserial, aggregate_type, aggregate_id, payload jsonb, created_at, published_at NULL | — |

`seats.event_id` is denormalised so the lock query needs no join.
Migrations: tiny loop over `embed.FS`, tracked in `schema_migrations`, one tx per file.

## Invariants
- No hold before `on_sale_at`; none after `closed` → `ErrNotOnSale`.
- Hold terminal states (expired/converted/released) are immutable: updates use `WHERE status = 'active'`.
- Reserved section: `capacity == count(seats)` (checked by seed helper test).

## Tests
- `TestMigrations_ApplyIdempotent` (integration): run twice, no error, versions recorded once.
- `TestHold_TerminalImmutable` (integration): release a converted hold → 0 rows, status unchanged.
