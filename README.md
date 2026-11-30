# Gate

Flash-sale ticketing backend in Go. The target is 50,000 seats on sale to
400,000 users arriving in 60 seconds, with **zero oversells and zero double
charges**.

Built spec-first: each milestone in [`docs/specs/`](docs/specs/) is written as
invariants plus required tests before the code exists, and
[`TESTS.md`](TESTS.md) maps every requirement to the test that proves it.

## Requirements

- Go 1.24.6 or newer
- Docker, for integration tests and the optional local Postgres

Dependencies are pinned to the newest releases that still build with Go 1.24.
If a command tries to download a newer toolchain, prefix it with
`GOTOOLCHAIN=local`, and check Go compatibility before bumping versions.

## Quick start

```bash
git clone https://github.com/pg005e/gate.git
cd gate

# Optional. SERVER_PORT already defaults to :8080.
cp .env.example .env

make run          # same as: go run ./cmd/gate
```

In another shell:

```bash
curl -i http://localhost:8080/healthz
```

```
HTTP/1.1 200 OK
X-Request-Id: EAVIGAYAVWKZ27FCNLYW7RD3XB
```

The server logs JSON:

```json
{"time":"2026-11-30T10:00:00Z","level":"INFO","msg":"http request","method":"GET","path":"/healthz","status":200,"duration_ms":0,"request_id":"EAVIGAYAVWKZ27FCNLYW7RD3XB"}
```

Stop it with `Ctrl-C` (or `SIGTERM`); in-flight requests get up to 20 s to
finish, then the process exits 0.

## Configuration

| Variable | Default | Notes |
|----------|---------|-------|
| `SERVER_PORT` | `:8080` | Value passed to `http.Server.Addr`. **Include the colon**: `:8080`, not `8080`. |

`.env` is loaded with `godotenv` if present. A missing `.env` logs an error
line but is not fatal. Variables already set in the shell win, so this works
without editing the file:

```bash
SERVER_PORT=:9090 make run
```

## Development

```bash
make test         # unit + integration; needs Docker
make test-unit    # -race, no Docker
make test-int     # -race with the integration build tag
make lint         # go vet + staticcheck
make run          # go run ./cmd/gate
```

Keep the suite green before every commit:

```bash
go vet -tags=integration ./... && make test && make lint
```

## Testing

- **Test first.** A requirement is not done until its failing test exists.
  [`TESTS.md`](TESTS.md) is the index: one row per test function.
- **`-race` everywhere**, including integration tests.
- **No `time.Sleep` in tests.** Use the fake clock, a channel barrier, or an
  `eventually`-style wait in integration tests.
- **Integration tests** live behind `//go:build integration`.
  `internal/testutil.Postgres` starts a disposable `postgres:16-alpine`
  container via testcontainers and tears it down with `t.Cleanup`.
- **HTTP tests** use `httptest` with a fake inventory; they never bind a port.

## Design rules

| Rule | Why |
|------|-----|
| Test first | Untested means not done; see `TESTS.md` |
| Inject `clock.Clock` | No `time.Now()` in domain code, so expiry is testable without sleeping |
| No `time.Sleep` in tests | Determinism; advance the fake clock instead |
