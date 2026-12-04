// Package domain contains the rocket state and the rules for changing it.
// It knows nothing about HTTP or the database.
package domain

import (
	"fmt"
	"time"
)

// Status is the lifecycle state of a rocket.
type Status string

const (
	StatusPending  Status = "PENDING"
	StatusLaunched Status = "LAUNCHED"
	StatusExploded Status = "EXPLODED"
)

// Rocket is the current state of one rocket.
//
// LastAppliedMessageNumber and UpdatedAt advance with every applied message.
// Type, Mission, Speed, LaunchedAt and ExplosionReason hold zero values
// until the rocket is launched (or explodes, for ExplosionReason).
type Rocket struct {
	Channel                  string
	Status                   Status
	Type                     string
	Mission                  string
	Speed                    int64
	ExplosionReason          string
	LaunchedAt               time.Time
	UpdatedAt                time.Time
	LastAppliedMessageNumber int64
}

// NewPendingRocket returns a rocket that has not received any message yet.
func NewPendingRocket(channel string) Rocket {
	return Rocket{
		Channel: channel,
		Status:  StatusPending,
	}
}

// ApplyMessage returns the state after applying msg, which must be the next
// message in order (LastAppliedMessageNumber + 1). The cursor and UpdatedAt
// always advance, even if the event changes nothing else.
// The receiver is not modified.
func (r Rocket) ApplyMessage(msg ReceivedMessage) (Rocket, error) {
	if msg.Channel != r.Channel {
		return Rocket{}, fmt.Errorf("message for channel %s applied to rocket %s", msg.Channel, r.Channel)
	}
	if want := r.LastAppliedMessageNumber + 1; msg.MessageNumber != want {
		return Rocket{}, fmt.Errorf("rocket %s expects message #%d, got #%d", r.Channel, want, msg.MessageNumber)
	}

	r.LastAppliedMessageNumber = msg.MessageNumber
	r.UpdatedAt = msg.MessageTime

	switch r.Status {
	case StatusPending:
		if e, ok := msg.Event.(Launched); ok {
			r.Status = StatusLaunched
			r.Type = e.Type
			r.Mission = e.Mission
			r.Speed = e.LaunchSpeed
			r.LaunchedAt = msg.MessageTime
		}
	case StatusLaunched:
		switch e := msg.Event.(type) {
		case Launched:
			// Already launched: a repeated launch changes nothing.
		case SpeedIncreased:
			r.Speed += e.By
		case SpeedDecreased:
			r.Speed -= e.By
		case MissionChanged:
			r.Mission = e.NewMission
		case Exploded:
			r.Status = StatusExploded
			r.ExplosionReason = e.Reason
		default:
			return Rocket{}, fmt.Errorf("rocket %s: unknown event %T", r.Channel, msg.Event)
		}
	case StatusExploded:
		// Terminal state: later events are ignored.
	default:
		return Rocket{}, fmt.Errorf("rocket %s has unknown status %q", r.Channel, r.Status)
	}
	return r, nil
}
