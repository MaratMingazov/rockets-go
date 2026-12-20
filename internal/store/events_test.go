package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/codec"
	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

func message(ch string, n int64, event domain.Event) domain.ReceivedMessage {
	return domain.ReceivedMessage{
		Channel:       ch,
		MessageNumber: n,
		MessageTime:   time.Date(2022, 2, 2, 19, 0, int(n), 0, time.UTC),
		Event:         event,
	}
}

func txStoreWithRockets(t *testing.T, channels ...string) *store.Store {
	t.Helper()
	newStore(t)
	txStore := store.New(begin(t))
	for _, ch := range channels {
		if _, err := txStore.LockOrCreate(t.Context(), ch); err != nil {
			t.Fatalf("LockOrCreate(%s): %v", ch, err)
		}
	}
	return txStore
}

func insertEvent(t *testing.T, st *store.Store, msg domain.ReceivedMessage) bool {
	t.Helper()
	inserted, err := st.InsertEventIfAbsent(t.Context(), msg)
	if err != nil {
		t.Fatalf("InsertEventIfAbsent(#%d): %v", msg.MessageNumber, err)
	}
	return inserted
}

func eventsAfter(t *testing.T, st *store.Store, ch string, after int64) []domain.ReceivedMessage {
	t.Helper()
	got, err := st.EventsAfter(t.Context(), ch, after)
	if err != nil {
		t.Fatalf("EventsAfter(%d): %v", after, err)
	}
	return got
}

func TestInsertEventIfAbsent(t *testing.T) {
	st := txStoreWithRockets(t, channel)
	first := message(channel, 1, domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"})
	duplicate := message(channel, 1, domain.SpeedIncreased{By: 100})

	if !insertEvent(t, st, first) {
		t.Fatal("first insert: inserted = false, want true")
	}
	if insertEvent(t, st, duplicate) {
		t.Error("duplicate insert: inserted = true, want false")
	}

	got := eventsAfter(t, st, channel, 0)
	if want := []domain.ReceivedMessage{first}; !slices.Equal(got, want) {
		t.Errorf("stored:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestEventsAfter(t *testing.T) {
	st := txStoreWithRockets(t, channel, rocketA)
	m2 := message(channel, 2, domain.SpeedIncreased{By: 3000})
	m3 := message(channel, 3, domain.MissionChanged{NewMission: "SHUTTLE_MIR"})
	m5 := message(channel, 5, domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"})
	for _, m := range []domain.ReceivedMessage{m5, m2, m3, message(rocketA, 4, domain.SpeedDecreased{By: 1})} {
		insertEvent(t, st, m)
	}

	tests := []struct {
		after int64
		want  []domain.ReceivedMessage
	}{
		{after: 0, want: []domain.ReceivedMessage{m2, m3, m5}},
		{after: 2, want: []domain.ReceivedMessage{m3, m5}},
		{after: 5, want: nil},
	}
	for _, tt := range tests {
		got := eventsAfter(t, st, channel, tt.after)
		if !slices.Equal(got, tt.want) {
			t.Errorf("EventsAfter(%d):\ngot  %+v\nwant %+v", tt.after, got, tt.want)
		}
	}
}

func TestEventsAfterRejectsCorruptedPayload(t *testing.T) {
	tests := []struct {
		name        string
		messageType string
		payload     string
	}{
		{"invalid value", codec.RocketSpeedIncreased, `{"by": -1}`},
		{"unknown message type", "RocketRenamed", `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := newStore(t)
			exec(t, `INSERT INTO rockets (channel, status) VALUES ($1, 'PENDING')`, channel)
			exec(t, `INSERT INTO rocket_events (channel, message_number, message_type, message_time, payload)
				VALUES ($1, 1, $2, '2022-02-02T19:00:00Z', $3)`,
				channel, tt.messageType, tt.payload)

			_, err := st.EventsAfter(t.Context(), channel, 0)
			if !errors.Is(err, codec.ErrInvalidMessage) {
				t.Errorf("EventsAfter error = %v, want %v", err, codec.ErrInvalidMessage)
			}
		})
	}
}
