package api

import (
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// defaultQuery is the query for GET /rockets without parameters.
var defaultQuery = domain.RocketQuery{Sort: domain.SortByLaunchedAt, Order: domain.OrderDesc}

// parseQuery parses a raw query string such as "sort=speed&order=asc".
func parseQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	params, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatalf("url.ParseQuery(%q) error = %v", raw, err)
	}
	return params
}

func TestParseRocketQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  domain.RocketQuery
	}{
		{
			name:  "no parameters",
			query: "",
			want:  defaultQuery,
		},
		{
			name:  "empty values mean defaults",
			query: "sort=&order=&status=&minSpeed=&maxSpeed=",
			want:  defaultQuery,
		},
		{
			name:  "all parameters, zero speed is a bound",
			query: "sort=speed&order=asc&status=EXPLODED&minSpeed=0&maxSpeed=20000",
			want: domain.RocketQuery{
				Status:   domain.StatusExploded,
				MinSpeed: new(int64(0)),
				MaxSpeed: new(int64(20000)),
				Sort:     domain.SortBySpeed,
				Order:    domain.OrderAsc,
			},
		},
		{
			name:  "minSpeed greater than maxSpeed is accepted",
			query: "minSpeed=500&maxSpeed=100",
			want: domain.RocketQuery{
				MinSpeed: new(int64(500)),
				MaxSpeed: new(int64(100)),
				Sort:     domain.SortByLaunchedAt,
				Order:    domain.OrderDesc,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRocketQuery(parseQuery(t, tt.query))
			if err != nil {
				t.Fatalf("parseRocketQuery() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseRocketQuery() =\n %+v\nwant\n %+v", got, tt.want)
			}
		})
	}
}

func TestParseRocketQueryRejects(t *testing.T) {
	tests := []struct {
		name  string
		query string
		// wantErr is the whole error message.
		wantErr string
	}{
		{
			name:    "unknown sort lists allowed values in order",
			query:   "sort=name",
			wantErr: `"sort" must be one of speed, type, mission, status, launchedAt, was "name"`,
		},
		{
			name:    "sort is case-sensitive",
			query:   "sort=Speed",
			wantErr: `"sort" must be one of speed, type, mission, status, launchedAt, was "Speed"`,
		},
		{
			name:    "unknown order",
			query:   "order=up",
			wantErr: `"order" must be one of asc, desc, was "up"`,
		},
		{
			name:    "PENDING rockets are not listed",
			query:   "status=PENDING",
			wantErr: `"status" must be one of LAUNCHED, EXPLODED, was "PENDING"`,
		},
		{
			name:    "status is case-sensitive",
			query:   "status=launched",
			wantErr: `"status" must be one of LAUNCHED, EXPLODED, was "launched"`,
		},
		{
			name:    "minSpeed is not a number",
			query:   "minSpeed=fast",
			wantErr: `"minSpeed" must be an integer, was "fast"`,
		},
		{
			name:    "maxSpeed is not an integer",
			query:   "maxSpeed=1.5",
			wantErr: `"maxSpeed" must be an integer, was "1.5"`,
		},
		{
			name:    "minSpeed overflows int64",
			query:   "minSpeed=9223372036854775808",
			wantErr: `"minSpeed" must be an integer, was "9223372036854775808"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseRocketQuery(parseQuery(t, tt.query))
			if err == nil {
				t.Fatal("parseRocketQuery() error = nil, want an error")
			}
			if got := err.Error(); !strings.Contains(got, tt.wantErr) {
				t.Errorf("parseRocketQuery() error = %q, want %q", got, tt.wantErr)
			}
		})
	}
}
