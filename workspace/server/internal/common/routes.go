package common

const (
	ParamTripID         = "trip_id"
	ParamNotificationID = "notification_id"
)

const (
	PathHealth  = "/healthz"
	PathSwagger = "/swagger/*any"
	PathAPIv1   = "/api/v1"

	PathAuth           = "/auth"
	PathRegister       = "/register"
	PathRegisterVerify = "/register/verify"
	PathLogin          = "/login"
	PathRefresh        = "/refresh"
	PathLogout         = "/logout"

	PathTrips  = "/trips"
	PathTripID = "/:" + ParamTripID

	PathNotifications           = "/notifications"
	PathNotificationUnreadCount = "/unread-count"
	PathNotificationReadByLink  = "/read-by-link"
	PathNotificationStream      = "/stream"
	PathNotificationOpen        = "/:" + ParamNotificationID + "/open"
)

// MethodQuery is the safe, idempotent HTTP method with a body (RFC 10008); register with group.Handle.
const MethodQuery = "QUERY"

const RefreshCookieName = "harmotrek_refresh"
