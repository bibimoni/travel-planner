package controller

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type FriendController struct{ uc usecase.FriendUsecase }

func NewFriendController(uc usecase.FriendUsecase) *FriendController {
	return &FriendController{uc: uc}
}

// SearchUsers implements UC-02-0004.
//
//	@Summary		Search traveler accounts and their relationship to the caller (wire method: QUERY)
//	@Description	The wire method is QUERY (RFC 10008); GET is only a documentation stand-in because Swagger 2.0 has no QUERY method.
//	@Tags			friends
//	@Accept			json
//	@Produce		json
//	@Param			body	body		friendSearchRequest	true	"Exact, case-insensitive e-mail search"
//	@Success		200		{object}	response.OKBody{data=[]friendUserSearchResponse}
//	@Failure		400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure		401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure		403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure		422		{object}	response.ErrorBody	"INVALID_INPUT; errors.q: REQUIRED, TOO_LONG"
//	@Failure		500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security		BearerAuth
//	@Router			/api/v1/users/search [get]
func (fc *FriendController) SearchUsers() gin.HandlerFunc {
	return Invoke(toFriendSearchInput, fc.uc.SearchUsers, writeFriendSearch)
}

// SendFriendRequest implements UC-02-0004.
//
//	@Summary	Send a pending friend request and notify its recipient
//	@Tags		friends
//	@Accept		json
//	@Produce	json
//	@Param		body	body		friendSendRequest	true	"Recipient account"
//	@Success	201		{object}	response.OKBody{data=friendRequestResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"ALREADY_FRIENDS; FRIEND_REQUEST_PENDING"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: REQUIRED, INVALID_FORMAT, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends/requests [post]
func (fc *FriendController) SendFriendRequest() gin.HandlerFunc {
	return Invoke(toFriendSendInput, fc.uc.SendFriendRequest, writeFriendRequest)
}

// AcceptFriendRequest implements UC-02-0005.
//
//	@Summary	Accept a received friend request and notify its sender
//	@Tags		friends
//	@Produce	json
//	@Param		user_id	path		string	true	"Original sender account id (UUID)"
//	@Success	200		{object}	response.OKBody{data=friendResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"FRIEND_REQUEST_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"ALREADY_FRIENDS"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: INVALID_FORMAT, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends/requests/{user_id}/accept [post]
func (fc *FriendController) AcceptFriendRequest() gin.HandlerFunc {
	return Invoke(toFriendPairInput, fc.uc.AcceptFriendRequest, writeFriend)
}

// DeclineFriendRequest implements UC-02-0005 alternative flow 2.1.
//
//	@Summary	Delete a received friend request without notifying its sender
//	@Tags		friends
//	@Produce	json
//	@Param		user_id	path		string	true	"Original sender account id (UUID)"
//	@Success	200		{object}	response.OKBody
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"FRIEND_REQUEST_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: INVALID_FORMAT, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends/requests/{user_id}/decline [post]
func (fc *FriendController) DeclineFriendRequest() gin.HandlerFunc {
	return Invoke(toFriendPairInput, fc.uc.DeclineFriendRequest, writeFriendMutation)
}

// RevokeFriendRequest implements UC-02-0008.
//
//	@Summary	Delete a sent pending friend request
//	@Tags		friends
//	@Produce	json
//	@Param		user_id	path		string	true	"Recipient account id (UUID)"
//	@Success	200		{object}	response.OKBody
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"FRIEND_REQUEST_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"ALREADY_FRIENDS"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: INVALID_FORMAT, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends/requests/{user_id} [delete]
func (fc *FriendController) RevokeFriendRequest() gin.HandlerFunc {
	return Invoke(toFriendPairInput, fc.uc.RevokeFriendRequest, writeFriendMutation)
}

// ListFriends implements UC-02-0007.
//
//	@Summary	List only the caller's friends, newest first
//	@Tags		friends
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=[]friendResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends [get]
func (fc *FriendController) ListFriends() gin.HandlerFunc {
	return Invoke(toFriendListInput, fc.uc.ListFriends, writeFriendList)
}

// ListFriendRequests implements UC-02-0007.
//
//	@Summary	List the caller's sent and received pending requests
//	@Tags		friends
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=friendRequestsResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends/requests [get]
func (fc *FriendController) ListFriendRequests() gin.HandlerFunc {
	return Invoke(toFriendListInput, fc.uc.ListFriendRequests, writeFriendRequests)
}

// Unfriend implements UC-02-0006.
//
//	@Summary	End a friendship without changing shared trips or memberships
//	@Tags		friends
//	@Produce	json
//	@Param		user_id	path		string	true	"Friend account id (UUID)"
//	@Success	200		{object}	response.OKBody
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_id: INVALID_FORMAT, NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/friends/{user_id} [delete]
func (fc *FriendController) Unfriend() gin.HandlerFunc {
	return Invoke(toFriendPairInput, fc.uc.Unfriend, writeFriendMutation)
}

type friendSearchRequest struct {
	Query string `json:"q" binding:"required"`
}

type friendSendRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

func toFriendSearchInput(c *gin.Context) (*usecase.FriendSearchInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request friendSearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.FriendSearchInput{UserID: principal.UserID, Query: request.Query}, nil
}

func toFriendSendInput(c *gin.Context) (*usecase.FriendPairInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request friendSendRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.FriendPairInput{UserID: principal.UserID, OtherUserID: request.UserID}, nil
}

func toFriendPairInput(c *gin.Context) (*usecase.FriendPairInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.FriendPairInput{UserID: principal.UserID, OtherUserID: c.Param(common.ParamUserID)}, nil
}

func toFriendListInput(c *gin.Context) (*usecase.FriendListInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.FriendListInput{UserID: principal.UserID}, nil
}

type friendUserResponse struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
}

type friendSearchUserResponse struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
}

type friendUserSearchResponse struct {
	User     friendSearchUserResponse `json:"user"`
	Relation string                   `json:"relation"`
}

type friendResponse struct {
	User  friendUserResponse `json:"user"`
	Since time.Time          `json:"since"`
}

type friendRequestResponse struct {
	User        friendUserResponse `json:"user"`
	RequestedAt time.Time          `json:"requested_at"`
}

type friendRequestsResponse struct {
	Sent     []friendRequestResponse `json:"sent"`
	Received []friendRequestResponse `json:"received"`
}

func presentFriendUser(user model.User) friendUserResponse {
	return friendUserResponse{ID: user.ID, DisplayName: user.DisplayName, AvatarURL: user.AvatarURL}
}

func presentFriendRequests(requests []model.FriendRequest) []friendRequestResponse {
	result := make([]friendRequestResponse, 0, len(requests))
	for _, request := range requests {
		result = append(result, friendRequestResponse{User: presentFriendUser(request.User), RequestedAt: request.RequestedAt})
	}
	return result
}

func writeFriendMutation(c *gin.Context, _ *usecase.FriendMutationOutput) {
	response.OK(c, nil)
}

func writeFriendSearch(c *gin.Context, out *usecase.FriendSearchOutput) {
	results := make([]friendUserSearchResponse, 0, len(out.Results))
	for _, result := range out.Results {
		results = append(results, friendUserSearchResponse{User: friendSearchUserResponse{
			ID: result.User.ID, DisplayName: result.User.DisplayName, AvatarURL: result.User.AvatarURL,
		}, Relation: string(result.Relation)})
	}
	response.OK(c, results)
}

func writeFriendRequest(c *gin.Context, out *usecase.FriendRequestOutput) {
	response.Created(c, friendRequestResponse{User: presentFriendUser(out.Request.User), RequestedAt: out.Request.RequestedAt})
}

func writeFriend(c *gin.Context, out *usecase.FriendOutput) {
	response.OK(c, friendResponse{User: presentFriendUser(out.Friend.User), Since: out.Friend.Since})
}

func writeFriendList(c *gin.Context, out *usecase.FriendListOutput) {
	friends := make([]friendResponse, 0, len(out.Friends))
	for _, friend := range out.Friends {
		friends = append(friends, friendResponse{User: presentFriendUser(friend.User), Since: friend.Since})
	}
	response.OK(c, friends)
}

func writeFriendRequests(c *gin.Context, out *usecase.FriendRequestsOutput) {
	response.OK(c, friendRequestsResponse{Sent: presentFriendRequests(out.Sent), Received: presentFriendRequests(out.Received)})
}
