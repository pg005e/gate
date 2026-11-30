package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/pg005e/gate/internal/inventory"
)

// ErrBadRequest marks client errors produced while decoding or validating a
// request. Handlers return it wrapped; the envelope maps it to 400.
var ErrBadRequest = errors.New("bad request")

var errInternal = errors.New("internal error")

// errorResponse is the single error shape emitted by this package.
type errorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// statusFor is the only place domain errors become HTTP statuses.
func statusFor(err error) (int, string) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable, "timeout"
	case errors.Is(err, ErrBadRequest):
		return http.StatusBadRequest, "bad_request"
	case errors.Is(err, inventory.ErrSeatUnavailable),
		errors.Is(err, inventory.ErrInsufficientGA):
		return http.StatusConflict, "unavailable"
	case errors.Is(err, inventory.ErrNotOnSale):
		return http.StatusConflict, "not_on_sale"
	case errors.Is(err, inventory.ErrHoldNotActive):
		return http.StatusConflict, "hold_not_active"
	default:
		return http.StatusInternalServerError, "internal"
	}
}

// writeError renders the error envelope. Server-side details never leak:
// only known client errors expose their message.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, code := statusFor(err)

	message := err.Error()
	switch code {
	case "timeout":
		message = "request timed out"
	case "internal":
		message = errInternal.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	if status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", "1")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		Code:      code,
		Message:   message,
		RequestID: requestIDForError(w, r),
	})
}
