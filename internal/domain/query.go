package domain

import "errors"

type SortField string

const (
	SortBySpeed      SortField = "speed"
	SortByType       SortField = "type"
	SortByMission    SortField = "mission"
	SortByStatus     SortField = "status"
	SortByLaunchedAt SortField = "launchedAt"
)

type SortOrder string

const (
	OrderAsc  SortOrder = "asc"
	OrderDesc SortOrder = "desc"
)

type RocketQuery struct {
	Status   Status
	MinSpeed *int64
	MaxSpeed *int64
	Sort     SortField
	Order    SortOrder
}

var ErrRocketNotFound = errors.New("rocket not found")
