package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// recordingReceiver remembers every message it receives and returns err from Receive.
type recordingReceiver struct {
	received []domain.ReceivedMessage
	err      error
}

func (r *recordingReceiver) Receive(ctx context.Context, msg domain.ReceivedMessage) error {
	r.received = append(r.received, msg)
	return r.err
}

type panickingReceiver struct{}

func (panickingReceiver) Receive(ctx context.Context, msg domain.ReceivedMessage) error {
	panic("boom")
}

// recordingReader remembers every call and serves rockets from its rockets field.
// If err is set, every method returns it.
type recordingReader struct {
	queries  []domain.RocketQuery
	channels []string
	rockets  []domain.Rocket
	err      error
}

func (f *recordingReader) ListRockets(ctx context.Context, q domain.RocketQuery) ([]domain.Rocket, error) {
	f.queries = append(f.queries, q)
	return f.rockets, f.err
}

func (f *recordingReader) FindRocket(ctx context.Context, channel string) (domain.Rocket, error) {
	f.channels = append(f.channels, channel)
	if f.err != nil {
		return domain.Rocket{}, f.err
	}
	for _, r := range f.rockets {
		if r.Channel == channel {
			return r, nil
		}
	}
	return domain.Rocket{}, domain.ErrRocketNotFound
}

// serve sends a request through the API routes, with receiver for POST /messages,
// and returns the recorded response.
func serve(receiver api.MessageReceiver, method, target, body string) *httptest.ResponseRecorder {
	return serveHandler(newHandler(receiver, &recordingReader{}), method, target, body)
}

// getRockets sends GET target through the API routes, with reader for the /rockets endpoints,
// and returns the recorded response.
func getRockets(reader api.RocketReader, target string) *httptest.ResponseRecorder {
	return serveHandler(newHandler(&recordingReceiver{}, reader), http.MethodGet, target, "")
}

func newHandler(receiver api.MessageReceiver, reader api.RocketReader) *api.Handler {
	return api.NewHandler(receiver, reader, prometheus.NewRegistry())
}

// serveHandler sends a request through the routes of h and returns the recorded response.
func serveHandler(h *api.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, req)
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
