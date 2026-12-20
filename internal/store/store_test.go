package store_test

import (
	"context"
	"flag"
	"fmt"
	"log"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/MaratMingazov/rockets-go/internal/store"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		m.Run()
		return
	}

	stop, err := startPostgres(context.Background())
	if err != nil {
		log.Fatalf("start postgres: %v", err)
	}
	defer stop()

	m.Run()
}

func startPostgres(ctx context.Context) (func(), error) {
	ctr, err := postgres.Run(ctx, "postgres:17-alpine", postgres.BasicWaitStrategies())
	if err != nil {
		return nil, fmt.Errorf("run container: %w", err)
	}
	terminate := func() {
		if err := ctr.Terminate(context.Background()); err != nil {
			log.Printf("terminate container: %v", err)
		}
	}

	connStr, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		terminate()
		return nil, fmt.Errorf("connection string: %w", err)
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		terminate()
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := store.Migrate(ctx, pool); err != nil {
		pool.Close()
		terminate()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	testPool = pool
	return func() {
		pool.Close()
		terminate()
	}, nil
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
