package controller

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type InviteController struct{ uc usecase.InviteUsecase }

func NewInviteController(uc usecase.InviteUsecase) *InviteController {
	return &InviteController{uc: uc}
}

// Candidates implements UC-04-0001 step 2.
//
//	@Summary	People who can be invited (wire method: QUERY)
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string				true	"trip_id"
//	@Param		body	body		candidatesRequest	true	"Request"
//	@Success	200		{object}	response.OKBody{data=candidatesResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.source: NOT_ALLOWED; errors.q: REQUIRED, TOO_LONG; errors.trip_id: REQUIRED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/invite-candidates [get]
func (ic *InviteController) Candidates() gin.HandlerFunc {
	return Invoke(toCandidatesInput, ic.uc.Candidates, writeCandidates)
}

// Invite implements UC-04-0001.
//
//	@Summary	Invite people, each with their own lời mời
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string			true	"trip_id"
//	@Param		body	body		inviteRequest	true	"Request"
//	@Success	201		{object}	response.OKBody{data=inviteResultResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"ALREADY_MEMBER; INVITE_PENDING; GROUP_FULL; TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.user_ids: REQUIRED, INVALID_FORMAT, INVALID; errors.expires_at: INVALID"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/invitations [post]
func (ic *InviteController) Invite() gin.HandlerFunc {
	return Invoke(toInviteInput, ic.uc.Invite, writeInviteResult)
}

// CreateLink implements UC-04-0002.
//
//	@Summary	Create the invite link, revoking the old one
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"trip_id"
//	@Success	201		{object}	response.OKBody{data=invitationResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/invite-link [post]
func (ic *InviteController) CreateLink() gin.HandlerFunc {
	return Invoke(toTripActionInput, ic.uc.CreateLink, writeLink)
}

// ChangeLinkExpiry implements UC-04-0002 1.2.
//
//	@Summary	Change when the invite link and its QR code stop working
//	@Tags		trips
//	@Accept		json
//	@Produce	json
//	@Param		trip_id	path		string				true	"trip_id"
//	@Param		body	body		linkExpiryRequest	true	"Request"
//	@Success	200		{object}	response.OKBody{data=invitationResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND; INVITE_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	410		{object}	response.ErrorBody	"INVITE_EXPIRED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.expires_at: REQUIRED, INVALID"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/invite-link [patch]
func (ic *InviteController) ChangeLinkExpiry() gin.HandlerFunc {
	return Invoke(toLinkExpiryInput, ic.uc.ChangeLinkExpiry, writeLinkExpiry)
}

// ListTripInvitations implements UC-04-0004 step 1.
//
//	@Summary	Open lời mời of a trip
//	@Tags		trips
//	@Produce	json
//	@Param		trip_id	path		string	true	"trip_id"
//	@Success	200		{object}	response.OKBody{data=[]invitationResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/invitations [get]
func (ic *InviteController) ListTripInvitations() gin.HandlerFunc {
	return Invoke(toTripActionInput, ic.uc.ListTripInvitations, writeTripInvitations)
}

// ListMyInvitations implements UC-04-0003.
//
//	@Summary	The caller's pending lời mời
//	@Tags		invitations
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=[]invitationResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/me/invitations [get]
func (ic *InviteController) ListMyInvitations() gin.HandlerFunc {
	return Invoke(toInvitationInput, ic.uc.ListMyInvitations, writeMyInvitations)
}

// Preview implements UC-04-0003 step 1.
//
//	@Summary	Which trip and who invited
//	@Tags		invitations
//	@Produce	json
//	@Param		token	path		string	true	"token"
//	@Success	200		{object}	response.OKBody{data=previewResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"INVITE_NOT_FOUND"
//	@Failure	410		{object}	response.ErrorBody	"INVITE_EXPIRED; INVITE_REVOKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/invitations/by-token/{token} [get]
func (ic *InviteController) Preview() gin.HandlerFunc {
	return Invoke(toInvitationInput, ic.uc.Preview, writePreview)
}

// Accept implements UC-04-0003.
//
//	@Summary	Accept a direct lời mời
//	@Tags		invitations
//	@Produce	json
//	@Param		invite_id	path		string	true	"invite_id"
//	@Success	200			{object}	response.OKBody{data=tripDetailResponse}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"INVITE_NOT_FOUND"
//	@Failure	409			{object}	response.ErrorBody	"ALREADY_MEMBER; INVITE_ANSWERED; GROUP_FULL; TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	410			{object}	response.ErrorBody	"INVITE_EXPIRED; INVITE_REVOKED"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/invitations/{invite_id}/accept [post]
func (ic *InviteController) Accept() gin.HandlerFunc {
	return Invoke(toInvitationInput, ic.uc.Accept, writeJoinedTrip)
}

// AcceptByToken implements UC-04-0003.
//
//	@Summary	Join through the link or QR code
//	@Tags		invitations
//	@Produce	json
//	@Param		token	path		string	true	"token"
//	@Success	200		{object}	response.OKBody{data=tripDetailResponse}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"INVITE_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"ALREADY_MEMBER; INVITE_ANSWERED; GROUP_FULL; TRIP_ENDED; TRIP_ARCHIVED"
//	@Failure	410		{object}	response.ErrorBody	"INVITE_EXPIRED; INVITE_REVOKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/invitations/by-token/{token}/accept [post]
func (ic *InviteController) AcceptByToken() gin.HandlerFunc {
	return Invoke(toInvitationInput, ic.uc.AcceptByToken, writeJoinedTrip)
}

// Decline implements UC-04-0003 2.1.
//
//	@Summary	Decline a direct lời mời
//	@Tags		invitations
//	@Produce	json
//	@Param		invite_id	path		string	true	"invite_id"
//	@Success	200			{object}	response.OKBody{data=object}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"INVITE_NOT_FOUND"
//	@Failure	409			{object}	response.ErrorBody	"INVITE_ANSWERED"
//	@Failure	410			{object}	response.ErrorBody	"INVITE_EXPIRED; INVITE_REVOKED"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/invitations/{invite_id}/decline [post]
func (ic *InviteController) Decline() gin.HandlerFunc {
	return InvokeNoContent(toInvitationInput, ic.uc.Decline, writeEmpty)
}

// DeclineByToken implements UC-04-0003 2.1.
//
//	@Summary	Turn down an invite opened by link or QR code
//	@Tags		invitations
//	@Produce	json
//	@Param		token	path		string	true	"token"
//	@Success	200		{object}	response.OKBody{data=object}
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"INVITE_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"ALREADY_MEMBER; INVITE_ANSWERED"
//	@Failure	410		{object}	response.ErrorBody	"INVITE_EXPIRED; INVITE_REVOKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/invitations/by-token/{token}/decline [post]
func (ic *InviteController) DeclineByToken() gin.HandlerFunc {
	return InvokeNoContent(toInvitationInput, ic.uc.DeclineByToken, writeEmpty)
}

// Revoke implements UC-04-0004.
//
//	@Summary	Revoke a lời mời
//	@Tags		invitations
//	@Produce	json
//	@Param		invite_id	path		string	true	"invite_id"
//	@Success	200			{object}	response.OKBody{data=object}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"FORBIDDEN; ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"INVITE_NOT_FOUND"
//	@Failure	409			{object}	response.ErrorBody	"NO_PENDING_RECIPIENT; LINK_NOT_REVOCABLE"
//	@Failure	410			{object}	response.ErrorBody	"INVITE_EXPIRED; INVITE_REVOKED"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/invitations/{invite_id}/revoke [post]
func (ic *InviteController) Revoke() gin.HandlerFunc {
	return InvokeNoContent(toInvitationInput, ic.uc.Revoke, writeEmpty)
}

type candidatesRequest struct {
	Source string `json:"source" binding:"required"`
	TripID string `json:"trip_id"`
	Q      string `json:"q"`
}

type inviteRequest struct {
	UserIDs []string `json:"user_ids" binding:"required"`
	// ExpiresAt replaces the default deadline.
	ExpiresAt *time.Time `json:"expires_at"`
}

type linkExpiryRequest struct {
	ExpiresAt *time.Time `json:"expires_at" binding:"required"`
}

type personResponse struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
}

type candidateResponse struct {
	personResponse
	Status string `json:"status"`
}

type candidatesResponse struct {
	Candidates  []candidateResponse `json:"candidates"`
	SuggestLink bool                `json:"suggest_link"`
}

type skippedResponse struct {
	personResponse
	Reason string `json:"reason"`
}

type inviteResultResponse struct {
	// InviteIDs is in the order of Invited.
	InviteIDs []string          `json:"invite_ids"`
	Invited   []string          `json:"invited"`
	Skipped   []skippedResponse `json:"skipped"`
}

type recipientResponse struct {
	personResponse
	Status string `json:"status"`
}

type invitationResponse struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	TripID    string         `json:"trip_id"`
	TripName  string         `json:"trip_name"`
	Inviter   personResponse `json:"inviter"`
	CreatedAt time.Time      `json:"created_at"`
	ExpiresAt time.Time      `json:"expires_at"`
	// Token and Recipients are only for those who manage the nhóm; a QR code carries the token.
	Token      string              `json:"token,omitempty"`
	Recipients []recipientResponse `json:"recipients,omitempty"`
}

type previewResponse struct {
	invitationResponse
	AlreadyMember bool `json:"already_member"`
}

func toCandidatesInput(c *gin.Context) (*usecase.CandidatesInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req candidatesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.CandidatesInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID),
		Source: req.Source, PreviousTripID: req.TripID, Query: req.Q}, nil
}

func toInviteInput(c *gin.Context) (*usecase.InviteInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req inviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.InviteInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID), UserIDs: req.UserIDs,
		ExpiresAt: req.ExpiresAt}, nil
}

func toLinkExpiryInput(c *gin.Context) (*usecase.LinkExpiryInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var req linkExpiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &usecase.LinkExpiryInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID), ExpiresAt: *req.ExpiresAt}, nil
}

func toInvitationInput(c *gin.Context) (*usecase.InvitationInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.InvitationInput{UserID: principal.UserID, InviteID: c.Param(common.ParamInviteID),
		Token: c.Param(common.ParamToken)}, nil
}

func presentPerson(p model.Person) personResponse {
	return personResponse{UserID: p.UserID, DisplayName: p.DisplayName, AvatarURL: p.AvatarURL}
}

func presentInviteResult(r model.InviteResult) inviteResultResponse {
	out := inviteResultResponse{InviteIDs: r.InviteIDs, Invited: r.Invited, Skipped: make([]skippedResponse, 0, len(r.Skipped))}
	for _, s := range r.Skipped {
		out.Skipped = append(out.Skipped, skippedResponse{personResponse: presentPerson(s.Person), Reason: string(s.Reason)})
	}
	return out
}

// presentInvitation omits the token and recipients, which only managers may see.
func presentInvitation(i model.Invitation) invitationResponse {
	return invitationResponse{ID: i.ID, Type: string(i.Type), TripID: i.TripID, TripName: i.TripName,
		Inviter: presentPerson(i.Sender), CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt}
}

func presentManagedInvitation(i model.Invitation) invitationResponse {
	out := presentInvitation(i)
	if i.Type == model.InviteLink {
		out.Token = i.Token
	}
	for _, r := range i.Recipients {
		out.Recipients = append(out.Recipients, recipientResponse{personResponse: presentPerson(r.Person), Status: string(r.Response)})
	}
	return out
}

func writeCandidates(c *gin.Context, out *usecase.CandidatesOutput) {
	body := candidatesResponse{Candidates: make([]candidateResponse, 0, len(out.Candidates)), SuggestLink: out.SuggestLink}
	for _, candidate := range out.Candidates {
		body.Candidates = append(body.Candidates, candidateResponse{personResponse: presentPerson(candidate.Person), Status: candidate.Status})
	}
	response.OK(c, body)
}

func writeInviteResult(c *gin.Context, out *usecase.InviteOutput) {
	response.Created(c, presentInviteResult(out.Result))
}

func writeLink(c *gin.Context, out *usecase.InvitationOutput) {
	response.Created(c, presentManagedInvitation(out.Invitation))
}

func writeLinkExpiry(c *gin.Context, out *usecase.InvitationOutput) {
	response.OK(c, presentManagedInvitation(out.Invitation))
}

func writeTripInvitations(c *gin.Context, out *usecase.InvitationsOutput) {
	body := make([]invitationResponse, 0, len(out.Invitations))
	for _, i := range out.Invitations {
		body = append(body, presentManagedInvitation(i))
	}
	response.OK(c, body)
}

func writeMyInvitations(c *gin.Context, out *usecase.InvitationsOutput) {
	body := make([]invitationResponse, 0, len(out.Invitations))
	for _, i := range out.Invitations {
		body = append(body, presentInvitation(i))
	}
	response.OK(c, body)
}

func writePreview(c *gin.Context, out *usecase.PreviewOutput) {
	response.OK(c, previewResponse{invitationResponse: presentInvitation(out.Invitation), AlreadyMember: out.AlreadyMember})
}

func writeJoinedTrip(c *gin.Context, out *usecase.AcceptOutput) {
	writeTripDetail(c, &usecase.TripDetailOutput{Trip: out.Trip, Members: out.Members, Role: out.Role})
}
