package codec_test

import (
	"encoding/json"
	"testing"

	"github.com/MaratMingazov/rockets-go/internal/codec"
)

func BenchmarkParse(b *testing.B) {
	payload := json.RawMessage(`{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}`)

	b.ReportAllocs()
	for b.Loop() {
		if _, err := codec.Parse(codec.RocketLaunched, payload); err != nil {
			b.Fatal(err)
		}
	}
}
