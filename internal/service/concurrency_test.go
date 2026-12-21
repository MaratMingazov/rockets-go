package service_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/service"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

const workers = 8

func flight(ch string, n, explodeAt int, r *rand.Rand) []domain.ReceivedMessage {
	start := time.Date(2022, 2, 2, 19, 0, 0, 0, time.UTC)
	msgs := make([]domain.ReceivedMessage, 0, n)
	for i := 1; i <= n; i++ {
		var event domain.Event
		switch {
		case i == 1:
			event = domain.Launched{Type: "Falcon-9", LaunchSpeed: r.Int64N(1000), Mission: "ARTEMIS"}
		case i == explodeAt:
			event = domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"}
		default:
			switch r.IntN(3) {
			case 0:
				event = domain.SpeedIncreased{By: r.Int64N(1000)}
			case 1:
				event = domain.SpeedDecreased{By: r.Int64N(1000)}
			default:
				event = domain.MissionChanged{NewMission: fmt.Sprintf("MISSION-%d", i)}
			}
		}
		msgs = append(msgs, domain.ReceivedMessage{
			Channel:       ch,
			MessageNumber: int64(i),
			MessageTime:   start.Add(time.Duration(i) * time.Second),
			Event:         event,
		})
	}
	return msgs
}

func withDuplicatesShuffled(msgs []domain.ReceivedMessage, r *rand.Rand) []domain.ReceivedMessage {
	out := slices.Clone(msgs)
	for range len(msgs) / 4 {
		out = append(out, msgs[r.IntN(len(msgs))])
	}
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func sendConcurrently(t *testing.T, svc *service.Service, msgs []domain.ReceivedMessage) {
	t.Helper()
	queue := make(chan domain.ReceivedMessage)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for m := range queue {
				if err := svc.Receive(t.Context(), m); err != nil {
					t.Errorf("Receive(%s #%d): %v", m.Channel, m.MessageNumber, err)
				}
			}
		})
	}

	for _, m := range msgs {
		queue <- m
	}
	close(queue)
	wg.Wait()
}

func assertDeliveredInOrder(t *testing.T, ch string, msgs []domain.ReceivedMessage) {
	t.Helper()
	if got, want := storedRocket(t, ch), appliedInOrder(t, ch, msgs); got != want {
		t.Errorf("rocket %s:\ngot  %+v\nwant %+v", ch, got, want)
	}

	journal, err := store.New(testPool).EventsAfter(t.Context(), ch, 0)
	if err != nil {
		t.Fatalf("EventsAfter(%s): %v", ch, err)
	}
	if !slices.Equal(journal, msgs) {
		t.Errorf("journal of %s: %d messages, want all %d in order", ch, len(journal), len(msgs))
	}
}

func TestReceiveConcurrently(t *testing.T) {
	svc := newService(t)
	r := rand.New(rand.NewPCG(7, 7))
	msgs := flight(channel, 200, 180, r)

	sendConcurrently(t, svc, withDuplicatesShuffled(msgs, r))

	assertDeliveredInOrder(t, channel, msgs)
}

func TestReceiveConcurrentlySeveralRockets(t *testing.T) {
	svc := newService(t)
	r := rand.New(rand.NewPCG(11, 11))
	flights := make(map[string][]domain.ReceivedMessage)
	var all []domain.ReceivedMessage
	for i := range 2 {
		ch := fmt.Sprintf("00000000-0000-0000-0000-%012d", i+1)
		explodeAt := 0
		if i == 1 {
			explodeAt = 90
		}
		flights[ch] = flight(ch, 100, explodeAt, r)
		all = append(all, flights[ch]...)
	}

	sendConcurrently(t, svc, withDuplicatesShuffled(all, r))

	for ch, msgs := range flights {
		assertDeliveredInOrder(t, ch, msgs)
	}
}
