package api

import (
	"context"
	"errors"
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

var (
	sortFields     = []domain.SortField{domain.SortBySpeed, domain.SortByType, domain.SortByMission, domain.SortByStatus, domain.SortByLaunchedAt}
	sortOrders     = []domain.SortOrder{domain.OrderAsc, domain.OrderDesc}
	listedStatuses = []domain.Status{domain.StatusLaunched, domain.StatusExploded}
)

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

type rocketsResponse struct {
	Rockets []rocketResponse `json:"rockets"`
}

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

func newRocketsResponse(rockets []domain.Rocket) rocketsResponse {
	resp := rocketsResponse{Rockets: make([]rocketResponse, 0, len(rockets))}
	for _, r := range rockets {
		resp.Rockets = append(resp.Rockets, newRocketResponse(r))
	}
	return resp
}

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

type RocketReader interface {
	ListRockets(ctx context.Context, q domain.RocketQuery) ([]domain.Rocket, error)
	FindRocket(ctx context.Context, channel string) (domain.Rocket, error)
}

func (h *Handler) listRockets(w http.ResponseWriter, r *http.Request) {
	q, err := parseRocketQuery(r.URL.Query())
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, err.Error())
		return
	}
	rockets, err := h.rockets.ListRockets(r.Context(), q)
	if err != nil {
		log.Printf("list rockets: %v", err)
		writeProblem(w, r, http.StatusInternalServerError, "Internal error")
		return
	}
	writeJSON(w, http.StatusOK, newRocketsResponse(rockets))
}

func (h *Handler) getRocket(w http.ResponseWriter, r *http.Request) {
	channel, err := parseChannel(r.PathValue("channel"))
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, err.Error())
		return
	}
	rocket, err := h.rockets.FindRocket(r.Context(), channel)
	if errors.Is(err, domain.ErrRocketNotFound) {
		writeProblem(w, r, http.StatusNotFound, fmt.Sprintf("Rocket %s not found", channel))
		return
	}
	if err != nil {
		log.Printf("find rocket %s: %v", channel, err)
		writeProblem(w, r, http.StatusInternalServerError, "Internal error")
		return
	}
	writeJSON(w, http.StatusOK, newRocketResponse(rocket))
}
