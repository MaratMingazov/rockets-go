// Package codec converts the wire form of a rocket message (the messageType
// name and the "message" JSON object) into a domain.Event.
// It knows nothing about HTTP: the caller decides what an invalid message means.
package codec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// Message type names, the values of metadata.messageType.
const (
	RocketLaunched       = "RocketLaunched"
	RocketSpeedIncreased = "RocketSpeedIncreased"
	RocketSpeedDecreased = "RocketSpeedDecreased"
	RocketExploded       = "RocketExploded"
	RocketMissionChanged = "RocketMissionChanged"
)

// ErrInvalidMessage is wrapped by every error that Parse returns.
// Check for it with errors.Is.
var ErrInvalidMessage = errors.New("invalid message")

// Parse converts the "message" object of the given type into an event and
// validates it. Unknown fields in payload are ignored.
func Parse(messageType string, payload json.RawMessage) (domain.Event, error) {
	var w wire
	switch messageType {
	case RocketLaunched:
		w = &launchedWire{}
	case RocketSpeedIncreased:
		w = &speedIncreasedWire{}
	case RocketSpeedDecreased:
		w = &speedDecreasedWire{}
	case RocketExploded:
		w = &explodedWire{}
	case RocketMissionChanged:
		w = &missionChangedWire{}
	default:
		return nil, fmt.Errorf("%w: unknown messageType %q", ErrInvalidMessage, messageType)
	}

	if bytes.Equal(bytes.TrimSpace(payload), []byte("null")) {
		return nil, fmt.Errorf("%w: %s: message must be a JSON object, was null", ErrInvalidMessage, messageType)
	}
	if err := json.Unmarshal(payload, w); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInvalidMessage, messageType, err)
	}
	return w.toEvent()
}

// wire is the JSON shape of one message type.
// Its fields are pointers: nil means the field is missing or null,
// which encoding/json cannot tell apart from a zero value otherwise.
type wire interface {
	toEvent() (domain.Event, error)
}

type launchedWire struct {
	Type        *string `json:"type"`
	LaunchSpeed *int64  `json:"launchSpeed"`
	Mission     *string `json:"mission"`
}

func (w *launchedWire) toEvent() (domain.Event, error) {
	typ, err := requireNotBlank("type", w.Type)
	if err != nil {
		return nil, err
	}
	speed, err := requireNotNegative("launchSpeed", w.LaunchSpeed)
	if err != nil {
		return nil, err
	}
	mission, err := requireNotBlank("mission", w.Mission)
	if err != nil {
		return nil, err
	}
	return domain.Launched{Type: typ, LaunchSpeed: speed, Mission: mission}, nil
}

type speedIncreasedWire struct {
	By *int64 `json:"by"`
}

func (w *speedIncreasedWire) toEvent() (domain.Event, error) {
	by, err := requireNotNegative("by", w.By)
	if err != nil {
		return nil, err
	}
	return domain.SpeedIncreased{By: by}, nil
}

type speedDecreasedWire struct {
	By *int64 `json:"by"`
}

func (w *speedDecreasedWire) toEvent() (domain.Event, error) {
	by, err := requireNotNegative("by", w.By)
	if err != nil {
		return nil, err
	}
	return domain.SpeedDecreased{By: by}, nil
}

type explodedWire struct {
	Reason *string `json:"reason"`
}

func (w *explodedWire) toEvent() (domain.Event, error) {
	reason, err := requireNotBlank("reason", w.Reason)
	if err != nil {
		return nil, err
	}
	return domain.Exploded{Reason: reason}, nil
}

type missionChangedWire struct {
	NewMission *string `json:"newMission"`
}

func (w *missionChangedWire) toEvent() (domain.Event, error) {
	mission, err := requireNotBlank("newMission", w.NewMission)
	if err != nil {
		return nil, err
	}
	return domain.MissionChanged{NewMission: mission}, nil
}

// requireNotBlank returns *value if the field is present and not blank.
func requireNotBlank(field string, value *string) (string, error) {
	if value == nil {
		return "", fmt.Errorf("%w: %q is missing or null", ErrInvalidMessage, field)
	}
	if strings.TrimSpace(*value) == "" {
		return "", fmt.Errorf("%w: %q must not be blank", ErrInvalidMessage, field)
	}
	return *value, nil
}

// requireNotNegative returns *v if the field is present and not negative.
func requireNotNegative(field string, v *int64) (int64, error) {
	if v == nil {
		return 0, fmt.Errorf("%w: %q is missing or null", ErrInvalidMessage, field)
	}
	if *v < 0 {
		return 0, fmt.Errorf("%w: %q must not be negative, was %d", ErrInvalidMessage, field, *v)
	}
	return *v, nil
}

func Encode(e domain.Event) (string, json.RawMessage, error) {
	var (
		messageType string
		w           any
	)
	switch e := e.(type) {
	case domain.Launched:
		messageType = RocketLaunched
		w = &launchedWire{Type: &e.Type, LaunchSpeed: &e.LaunchSpeed, Mission: &e.Mission}
	case domain.SpeedIncreased:
		messageType = RocketSpeedIncreased
		w = &speedIncreasedWire{By: &e.By}
	case domain.SpeedDecreased:
		messageType = RocketSpeedDecreased
		w = &speedDecreasedWire{By: &e.By}
	case domain.Exploded:
		messageType = RocketExploded
		w = &explodedWire{Reason: &e.Reason}
	case domain.MissionChanged:
		messageType = RocketMissionChanged
		w = &missionChangedWire{NewMission: &e.NewMission}
	default:
		return "", nil, fmt.Errorf("encode event: unknown event %T", e)
	}

	payload, err := json.Marshal(w)
	if err != nil {
		return "", nil, fmt.Errorf("encode %s: %w", messageType, err)
	}
	return messageType, payload, nil
}
