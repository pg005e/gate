# 02 — Inventory: PostgresRowLock (M1, task §4.1)

## Interface (`internal/inventory/inventory.go`)
```go
type Inventory interface {
    HoldSeats(ctx context.Context, eventID, userID string, seatIDs []string, ttl time.Duration) (*Hold, error)
    HoldGA(ctx context.Context, sectionID, userID string, qty int, ttl time.Duration) (*Hold, error)
    Release(ctx context.Context, holdID string) error
}

var (
    ErrSeatUnavailable  = errors.New("seat unavailable")
    ErrInsufficientGA   = errors.New("insufficient general admission")
    ErrNotOnSale        = errors.New("event not on sale")
    ErrHoldNotActive    = errors.New("hold not active")
)
```

## PostgresRowLock
One transaction per call, `defer tx.Rollback(ctx)`.

**HoldSeats**
1. Check event is on sale (`on_sale_at <= clock.Now()`, status `on_sale`).
2. `SELECT id FROM seats WHERE id = ANY($1) AND event_id = $2 AND hold_id IS NULL AND ticket_id IS NULL FOR UPDATE SKIP LOCKED`.
3. Fewer rows than requested → `ErrSeatUnavailable` (all-or-nothing).
4. Insert hold + `hold_seats`, set `seats.hold_id`, write outbox `HoldCreated` — same tx. Commit.

**HoldGA** — `qty` 1..4.
`UPDATE ga_pools SET available = available - $1 WHERE section_id = $2 AND available >= $1 RETURNING available`. Zero rows → `ErrInsufficientGA`. Then insert hold + outbox. Commit.

**Release** — `UPDATE holds SET status='released' WHERE id=$1 AND status='active'`; zero rows → `ErrHoldNotActive`. Clear `seats.hold_id` or add `qty` back to the pool. Same tx.

## Required tests (integration, `-race`)
| Test | Assertion |
|------|-----------|
| `TestHoldGA_PartialQtyRejected` | Pool=3, HoldGA(5) fails, pool still 3. *(write first)* |
| `TestHoldSeats_NoDoubleHold_Concurrent` | 10k goroutines, 100 seats → exactly 100 ok, 9,900 `ErrSeatUnavailable`, 100 active holds in DB. `-count=20`. |
| `TestHoldGA_NeverOversells` | Capacity 1,000; 5,000 concurrent HoldGA(1..4) → Σqty ≤ 1,000, pool == 1,000 − Σqty. |
| `TestHoldSeats_CtxCancelReleasesLock` | Cancel ctx mid-tx → no rows in `pg_locks` for the tx, no hold row. |
| `TestRelease_ReturnsInventory` | Release → seat holdable again / pool restored by exact qty. |

`TestInventory_StrategyParity` and `BenchmarkHoldGA` land in 09 with the second strategy; write the contract scenario helper now so Postgres runs it.
