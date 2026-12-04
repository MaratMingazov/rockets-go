package domain_test

import (
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

const channel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

func TestNewPendingRocket(t *testing.T) {
	got := domain.NewPendingRocket("193270a9-c9cf-404a-8f83-838e71d9ae67")

	want := domain.Rocket{
		Channel: channel,
		Status:  domain.StatusPending,
	}
	if got != want {
		t.Errorf("NewPendingRocket() = %+v, want %+v", got, want)
	}
}

func TestApplyMessageLaunchesPendingRocket(t *testing.T) {
	launchTime := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	rocket := domain.NewPendingRocket(channel)

	got, err := rocket.ApplyMessage(domain.ReceivedMessage{
		Channel:       channel,
		MessageNumber: 1,
		MessageTime:   launchTime,
		Event:         domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
	})
	if err != nil {
		t.Fatalf("ApplyMessage() error = %v", err)
	}

	want := domain.Rocket{
		Channel:                  channel,
		Status:                   domain.StatusLaunched,
		Type:                     "Falcon-9",
		Mission:                  "ARTEMIS",
		Speed:                    500,
		LaunchedAt:               launchTime,
		UpdatedAt:                launchTime,
		LastAppliedMessageNumber: 1,
	}
	if got != want {
		t.Errorf("ApplyMessage() =\n %+v\nwant\n %+v", got, want)
	}
	if rocket.Status != domain.StatusPending {
		t.Errorf("original rocket changed: status = %s, want %s", rocket.Status, domain.StatusPending)
	}
}

func TestApplyMessageRejectsOutOfOrderMessage(t *testing.T) {
	rocket := domain.NewPendingRocket(channel)

	_, err := rocket.ApplyMessage(domain.ReceivedMessage{
		Channel:       channel,
		MessageNumber: 2,
		Event:         domain.SpeedIncreased{By: 100},
	})
	if err == nil {
		t.Fatal("ApplyMessage() error = nil, want an error for message #2 before #1")
	}
}
