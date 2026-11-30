// Package inventory owns seat and general-admission allocation.
//
// The interface and its sentinel errors are the contract every strategy
// (Postgres row locks, Redis, ...) must satisfy. Strategies land with their
// own specs; this package holds the shared surface.
package inventory

import (
	"context"
	"errors"
	"time"
)

// Hold is a temporary reservation of seats or general-admission quantity.
type Hold struct {
	ID        string
	Status    string
	ExpiresAt time.Time
	SeatIDs   []string
	SectionID string
	Qty       int
}

// Inventory reserves and releases stock. Implementations must never oversell.
type Inventory interface {
	HoldSeats(ctx context.Context, eventID, userID string, seatIDs []string, ttl time.Duration) (*Hold, error)
	HoldGA(ctx context.Context, sectionID, userID string, qty int, ttl time.Duration) (*Hold, error)
	Release(ctx context.Context, holdID string) error
}

// Sentinel errors returned by Inventory implementations. HTTP status mapping
// lives in internal/httpapi; domain packages never import net/http.
var (
	ErrSeatUnavailable = errors.New("seat unavailable")
	ErrInsufficientGA  = errors.New("insufficient general admission")
	ErrNotOnSale       = errors.New("event not on sale")
	ErrHoldNotActive   = errors.New("hold not active")
)
