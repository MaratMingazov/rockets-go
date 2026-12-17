package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

const channel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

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
