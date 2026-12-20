package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

const channel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

const (
	rocketA = "00000000-0000-0000-0000-000000000001"
	rocketB = "00000000-0000-0000-0000-000000000002"
	rocketC = "00000000-0000-0000-0000-000000000003"
	rocketD = "00000000-0000-0000-0000-000000000004"
	pending = "00000000-0000-0000-0000-000000000005"
)

func TestFindRocket(t *testing.T) {
	st := newStore(t)
	exec(t, `INSERT INTO rockets
		(channel, status, type, mission, speed, launched_at, updated_at, last_applied_message_number)
		VALUES ($1, 'LAUNCHED', 'Falcon-9', 'ARTEMIS', 500,
		        '2022-02-02T19:39:05.86337+01:00', '2022-02-02T19:40:00Z', 3)`, channel)

	got, err := st.FindRocket(t.Context(), channel)
	if err != nil {
		t.Fatalf("FindRocket: %v", err)
	}

	want := domain.Rocket{
		Channel:                  channel,
		Status:                   domain.StatusLaunched,
		Type:                     "Falcon-9",
		Mission:                  "ARTEMIS",
		Speed:                    500,
		LaunchedAt:               time.Date(2022, 2, 2, 18, 39, 5, 863370000, time.UTC),
		UpdatedAt:                time.Date(2022, 2, 2, 19, 40, 0, 0, time.UTC),
		LastAppliedMessageNumber: 3,
	}
	if got != want {
		t.Errorf("FindRocket:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestFindRocketNotFound(t *testing.T) {
	tests := []struct {
		name  string
		setup string
	}{
		{"unknown channel", ""},
		{"pending rocket", `INSERT INTO rockets (channel, status) VALUES ($1, 'PENDING')`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := newStore(t)
			if tt.setup != "" {
				exec(t, tt.setup, channel)
			}

			_, err := st.FindRocket(t.Context(), channel)
			if !errors.Is(err, domain.ErrRocketNotFound) {
				t.Errorf("FindRocket error = %v, want %v", err, domain.ErrRocketNotFound)
			}
		})
	}
}

func TestListRockets(t *testing.T) {
	st := newStore(t)
	exec(t, `INSERT INTO rockets (channel, status, type, mission, speed, explosion_reason, launched_at) VALUES                                                
                  ($1, 'LAUNCHED', 'Falcon-9', 'ARTEMIS', 500,  NULL,             '2022-02-02T10:00:00Z'),                                                          
                  ($2, 'EXPLODED', 'Atlas',    'APOLLO',  1000, 'PRESSURE_VESSEL', '2022-02-02T11:00:00Z'),                                                         
                  ($3, 'LAUNCHED', 'Delta',    'GEMINI',  300,  NULL,             '2022-02-02T09:00:00Z'),                                                          
                  ($4, 'LAUNCHED', 'Soyuz',    'ZOND',    500,  NULL,             '2022-02-02T12:00:00Z'),                                                          
                  ($5, 'PENDING',  NULL,       NULL,      NULL, NULL,             NULL)`,
		rocketA, rocketB, rocketC, rocketD, pending)

	tests := []struct {
		name  string
		query domain.RocketQuery
		want  []string
	}{
		{"launchedAt desc", domain.RocketQuery{Sort: domain.SortByLaunchedAt, Order: domain.OrderDesc},
			[]string{rocketD, rocketB, rocketA, rocketC}},
		{"launchedAt asc", domain.RocketQuery{Sort: domain.SortByLaunchedAt, Order: domain.OrderAsc},
			[]string{rocketC, rocketA, rocketB, rocketD}},
		{"speed asc, ties by channel", domain.RocketQuery{Sort: domain.SortBySpeed, Order: domain.OrderAsc},
			[]string{rocketC, rocketA, rocketD, rocketB}},
		{"speed desc, ties still by channel asc", domain.RocketQuery{Sort: domain.SortBySpeed, Order: domain.OrderDesc},
			[]string{rocketB, rocketA, rocketD, rocketC}},
		{"type asc", domain.RocketQuery{Sort: domain.SortByType, Order: domain.OrderAsc},
			[]string{rocketB, rocketC, rocketA, rocketD}},
		{"mission desc", domain.RocketQuery{Sort: domain.SortByMission, Order: domain.OrderDesc},
			[]string{rocketD, rocketC, rocketA, rocketB}},
		{"status asc", domain.RocketQuery{Sort: domain.SortByStatus, Order: domain.OrderAsc},
			[]string{rocketB, rocketA, rocketC, rocketD}},
		{"status filter", domain.RocketQuery{Status: domain.StatusExploded, Sort: domain.SortByLaunchedAt, Order: domain.OrderDesc},
			[]string{rocketB}},
		{"min speed", domain.RocketQuery{MinSpeed: new(int64(500)), Sort: domain.SortByLaunchedAt, Order: domain.OrderDesc},
			[]string{rocketD, rocketB, rocketA}},
		{"max speed", domain.RocketQuery{MaxSpeed: new(int64(500)), Sort: domain.SortByLaunchedAt, Order: domain.OrderDesc},
			[]string{rocketD, rocketA, rocketC}},
		{"all filters", domain.RocketQuery{Status: domain.StatusLaunched, MinSpeed: new(int64(400)), MaxSpeed: new(int64(500)),
			Sort: domain.SortBySpeed, Order: domain.OrderAsc},
			[]string{rocketA, rocketD}},
		{"max speed 0 is a filter, not absent", domain.RocketQuery{MaxSpeed: new(int64(0)), Sort: domain.SortBySpeed, Order: domain.OrderAsc},
			nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rockets, err := st.ListRockets(t.Context(), tt.query)
			if err != nil {
				t.Fatalf("ListRockets: %v", err)
			}
			var got []string
			for _, r := range rockets {
				got = append(got, r.Channel)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("ListRockets channels:\ngot  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestListRocketsRejectsUnknownSort(t *testing.T) {
	st := newStore(t)
	tests := []struct {
		name  string
		query domain.RocketQuery
	}{
		{"unknown field", domain.RocketQuery{Sort: "speed; DROP TABLE rockets", Order: domain.OrderAsc}},
		{"empty field", domain.RocketQuery{Order: domain.OrderAsc}},
		{"unknown order", domain.RocketQuery{Sort: domain.SortBySpeed, Order: "sideways"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := st.ListRockets(t.Context(), tt.query); err == nil {
				t.Error("ListRockets error = nil, want error")
			}
		})
	}
}

func TestLockOrCreate(t *testing.T) {
	t.Run("creates a pending rocket", func(t *testing.T) {
		newStore(t)
		got, err := store.New(begin(t)).LockOrCreate(t.Context(), channel)
		if err != nil {
			t.Fatalf("LockOrCreate: %v", err)
		}
		if want := domain.NewPendingRocket(channel); got != want {
			t.Errorf("LockOrCreate:\ngot  %+v\nwant %+v", got, want)
		}
	})

	t.Run("returns the existing rocket", func(t *testing.T) {
		st := newStore(t)
		exec(t, `INSERT INTO rockets                                                                                 
                          (channel, status, type, mission, speed, launched_at, updated_at, last_applied_message_number)        
                          VALUES ($1, 'LAUNCHED', 'Falcon-9', 'ARTEMIS', 500,                                                  
                                  '2022-02-02T18:39:05.86337Z', '2022-02-02T19:40:00Z', 3)`, channel)
		want, err := st.FindRocket(t.Context(), channel)
		if err != nil {
			t.Fatalf("FindRocket: %v", err)
		}

		got, err := store.New(begin(t)).LockOrCreate(t.Context(), channel)
		if err != nil {
			t.Fatalf("LockOrCreate: %v", err)
		}
		if got != want {
			t.Errorf("LockOrCreate:\ngot  %+v\nwant %+v", got, want)
		}
	})
}

func TestUpdate(t *testing.T) {
	t.Run("writes the full state", func(t *testing.T) {
		st := newStore(t)
		tx := begin(t)
		txStore := store.New(tx)
		if _, err := txStore.LockOrCreate(t.Context(), channel); err != nil {
			t.Fatalf("LockOrCreate: %v", err)
		}

		want := domain.Rocket{
			Channel:                  channel,
			Status:                   domain.StatusExploded,
			Type:                     "Falcon-9",
			Mission:                  "ARTEMIS",
			Speed:                    0,
			ExplosionReason:          "PRESSURE_VESSEL_FAILURE",
			LaunchedAt:               time.Date(2022, 2, 2, 18, 39, 5, 863370000, time.UTC),
			UpdatedAt:                time.Date(2022, 2, 2, 19, 40, 0, 0, time.UTC),
			LastAppliedMessageNumber: 7,
		}
		if err := txStore.Update(t.Context(), want); err != nil {
			t.Fatalf("Update: %v", err)
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatalf("commit: %v", err)
		}

		got, err := st.FindRocket(t.Context(), channel)
		if err != nil {
			t.Fatalf("FindRocket: %v", err)
		}
		if got != want {
			t.Errorf("after Update:\ngot  %+v\nwant %+v", got, want)
		}
	})

	t.Run("writes zero values of a pending rocket as NULL", func(t *testing.T) {
		newStore(t)
		tx := begin(t)
		txStore := store.New(tx)
		rocket, err := txStore.LockOrCreate(t.Context(), channel)
		if err != nil {
			t.Fatalf("LockOrCreate: %v", err)
		}
		rocket.UpdatedAt = time.Date(2022, 2, 2, 19, 40, 0, 0, time.UTC)
		rocket.LastAppliedMessageNumber = 2
		if err := txStore.Update(t.Context(), rocket); err != nil {
			t.Fatalf("Update: %v", err)
		}

		var allNull bool
		err = tx.QueryRow(t.Context(), `SELECT type IS NULL AND mission IS NULL AND speed IS NULL          
                          AND explosion_reason IS NULL AND launched_at IS NULL                                       
                          FROM rockets WHERE channel = $1`, channel).Scan(&allNull)
		if err != nil {
			t.Fatalf("select: %v", err)
		}
		if !allNull {
			t.Error("zero values of a pending rocket were not written as NULL")
		}
	})

	t.Run("fails for an unknown rocket", func(t *testing.T) {
		newStore(t)
		err := store.New(begin(t)).Update(t.Context(), domain.NewPendingRocket(channel))
		if err == nil {
			t.Fatal("Update error = nil, want an error")
		}
	})
}
