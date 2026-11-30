// Package httpapi contains the HTTP surface: routes, middleware, and the
// error envelope. It is the only package that knows about HTTP status codes.
package httpapi

import (
	"log/slog"
	"net/http"
)

// API holds the HTTP dependencies and builds the handler tree.
//
// It is not a listener: cmd/gate owns the http.Server, its address, timeouts,
// and shutdown. Inventory and clock wiring arrive later with the hold
// endpoints.
type API struct {
	log *slog.Logger
}

// New builds an API. A nil log is replaced with a discard logger so tests and
// health probes never panic.
func New(log *slog.Logger) *API {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &API{log: log}
}

// Handler builds the handler tree with middleware applied outermost first:
// Recover -> RequestID -> Logging. The result is what http.Server.Handler
// expects.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.handleHealthz)
	return Recover(a.log, RequestID(Logging(a.log, mux)))
}

func (a *API) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
