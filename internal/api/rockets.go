package api

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// Allowed values of the GET /rockets parameters,
// in the order they are listed in error messages.
var (
	sortFields     = []domain.SortField{domain.SortBySpeed, domain.SortByType, domain.SortByMission, domain.SortByStatus, domain.SortByLaunchedAt}
	sortOrders     = []domain.SortOrder{domain.OrderAsc, domain.OrderDesc}
	listedStatuses = []domain.Status{domain.StatusLaunched, domain.StatusExploded}
)

// parseRocketQuery converts the query parameters of GET /rockets into a rocket query.
// A missing or empty parameter takes its default value.
// Every error it returns is the client's fault.
func parseRocketQuery(params url.Values) (domain.RocketQuery, error) {
	sortBy, err := parseEnum("sort", params.Get("sort"), domain.SortByLaunchedAt, sortFields)
	if err != nil {
		return domain.RocketQuery{}, err
	}
	order, err := parseEnum("order", params.Get("order"), domain.OrderDesc, sortOrders)
	if err != nil {
		return domain.RocketQuery{}, err
	}
	status, err := parseEnum("status", params.Get("status"), "", listedStatuses)
	if err != nil {
		return domain.RocketQuery{}, err
	}
	minSpeed, err := parseSpeed("minSpeed", params.Get("minSpeed"))
	if err != nil {
		return domain.RocketQuery{}, err
	}
	maxSpeed, err := parseSpeed("maxSpeed", params.Get("maxSpeed"))
	if err != nil {
		return domain.RocketQuery{}, err
	}
	return domain.RocketQuery{
		Status:   status,
		MinSpeed: minSpeed,
		MaxSpeed: maxSpeed,
		Sort:     sortBy,
		Order:    order,
	}, nil
}

// parseEnum returns value converted to T if it is one of allowed,
// or def if value is empty.
func parseEnum[T ~string](name, value string, def T, allowed []T) (T, error) {
	if value == "" {
		return def, nil
	}
	if slices.Contains(allowed, T(value)) {
		return T(value), nil
	}
	names := make([]string, len(allowed))
	for i, a := range allowed {
		names[i] = string(a)
	}
	return "", fmt.Errorf("%q must be one of %s, was %q", name, strings.Join(names, ", "), value)
}

// parseSpeed parses an optional speed bound.
// An empty value means no bound: the result is nil and so is the error.
func parseSpeed(name, value string) (*int64, error) {
	if value == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%q must be an integer, was %q", name, value)
	}
	return &v, nil
}

// rocketsResponse is the body of GET /rockets.
// The rockets are wrapped in an object to leave room for pagination.
type rocketsResponse struct {
	Rockets []rocketResponse `json:"rockets"`
}

// rocketResponse is a rocket as the API shows it.
type rocketResponse struct {
	Channel         string        `json:"channel"`
	Type            string        `json:"type"`
	Mission         string        `json:"mission"`
	Speed           int64         `json:"speed"`
	Status          domain.Status `json:"status"`
	ExplosionReason *string       `json:"explosionReason"`
	LaunchedAt      time.Time     `json:"launchedAt"`
	UpdatedAt       time.Time     `json:"updatedAt"`
}

// newRocketsResponse converts rockets into the body of GET /rockets.
// No rockets give an empty array, never null.
func newRocketsResponse(rockets []domain.Rocket) rocketsResponse {
	resp := rocketsResponse{Rockets: make([]rocketResponse, 0, len(rockets))}
	for _, r := range rockets {
		resp.Rockets = append(resp.Rockets, newRocketResponse(r))
	}
	return resp
}

// newRocketResponse converts a launched or exploded rocket into its API form.
// ExplosionReason is null unless the rocket has exploded.
func newRocketResponse(r domain.Rocket) rocketResponse {
	resp := rocketResponse{
		Channel:    r.Channel,
		Type:       r.Type,
		Mission:    r.Mission,
		Speed:      r.Speed,
		Status:     r.Status,
		LaunchedAt: r.LaunchedAt,
		UpdatedAt:  r.UpdatedAt,
	}
	if r.ExplosionReason != "" {
		resp.ExplosionReason = &r.ExplosionReason
	}
	return resp
}

// RocketLister returns the rockets that match a query, in the query's order.
// PENDING rockets are never returned.
type RocketLister interface {
	ListRockets(q domain.RocketQuery) ([]domain.Rocket, error)
}

func (h *Handler) listRockets(w http.ResponseWriter, r *http.Request) {
	q, err := parseRocketQuery(r.URL.Query())
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, err.Error())
		return
	}
	rockets, err := h.rockets.ListRockets(q)
	if err != nil {
		log.Printf("list rockets: %v", err)
		writeProblem(w, r, http.StatusInternalServerError, "Internal error")
		return
	}
	writeJSON(w, http.StatusOK, newRocketsResponse(rockets))
}
