//go:build integration

package testutil_test

import (
	"testing"

	"github.com/pg005e/gate/internal/testutil"
)

func TestPostgres_StartsAndPings(t *testing.T) {
	pool := testutil.Postgres(t)
	if err := pool.Ping(t.Context()); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
