package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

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

func TestListRockets(t *testing.T) {
	lister := &recordingReader{rockets: []domain.Rocket{{
		Channel:    "193270a9-c9cf-404a-8f83-838e71d9ae67",
		Status:     domain.StatusLaunched,
		Type:       "Falcon-9",
		Mission:    "ARTEMIS",
		Speed:      500,
		LaunchedAt: time.Date(2022, 2, 2, 18, 39, 5, 0, time.UTC),
		UpdatedAt:  time.Date(2022, 2, 2, 18, 39, 5, 0, time.UTC),
	}}}

	rec := getRockets(lister, "/rockets?sort=speed&order=asc&minSpeed=100")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var body struct {
		Rockets []struct {
			Channel string `json:"channel"`
		} `json:"rockets"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Rockets) != 1 || body.Rockets[0].Channel != "193270a9-c9cf-404a-8f83-838e71d9ae67" {
		t.Errorf("rockets = %+v, want the one rocket from the lister", body.Rockets)
	}

	want := []domain.RocketQuery{{
		MinSpeed: new(int64(100)),
		Sort:     domain.SortBySpeed,
		Order:    domain.OrderAsc,
	}}
	if !reflect.DeepEqual(lister.queries, want) {
		t.Errorf("queries = %+v, want %+v", lister.queries, want)
	}
}

func TestListRocketsEmpty(t *testing.T) {
	rec := getRockets(&recordingReader{rockets: nil}, "/rockets")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body)
	}
	if got, want := rec.Body.String(), `{"rockets":[]}`+"\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestListRocketsRejectsInvalidQuery(t *testing.T) {
	tests := []struct {
		name   string
		target string
		// wantDetail must be a part of the problem detail.
		wantDetail string
	}{
		{
			name:       "unknown sort",
			target:     "/rockets?sort=name",
			wantDetail: `"sort" must be one of`,
		},
		{
			name:       "minSpeed is not a number",
			target:     "/rockets?minSpeed=fast",
			wantDetail: `"minSpeed" must be an integer`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lister := &recordingReader{}

			rec := getRockets(lister, tt.target)

			p := checkProblem(t, rec, http.StatusBadRequest)
			if !strings.Contains(p.Detail, tt.wantDetail) {
				t.Errorf("detail = %q, want it to contain %q", p.Detail, tt.wantDetail)
			}
			if len(lister.queries) != 0 {
				t.Errorf("queries = %+v, want none", lister.queries)
			}
		})
	}
}

func TestListRocketsHidesListerError(t *testing.T) {
	lister := &recordingReader{err: errors.New("database is down")}

	rec := getRockets(lister, "/rockets")

	p := checkProblem(t, rec, http.StatusInternalServerError)
	if p.Detail != "Internal error" {
		t.Errorf("detail = %q, want %q", p.Detail, "Internal error")
	}
}

func TestRocketsRejectsPost(t *testing.T) {
	rec := serve(&recordingReceiver{}, http.MethodPost, "/rockets", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// rocketChannel is the channel of the rocket that the GET /rockets/{channel} tests look up.
const rocketChannel = "193270a9-c9cf-404a-8f83-838e71d9ae67"

func TestGetRocket(t *testing.T) {
	tests := []struct {
		name   string
		target string
	}{
		{
			name:   "canonical channel",
			target: "/rockets/" + rocketChannel,
		},
		{
			name:   "upper-case channel is converted to the canonical form",
			target: "/rockets/" + strings.ToUpper(rocketChannel),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &recordingReader{rockets: []domain.Rocket{{
				Channel:    rocketChannel,
				Status:     domain.StatusExploded,
				Type:       "Falcon-9",
				Mission:    "ARTEMIS",
				Speed:      500,
				LaunchedAt: time.Date(2022, 2, 2, 18, 39, 5, 0, time.UTC),
				UpdatedAt:  time.Date(2022, 2, 2, 18, 45, 0, 0, time.UTC),
			}}}

			rec := getRockets(reader, tt.target)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want %q", got, "application/json")
			}
			// The rocket is the top-level object, not wrapped like in GET /rockets.
			var body struct {
				Channel string `json:"channel"`
				Status  string `json:"status"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Channel != rocketChannel || body.Status != "EXPLODED" {
				t.Errorf("body = %+v, want channel %s with status EXPLODED", body, rocketChannel)
			}
			if want := []string{rocketChannel}; !slices.Equal(reader.channels, want) {
				t.Errorf("channels = %q, want %q", reader.channels, want)
			}
		})
	}
}

func TestGetRocketNotFound(t *testing.T) {
	rec := getRockets(&recordingReader{}, "/rockets/"+rocketChannel)

	p := checkProblem(t, rec, http.StatusNotFound)
	if want := "Rocket " + rocketChannel + " not found"; p.Detail != want {
		t.Errorf("detail = %q, want %q", p.Detail, want)
	}
}

func TestGetRocketRejectsInvalidChannel(t *testing.T) {
	reader := &recordingReader{}

	rec := getRockets(reader, "/rockets/nope")

	p := checkProblem(t, rec, http.StatusBadRequest)
	if want := `"channel" must be a UUID, was "nope"`; p.Detail != want {
		t.Errorf("detail = %q, want %q", p.Detail, want)
	}
	if len(reader.channels) != 0 {
		t.Errorf("channels = %q, want none", reader.channels)
	}
}

func TestGetRocketHidesReaderError(t *testing.T) {
	reader := &recordingReader{err: errors.New("database is down")}

	rec := getRockets(reader, "/rockets/"+rocketChannel)

	p := checkProblem(t, rec, http.StatusInternalServerError)
	if p.Detail != "Internal error" {
		t.Errorf("detail = %q, want %q", p.Detail, "Internal error")
	}
}

func TestGetRocketPathMustBeOneSegment(t *testing.T) {
	rec := getRockets(&recordingReader{}, "/rockets/"+rocketChannel+"/extra")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestPostMessageRecoversPanic(t *testing.T) {
	rec := serve(panickingReceiver{}, http.MethodPost, "/messages", messageBody)

	p := checkProblem(t, rec, http.StatusInternalServerError)
	if p.Detail != "Internal error" {
		t.Errorf("detail = %q, want %q", p.Detail, "Internal error")
	}
}

func TestMetrics(t *testing.T) {
	h := newHandler(&recordingReceiver{}, &recordingReader{})
	serveHandler(h, http.MethodGet, "/health", "")
	serveHandler(h, http.MethodGet, "/health", "")
	serveHandler(h, http.MethodGet, "/rockets/193270a9-c9cf-404a-8f83-838e71d9ae67", "")
	serveHandler(h, http.MethodGet, "/nope", "")
	serveHandler(h, http.MethodPost, "/health", "")

	rec := serveHandler(h, http.MethodGet, "/metrics", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want text/plain", got)
	}
	checkMetrics(t, rec.Body.String(),
		`http_server_requests_seconds_count{method="GET",status="200",uri="/health"} 2`,
		`http_server_requests_seconds_count{method="GET",status="404",uri="/rockets/{channel}"} 1`,
		`http_server_requests_seconds_count{method="GET",status="404",uri="UNKNOWN"} 1`,
		`http_server_requests_seconds_count{method="POST",status="405",uri="UNKNOWN"} 1`,
		`http_server_requests_seconds_bucket{method="GET",status="200",uri="/health",le="+Inf"} 2`,
	)
}

func TestMetricsSeePanicAs500(t *testing.T) {
	h := newHandler(panickingReceiver{}, &recordingReader{})
	serveHandler(h, http.MethodPost, "/messages", messageBody)

	rec := serveHandler(h, http.MethodGet, "/metrics", "")

	checkMetrics(t, rec.Body.String(),
		`http_server_requests_seconds_count{method="POST",status="500",uri="/messages"} 1`,
	)
}

func TestMetricsExcludeGoRuntime(t *testing.T) {
	rec := serve(&recordingReceiver{}, http.MethodGet, "/metrics", "")

	if body := rec.Body.String(); strings.Contains(body, "go_goroutines") {
		t.Errorf("metrics contain go_goroutines, want only the registry passed to NewHandler:\n%s", body)
	}
}

func checkMetrics(t *testing.T, body string, lines ...string) {
	t.Helper()
	for _, want := range lines {
		if !strings.Contains(body, want+"\n") {
			t.Errorf("metrics do not contain line\n%s\ngot:\n%s", want, body)
		}
	}
}
