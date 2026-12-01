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
//	@Summary	Create a trip
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		body	body		createTripRequest	true	"Trip to create"
//	@Success	201		{object}	response.OKBody{data=tripResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.name: REQUIRED, TOO_LONG"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/trips [post]
func (tc *TripController) CreateTrip() gin.HandlerFunc {
	return Invoke(toCreateTripInput, tc.uc.CreateTrip, writeTrip(response.Created))
}

// GetTrip implements UC-05-0003.
//
//	@Summary	Get a trip
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=tripResponse}
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/trips/{trip_id} [get]
func (tc *TripController) GetTrip() gin.HandlerFunc {
	return Invoke(toGetTripInput, tc.uc.GetTrip, writeTrip(response.OK))
}

// ── Input: request → use-case input. Only shape checks here; business rules live in the use case.

type createTripRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func toCreateTripInput(c *gin.Context) (*usecase.CreateTripInput, error) {
	var req createTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.CreateTripInput{Name: req.Name, Description: req.Description}, nil
}

func toGetTripInput(c *gin.Context) (*usecase.GetTripInput, error) {
	return &usecase.GetTripInput{TripID: c.Param(common.ParamTripID)}, nil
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

func presentTrip(t model.Trip) tripResponse {
	return tripResponse{
		ID: t.ID, GroupID: t.GroupID, ConversationID: t.ConversationID,
		Name: t.Name, Description: t.Description, Status: string(t.Status), CreatedAt: t.CreatedAt,
	}
}

func writeTrip(write func(*gin.Context, any)) func(*gin.Context, *usecase.TripOutput) {
	return func(c *gin.Context, out *usecase.TripOutput) { write(c, presentTrip(out.Trip)) }
}
