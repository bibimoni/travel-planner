package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type GroupController struct{ uc usecase.GroupUsecase }

func NewGroupController(uc usecase.GroupUsecase) *GroupController { return &GroupController{uc: uc} }

// EditTrip implements UC-03-0001.
//
//	@Summary	Edit name, description, cover and days (Phó nhóm and up)
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string			true	"trip_id"
//	@Param		body	body		editTripRequest	true	"Request"
//	@Success	200		{object}	response.OKBody{data=tripDetailResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_EDIT_CONFLICT; TRIP_ARCHIVED; TRIP_DATES_LOCKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.name: REQUIRED, TOO_LONG; errors.start_date, errors.end_date: REQUIRED, INVALID_FORMAT; errors.end_date, errors.destination_id: INVALID"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id} [patch]
func (gc *GroupController) EditTrip() gin.HandlerFunc {
	return Invoke(toEditTripInput, gc.uc.EditTrip, writeTripDetail)
}

// ListMembers implements UC-03-0002.
//
//	@Summary	List members with their roles
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"trip_id"
//	@Success	200		{object}	response.OKBody{data=[]memberResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/members [get]
func (gc *GroupController) ListMembers() gin.HandlerFunc {
	return Invoke(toTripActionInput, gc.uc.ListMembers, writeMembers)
}

// LeaveTrip implements UC-03-0003.
//
//	@Summary	Leave the trip
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"trip_id"
//	@Success	200		{object}	response.OKBody{data=object}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"LEADER_MUST_HAND_OVER; LAST_MEMBER_MUST_ARCHIVE; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/leave [post]
func (gc *GroupController) LeaveTrip() gin.HandlerFunc {
	return InvokeNoContent(toTripActionInput, gc.uc.LeaveTrip, writeEmpty)
}

// RemoveMember implements UC-03-0004.
//
//	@Summary	Remove a member
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"trip_id"
//	@Param		user_id	path		string	true	"user_id"
//	@Success	200		{object}	response.OKBody{data=object}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; CANNOT_REMOVE_PEER; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; MEMBER_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/members/{user_id} [delete]
func (gc *GroupController) RemoveMember() gin.HandlerFunc {
	return InvokeNoContent(toMemberActionInput, gc.uc.RemoveMember, writeEmpty)
}

// ChangeRole implements UC-03-0005.
//
//	@Summary	Promote to Phó nhóm or demote
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string				true	"trip_id"
//	@Param		user_id	path		string				true	"user_id"
//	@Param		body	body		changeRoleRequest	true	"Request"
//	@Success	200		{object}	response.OKBody{data=[]memberResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; MEMBER_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.role: REQUIRED, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/members/{user_id}/role [post]
func (gc *GroupController) ChangeRole() gin.HandlerFunc {
	return Invoke(toChangeRoleInput, gc.uc.ChangeRole, writeMembers)
}

// HandOverLeader implements UC-03-0005 1.1.
//
//	@Summary	Swap roles with another member, making them Trưởng nhóm
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string			true	"trip_id"
//	@Param		body	body		handOverRequest	true	"Request"
//	@Success	200		{object}	response.OKBody{data=[]memberResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; MEMBER_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: REQUIRED, INVALID_FORMAT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/leader [post]
func (gc *GroupController) HandOverLeader() gin.HandlerFunc {
	return Invoke(toHandOverInput, gc.uc.HandOverLeader, writeMembers)
}

// HandOverDeputy implements UC-03-0005 1.2.
//
//	@Summary	Pass the caller's Phó nhóm role to an ordinary member
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string			true	"trip_id"
//	@Param		body	body		handOverRequest	true	"Request"
//	@Success	200		{object}	response.OKBody{data=[]memberResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; MEMBER_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: REQUIRED, INVALID_FORMAT, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/deputy [post]
func (gc *GroupController) HandOverDeputy() gin.HandlerFunc {
	return Invoke(toHandOverInput, gc.uc.HandOverDeputy, writeMembers)
}

// ArchiveTrip implements UC-03-0006.
//
//	@Summary	Archive an ended trip
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"trip_id"
//	@Success	200		{object}	response.OKBody{data=tripDetailResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_NOT_ENDED; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/archive [post]
func (gc *GroupController) ArchiveTrip() gin.HandlerFunc {
	return Invoke(toTripActionInput, gc.uc.ArchiveTrip, writeTripDetail)
}

type editTripRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	// CoverURL removes the cover when sent empty.
	CoverURL      *string `json:"cover_url"`
	DestinationID *string `json:"destination_id"`
	// StartDate and EndDate are YYYY-MM-DD; send both empty to remove the days.
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
	Revision  string  `json:"revision"`
}

type changeRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

type handOverRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

func toEditTripInput(c *gin.Context) (*usecase.EditTripInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req editTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.EditTripInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		Name: req.Name, Description: req.Description,
		CoverURL: req.CoverURL, DestinationID: req.DestinationID, Revision: req.Revision, StartDate: req.StartDate, EndDate: req.EndDate}, nil
}

func toMemberActionInput(c *gin.Context) (*usecase.MemberActionInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.MemberActionInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		TargetID: c.Param(common.ParamUserID)}, nil
}

func toChangeRoleInput(c *gin.Context) (*usecase.ChangeRoleInput, error) {
	member, err := toMemberActionInput(c)
	if err != nil {
		return nil, err
	}
	var req changeRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.ChangeRoleInput{MemberActionInput: *member, Role: req.Role}, nil
}

func toHandOverInput(c *gin.Context) (*usecase.MemberActionInput, error) {
	member, err := toMemberActionInput(c)
	if err != nil {
		return nil, err
	}
	var req handOverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	member.TargetID = req.UserID
	return member, nil
}

func writeMembers(c *gin.Context, out *usecase.ListMembersOutput) {
	response.OK(c, presentMembers(out.Members))
}

func writeEmpty(c *gin.Context) { response.OK(c, struct{}{}) }
