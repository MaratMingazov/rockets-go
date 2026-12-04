// Package domain contains the rocket state and the rules for changing it.
// It knows nothing about HTTP or the database.
package domain

import "time"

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
