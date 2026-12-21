package service_test

import (
	"context"
	"flag"
	"log"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/pgtest"
	"github.com/MaratMingazov/rockets-go/internal/service"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

const channel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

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

func newService(t *testing.T) *service.Service {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test, needs Docker")
	}
	if _, err := testPool.Exec(t.Context(), "TRUNCATE rocket_events, rockets"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return service.New(testPool)
}

var messages = []domain.ReceivedMessage{
	message(1, domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"}),
	message(2, domain.SpeedIncreased{By: 3000}),
	message(3, domain.SpeedDecreased{By: 1000}),
	message(4, domain.MissionChanged{NewMission: "SHUTTLE_MIR"}),
	message(5, domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"}),
	message(6, domain.SpeedIncreased{By: 5000}),
}

func message(n int64, event domain.Event) domain.ReceivedMessage {
	return domain.ReceivedMessage{
		Channel:       channel,
		MessageNumber: n,
		MessageTime:   time.Date(2022, 2, 2, 19, 0, int(n), 0, time.UTC),
		Event:         event,
	}
}

func appliedInOrder(t *testing.T, ch string, msgs []domain.ReceivedMessage) domain.Rocket {
	t.Helper()
	rocket := domain.NewPendingRocket(ch)
	for _, m := range msgs {
		var err error
		rocket, err = rocket.ApplyMessage(m)
		if err != nil {
			t.Fatalf("ApplyMessage(%s #%d): %v", ch, m.MessageNumber, err)
		}
	}
	return rocket
}

func storedRocket(t *testing.T, ch string) domain.Rocket {
	t.Helper()
	tx, err := testPool.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback(t.Context())

	rocket, err := store.New(tx).LockOrCreate(t.Context(), ch)
	if err != nil {
		t.Fatalf("LockOrCreate: %v", err)
	}
	return rocket
}

func TestReceive(t *testing.T) {
	tests := []struct {
		name        string
		deliver     []int64
		wantApplied int64
	}{
		{"in order", []int64{1, 2, 3, 4, 5, 6}, 6},
		{"reverse order", []int64{6, 5, 4, 3, 2, 1}, 6},
		{"shuffled", []int64{3, 1, 2, 6, 4, 5}, 6},
		{"gap", []int64{1, 2, 4, 5}, 2},
		{"gap filled later", []int64{1, 2, 4, 5, 3}, 5},
		{"nothing applicable yet", []int64{2, 3}, 0},
		{"duplicate of applied", []int64{1, 2, 1, 2}, 2},
		{"duplicate of buffered", []int64{1, 3, 3, 2}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newService(t)
			for _, n := range tt.deliver {
				if err := svc.Receive(t.Context(), messages[n-1]); err != nil {
					t.Fatalf("Receive(#%d): %v", n, err)
				}
			}

			got := storedRocket(t, channel)
			if want := appliedInOrder(t, channel, messages[:tt.wantApplied]); got != want {
				t.Errorf("after delivering %v:\ngot  %+v\nwant %+v", tt.deliver, got, want)
			}
		})
	}
}

func TestReceiveRollsBackOnError(t *testing.T) {
	svc := newService(t)
	if err := svc.Receive(t.Context(), message(1, nil)); err == nil {
		t.Fatal("Receive error = nil, want an error")
	}

	var rockets int
	if err := testPool.QueryRow(t.Context(), "SELECT count(*) FROM rockets").Scan(&rockets); err != nil {
		t.Fatalf("count: %v", err)
	}
	if rockets != 0 {
		t.Errorf("rockets after failed Receive = %d, want 0", rockets)
	}
}
