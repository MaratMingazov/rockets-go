package domain

import "time"

// Event is a change reported for a rocket: one of Launched, SpeedIncreased,
// SpeedDecreased, MissionChanged or Exploded.
//
//sumtype:decl
type Event interface {
	isEvent()
}

// Launched reports that the rocket has been launched.
type Launched struct {
	Type        string
	LaunchSpeed int64
	Mission     string
}

// SpeedIncreased reports that the rocket's speed has increased by By.
type SpeedIncreased struct {
	By int64
}

// SpeedDecreased reports that the rocket's speed has decreased by By.
type SpeedDecreased struct {
	By int64
}

// MissionChanged reports that the rocket has a new mission.
type MissionChanged struct {
	NewMission string
}

// Exploded reports that the rocket has exploded.
type Exploded struct {
	Reason string
}

func (Launched) isEvent()       {}
func (SpeedIncreased) isEvent() {}
func (SpeedDecreased) isEvent() {}
func (MissionChanged) isEvent() {}
func (Exploded) isEvent()       {}

// ReceivedMessage is an event together with its delivery metadata.
type ReceivedMessage struct {
	Channel       string
	MessageNumber int64
	MessageTime   time.Time
	Event         Event
}
