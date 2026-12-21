package api_test

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// messageBody is a valid POST /messages body.
const messageBody = `{"metadata":{"channel":"193270a9-c9cf-404a-8f83-838e71d9ae67","messageNumber":1,"messageTime":"2022-02-02T19:39:05.86337+01:00","messageType":"RocketLaunched"},"message":{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}}`

func TestPostMessage(t *testing.T) {
	receiver := &recordingReceiver{}

	rec := serve(receiver, http.MethodPost, "/messages", messageBody)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body)
	}
	want := []domain.ReceivedMessage{{
		Channel:       "193270a9-c9cf-404a-8f83-838e71d9ae67",
		MessageNumber: 1,
		MessageTime:   time.Date(2022, 2, 2, 18, 39, 5, 863370000, time.UTC),
		Event:         domain.Launched{Type: "Falcon-9", LaunchSpeed: 500, Mission: "ARTEMIS"},
	}}
	if !slices.Equal(receiver.received, want) {
		t.Errorf("received =\n %+v\nwant\n %+v", receiver.received, want)
	}
}

func TestPostMessageRejectsInvalidMessage(t *testing.T) {
	tests := []struct {
		name string
		body string
		// wantDetail must be a part of the problem detail.
		wantDetail string
	}{
		{
			name:       "malformed JSON",
			body:       `{oops`,
			wantDetail: "malformed request body",
		},
		{
			name:       "unknown messageType",
			body:       strings.Replace(messageBody, `"RocketLaunched"`, `"RocketTeleported"`, 1),
			wantDetail: `unknown messageType "RocketTeleported"`,
		},
		{
			name:       "messageNumber below 1",
			body:       strings.Replace(messageBody, `"messageNumber":1`, `"messageNumber":0`, 1),
			wantDetail: `"messageNumber" must be at least 1, was 0`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			receiver := &recordingReceiver{}

			rec := serve(receiver, http.MethodPost, "/messages", tt.body)

			p := checkProblem(t, rec, http.StatusBadRequest)
			if !strings.Contains(p.Detail, tt.wantDetail) {
				t.Errorf("detail = %q, want it to contain %q", p.Detail, tt.wantDetail)
			}
			if len(receiver.received) != 0 {
				t.Errorf("received = %+v, want nothing", receiver.received)
			}
		})
	}
}

func TestPostMessageHidesReceiverError(t *testing.T) {
	receiver := &recordingReceiver{err: errors.New("database is down")}

	rec := serve(receiver, http.MethodPost, "/messages", messageBody)

	p := checkProblem(t, rec, http.StatusInternalServerError)
	if p.Detail != "Internal error" {
		t.Errorf("detail = %q, want %q", p.Detail, "Internal error")
	}
}

func TestMessagesRejectsGet(t *testing.T) {
	rec := serve(&recordingReceiver{}, http.MethodGet, "/messages", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
