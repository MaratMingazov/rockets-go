package domain_test

import (
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

const channel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

var t0 = time.Date(2022, 2, 2, 18, 39, 5, 0, time.UTC)

// at returns the time of message number n: t0 plus n seconds.
func at(n int64) time.Time {
	return t0.Add(time.Duration(n) * time.Second)
}

// msg returns message number n for the test channel.
func msg(n int64, event domain.Event) domain.ReceivedMessage {
	return domain.ReceivedMessage{
		Channel:       channel,
		MessageNumber: n,
		MessageTime:   at(n),
		Event:         event,
	}
}

// apply applies msg and fails the test if it returns an error.
func apply(t *testing.T, rocket domain.Rocket, m domain.ReceivedMessage) domain.Rocket {
	t.Helper()
	got, err := rocket.ApplyMessage(m)
	if err != nil {
		t.Fatalf("ApplyMessage(#%d) error = %v", m.MessageNumber, err)
	}
	return got
}

// launched returns a rocket after message #1: Launched.
func launched(t *testing.T) domain.Rocket {
	t.Helper()
	return apply(t, domain.NewPendingRocket(channel), msg(1, domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"}))
}

// exploded returns a rocket after message #2: Exploded.
func exploded(t *testing.T) domain.Rocket {
	t.Helper()
	return apply(t, launched(t), msg(2, domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"}))
}

// unchanged is the expected change for an ignored event: nothing besides the cursor.
func unchanged(r domain.Rocket) domain.Rocket {
	return r
}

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

func TestApplyMessage(t *testing.T) {
	tests := []struct {
		name   string
		before domain.Rocket
		event  domain.Event
		// want gets the rocket with the cursor and UpdatedAt already advanced
		// and returns the expected state.
		want func(r domain.Rocket) domain.Rocket
	}{
		{
			name:   "pending + Launched launches the rocket",
			before: domain.NewPendingRocket(channel),
			event:  domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
			want: func(r domain.Rocket) domain.Rocket {
				r.Status = domain.StatusLaunched
				r.Type = "Falcon-9"
				r.Mission = "ARTEMIS"
				r.Speed = 500
				r.LaunchedAt = at(1)
				return r
			},
		},
		{name: "pending ignores SpeedIncreased", before: domain.NewPendingRocket(channel), event: domain.SpeedIncreased{By: 100}, want: unchanged},
		{name: "pending ignores SpeedDecreased", before: domain.NewPendingRocket(channel), event: domain.SpeedDecreased{By: 100}, want: unchanged},
		{name: "pending ignores MissionChanged", before: domain.NewPendingRocket(channel), event: domain.MissionChanged{NewMission: "APOLLO"}, want: unchanged},
		{name: "pending ignores Exploded", before: domain.NewPendingRocket(channel), event: domain.Exploded{Reason: "BOOM"}, want: unchanged},
		{
			name:   "launched + SpeedIncreased adds to speed",
			before: launched(t),
			event:  domain.SpeedIncreased{By: 3000},
			want: func(r domain.Rocket) domain.Rocket {
				r.Speed = 3500
				return r
			},
		},
		{
			name:   "launched + SpeedDecreased subtracts from speed",
			before: launched(t),
			event:  domain.SpeedDecreased{By: 200},
			want: func(r domain.Rocket) domain.Rocket {
				r.Speed = 300
				return r
			},
		},
		{
			name:   "speed is not clamped at zero",
			before: launched(t),
			event:  domain.SpeedDecreased{By: 600},
			want: func(r domain.Rocket) domain.Rocket {
				r.Speed = -100
				return r
			},
		},
		{
			name:   "launched + MissionChanged changes mission",
			before: launched(t),
			event:  domain.MissionChanged{NewMission: "SHUTTLE_MIR"},
			want: func(r domain.Rocket) domain.Rocket {
				r.Mission = "SHUTTLE_MIR"
				return r
			},
		},
		{
			name:   "launched + Exploded explodes the rocket and keeps the rest",
			before: launched(t),
			event:  domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"},
			want: func(r domain.Rocket) domain.Rocket {
				r.Status = domain.StatusExploded
				r.ExplosionReason = "PRESSURE_VESSEL_FAILURE"
				return r
			},
		},
		{name: "second Launched is ignored", before: launched(t), event: domain.Launched{Type: "Atlas", LaunchSpeed: 9999, Mission: "GEMINI"}, want: unchanged},
		{name: "exploded ignores Launched", before: exploded(t), event: domain.Launched{Type: "Atlas", LaunchSpeed: 9999, Mission: "GEMINI"}, want: unchanged},
		{name: "exploded ignores SpeedIncreased", before: exploded(t), event: domain.SpeedIncreased{By: 100}, want: unchanged},
		{name: "exploded ignores SpeedDecreased", before: exploded(t), event: domain.SpeedDecreased{By: 100}, want: unchanged},
		{name: "exploded ignores MissionChanged", before: exploded(t), event: domain.MissionChanged{NewMission: "APOLLO"}, want: unchanged},
		{name: "exploded ignores Exploded", before: exploded(t), event: domain.Exploded{Reason: "AGAIN"}, want: unchanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := tt.before.LastAppliedMessageNumber + 1
			before := tt.before

			got, err := tt.before.ApplyMessage(msg(n, tt.event))
			if err != nil {
				t.Fatalf("ApplyMessage() error = %v", err)
			}

			advanced := before
			advanced.LastAppliedMessageNumber = n
			advanced.UpdatedAt = at(n)
			if want := tt.want(advanced); got != want {
				t.Errorf("ApplyMessage() =\n %+v\nwant\n %+v", got, want)
			}
			if tt.before != before {
				t.Errorf("ApplyMessage() modified the original rocket:\n %+v\nwas\n %+v", tt.before, before)
			}
		})
	}
}

func TestApplyMessageRejects(t *testing.T) {
	tests := []struct {
		name   string
		rocket domain.Rocket
		msg    domain.ReceivedMessage
	}{
		{name: "message after a gap", rocket: launched(t), msg: msg(3, domain.SpeedIncreased{By: 1})},
		{name: "already applied message", rocket: launched(t), msg: msg(1, domain.SpeedIncreased{By: 1})},
		{
			name:   "message for another channel",
			rocket: domain.NewPendingRocket(channel),
			msg: domain.ReceivedMessage{
				Channel:       "00000000-0000-0000-0000-000000000001",
				MessageNumber: 1,
				Event:         domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
			},
		},
		{name: "rocket without status", rocket: domain.Rocket{Channel: channel}, msg: msg(1, domain.SpeedIncreased{By: 1})},
		{name: "launched rocket, nil event", rocket: launched(t), msg: msg(2, nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.rocket.ApplyMessage(tt.msg); err == nil {
				t.Errorf("ApplyMessage(#%d) error = nil, want an error", tt.msg.MessageNumber)
			}
		})
	}
}

func TestApplyMessageFullFlight(t *testing.T) {
	messages := []domain.ReceivedMessage{
		msg(1, domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"}),
		msg(2, domain.SpeedIncreased{By: 3000}),
		msg(3, domain.SpeedDecreased{By: 1000}),
		msg(4, domain.MissionChanged{NewMission: "SHUTTLE_MIR"}),
		msg(5, domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"}),
		msg(6, domain.SpeedIncreased{By: 5000}),
	}

	rocket := domain.NewPendingRocket(channel)
	for _, m := range messages {
		rocket = apply(t, rocket, m)
	}

	want := domain.Rocket{
		Channel:                  channel,
		Status:                   domain.StatusExploded,
		Type:                     "Falcon-9",
		Mission:                  "SHUTTLE_MIR",
		Speed:                    2500,
		ExplosionReason:          "PRESSURE_VESSEL_FAILURE",
		LaunchedAt:               at(1),
		UpdatedAt:                at(6),
		LastAppliedMessageNumber: 6,
	}
	if rocket != want {
		t.Errorf("after a full flight =\n %+v\nwant\n %+v", rocket, want)
	}
}
