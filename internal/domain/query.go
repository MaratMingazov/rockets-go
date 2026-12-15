package domain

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

// RocketQuery selects and orders rockets in a rocket list.
// PENDING rockets are never listed.
//
// Status "" and nil MinSpeed or MaxSpeed mean "no filter"; the speed bounds
// are inclusive. Sort and Order have no meaningful zero value and must be set.
type RocketQuery struct {
	Status   Status
	MinSpeed *int64
	MaxSpeed *int64
	Sort     SortField
	Order    SortOrder
}
