package router_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/router"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type fakeMembership map[string]model.MemberRole

func (f fakeMembership) TripRole(_ context.Context, _, userID string) (model.MemberRole, error) {
	if role, ok := f[userID]; ok {
		return role, nil
	}
	return "", model.ErrNotFound
}

// NFR-05/06: which rank passes the guards of each trip route. The use cases behind the
// handlers are empty, so any answer other than 403 or 404 means the guards let it through.
func TestTripRoleMatrix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	errorWriter := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = io.Discard // the recovered panics of the empty use cases
	t.Cleanup(func() { gin.DefaultErrorWriter = errorWriter })
	members := fakeMembership{"leader": model.MemberLeader, "deputy": model.MemberDeputy, "member": model.MemberTraveler}
	noop := func(*gin.Context) {}
	authenticate := func(c *gin.Context) {
		c.Request = c.Request.WithContext(model.WithPrincipal(c.Request.Context(), model.Principal{UserID: c.GetHeader("X-User")}))
	}
	engine := router.New(router.Middlewares{RequestLogger: noop, CORS: noop, Authenticate: authenticate,
		RequireTripRole: middleware.RequireMember(members),
		RequireDeputy:   middleware.RequireTripRole(members, model.MemberDeputy),
		RequireLeader:   middleware.RequireTripRole(members, model.MemberLeader),
	}, matrixControllers(), nil)
	rank := map[string]int{"outsider": 0, "member": 1, "deputy": 2, "leader": 3}
	routes := []struct {
		method, path string
		min          int
	}{
		{http.MethodGet, "/members", 1},
		{http.MethodPost, "/leave", 1},
		{http.MethodGet, "/live", 1},
		{http.MethodGet, "/outline", 1},
		{http.MethodPut, "/outline", 1},
		{http.MethodPost, "/outline/confirm", 1},
		{http.MethodGet, "/plans/history", 1},
		{http.MethodGet, "/itinerary.ics", 1},
		{http.MethodPost, "/adjustments/a/post", 1},
		{http.MethodPost, "/plans/p/travel", 1},
		{http.MethodGet, "/plans/p/paths", 1},
		{http.MethodPost, "/adjustments/rest", 1},
		{"QUERY", "/places", 1},
		{http.MethodPost, "/ride-prices", 1},
		{http.MethodPatch, "", 2},
		{http.MethodDelete, "/members/u", 2},
		{"QUERY", "/invite-candidates", 2},
		{http.MethodPost, "/invitations", 2},
		{http.MethodGet, "/invitations", 2},
		{http.MethodPost, "/invite-link", 2},
		{http.MethodPatch, "/invite-link", 2},
		{http.MethodPost, "/end", 3},
		{http.MethodPost, "/plans/p/finalize", 3},
		{http.MethodPost, "/adjustments/a/apply", 3},
		{http.MethodPost, "/archive", 3},
		{http.MethodPost, "/members/u/role", 3},
		{http.MethodPost, "/leader", 3},
		{http.MethodPost, "/deputy", 2},
	}
	for _, route := range routes {
		for user, have := range rank {
			request := httptest.NewRequest(route.method, "/api/v1/trips/t"+route.path, nil)
			request.Header.Set("X-User", user)
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)
			name := route.method + " " + route.path + " as " + user
			switch {
			case have == 0:
				assert.Equal(t, http.StatusNotFound, recorder.Code, name)
			case have < route.min:
				assert.Equal(t, http.StatusForbidden, recorder.Code, name)
			default:
				assert.NotContains(t, []int{http.StatusForbidden, http.StatusNotFound}, recorder.Code, name)
			}
		}
	}
}

func matrixControllers() router.Controllers {
	return router.Controllers{
		Health: controller.NewHealthController(okPinger{}), Auth: controller.NewAuthController(stubAuth{}, false),
		User:    controller.NewUserController(controller.UserControllerOptions{Usecase: stubUsers{}}),
		Friends: controller.NewFriendController(stubFriends{}), Trip: controller.NewTripController(stubTrips{}),
		Uploads: controller.NewUploadController(usecase.NewUploadUsecase(nil), 0, 0),
		// Never called: the request stops at the guard under test.
		Group:    controller.NewGroupController(usecase.NewGroupUsecase(nil, nil, nil, nil, nil, nil, nil)),
		Invites:  controller.NewInviteController(usecase.NewInviteUsecase(nil, nil, nil, nil, nil, nil, nil, usecase.InviteUsecaseConfig{})),
		Requests: controller.NewSystemRequestController(controller.SystemRequestControllerOptions{Usecase: stubRequests{}}),
		Plans:    controller.NewPlanController(stubPlans{}), Agent: controller.NewAgentController(stubAgent{}),
		Replans:       controller.NewReplanController(usecase.NewReplanUsecase(stubPlans{}, nil, usecase.ReplanConfig{})),
		TripRun:       controller.NewTripRunController(usecase.NewTripRunUsecase(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)),
		Outlines:      controller.NewOutlineController(usecase.NewOutlineUsecase(nil, nil, nil)),
		Notifications: controller.NewNotificationController(controller.NotificationControllerOptions{Usecase: usecase.NewNotificationUsecase(nil, usecase.NotificationConfig{})}),
	}
}
