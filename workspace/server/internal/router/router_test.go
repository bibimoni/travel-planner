package router_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/bibimoni/travel-planner/workspace/server/docs"
	"github.com/bibimoni/travel-planner/workspace/server/internal/controller"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/router"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type okPinger struct{}

func (okPinger) Ping(context.Context) error { return nil }

type stubAuth struct{}

func (stubAuth) CurrentTerms(context.Context, *usecase.CurrentTermsInput) (*usecase.CurrentTermsOutput, error) {
	return &usecase.CurrentTermsOutput{}, nil
}

func (stubAuth) Register(context.Context, *usecase.RegisterInput) error { return nil }

func (stubAuth) VerifyRegistration(context.Context, *usecase.RegisterVerifyInput) (*usecase.AuthOutput, error) {
	return &usecase.AuthOutput{}, nil
}

func (stubAuth) Login(context.Context, *usecase.LoginInput) (*usecase.AuthOutput, error) {
	return &usecase.AuthOutput{}, nil
}

func (stubAuth) Refresh(context.Context, *usecase.RefreshInput) (*usecase.AuthOutput, error) {
	return &usecase.AuthOutput{}, nil
}

func (stubAuth) Logout(context.Context, *usecase.LogoutInput) error { return nil }
func (stubAuth) RunPasswordResetWorker(context.Context) error       { return nil }
func (stubAuth) Close()                                             {}
func (stubAuth) ForgotPassword(context.Context, *usecase.ForgotPasswordInput) error {
	return nil
}
func (stubAuth) ResetPassword(context.Context, *usecase.ResetPasswordInput) error {
	return nil
}
func (stubAuth) CheckRegistrationCode(context.Context, *usecase.CodeCheckInput) error {
	return nil
}
func (stubAuth) CheckResetCode(context.Context, *usecase.CodeCheckInput) error { return nil }
func (stubAuth) ChangePassword(context.Context, *usecase.ChangePasswordInput) error {
	return nil
}
func (stubAuth) ListSessions(context.Context, *usecase.SessionListInput) (*usecase.SessionListOutput, error) {
	return &usecase.SessionListOutput{}, nil
}
func (stubAuth) EndSession(context.Context, *usecase.SessionEndInput) error { return nil }

type stubUsers struct{}

func (stubUsers) ViewProfile(context.Context, *usecase.UserProfileInput) (*usecase.UserProfileOutput, error) {
	return &usecase.UserProfileOutput{}, nil
}
func (stubUsers) EditProfile(context.Context, *usecase.UserProfileEditInput) (*usecase.UserProfileOutput, error) {
	return &usecase.UserProfileOutput{}, nil
}
func (stubUsers) ReplaceAvatar(context.Context, *usecase.UserAvatarInput) (*usecase.UserProfileOutput, error) {
	return &usecase.UserProfileOutput{}, nil
}
func (stubUsers) RemoveAvatar(context.Context, *usecase.UserProfileInput) (*usecase.UserProfileOutput, error) {
	return &usecase.UserProfileOutput{}, nil
}
func (stubUsers) SavePreferences(context.Context, *usecase.PreferenceInput) (*usecase.PreferenceOutput, error) {
	return &usecase.PreferenceOutput{}, nil
}
func (stubUsers) SaveSettings(context.Context, *usecase.SettingsInput) (*usecase.SettingsOutput, error) {
	return &usecase.SettingsOutput{}, nil
}

type stubTrips struct{ usecase.TripUsecase }

func (stubTrips) CreateTrip(context.Context, *usecase.CreateTripInput) (*usecase.TripOutput, error) {
	return nil, nil
}

func (stubTrips) GetTrip(context.Context, *usecase.GetTripInput) (*usecase.TripDetailOutput, error) {
	return nil, nil
}

type stubRequests struct{}

func (stubRequests) Send(context.Context, *usecase.SendRequestInput) (*usecase.RequestStream, error) {
	return nil, nil
}
func (stubRequests) Cancel(context.Context, *usecase.CancelRequestInput) (*usecase.CancelRequestOutput, error) {
	return nil, nil
}
func (stubRequests) Retry(context.Context, *usecase.RetryRequestInput) (*usecase.RetryRequestOutput, error) {
	return nil, nil
}
func (stubRequests) List(context.Context, *usecase.ListRequestsInput) (*usecase.ListRequestsOutput, error) {
	return nil, nil
}
func (stubRequests) Claim(context.Context) (*usecase.ClaimOutput, error) {
	return &usecase.ClaimOutput{}, nil
}
func (stubRequests) ReportEvents(context.Context, *usecase.EventsInput) error {
	return nil
}
func (stubRequests) RunStatus(context.Context, *usecase.RunStatusInput) (*usecase.RunStatusOutput, error) {
	return &usecase.RunStatusOutput{}, nil
}

type stubAgent struct{}

func (stubAgent) FAQ(context.Context, *usecase.AgentFAQInput) (*usecase.AgentFAQOutput, error) {
	return nil, nil
}

func (stubAgent) SearchPlaces(context.Context, *usecase.AgentPlacesInput) (*usecase.AgentPlacesOutput, error) {
	return &usecase.AgentPlacesOutput{}, nil
}

func (stubAgent) DraftTrip(context.Context, *usecase.AgentDraftInput) (*usecase.AgentDraftOutput, error) {
	return &usecase.AgentDraftOutput{}, nil
}

func (stubAgent) SuggestItinerary(context.Context, *usecase.AgentSuggestInput) (*usecase.AgentSuggestOutput, error) {
	return nil, nil
}

type stubPlans struct{}

func (stubPlans) MemberDeparted(context.Context, model.Trip, string) {}

func (stubPlans) Finalize(context.Context, *usecase.GetPlanInput) (*usecase.TripOutput, error) {
	return nil, nil
}

func (stubPlans) ChangeTravel(context.Context, *usecase.ChangeTravelInput) (*usecase.PlanOutput, error) {
	return &usecase.PlanOutput{}, nil
}

func (stubPlans) ReportRidePrice(context.Context, *usecase.RidePriceInput) (*usecase.RideAdvice, error) {
	return &usecase.RideAdvice{}, nil
}

func (stubPlans) SearchPlaces(context.Context, *usecase.SearchPlacesInput) (*usecase.SearchPlacesOutput, error) {
	return &usecase.SearchPlacesOutput{}, nil
}

func (stubPlans) Paths(context.Context, *usecase.GetPlanInput) (*usecase.PlanPathsOutput, error) {
	return &usecase.PlanPathsOutput{}, nil
}

func (stubPlans) Delete(context.Context, *usecase.GetPlanInput) error { return nil }

func (stubPlans) Suggest(context.Context, *usecase.SuggestPlanInput) (*usecase.PlanOutput, error) {
	return nil, nil
}

func (stubPlans) Parameters(context.Context, *usecase.PlanParametersInput) (*usecase.PlanParametersOutput, error) {
	return &usecase.PlanParametersOutput{}, nil
}

func (stubPlans) Keep(context.Context, *usecase.KeepPlanInput) (*usecase.PlanOutput, error) {
	return nil, nil
}

func (stubPlans) ListKept(context.Context, *usecase.ListPlansInput) (*usecase.ListPlansOutput, error) {
	return nil, nil
}

func (stubPlans) Get(context.Context, *usecase.GetPlanInput) (*usecase.PlanOutput, error) {
	return nil, nil
}

func (stubPlans) History(context.Context, *usecase.ListPlansInput) (*usecase.PlanHistoryOutput, error) {
	return nil, nil
}

type stubNotifications struct{}

func (stubNotifications) ListNotifications(context.Context, *usecase.NotificationListInput) (*usecase.NotificationListOutput, error) {
	return &usecase.NotificationListOutput{}, nil
}
func (stubNotifications) UnreadNotificationCount(context.Context, *usecase.NotificationUserInput) (*usecase.NotificationCountOutput, error) {
	return &usecase.NotificationCountOutput{}, nil
}
func (stubNotifications) OpenNotification(context.Context, *usecase.NotificationOpenInput) (*usecase.NotificationOpenOutput, error) {
	return &usecase.NotificationOpenOutput{}, nil
}
func (stubNotifications) ReadNotificationsByLink(context.Context, *usecase.NotificationLinkInput) (*usecase.NotificationCountOutput, error) {
	return &usecase.NotificationCountOutput{}, nil
}
func (stubNotifications) StreamNotifications(context.Context, *usecase.NotificationUserInput) (<-chan model.Notification, error) {
	return nil, nil
}

type stubFriends struct{}

func (stubFriends) SearchUsers(context.Context, *usecase.FriendSearchInput) (*usecase.FriendSearchOutput, error) {
	return &usecase.FriendSearchOutput{}, nil
}
func (stubFriends) SendFriendRequest(context.Context, *usecase.FriendPairInput) (*usecase.FriendRequestOutput, error) {
	return &usecase.FriendRequestOutput{}, nil
}
func (stubFriends) AcceptFriendRequest(context.Context, *usecase.FriendPairInput) (*usecase.FriendOutput, error) {
	return &usecase.FriendOutput{}, nil
}
func (stubFriends) DeclineFriendRequest(context.Context, *usecase.FriendPairInput) (*usecase.FriendMutationOutput, error) {
	return &usecase.FriendMutationOutput{}, nil
}
func (stubFriends) RevokeFriendRequest(context.Context, *usecase.FriendPairInput) (*usecase.FriendMutationOutput, error) {
	return &usecase.FriendMutationOutput{}, nil
}
func (stubFriends) Unfriend(context.Context, *usecase.FriendPairInput) (*usecase.FriendMutationOutput, error) {
	return &usecase.FriendMutationOutput{}, nil
}
func (stubFriends) ListFriends(context.Context, *usecase.FriendListInput) (*usecase.FriendListOutput, error) {
	return &usecase.FriendListOutput{}, nil
}
func (stubFriends) ListFriendRequests(context.Context, *usecase.FriendListInput) (*usecase.FriendRequestsOutput, error) {
	return &usecase.FriendRequestsOutput{}, nil
}

func get(docs router.Docs, path string) int {
	gin.SetMode(gin.TestMode)
	noop := func(c *gin.Context) {}
	r := router.New(
		router.Middlewares{RequestLogger: noop, CORS: noop, Authenticate: noop},
		router.Controllers{
			Health:  controller.NewHealthController(okPinger{}),
			Uploads: controller.NewUploadController(usecase.NewUploadUsecase(nil), 0, 0),
			Auth:    controller.NewAuthController(stubAuth{}, false),
			User: controller.NewUserController(controller.UserControllerOptions{
				Usecase: stubUsers{}, AvatarMaxSize: 5 << 20, AvatarMultipartOverhead: 64 << 10,
			}),
			Friends:  controller.NewFriendController(stubFriends{}),
			Trip:     controller.NewTripController(stubTrips{}),
			Requests: controller.NewSystemRequestController(controller.SystemRequestControllerOptions{Usecase: stubRequests{}, HeartbeatInterval: time.Second}),
			Agent:    controller.NewAgentController(stubAgent{}),
			Harness:  controller.NewHarnessController(stubRequests{}),
			Plans:    controller.NewPlanController(stubPlans{}),
			Replans:  controller.NewReplanController(usecase.NewReplanUsecase(stubPlans{}, nil, usecase.ReplanConfig{})),
			TripRun:  controller.NewTripRunController(usecase.NewTripRunUsecase(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)),
			Outlines: controller.NewOutlineController(usecase.NewOutlineUsecase(nil, nil, nil)),
			Notifications: controller.NewNotificationController(controller.NotificationControllerOptions{
				Usecase: stubNotifications{}, HeartbeatInterval: time.Second,
			}),
		},
		docs,
	)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func TestSwaggerOnlyWhenEnabled(t *testing.T) {
	assert.Equal(t, http.StatusOK, get(router.Docs(ginSwagger.WrapHandler(swaggerFiles.Handler)), "/swagger/doc.json"))
	assert.Equal(t, http.StatusNotFound, get(nil, "/swagger/doc.json"))
}
