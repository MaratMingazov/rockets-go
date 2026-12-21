package pgmetrics_test

import (
	"context"
	"flag"
	"log"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/MaratMingazov/rockets-go/internal/pgmetrics"
	"github.com/MaratMingazov/rockets-go/internal/pgtest"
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

func newCollector(t *testing.T) *pgmetrics.Collector {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test: needs Docker")
	}
	return pgmetrics.NewCollector(testPool)
}

func TestCollectorFollowsConventions(t *testing.T) {
	c := newCollector(t)

	if n := testutil.CollectAndCount(c); n != 9 {
		t.Errorf("metrics = %d, want 9", n)
	}
	problems, err := testutil.CollectAndLint(c)
	if err != nil {
		t.Fatalf("lint: %v", err)
	}
	for _, p := range problems {
		t.Errorf("%s: %s", p.Metric, p.Text)
	}
}

func TestCollectorReportsAcquiredConnections(t *testing.T) {
	c := newCollector(t)
	for range 2 {
		conn, err := testPool.Acquire(t.Context())
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		defer conn.Release()
	}

	want := `
# HELP pgxpool_connections_acquired Connections currently in use.
# TYPE pgxpool_connections_acquired gauge
pgxpool_connections_acquired 2
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want), "pgxpool_connections_acquired"); err != nil {
		t.Error(err)
	}
}
