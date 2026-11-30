package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pg005e/gate/internal/inventory"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func TestHealthz_200AndRequestID(t *testing.T) {
	rec := httptest.NewRecorder()
	New(discardLogger()).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("X-Request-Id"); got == "" {
		t.Fatal("X-Request-Id response header is empty")
	}
}

func TestRequestID_EchoesIncoming(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = requestID(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", "abc-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if seen != "abc-123" {
		t.Fatalf("context id = %q, want %q", seen, "abc-123")
	}
	if got := rec.Header().Get("X-Request-Id"); got != "abc-123" {
		t.Fatalf("response id = %q, want %q", got, "abc-123")
	}
}

func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = requestID(r.Context())
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if seen == "" {
		t.Fatal("context id is empty")
	}
	if got := rec.Header().Get("X-Request-Id"); got != seen {
		t.Fatalf("response id = %q, context id = %q", got, seen)
	}
}

func TestRecover_PanicReturns500(t *testing.T) {
	log := discardLogger()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("boom: secret detail")
	})
	h := Recover(log, RequestID(Logging(log, mux)))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if body.Code != "internal" {
		t.Fatalf("code = %q, want %q", body.Code, "internal")
	}
	if body.Message != "internal error" {
		t.Fatalf("message = %q leaks internals or drifts from %q", body.Message, "internal error")
	}
	if body.RequestID == "" {
		t.Fatal("request_id is empty")
	}
	if got := rec.Header().Get("X-Request-Id"); got != body.RequestID {
		t.Fatalf("envelope request_id = %q, header = %q", body.RequestID, got)
	}

	// The same handler tree must still serve after a panic.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("post-panic status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestStatusFor(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"bad request", ErrBadRequest, http.StatusBadRequest, "bad_request"},
		{"wrapped bad request", fmt.Errorf("field qty: %w", ErrBadRequest), http.StatusBadRequest, "bad_request"},
		{"seat unavailable", inventory.ErrSeatUnavailable, http.StatusConflict, "unavailable"},
		{"insufficient GA", inventory.ErrInsufficientGA, http.StatusConflict, "unavailable"},
		{"not on sale", inventory.ErrNotOnSale, http.StatusConflict, "not_on_sale"},
		{"hold not active", inventory.ErrHoldNotActive, http.StatusConflict, "hold_not_active"},
		{"deadline", context.DeadlineExceeded, http.StatusServiceUnavailable, "timeout"},
		{"wrapped deadline", fmt.Errorf("db: %w", context.DeadlineExceeded), http.StatusServiceUnavailable, "timeout"},
		{"unknown", errors.New("boom"), http.StatusInternalServerError, "internal"},
		{"nil", nil, http.StatusInternalServerError, "internal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, code := statusFor(tc.err)
			if status != tc.wantStatus || code != tc.wantCode {
				t.Fatalf("statusFor(%v) = (%d, %q), want (%d, %q)", tc.err, status, code, tc.wantStatus, tc.wantCode)
			}
		})
	}
}

func TestWriteError_TimeoutSetsRetryAfter(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, httptest.NewRequest(http.MethodGet, "/", nil), context.DeadlineExceeded)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want %q", got, "1")
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if body.Code != "timeout" || body.Message != "request timed out" {
		t.Fatalf("envelope = %+v, want timeout/request timed out", body)
	}
}

func TestWriteError_UnknownDoesNotLeak(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, httptest.NewRequest(http.MethodGet, "/", nil), errors.New("postgres://user:pass@host"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if body := rec.Body.String(); body != `{"code":"internal","message":"internal error","request_id":""}`+"\n" {
		t.Fatalf("body = %q, leaked internal detail", body)
	}
}

// TestLogging_RecordsStatusAndRequestID pins the access-log contract: exactly
// one structured line per request, carrying the real status (not the recorder
// default) and the same request_id the client received.
func TestLogging_RecordsStatusAndRequestID(t *testing.T) {
	tests := []struct {
		name    string
		handler http.Handler
		want    int
	}{
		{
			name: "implicit 200",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("ok"))
			}),
			want: http.StatusOK,
		},
		{
			name: "explicit 409",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusConflict)
			}),
			want: http.StatusConflict,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			log := slog.New(slog.NewJSONHandler(&buf, nil))

			h := RequestID(Logging(log, tc.handler))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/holds", nil))

			lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
			if len(lines) != 1 {
				t.Fatalf("log lines = %d, want 1: %q", len(lines), buf.String())
			}

			var entry map[string]any
			if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
				t.Fatalf("log line is not JSON: %v: %q", err, lines[0])
			}

			if got := entry["msg"]; got != "http request" {
				t.Fatalf("msg = %v, want %q", got, "http request")
			}
			if got := entry["method"]; got != http.MethodGet {
				t.Fatalf("method = %v, want %q", got, http.MethodGet)
			}
			if got := entry["path"]; got != "/holds" {
				t.Fatalf("path = %v, want %q", got, "/holds")
			}
			if got, ok := entry["status"].(float64); !ok || int(got) != tc.want {
				t.Fatalf("status = %v, want %d", entry["status"], tc.want)
			}
			if _, ok := entry["duration_ms"].(float64); !ok {
				t.Fatalf("duration_ms missing or not a number: %v", entry["duration_ms"])
			}

			wantID := rec.Header().Get("X-Request-Id")
			if wantID == "" {
				t.Fatal("response X-Request-Id is empty")
			}
			if got := entry["request_id"]; got != wantID {
				t.Fatalf("log request_id = %v, response id = %q", got, wantID)
			}
		})
	}
}
