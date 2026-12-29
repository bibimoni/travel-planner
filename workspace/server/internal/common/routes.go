package common

const (
	ParamTripID         = "trip_id"
	ParamRunID          = "run_id"
	ParamRequestID      = "request_id"
	ParamNotificationID = "notification_id"
	ParamSessionID      = "session_id"
	ParamUserID         = "user_id"
	ParamPlanID         = "plan_id"
	ParamAdjustmentID   = "adjustment_id"
	ParamInviteID       = "invite_id"
	ParamToken          = "token"
)

const (
	PathHealth  = "/healthz"
	PathSwagger = "/swagger/*any"
	PathAPIv1   = "/api/v1"

	PathAuth           = "/auth"
	PathRegister       = "/register"
	PathRegisterVerify = "/register/verify"
	PathRegisterCode   = "/register/code"
	PathLogin          = "/login"
	PathRefresh        = "/refresh"
	PathLogout         = "/logout"
	PathPassword       = "/password"
	PathForgotPassword = "/forgot"
	PathResetPassword  = "/reset"
	PathResetCode      = "/code"

	PathTerms        = "/terms"
	PathTermsCurrent = "/current"

	PathMe          = "/me"
	PathAvatar      = "/avatar"
	PathPreferences = "/preferences"
	PathSettings    = "/settings"
	PathTracking    = "/tracking-settings"
	PathSessions    = "/sessions"
	PathSessionID   = "/:" + ParamSessionID
	PathUserID      = "/:" + ParamUserID

	PathUsers  = "/users"
	PathSearch = "/search"

	PathFriends  = "/friends"
	PathRequests = "/requests"
	PathAccept   = "/accept"
	PathDecline  = "/decline"

	PathMembers = "/members"
	PathQuick   = "/quick"
	PathEnd     = "/end"
	PathArchive = "/archive"
	PathLeave   = "/leave"
	PathRole    = "/role"
	PathLeader  = "/leader"
	PathDeputy  = "/deputy"

	PathMapPlaces        = "/map/places"
	PathInviteCandidates = "/invite-candidates"
	PathInviteLink       = "/invite-link"
	PathInvitations      = "/invitations"
	PathByToken          = "/by-token"
	PathToken            = "/:" + ParamToken
	PathInviteID         = "/:" + ParamInviteID
	PathRevoke           = "/revoke"
	PathRequirements     = "/requirements"

	PathDestinations = "/destinations"
	PathTrips        = "/trips"
	PathUploadImages = "/uploads/images"
	PathTripID       = "/:" + ParamTripID
	PathMatrix       = "/matrix"
	PathLoginToken   = "/login-token"
	PathJoin         = "/join"

	PathSystemRequests = "/system-requests"
	PathRequestID      = "/:" + ParamRequestID
	PathCancel         = "/cancel"
	PathRetry          = "/retry"

	PathAgent = "/agent"
	PathFAQ   = "/faq"

	// The Harness dials out to these: OpenShell gives no ingress into the sandbox.
	PathInternalHarness = "/internal/harness"
	PathRuns            = "/runs"
	PathClaim           = "/claim"
	PathRunID           = "/:" + ParamRunID
	PathEvents          = "/events"

	PathSuggestItinerary = "/suggest-itinerary"
	PathDraftTrip        = "/draft-trip"
	PathPlaces           = "/places"
	PathAdjustItinerary  = "/adjust-itinerary"

	PathPlans          = "/plans"
	PathPaths          = "/paths"
	PathPlanParameters = "/plan-parameters"
	PathHistory        = "/history"
	PathSuggest        = "/suggest"
	PathKeep           = "/keep"
	PathFinalize       = "/finalize"
	PathTravel         = "/travel"
	PathRidePrices     = "/ride-prices"
	PathPlanID         = "/:" + ParamPlanID
	PathLive           = "/live"
	PathItineraryICS   = "/itinerary.ics"
	PathOutline        = "/outline"
	PathConfirm        = "/confirm"
	PathAdjustments    = "/adjustments"
	PathRest           = "/rest"
	PathAlternatives   = "/alternatives"
	PathAdjustmentID   = "/:" + ParamAdjustmentID
	PathPost           = "/post"
	PathApply          = "/apply"

	// QueryKept narrows the plan list to the kept options.
	QueryKept = "kept"

	PathNotifications           = "/notifications"
	PathNotificationUnreadCount = "/unread-count"
	PathNotificationReadByLink  = "/read-by-link"
	PathNotificationStream      = "/stream"
	PathNotificationOpen        = "/:" + ParamNotificationID + "/open"
)

// MethodQuery is the safe, idempotent HTTP method with a body (RFC 10008); register with group.Handle.
const MethodQuery = "QUERY"

const RefreshCookieName = "harmotrek_refresh"
