package controller

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type SystemRequestController struct {
	uc                usecase.SystemRequestUsecase
	heartbeatInterval time.Duration
}

type SystemRequestControllerOptions struct {
	Usecase           usecase.SystemRequestUsecase
	HeartbeatInterval time.Duration
}

func NewSystemRequestController(options SystemRequestControllerOptions) *SystemRequestController {
	return &SystemRequestController{uc: options.Usecase, heartbeatInterval: options.HeartbeatInterval}
}

// SendRequest implements UC-05-0007 (private only): the answer streams back as AG-UI events.
//
//	@Summary	Send a private yêu cầu hệ thống and stream the AG-UI answer
//	@Tags		system-requests
//	@Accept		json
//	@Produce	text/event-stream
//	@Param		trip_id	path		string				true	"Trip id (UUID)"
//	@Param		body	body		object				true	"AG-UI RunAgentInput, or {answer:{tool_call_id,answers}} for an open ask_user form"
//	@Success	200		{string}	string				"event: message; data: AG-UI event"
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404		{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	409		{object}	response.ErrorBody	"TRIP_ENDED; QUESTION_CLOSED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.messages/answers.*: REQUIRED, NOT_ALLOWED, INVALID_TYPE, INVALID_FORMAT, INVALID"
//	@Failure	503		{object}	response.ErrorBody	"ASSISTANT_BUSY; ASSISTANT_UNAVAILABLE"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/system-requests [post]
func (sc *SystemRequestController) SendRequest() gin.HandlerFunc {
	return sc.stream(toSendRequestInput, func(ctx context.Context, in *usecase.SendRequestInput) (*usecase.RequestStream, error) {
		return sc.uc.Send(ctx, in)
	})
}

// CancelRequest implements UC-05-0007 exception: the sender cancels their own running request.
//
//	@Summary	Cancel a running yêu cầu hệ thống
//	@Tags		system-requests
//	@Produce	json
//	@Param		trip_id		path		string	true	"Trip id (UUID)"
//	@Param		request_id	path		string	true	"Request id (UUID)"
//	@Success	200			{object}	response.OKBody{data=systemRequestResponse}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"TRIP_NOT_FOUND; REQUEST_NOT_FOUND"
//	@Failure	409			{object}	response.ErrorBody	"REQUEST_NOT_CANCELLABLE"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT; errors.request_id: INVALID_FORMAT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/system-requests/{request_id}/cancel [post]
func (sc *SystemRequestController) CancelRequest() gin.HandlerFunc {
	return Invoke(toRequestInput, sc.uc.Cancel, writeCancel)
}

// RetryRequest implements UC-05-0007 alternative 4.2: a new run on the original text.
// It reaches InvokeStream through usecase.RetryRequest, whose Output is the new run's
// stream, so the SSE flow is identical to sending a request.
//
//	@Summary	Retry a failed or cancelled yêu cầu hệ thống and stream the new run
//	@Tags		system-requests
//	@Produce	text/event-stream
//	@Param		trip_id		path		string				true	"Trip id (UUID)"
//	@Param		request_id	path		string				true	"Request id (UUID)"
//	@Success	200			{string}	string				"event: message; data: AG-UI event"
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"TRIP_NOT_FOUND; REQUEST_NOT_FOUND"
//	@Failure	409			{object}	response.ErrorBody	"REQUEST_NOT_RETRYABLE; TRIP_ENDED"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT; errors.request_id: INVALID_FORMAT"
//	@Failure	503			{object}	response.ErrorBody	"ASSISTANT_BUSY; ASSISTANT_UNAVAILABLE"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/system-requests/{request_id}/retry [post]
func (sc *SystemRequestController) RetryRequest() gin.HandlerFunc {
	return sc.stream(toRequestInput, func(ctx context.Context, in *usecase.CancelRequestInput) (*usecase.RequestStream, error) {
		out, err := sc.uc.Retry(ctx, &usecase.RetryRequestInput{
			UserID: in.UserID, TripID: in.TripID, RequestID: in.RequestID,
		})
		if err != nil {
			return nil, err
		}
		return out.Stream, nil
	})
}

// stream relays one run's events. The client-gone signal belongs to that run, so it is
// captured here rather than fixed per route; only these streams tell their run to drain.
func (sc *SystemRequestController) stream[Input any](
	getInput func(*gin.Context) (*Input, error),
	start func(context.Context, *Input) (*usecase.RequestStream, error),
) gin.HandlerFunc {
	return InvokeStream[Input, []byte](getInput,
		func(ctx context.Context, in *Input) (<-chan []byte, error) {
			stream, err := start(ctx, in)
			if err != nil {
				return nil, err
			}
			return stream.Events, nil
		},
		presentRunEvent,
		StreamOptions{HeartbeatInterval: sc.heartbeatInterval},
	)
}

// ListRequests implements UC-05-0007: the sender reopens the chuyến đi and reads their own requests.
//
//	@Summary	List the caller's own yêu cầu hệ thống in a trip
//	@Tags		system-requests
//	@Produce	json
//	@Param		trip_id		path		string	true	"Trip id (UUID)"
//	@Param		page		query		int		false	"Page number"
//	@Param		page_size	query		int		false	"Items per page (defaults from config)"
//	@Success	200			{object}	response.OKBody{data=systemRequestListResponse}
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"TRIP_NOT_FOUND"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT; errors.page/page_size: INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/trips/{trip_id}/system-requests [get]
func (sc *SystemRequestController) ListRequests() gin.HandlerFunc {
	return Invoke(toListRequestsInput, sc.uc.List, writeRequestList)
}

// ── Input: request → use-case input.

func toSendRequestInput(c *gin.Context) (*usecase.SendRequestInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, model.ErrMalformed
	}
	return &usecase.SendRequestInput{UserID: principal.UserID, TripID: c.Param(common.ParamTripID), Body: body}, nil
}

func toRequestInput(c *gin.Context) (*usecase.CancelRequestInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.CancelRequestInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID), RequestID: c.Param(common.ParamRequestID),
	}, nil
}

func toListRequestsInput(c *gin.Context) (*usecase.ListRequestsInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var query requestListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		return nil, queryInputError(c, err)
	}
	return &usecase.ListRequestsInput{
		UserID: principal.UserID, TripID: c.Param(common.ParamTripID), Page: query.Page, Size: query.PageSize,
	}, nil
}

// ── Output: presenters.

// presentRunEvent relays one Harness AG-UI event under one SSE event name. The payload is
// already JSON, so it is passed as a raw message and never re-quoted.
func presentRunEvent(event []byte) (string, any) { return "message", json.RawMessage(event) }

type requestListQuery struct {
	Page     int `form:"page" binding:"omitempty,gte=0"`
	PageSize int `form:"page_size" binding:"omitempty,gte=0"`
}

type systemToolCallResponse struct {
	ToolCallID string `json:"tool_call_id"`
	ToolName   string `json:"tool_name"`
	Args       any    `json:"args"`
	Result     string `json:"result,omitempty"`
	Status     string `json:"status"`
}

type systemRequestResponse struct {
	ID         string                   `json:"id"`
	RetryOfID  string                   `json:"retry_of_id,omitempty"`
	Kind       string                   `json:"kind"`
	Body       string                   `json:"body"`
	Status     string                   `json:"status"`
	Result     map[string]any           `json:"result,omitempty"`
	Answer     string                   `json:"answer,omitempty"`
	ToolCalls  []systemToolCallResponse `json:"tool_calls,omitempty"`
	CreatedAt  time.Time                `json:"created_at"`
	FinishedAt *time.Time               `json:"finished_at,omitempty"`
}

type systemRequestListResponse struct {
	Requests []systemRequestResponse `json:"requests"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

func presentRequest(request model.SystemRequest) systemRequestResponse {
	presented := systemRequestResponse{
		ID: request.ID, RetryOfID: request.RetryOfID, Kind: request.Kind, Body: request.Body,
		Status: string(request.Status), CreatedAt: request.CreatedAt, FinishedAt: request.FinishedAt,
	}
	presented.Answer = request.Answer
	for _, call := range request.ToolCalls {
		presented.ToolCalls = append(presented.ToolCalls, systemToolCallResponse{
			ToolCallID: call.ID, ToolName: call.Name, Args: call.Args, Result: call.Result, Status: call.Status,
		})
	}
	if len(request.Result) > 0 {
		// result is whatever the run recorded; a stored failure carries only its reason.
		var stored map[string]any
		if json.Unmarshal(request.Result, &stored) == nil {
			delete(stored, "confirmed_plan_parameters")
			if len(stored) > 0 {
				presented.Result = stored
			}
		}
	}
	return presented
}

func writeCancel(c *gin.Context, out *usecase.CancelRequestOutput) {
	response.OK(c, presentRequest(out.Request))
}

func writeRequestList(c *gin.Context, out *usecase.ListRequestsOutput) {
	presented := make([]systemRequestResponse, 0, len(out.Requests))
	for _, request := range out.Requests {
		presented = append(presented, presentRequest(request))
	}
	response.OK(c, systemRequestListResponse{Requests: presented, Page: out.Page, PageSize: out.PageSize})
}
