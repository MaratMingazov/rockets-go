package codec_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/MaratMingazov/rockets-go/internal/codec"
)

func FuzzParse(f *testing.F) {
	f.Add(codec.RocketLaunched, []byte(`{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}`))
	f.Add(codec.RocketSpeedIncreased, []byte(`{"by":3000}`))
	f.Add(codec.RocketSpeedDecreased, []byte(`{"by":2500}`))
	f.Add(codec.RocketExploded, []byte(`{"reason":"PRESSURE_VESSEL_FAILURE"}`))
	f.Add(codec.RocketMissionChanged, []byte(`{"newMission":"SHUTTLE_MIR"}`))

	f.Fuzz(func(t *testing.T, messageType string, payload []byte) {
		event, err := codec.Parse(messageType, json.RawMessage(payload))
		if err != nil {
			if !errors.Is(err, codec.ErrInvalidMessage) {
				t.Fatalf("Parse() error = %v, want ErrInvalidMessage", err)
			}
			return
		}

		gotType, encoded, err := codec.Encode(event)
		if err != nil {
			t.Fatalf("Encode(%#v) error = %v", event, err)
		}
		again, err := codec.Parse(gotType, encoded)
		if err != nil {
			t.Fatalf("Parse(Encode(%#v)) error = %v", event, err)
		}
		if again != event {
			t.Fatalf("Parse(Encode(e)) = %#v, want %#v", again, event)
		}
	})
}
