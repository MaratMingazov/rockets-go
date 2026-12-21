package api

import (
	"strings"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// validBody is a valid POST /messages body. Test cases change one part of it with validWith.
const validBody = `{"metadata":{"channel":"193270a9-c9cf-404a-8f83-838e71d9ae67","messageNumber":1,"messageTime":"2022-02-02T19:39:05.86337+01:00","messageType":"RocketLaunched"},"message":{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}}`

// validWith returns validBody with from replaced by to.
func validWith(t *testing.T, from, to string) string {
	t.Helper()
	if !strings.Contains(validBody, from) {
		t.Fatalf("validBody does not contain %q", from)
	}
	return strings.Replace(validBody, from, to, 1)
}

// validMessage is the domain message that validBody converts to.
var validMessage = domain.ReceivedMessage{
	Channel:       "193270a9-c9cf-404a-8f83-838e71d9ae67",
	MessageNumber: 1,
	MessageTime:   time.Date(2022, 2, 2, 18, 39, 5, 863370000, time.UTC),
	Event:         domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
}

func TestParseMessageRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
		want domain.ReceivedMessage
	}{
		{
			name: "valid message, time converted to UTC",
			body: validBody,
			want: validMessage,
		},
		{
			name: "upper-case channel is converted to the canonical form",
			body: validWith(t, "193270a9-c9cf-404a-8f83-838e71d9ae67", "193270A9-C9CF-404A-8F83-838E71D9AE67"),
			want: validMessage,
		},
		{
			name: "unknown fields are ignored",
			body: validWith(t, `"messageNumber":1,`, `"messageNumber":1,"extra":true,`),
			want: validMessage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMessageRequest(strings.NewReader(tt.body))
			if err != nil {
				t.Fatalf("parseMessageRequest() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("parseMessageRequest() =\n %#v\nwant\n %#v", got, tt.want)
			}
		})
	}
}

func TestParseMessageRequestRejects(t *testing.T) {
	tests := []struct {
		name string
		body string
		// wantText must be a part of the error message.
		wantText string
	}{
		{
			name:     "malformed JSON",
			body:     `{oops`,
			wantText: "malformed request body",
		},
		{
			name:     "empty body",
			body:     ``,
			wantText: "malformed request body",
		},
		{
			name:     "messageNumber of a wrong type",
			body:     validWith(t, `"messageNumber":1`, `"messageNumber":"one"`),
			wantText: "malformed request body",
		},
		{
			name:     "messageTime that is not a time",
			body:     validWith(t, `"2022-02-02T19:39:05.86337+01:00"`, `"yesterday"`),
			wantText: "malformed request body",
		},
		{
			name:     "invalid channel",
			body:     validWith(t, `"193270a9-c9cf-404a-8f83-838e71d9ae67"`, `"not-a-uuid"`),
			wantText: `"channel" must be a UUID, was "not-a-uuid"`,
		},
		{
			name:     "missing channel",
			body:     validWith(t, `"channel":"193270a9-c9cf-404a-8f83-838e71d9ae67",`, ``),
			wantText: `"channel" must be a UUID, was ""`,
		},
		{
			name:     "messageNumber below 1",
			body:     validWith(t, `"messageNumber":1`, `"messageNumber":0`),
			wantText: `"messageNumber" must be at least 1, was 0`,
		},
		{
			name:     "missing messageNumber",
			body:     validWith(t, `"messageNumber":1,`, ``),
			wantText: `"messageNumber" must be at least 1, was 0`,
		},
		{
			name:     "missing messageTime",
			body:     validWith(t, `"messageTime":"2022-02-02T19:39:05.86337+01:00",`, ``),
			wantText: `"messageTime" is missing or null`,
		},
		{
			name:     "null messageTime",
			body:     validWith(t, `"2022-02-02T19:39:05.86337+01:00"`, `null`),
			wantText: `"messageTime" is missing or null`,
		},
		{
			name:     "unknown messageType",
			body:     validWith(t, `"RocketLaunched"`, `"RocketTeleported"`),
			wantText: `unknown messageType "RocketTeleported"`,
		},
		{
			name:     "invalid message content",
			body:     validWith(t, `"launchSpeed":500`, `"launchSpeed":-1`),
			wantText: `"launchSpeed" must not be negative`,
		},
		{
			name:     "missing message",
			body:     validWith(t, `,"message":{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}`, ``),
			wantText: "RocketLaunched:",
		},
		{
			name:     "null body",
			body:     `null`,
			wantText: `"channel" must be a UUID, was ""`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseMessageRequest(strings.NewReader(tt.body))
			if err == nil {
				t.Fatal("parseMessageRequest() error = nil, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("parseMessageRequest() error = %q, want it to contain %q", err, tt.wantText)
			}
		})
	}
}
