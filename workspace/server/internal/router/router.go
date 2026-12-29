// Package router is the route table: URL → controller handler. No logic lives here.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
)

// Docs serves Swagger UI when set; main sets it only in development.
type Docs gin.HandlerFunc

type Middlewares struct {
	Tracer        gin.HandlerFunc
	ScenarioTag   gin.HandlerFunc
	RequestLogger gin.HandlerFunc
	CORS          gin.HandlerFunc
	Authenticate  gin.HandlerFunc
	// RequireTripRole guards the member routes of one chuyến đi; nil means no guard.
	RequireTripRole gin.HandlerFunc
	// RequireDeputy and RequireLeader are the stricter tiers nested inside the member one.
	RequireDeputy gin.HandlerFunc
	RequireLeader gin.HandlerFunc
	// RequireRunTool guards one agent tool route with the run token that allows that tool.
	RequireRunTool func(tool string) gin.HandlerFunc
	// RequireHarness guards the claim route; nil means no guard.
	RequireHarness gin.HandlerFunc
	// RequireRun guards a run's own transport routes: events and status.
	RequireRun gin.HandlerFunc
}

type Controllers struct {
	Health        *controller.HealthController
	Auth          *controller.AuthController
	User          *controller.UserController
	Uploads       *controller.UploadController
	Friends       *controller.FriendController
	Trip          *controller.TripController
	Group         *controller.GroupController
	Invites       *controller.InviteController
	Matrix        *controller.MatrixController
	Requirements  *controller.RequirementController
	Requests      *controller.SystemRequestController
	Places        *controller.PlaceController
	Plans         *controller.PlanController
	Outlines      *controller.OutlineController
	TripRun       *controller.TripRunController
	Replans       *controller.ReplanController
	Agent         *controller.AgentController
	Notifications *controller.NotificationController
	Harness       *controller.HarnessController
}

func New(mw Middlewares, c Controllers, docs Docs) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	if mw.Tracer != nil {
		r.Use(mw.Tracer)
	}
	if mw.ScenarioTag != nil {
		r.Use(mw.ScenarioTag)
	}
	r.Use(mw.RequestLogger, mw.CORS)

	r.GET(common.PathHealth, c.Health.Check())
	if docs != nil {
		r.GET(common.PathSwagger, gin.HandlerFunc(docs))
	}

	v1 := r.Group(common.PathAPIv1)

	// The Harness's own routes. They sit outside /api/v1 and behind their own token tiers:
	// the claim route takes the service token, a run's routes take its run token. Nginx
	// never proxies /internal, so a browser cannot reach them even by accident.
	if c.Harness != nil {
		harness := r.Group(common.PathInternalHarness)
		if mw.RequireHarness != nil {
			harness.POST(common.PathRuns+common.PathClaim, mw.RequireHarness, c.Harness.ClaimRun())
		}
		runs := harness.Group(common.PathRuns + common.PathRunID)
		if mw.RequireRun != nil {
			runs.Use(mw.RequireRun)
		}
		{
			runs.POST(common.PathEvents, c.Harness.ReportEvents())
			runs.GET("", c.Harness.RunStatus())
		}
	}

	public := v1.Group("")
	{
		public.GET(common.PathTerms+common.PathTermsCurrent, c.Auth.CurrentTerms())
		auth := public.Group(common.PathAuth)
		{
			auth.POST(common.PathRegister, c.Auth.Register())
			auth.POST(common.PathRegisterVerify, c.Auth.VerifyRegistration())
			auth.POST(common.PathRegisterCode, c.Auth.CheckRegistrationCode())
			auth.POST(common.PathLogin, c.Auth.Login())
			auth.POST(common.PathRefresh, c.Auth.Refresh())
			auth.POST(common.PathLogout, c.Auth.Logout())
			password := auth.Group(common.PathPassword)
			{
				password.POST(common.PathForgotPassword, c.Auth.ForgotPassword())
				password.POST(common.PathResetPassword, c.Auth.ResetPassword())
				password.POST(common.PathResetCode, c.Auth.CheckResetCode())
			}
		}
	}

	protected := v1.Group("", mw.Authenticate)
	{
		if c.Matrix != nil {
			protected.POST(common.PathMatrix+common.PathLoginToken, c.Matrix.LoginToken())
		}
		me := protected.Group(common.PathMe)
		{
			me.GET("", c.User.ViewProfile())
			me.PATCH("", c.User.EditProfile())
			me.PUT(common.PathAvatar, c.User.ReplaceAvatar())
			me.DELETE(common.PathAvatar, c.User.RemoveAvatar())
			me.PUT(common.PathPreferences, c.User.SavePreferences())
			me.PUT(common.PathSettings, c.User.SaveSettings())
			me.GET(common.PathTracking, c.TripRun.GetTrackingSettings())
			me.PUT(common.PathTracking, c.TripRun.SaveTrackingSettings())
			me.POST(common.PathPassword, c.Auth.ChangePassword())
			sessions := me.Group(common.PathSessions)
			{
				sessions.GET("", c.Auth.ListSessions())
				sessions.DELETE(common.PathSessionID, c.Auth.EndSession())
			}
		}
		users := protected.Group(common.PathUsers)
		{
			users.Handle(common.MethodQuery, common.PathSearch, c.Friends.SearchUsers())
		}
		friends := protected.Group(common.PathFriends)
		{
			friends.GET("", c.Friends.ListFriends())
			friends.DELETE(common.PathUserID, c.Friends.Unfriend())
			requests := friends.Group(common.PathRequests)
			{
				requests.GET("", c.Friends.ListFriendRequests())
				requests.POST("", c.Friends.SendFriendRequest())
				requests.DELETE(common.PathUserID, c.Friends.RevokeFriendRequest())
				requests.POST(common.PathUserID+common.PathAccept, c.Friends.AcceptFriendRequest())
				requests.POST(common.PathUserID+common.PathDecline, c.Friends.DeclineFriendRequest())
			}
		}
		protected.POST(common.PathUploadImages, c.Uploads.UploadImage())
		protected.GET(common.PathDestinations, c.Trip.ListDestinations())
		if c.Places != nil {
			protected.GET(common.PathMapPlaces, c.Places.ListPlaces())
		}
		trips := protected.Group(common.PathTrips)
		{
			trips.POST("", c.Trip.CreateTrip())
			trips.GET(common.PathTripID, c.Trip.GetTrip())
			trips.POST(common.PathQuick, c.Trip.QuickCreateTrip())
			trips.Handle(common.MethodQuery, "", c.Trip.ListTrips())
		}
		memberTrips := protected.Group(common.PathTrips + common.PathTripID)
		if mw.RequireTripRole != nil {
			memberTrips.Use(mw.RequireTripRole)
		}
		{
			if c.Group != nil {
				memberTrips.GET(common.PathMembers, c.Group.ListMembers())
				memberTrips.POST(common.PathLeave, c.Group.LeaveTrip())
			}
			deputy := memberTrips.Group("")
			if mw.RequireDeputy != nil {
				deputy.Use(mw.RequireDeputy)
			}
			{
				if c.Group != nil {
					deputy.PATCH("", c.Group.EditTrip())
					deputy.DELETE(common.PathMembers+common.PathUserID, c.Group.RemoveMember())
					deputy.POST(common.PathDeputy, c.Group.HandOverDeputy())
				}
				if c.Invites != nil {
					deputy.Handle(common.MethodQuery, common.PathInviteCandidates, c.Invites.Candidates())
					deputy.POST(common.PathInvitations, c.Invites.Invite())
					deputy.GET(common.PathInvitations, c.Invites.ListTripInvitations())
					deputy.POST(common.PathInviteLink, c.Invites.CreateLink())
					deputy.PATCH(common.PathInviteLink, c.Invites.ChangeLinkExpiry())
				}
			}
			leader := memberTrips.Group("")
			if mw.RequireLeader != nil {
				leader.Use(mw.RequireLeader)
			}
			{
				leader.POST(common.PathEnd, c.Trip.EndTrip())
				leader.POST(common.PathPlans+common.PathPlanID+common.PathFinalize, c.Plans.FinalizePlan())
				leader.POST(common.PathAdjustments+common.PathAdjustmentID+common.PathApply, c.TripRun.ApplyAdjustment())
				if c.Group != nil {
					leader.POST(common.PathArchive, c.Group.ArchiveTrip())
					leader.POST(common.PathMembers+common.PathUserID+common.PathRole, c.Group.ChangeRole())
					leader.POST(common.PathLeader, c.Group.HandOverLeader())
				}
			}
			if c.Matrix != nil && mw.RequireTripRole != nil {
				memberTrips.POST(common.PathMatrix+common.PathJoin, c.Matrix.JoinRoom())
			}
			if c.Requirements != nil {
				memberTrips.GET(common.PathRequirements, c.Requirements.DeclarationStatuses())
				memberTrips.PUT(common.PathRequirements+common.PathMe, c.Requirements.SaveDeclaration())
				memberTrips.GET(common.PathRequirements+common.PathMe, c.Requirements.GetDeclaration())
			}
			memberTrips.GET(common.PathSystemRequests, c.Requests.ListRequests())
			memberTrips.POST(common.PathSystemRequests, c.Requests.SendRequest())
			memberTrips.POST(common.PathSystemRequests+common.PathRequestID+common.PathCancel, c.Requests.CancelRequest())
			memberTrips.POST(common.PathSystemRequests+common.PathRequestID+common.PathRetry, c.Requests.RetryRequest())
			memberTrips.POST(common.PathPlans+common.PathSuggest, c.Plans.SuggestPlan())
			memberTrips.GET(common.PathPlanParameters, c.Plans.PlanParameters())
			memberTrips.GET(common.PathPlans, c.Plans.ListKeptPlans())
			memberTrips.GET(common.PathPlans+common.PathHistory, c.Plans.ListSuggestionHistory())
			memberTrips.GET(common.PathPlans+common.PathPlanID, c.Plans.GetPlan())
			memberTrips.GET(common.PathPlans+common.PathPlanID+common.PathPaths, c.Plans.GetPlanPaths())
			memberTrips.POST(common.PathPlans+common.PathPlanID+common.PathKeep, c.Plans.KeepPlan())
			memberTrips.POST(common.PathPlans+common.PathPlanID+common.PathTravel, c.Plans.ChangeTravel())
			memberTrips.POST(common.PathRidePrices, c.Plans.ReportRidePrice())
			memberTrips.Handle(common.MethodQuery, common.PathPlaces, c.Plans.SearchPlaces())
			memberTrips.DELETE(common.PathPlans+common.PathPlanID, c.Plans.DeletePlan())
			memberTrips.GET(common.PathOutline, c.Outlines.GetOutline())
			memberTrips.PUT(common.PathOutline, c.Outlines.SaveOutline())
			memberTrips.POST(common.PathOutline+common.PathConfirm, c.Outlines.ConfirmOutline())
			memberTrips.GET(common.PathLive, c.TripRun.Live())
			memberTrips.GET(common.PathItineraryICS, c.TripRun.ExportItinerary())
			memberTrips.Handle(common.MethodQuery, common.PathAdjustments+common.PathAlternatives, c.TripRun.Alternatives())
			memberTrips.POST(common.PathAdjustments, c.TripRun.Propose())
			memberTrips.POST(common.PathAdjustments+common.PathRest, c.Replans.ProposeRest())
			memberTrips.POST(common.PathAdjustments+common.PathAdjustmentID+common.PathPost, c.TripRun.PostAdjustment())
		}

		if c.Invites != nil {
			protected.GET(common.PathMe+common.PathInvitations, c.Invites.ListMyInvitations())
			invitations := protected.Group(common.PathInvitations)
			{
				invitations.GET(common.PathByToken+common.PathToken, c.Invites.Preview())
				invitations.POST(common.PathByToken+common.PathToken+common.PathAccept, c.Invites.AcceptByToken())
				invitations.POST(common.PathByToken+common.PathToken+common.PathDecline, c.Invites.DeclineByToken())
				invitations.POST(common.PathInviteID+common.PathAccept, c.Invites.Accept())
				invitations.POST(common.PathInviteID+common.PathDecline, c.Invites.Decline())
				invitations.POST(common.PathInviteID+common.PathRevoke, c.Invites.Revoke())
			}
		}

		// Agent routes take a run token only, never a user token: the middleware tier is
		// nested inside `protected` but ignores its auth and re-reads the header itself.
		agent := v1.Group(common.PathAgent)
		if mw.RequireRunTool != nil {
			agent.GET(common.PathFAQ, mw.RequireRunTool(middleware.AgentToolFAQ), c.Agent.FAQ())
			agent.POST(common.PathSuggestItinerary, mw.RequireRunTool(middleware.AgentToolSuggestItinerary), c.Agent.SuggestItinerary())
			agent.POST(common.PathDraftTrip, mw.RequireRunTool(middleware.AgentToolDraftTrip), c.Agent.DraftTrip())
			agent.GET(common.PathPlaces, mw.RequireRunTool(middleware.AgentToolSearchPlaces), c.Agent.SearchPlaces())
			agent.POST(common.PathAdjustItinerary, mw.RequireRunTool(middleware.AgentToolAdjustItinerary), c.TripRun.AgentAlternatives())
		}
		notifications := protected.Group(common.PathNotifications)
		{
			notifications.GET("", c.Notifications.ListNotifications())
			notifications.GET(common.PathNotificationUnreadCount, c.Notifications.UnreadNotificationCount())
			notifications.GET(common.PathNotificationStream, c.Notifications.StreamNotifications())
			notifications.POST(common.PathNotificationOpen, c.Notifications.OpenNotification())
			notifications.POST(common.PathNotificationReadByLink, c.Notifications.ReadNotificationsByLink())
		}
	}

	return r
}
