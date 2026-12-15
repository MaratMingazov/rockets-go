package api

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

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
