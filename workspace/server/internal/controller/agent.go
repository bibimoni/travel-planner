package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

// AgentController serves the Harness's tool calls. Every route sits behind
// middleware.RequireRunToken, so the caller is the run's sender in the run's chuyến đi.
type AgentController struct {
	uc usecase.AgentToolUsecase
}

func NewAgentController(uc usecase.AgentToolUsecase) *AgentController {
	return &AgentController{uc: uc}
}

// FAQ implements UC-05-0007 alternative 3.3: help and policy pages for the assistant to quote.
//
//	@Summary	Read the help and policy pages for a run (run token only)
//	@Tags		agent
//	@Produce	json
//	@Param		q	query		string	false	"Words to look for; empty returns every section"
//	@Success	200	{object}	response.OKBody{data=faqResponse}
//	@Failure	401	{object}	response.ErrorBody	"RUN_TOKEN_INVALID"
//	@Failure	403	{object}	response.ErrorBody	"FORBIDDEN"
//	@Failure	404	{object}	response.ErrorBody	"NOT_FOUND"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/agent/faq [get]
func (ac *AgentController) FAQ() gin.HandlerFunc {
	return Invoke(toAgentFAQInput, ac.uc.FAQ, writeAgentFAQ)
}

func toAgentFAQInput(c *gin.Context) (*usecase.AgentFAQInput, error) {
	run, ok := model.RunPrincipalFrom(c.Request.Context())
	if !ok {
		return nil, model.ErrAgentRunTokenInvalid
	}
	return &usecase.AgentFAQInput{Run: run, Query: c.Query("q")}, nil
}

type faqResponse struct {
	Sections []string `json:"sections"`
}

func writeAgentFAQ(c *gin.Context, out *usecase.AgentFAQOutput) {
	response.OK(c, faqResponse{Sections: out.Sections})
}
