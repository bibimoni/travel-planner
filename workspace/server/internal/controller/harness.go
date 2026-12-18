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

// HarnessController is the Harness's side of the reverse transport. The Harness dials out
// to it because OpenShell gives no ingress into the sandbox; every route here is under
// /internal and is never reachable through Nginx.
type HarnessController struct {
	uc usecase.SystemRequestUsecase
}

func NewHarnessController(uc usecase.SystemRequestUsecase) *HarnessController {
	return &HarnessController{uc: uc}
}

// ClaimRun hands one queued run to the Harness, long-polling when the queue is empty.
//
//	@Summary	Claim one queued run for the Harness (service token only)
//	@Tags		harness
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=harnessClaimResponse}
//	@Success	204	"no run arrived before the claim timed out"
//	@Failure	401	{object}	response.ErrorBody	"HARNESS_SERVICE_TOKEN_INVALID"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/internal/harness/runs/claim [post]
func (hc *HarnessController) ClaimRun() gin.HandlerFunc {
	return Invoke(func(*gin.Context) (*claimInput, error) { return &claimInput{}, nil },
		func(ctx context.Context, _ *claimInput) (*harnessClaimResponse, error) {
			out, err := hc.uc.Claim(ctx)
			if err != nil {
				return nil, err
			}
			if out.Message == nil {
				return nil, nil
			}
			return &harnessClaimResponse{
				RunInput: json.RawMessage(out.Message.Input),
				RunToken: out.Message.RunToken,
				Deadline: out.Message.Deadline,
			}, nil
		},
		writeHarnessClaim)
}

// ReportEvents stores one batch of a run's AG-UI events.
//
//	@Summary	Post a batch of AG-UI events for one run (run token only)
//	@Tags		harness
//	@Accept		json
//	@Produce	json
//	@Param		run_id	path		string				true	"Run id (UUID)"
//	@Param		body	body		[]object			true	"AG-UI events"
//	@Success	200		{object}	response.OKBody		"stored"
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	410		{object}	response.ErrorBody	"RUN_GONE"	"the run is no longer processing"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/internal/harness/runs/{run_id}/events [post]
func (hc *HarnessController) ReportEvents() gin.HandlerFunc {
	return Invoke(toHarnessEventsInput, func(ctx context.Context, in *usecase.EventsInput) (*storedOutput, error) {
		if err := hc.uc.ReportEvents(ctx, in); err != nil {
			return nil, err
		}
		return &storedOutput{}, nil
	}, writeStored)
}

// RunStatus answers the Harness's cancel poll for one run.
//
//	@Summary	Read whether a run is still processing (run token only)
//	@Tags		harness
//	@Produce	json
//	@Param		run_id	path		string	true	"Run id (UUID)"
//	@Success	200		{object}	response.OKBody{data=harnessRunStatusResponse}
//	@Failure	401		{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	410		{object}	response.ErrorBody	"RUN_GONE"	"the run is no longer processing"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/internal/harness/runs/{run_id} [get]
func (hc *HarnessController) RunStatus() gin.HandlerFunc {
	return Invoke(toHarnessRunInput, func(ctx context.Context, in *usecase.RunStatusInput) (*harnessRunStatusResponse, error) {
		out, err := hc.uc.RunStatus(ctx, in)
		if err != nil {
			return nil, err
		}
		return &harnessRunStatusResponse{RunID: in.RequestID, Status: string(out.Status)}, nil
	}, writeHarnessRunStatus)
}

type claimInput struct{}

type storedOutput struct{}

type harnessClaimResponse struct {
	RunInput any       `json:"run_input"`
	RunToken string    `json:"run_token"`
	Deadline time.Time `json:"deadline"`
}

type harnessRunStatusResponse struct {
	RunID  string `json:"run_id"`
	Status string `json:"status"`
}

func toHarnessEventsInput(c *gin.Context) (*usecase.EventsInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, model.ErrMalformed
	}
	return &usecase.EventsInput{Run: run, RequestID: c.Param(common.ParamRunID), Body: body}, nil
}

func toHarnessRunInput(c *gin.Context) (*usecase.RunStatusInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	return &usecase.RunStatusInput{Run: run, RequestID: c.Param(common.ParamRunID)}, nil
}

// writeHarnessClaim answers 204 when nothing came, so a free Harness simply asks again.
func writeHarnessClaim(c *gin.Context, claim *harnessClaimResponse) {
	if claim == nil {
		response.NoContent(c)
		return
	}
	response.OK(c, claim)
}

func writeStored(c *gin.Context, _ *storedOutput) {
	response.OK(c, gin.H{"stored": true})
}

func writeHarnessRunStatus(c *gin.Context, out *harnessRunStatusResponse) {
	response.OK(c, out)
}
