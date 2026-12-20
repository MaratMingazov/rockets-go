package store_test

import (
	"context"
	"flag"
	"log"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MaratMingazov/rockets-go/internal/pgtest"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		m.Run()
		return
	}

	pool, stop, err := pgtest.Start(context.Background())
	if err != nil {
		log.Fatalf("start postgres: %v", err)
	}
	defer stop()

	testPool = pool
	m.Run()
}

func newStore(t *testing.T) *store.Store {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test, needs Docker")
	}
	exec(t, "TRUNCATE rocket_events, rockets")
	return store.New(testPool)
}

func exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := testPool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func begin(t *testing.T) pgx.Tx {
	t.Helper()
	tx, err := testPool.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(context.Background())
	})
	return tx
}
