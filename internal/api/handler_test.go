package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// recordingReceiver remembers every message it receives and returns err from Receive.
type recordingReceiver struct {
	received []domain.ReceivedMessage
	err      error
}

func (r *recordingReceiver) Receive(msg domain.ReceivedMessage) error {
	r.received = append(r.received, msg)
	return r.err
}

// serve sends a request through the API routes and returns the recorded response.
func serve(receiver api.MessageReceiver, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	api.NewHandler(receiver).Routes().ServeHTTP(rec, req)
	return rec
}

// problemBody holds the Problem Details fields the tests check.
type problemBody struct {
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// checkProblem checks that rec is a Problem Details response with the given status
// and returns its body.
func checkProblem(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) problemBody {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, wantStatus, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/problem+json")
	}
	var p problemBody
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if p.Status != wantStatus {
		t.Errorf("problem status = %d, want %d", p.Status, wantStatus)
	}
	return p
}

func TestHealth(t *testing.T) {
	rec := serve(&recordingReceiver{}, http.MethodGet, "/health", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	if got := rec.Body.String(); got != `{"status":"UP"}` {
		t.Errorf("body = %q, want %q", got, `{"status":"UP"}`)
	}
}

func TestHealthRejectsPost(t *testing.T) {
	rec := serve(&recordingReceiver{}, http.MethodPost, "/health", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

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
