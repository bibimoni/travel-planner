package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type MatrixController struct {
	uc *usecase.MatrixUsecase
}

func NewMatrixController(uc *usecase.MatrixUsecase) *MatrixController {
	return &MatrixController{uc: uc}
}

type matrixTokenResponse struct {
	Token string `json:"token"`
}

type matrixRoomResponse struct {
	RoomID   string `json:"room_id"`
	ReadOnly bool   `json:"read_only"`
}

// LoginToken supports UC-05-0006 by signing a short-lived Matrix login JWT.
//
//	@Summary	Exchange the current application identity for a Matrix login token
//	@Tags		matrix
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=matrixTokenResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	503	{object}	response.ErrorBody	"UNAVAILABLE"
//	@Security	BearerAuth
//	@Router		/api/v1/matrix/login-token [post]
func (mc *MatrixController) LoginToken() gin.HandlerFunc {
	return Invoke(toLoginTokenInput, mc.uc.LoginToken, writeLoginToken)
}

// JoinRoom supports UC-05-0006 by letting a member into the trip's Matrix room; Matrix itself serves the history.
//
//	@Summary	Open the Matrix room of a trip
//	@Tags		matrix
//	@Produce	json
//	@Param		trip_id	path		string	true	"Trip id (UUID)"
//	@Success	200		{object}	response.OKBody{data=matrixRoomResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.trip_id: INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Failure	503		{object}	response.ErrorBody	"UNAVAILABLE"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/matrix/join [post]
func (mc *MatrixController) JoinRoom() gin.HandlerFunc {
	return Invoke(toGetTripInput, mc.uc.JoinRoom, writeMatrixRoom)
}

func toLoginTokenInput(c *gin.Context) (*string, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &principal.UserID, nil
}

func writeLoginToken(c *gin.Context, token *string) {
	c.Header(common.HeaderCacheControl, common.CacheControlNoStore)
	response.OK(c, matrixTokenResponse{Token: *token})
}

func writeMatrixRoom(c *gin.Context, room *usecase.MatrixRoom) {
	response.OK(c, matrixRoomResponse{RoomID: room.ID, ReadOnly: room.ReadOnly})
}
