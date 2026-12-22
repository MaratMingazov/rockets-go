package memory_test

import (
	"errors"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/memory"
)

var (
	_ api.MessageReceiver = (*memory.Store)(nil)
	_ api.RocketReader    = (*memory.Store)(nil)
)

const channel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

var messages = []domain.ReceivedMessage{
	message(1, domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"}),
	message(2, domain.SpeedIncreased{By: 3000}),
	message(3, domain.SpeedDecreased{By: 1000}),
	message(4, domain.MissionChanged{NewMission: "SHUTTLE_MIR"}),
}

func message(n int64, event domain.Event) domain.ReceivedMessage {
	return domain.ReceivedMessage{
		Channel:       channel,
		MessageNumber: n,
		MessageTime:   time.Date(2022, 2, 2, 19, 0, int(n), 0, time.UTC),
		Event:         event,
	}
}

func appliedInOrder(t *testing.T, msgs []domain.ReceivedMessage) domain.Rocket {
	t.Helper()
	rocket := domain.NewPendingRocket(channel)
	for _, m := range msgs {
		var err error
		rocket, err = rocket.ApplyMessage(m)
		if err != nil {
			t.Fatalf("ApplyMessage(#%d): %v", m.MessageNumber, err)
		}
	}
	return rocket
}

func TestReceive(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		applied int
	}{
		{name: "in order", numbers: []int{1, 2, 3, 4}, applied: 4},
		{name: "reversed", numbers: []int{4, 3, 2, 1}, applied: 4},
		{name: "gap holds later messages", numbers: []int{1, 3, 4}, applied: 1},
		{name: "gap is filled", numbers: []int{1, 3, 4, 2}, applied: 4},
		{name: "duplicate of an applied message", numbers: []int{1, 2, 2, 1}, applied: 2},
		{name: "duplicate of a held message", numbers: []int{1, 3, 3, 2}, applied: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := memory.New()
			for _, n := range tt.numbers {
				if err := st.Receive(t.Context(), messages[n-1]); err != nil {
					t.Fatalf("Receive(#%d) error = %v", n, err)
				}
			}

			got, err := st.FindRocket(t.Context(), channel)
			if err != nil {
				t.Fatalf("FindRocket() error = %v", err)
			}
			if want := appliedInOrder(t, messages[:tt.applied]); got != want {
				t.Errorf("FindRocket() =\n %+v\nwant\n %+v", got, want)
			}
		})
	}
}

func TestRocketIsHiddenUntilLaunched(t *testing.T) {
	st := memory.New()
	if err := st.Receive(t.Context(), messages[1]); err != nil {
		t.Fatalf("Receive(#2) error = %v", err)
	}

	if _, err := st.FindRocket(t.Context(), channel); !errors.Is(err, domain.ErrRocketNotFound) {
		t.Errorf("FindRocket() error = %v, want %v", err, domain.ErrRocketNotFound)
	}
	assertListed(t, st, 0)

	if err := st.Receive(t.Context(), messages[0]); err != nil {
		t.Fatalf("Receive(#1) error = %v", err)
	}
	assertListed(t, st, 1)
}

func assertListed(t *testing.T, st *memory.Store, want int) {
	t.Helper()
	rockets, err := st.ListRockets(t.Context(), domain.RocketQuery{})
	if err != nil {
		t.Fatalf("ListRockets() error = %v", err)
	}
	if len(rockets) != want {
		t.Errorf("ListRockets() returned %d rockets, want %d", len(rockets), want)
	}
}
