package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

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
