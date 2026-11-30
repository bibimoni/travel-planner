package common

const (
	ParamTripID = "trip_id"
)

const (
	PathHealth  = "/healthz"
	PathSwagger = "/swagger/*any"
	PathAPIv1   = "/api/v1"

	PathTrips  = "/trips"
	PathTripID = "/:" + ParamTripID
)

// MethodQuery is the safe, idempotent HTTP method with a body (RFC 10008); register with group.Handle.
const MethodQuery = "QUERY"
