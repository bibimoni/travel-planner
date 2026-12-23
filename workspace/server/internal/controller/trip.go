package controller

import (
	"errors"
	"io"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type TripController struct {
	uc usecase.TripUsecase
}

func NewTripController(uc usecase.TripUsecase) *TripController {
	return &TripController{uc: uc}
}

// CreateTrip implements UC-05-0002.
//
//	@Summary	Create a trip, become its Trưởng nhóm and invite the picked people
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		body	body		createTripRequest	true	"Trip to create"
//	@Success	201		{object}	response.OKBody{data=tripResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.name: REQUIRED, TOO_LONG; errors.invitee_ids: REQUIRED, INVALID_FORMAT, INVALID; errors.start_date, errors.end_date: REQUIRED, INVALID_FORMAT, INVALID"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Failure	503		{object}	response.ErrorBody	"UNAVAILABLE"
//	@Security	BearerAuth
//	@Router		/api/v1/trips [post]
func (tc *TripController) CreateTrip() gin.HandlerFunc {
	return Invoke(toCreateTripInput, tc.uc.CreateTrip, writeTrip(response.Created))
}

// GetTrip implements UC-05-0003.
//
//	@Summary	Get a trip with its members and the caller's role
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=tripDetailResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id} [get]
func (tc *TripController) GetTrip() gin.HandlerFunc {
	return Invoke(toGetTripInput, tc.uc.GetTrip, writeTripDetail)
}

// QuickCreateTrip implements UC-05-0001.
//
//	@Summary		Create a trip from the home input
//	@Description	200 with existing=true when the text matches the name of one of the caller's trips; send create_anyway to create regardless. The client then sends the text as the first system request.
//	@Tags			trips
//	@Accept			json
//	@Produce		json
//	@Param			body	body		quickCreateRequest	true	"What was typed; idea is accepted for prompt"
//	@Success		200		{object}	response.OKBody{data=quickTripResponse}
//	@Success		201		{object}	response.OKBody{data=quickTripResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.prompt: REQUIRED"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Failure		503		{object}	response.ErrorBody	"UNAVAILABLE"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/quick [post]
func (tc *TripController) QuickCreateTrip() gin.HandlerFunc {
	return Invoke(toQuickCreateInput, tc.uc.QuickCreateTrip, writeQuickTrip)
}

// ListDestinations lists the điểm đến and their hotels so a member can choose one.
//
//	@Summary	List the destinations and their hotels
//	@Tags		trips
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=[]destinationResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/destinations [get]
func (tc *TripController) ListDestinations() gin.HandlerFunc {
	return Invoke(toListDestinationsInput, tc.uc.ListDestinations, writeDestinations)
}

func toListDestinationsInput(c *gin.Context) (*usecase.ListDestinationsInput, error) {
	return &usecase.ListDestinationsInput{}, nil
}

func writeDestinations(c *gin.Context, out *usecase.ListDestinationsOutput) {
	presented := make([]destinationResponse, 0, len(out.Choices))
	for _, choice := range out.Choices {
		hotels := make([]destinationHotelResponse, 0, len(choice.Hotels))
		for _, hotel := range choice.Hotels {
			hotels = append(hotels, destinationHotelResponse{ID: hotel.ID, Name: hotel.Name})
		}
		presented = append(presented, destinationResponse{
			ID: choice.Destination.ID, Name: choice.Destination.Name, Province: choice.Destination.Province,
			HotelPlaceID: choice.Destination.HotelPlaceID, Hotels: hotels,
		})
	}
	response.OK(c, presented)
}

// ListTrips implements UC-05-0003.
//
//	@Summary		List the caller's trips
//	@Description	The wire method is QUERY (RFC 10008); GET is only a documentation stand-in because Swagger 2.0 has no QUERY method. The body is optional.
//	@Tags			trips
//	@Accept			json
//	@Produce		json
//	@Param			body	body		listTripsRequest	false	"Filters"
//	@Success		200		{object}	response.OKBody{data=[]tripSummaryResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.state: NOT_ALLOWED"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips [get]
func (tc *TripController) ListTrips() gin.HandlerFunc {
	return Invoke(toListTripsInput, tc.uc.ListTrips, writeTripList)
}

// EndTrip implements UC-08-0006.
//
//	@Summary	End a trip in any state; its pending adjustment proposals expire
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=tripDetailResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/end [post]
func (tc *TripController) EndTrip() gin.HandlerFunc {
	return Invoke(toTripActionInput, tc.uc.EndTrip, writeTripDetail)
}

type quickCreateRequest struct {
	Prompt string `json:"prompt"`
	// Idea is the name the web app's home input already sends.
	Idea         string `json:"idea"`
	CreateAnyway bool   `json:"create_anyway"`
}

type listTripsRequest struct {
	State string `json:"state"`
	Q     string `json:"q"`
}

type quickTripResponse struct {
	tripResponse
	Existing bool `json:"existing"`
}

type tripSummaryResponse struct {
	tripResponse
	Role        string `json:"role"`
	MemberCount int    `json:"member_count"`
}

func toQuickCreateInput(c *gin.Context) (*usecase.QuickCreateTripInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req quickCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	if req.Prompt == "" {
		req.Prompt = req.Idea
	}
	return &usecase.QuickCreateTripInput{CreatorID: principal.UserID, Prompt: req.Prompt, CreateAnyway: req.CreateAnyway}, nil
}

func toListTripsInput(c *gin.Context) (*usecase.ListTripsInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req listTripsRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return &usecase.ListTripsInput{UserID: principal.UserID, State: req.State, Keyword: req.Q}, nil
}

func toTripActionInput(c *gin.Context) (*usecase.TripActionInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.TripActionInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID)}, nil
}

func writeQuickTrip(c *gin.Context, out *usecase.QuickCreateTripOutput) {
	body := quickTripResponse{tripResponse: presentTrip(out.Trip), Existing: out.Existing}
	if out.Existing {
		response.OK(c, body)
		return
	}
	response.Created(c, body)
}

func writeTripList(c *gin.Context, out *usecase.ListTripsOutput) {
	trips := make([]tripSummaryResponse, 0, len(out.Trips))
	for _, t := range out.Trips {
		trips = append(trips, tripSummaryResponse{tripResponse: presentTrip(t.Trip), Role: string(t.Role), MemberCount: t.MemberCount})
	}
	response.OK(c, trips)
}

// ── Input: request → use-case input. Only shape checks here; business rules live in the use case.

type createTripRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	// CoverURL is what POST /uploads/images returned.
	CoverURL   string   `json:"cover_url"`
	InviteeIDs []string `json:"invitee_ids"`
	// StartDate and EndDate are YYYY-MM-DD; send both or neither.
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
	// DestinationID optionally names the điểm đến the trip stays in.
	DestinationID string `json:"destination_id"`
}

func toCreateTripInput(c *gin.Context) (*usecase.CreateTripInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req createTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.CreateTripInput{CreatorID: principal.UserID, Name: req.Name, Description: req.Description,
		InviteeIDs: req.InviteeIDs, CoverURL: req.CoverURL,
		StartDate: deref(req.StartDate), EndDate: deref(req.EndDate), DestinationID: req.DestinationID}, nil
}

func toGetTripInput(c *gin.Context) (*usecase.GetTripInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.GetTripInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID)}, nil
}

// ── Output: presenter. Decides the JSON shape; the use case never sees it.

type tripResponse struct {
	ID             string    `json:"id"`
	GroupID        string    `json:"group_id"`
	ConversationID string    `json:"conversation_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	Archived       bool      `json:"archived"`
	StartDate      string    `json:"start_date,omitempty"`
	EndDate        string    `json:"end_date,omitempty"`
	// ScheduleID is the phương án the trip follows, absent until one is chốt.
	ScheduleID    string `json:"schedule_id,omitempty"`
	DestinationID string `json:"destination_id,omitempty"`
	// Revision is sent back with an edit so a newer change is not overwritten.
	Revision string `json:"revision"`
}

type createdTripResponse struct {
	tripResponse
	Invitations *inviteResultResponse `json:"invitations,omitempty"`
}

type memberResponse struct {
	UserID      string    `json:"user_id"`
	DisplayName string    `json:"display_name"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}

type tripDetailResponse struct {
	tripResponse
	Role    string           `json:"role"`
	Members []memberResponse `json:"members"`
}

type destinationHotelResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type destinationResponse struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	Province     string                     `json:"province"`
	HotelPlaceID string                     `json:"hotel_place_id,omitempty"`
	Hotels       []destinationHotelResponse `json:"hotels"`
}

func presentTrip(t model.Trip) tripResponse {
	return tripResponse{
		ID: t.ID, GroupID: t.GroupID, ConversationID: t.ConversationID,
		Name: t.Name, Description: t.Description, CoverURL: t.CoverURL, Status: string(t.Status), CreatedAt: t.CreatedAt,
		Archived: t.ArchivedAt != nil, Revision: t.Revision(),
		StartDate: day(t.StartDate), EndDate: day(t.EndDate), ScheduleID: t.ScheduleID,
		DestinationID: t.DestinationID,
	}
}

func presentMembers(members []model.Member) []memberResponse {
	presented := make([]memberResponse, 0, len(members))
	for _, member := range members {
		presented = append(presented, memberResponse{
			UserID: member.UserID, DisplayName: member.DisplayName, AvatarURL: member.AvatarURL,
			Role: string(member.Role), JoinedAt: member.JoinedAt,
		})
	}
	return presented
}

func writeTrip(write func(*gin.Context, any)) func(*gin.Context, *usecase.TripOutput) {
	return func(c *gin.Context, out *usecase.TripOutput) {
		created := createdTripResponse{tripResponse: presentTrip(out.Trip)}
		if out.Invitations != nil {
			result := presentInviteResult(*out.Invitations)
			created.Invitations = &result
		}
		write(c, created)
	}
}

func writeTripDetail(c *gin.Context, out *usecase.TripDetailOutput) {
	response.OK(c, tripDetailResponse{
		tripResponse: presentTrip(out.Trip), Role: string(out.Role), Members: presentMembers(out.Members),
	})
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func day(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.DateOnly)
}
