package controller

import (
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
//	@Summary	Create a trip and become its Trưởng nhóm
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		body	body		createTripRequest	true	"Trip to create"
//	@Success	201		{object}	response.OKBody{data=tripResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.name: REQUIRED, TOO_LONG"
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

// AddMember implements nothing in the report yet: it is the temporary stand-in for
// slice 2's lời mời (UC-04-0001). The Trưởng nhóm only, by user id or e-mail.
//
//	@Summary		Add a member directly (temporary, replaced by lời mời)
//	@Description	Temporary: slice 2 replaces this endpoint with UC-04-0001 lời mời. No lời mời row and no notification are created.
//	@Tags			trips
//	@Accept			json
//	@Produce		json
//	@Param			trip_id	path		string				true	"Trip id (UUID)"
//	@Param			body	body		addMemberRequest	true	"Person to add, by user id or e-mail"
//	@Success		201		{object}	response.OKBody{data=memberResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure		404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure		409		{object}	response.ErrorBody	"CANNOT_ADD_MEMBER; TRIP_ENDED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: REQUIRED, INVALID_FORMAT; errors.email: INVALID"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/trips/{trip_id}/members [post]
func (tc *TripController) AddMember() gin.HandlerFunc {
	return Invoke(toAddMemberInput, tc.uc.AddMember, writeMember)
}

// ── Input: request → use-case input. Only shape checks here; business rules live in the use case.

type createTripRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type addMemberRequest struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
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
	return &usecase.CreateTripInput{CreatorID: principal.UserID, Name: req.Name, Description: req.Description}, nil
}

func toGetTripInput(c *gin.Context) (*usecase.GetTripInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.GetTripInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID)}, nil
}

func toAddMemberInput(c *gin.Context) (*usecase.AddMemberInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req addMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.AddMemberInput{
		TripID: c.Param(common.ParamTripID), UserID: principal.UserID,
		OtherUserID: req.UserID, Email: req.Email,
	}, nil
}

// ── Output: presenter. Decides the JSON shape; the use case never sees it.

type tripResponse struct {
	ID             string    `json:"id"`
	GroupID        string    `json:"group_id"`
	ConversationID string    `json:"conversation_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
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

func presentTrip(t model.Trip) tripResponse {
	return tripResponse{
		ID: t.ID, GroupID: t.GroupID, ConversationID: t.ConversationID,
		Name: t.Name, Description: t.Description, Status: string(t.Status), CreatedAt: t.CreatedAt,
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
	return func(c *gin.Context, out *usecase.TripOutput) { write(c, presentTrip(out.Trip)) }
}

func writeTripDetail(c *gin.Context, out *usecase.TripDetailOutput) {
	response.OK(c, tripDetailResponse{
		tripResponse: presentTrip(out.Trip), Role: string(out.Role), Members: presentMembers(out.Members),
	})
}

func writeMember(c *gin.Context, out *usecase.AddMemberOutput) {
	response.Created(c, presentMembers([]model.Member{out.Member})[0])
}
