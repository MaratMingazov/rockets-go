package codec_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/MaratMingazov/rockets-go/internal/codec"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name        string
		messageType string
		payload     string
		want        domain.Event
	}{
		{
			name:        "RocketLaunched",
			messageType: codec.RocketLaunched,
			payload:     `{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}`,
			want:        domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
		},
		{
			name:        "RocketSpeedIncreased",
			messageType: codec.RocketSpeedIncreased,
			payload:     `{"by":3000}`,
			want:        domain.SpeedIncreased{By: 3000},
		},
		{
			name:        "RocketSpeedDecreased",
			messageType: codec.RocketSpeedDecreased,
			payload:     `{"by":2500}`,
			want:        domain.SpeedDecreased{By: 2500},
		},
		{
			name:        "RocketExploded",
			messageType: codec.RocketExploded,
			payload:     `{"reason":"PRESSURE_VESSEL_FAILURE"}`,
			want:        domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"},
		},
		{
			name:        "RocketMissionChanged",
			messageType: codec.RocketMissionChanged,
			payload:     `{"newMission":"SHUTTLE_MIR"}`,
			want:        domain.MissionChanged{NewMission: "SHUTTLE_MIR"},
		},
		{
			name:        "ignores unknown fields",
			messageType: codec.RocketSpeedIncreased,
			payload:     `{"by":10,"extra":true}`,
			want:        domain.SpeedIncreased{By: 10},
		},
		{
			name:        "zero is a valid value, not a missing one",
			messageType: codec.RocketSpeedIncreased,
			payload:     `{"by":0}`,
			want:        domain.SpeedIncreased{By: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := codec.Parse(tt.messageType, json.RawMessage(tt.payload))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Parse() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseRejects(t *testing.T) {
	tests := []struct {
		name        string
		messageType string
		payload     string
		// wantText must be a part of the error message.
		wantText string
	}{
		{
			name:        "unknown messageType",
			messageType: "RocketTeleported",
			payload:     `{}`,
			wantText:    `unknown messageType "RocketTeleported"`,
		},
		{
			name:        "missing string field",
			messageType: codec.RocketExploded,
			payload:     `{}`,
			wantText:    `"reason" is missing or null`,
		},
		{
			name:        "missing numeric field",
			messageType: codec.RocketSpeedIncreased,
			payload:     `{}`,
			wantText:    `"by" is missing or null`,
		},
		{
			name:        "one of several fields is missing",
			messageType: codec.RocketLaunched,
			payload:     `{"type":"Falcon-9","launchSpeed":500}`,
			wantText:    `"mission" is missing or null`,
		},
		{
			name:        "null field",
			messageType: codec.RocketMissionChanged,
			payload:     `{"newMission":null}`,
			wantText:    `"newMission" is missing or null`,
		},
		{
			name:        "wrong field type",
			messageType: codec.RocketSpeedDecreased,
			payload:     `{"by":"fast"}`,
			wantText:    codec.RocketSpeedDecreased + ":",
		},
		{
			name:        "fractional number",
			messageType: codec.RocketSpeedIncreased,
			payload:     `{"by":1.5}`,
			wantText:    codec.RocketSpeedIncreased + ":",
		},
		{
			name:        "payload is an array",
			messageType: codec.RocketSpeedIncreased,
			payload:     `[1,2,3]`,
			wantText:    codec.RocketSpeedIncreased + ":",
		},
		{
			name:        "payload is a number",
			messageType: codec.RocketSpeedIncreased,
			payload:     `5`,
			wantText:    codec.RocketSpeedIncreased + ":",
		},
		{
			name:        "null payload",
			messageType: codec.RocketSpeedIncreased,
			payload:     `null`,
			wantText:    "must be a JSON object, was null",
		},
		{
			name:        "empty payload",
			messageType: codec.RocketSpeedIncreased,
			payload:     ``,
			wantText:    codec.RocketSpeedIncreased + ":",
		},
		{
			name:        "negative speed change",
			messageType: codec.RocketSpeedDecreased,
			payload:     `{"by":-5}`,
			wantText:    `"by" must not be negative`,
		},
		{
			name:        "negative launch speed",
			messageType: codec.RocketLaunched,
			payload:     `{"type":"Falcon-9","launchSpeed":-1,"mission":"ARTEMIS"}`,
			wantText:    `"launchSpeed" must not be negative`,
		},
		{
			name:        "blank string",
			messageType: codec.RocketExploded,
			payload:     `{"reason":"  "}`,
			wantText:    `"reason" must not be blank`,
		},
		{
			name:        "empty string",
			messageType: codec.RocketLaunched,
			payload:     `{"type":"","launchSpeed":500,"mission":"ARTEMIS"}`,
			wantText:    `"type" must not be blank`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := codec.Parse(tt.messageType, json.RawMessage(tt.payload))
			if err == nil {
				t.Fatalf("Parse() = %#v, want an error", got)
			}
			if !errors.Is(err, codec.ErrInvalidMessage) {
				t.Errorf("Parse() error = %v, want it to wrap ErrInvalidMessage", err)
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("Parse() error = %q, want it to contain %q", err, tt.wantText)
			}
			if got != nil {
				t.Errorf("Parse() event = %#v, want nil", got)
			}
		})
	}
}

func TestEncode(t *testing.T) {
	tests := []struct {
		event    domain.Event
		wantType string
		wantJSON string
	}{
		{
			event:    domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
			wantType: codec.RocketLaunched,
			wantJSON: `{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}`,
		},
		{
			event:    domain.SpeedIncreased{By: 3000},
			wantType: codec.RocketSpeedIncreased,
			wantJSON: `{"by":3000}`,
		},
		{
			event:    domain.SpeedDecreased{By: 0},
			wantType: codec.RocketSpeedDecreased,
			wantJSON: `{"by":0}`,
		},
		{
			event:    domain.Exploded{Reason: "PRESSURE_VESSEL_FAILURE"},
			wantType: codec.RocketExploded,
			wantJSON: `{"reason":"PRESSURE_VESSEL_FAILURE"}`,
		},
		{
			event:    domain.MissionChanged{NewMission: "SHUTTLE_MIR"},
			wantType: codec.RocketMissionChanged,
			wantJSON: `{"newMission":"SHUTTLE_MIR"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.wantType, func(t *testing.T) {
			gotType, payload, err := codec.Encode(tt.event)
			if err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			if gotType != tt.wantType {
				t.Errorf("messageType = %q, want %q", gotType, tt.wantType)
			}
			if string(payload) != tt.wantJSON {
				t.Errorf("payload = %s, want %s", payload, tt.wantJSON)
			}

			back, err := codec.Parse(gotType, payload)
			if err != nil {
				t.Fatalf("Parse(Encode()) error = %v", err)
			}
			if back != tt.event {
				t.Errorf("Parse(Encode()) = %#v, want %#v", back, tt.event)
			}
		})
	}
}

func TestEncodeRejectsNil(t *testing.T) {
	if _, _, err := codec.Encode(nil); err == nil {
		t.Fatal("Encode(nil) error = nil, want an error")
	}
}
