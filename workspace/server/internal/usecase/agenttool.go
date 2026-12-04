package usecase

import (
	"context"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// AgentToolUsecase answers the Harness's tool calls. The caller is always the run token's
// sender in the run token's chuyến đi, so nothing here trusts a request body for identity.
type AgentToolUsecase interface {
	FAQ(ctx context.Context, in *AgentFAQInput) (*AgentFAQOutput, error)
	// SuggestItinerary is UC-07-0001 alternative 1.1: the tool asks for the same
	// suggestion the Gợi ý phương án button asks for, for the run's own sender.
	SuggestItinerary(ctx context.Context, in *AgentSuggestInput) (*AgentSuggestOutput, error)
}

type (
	AgentFAQInput struct {
		Run   model.RunPrincipal
		Query string
	}

	AgentFAQOutput struct {
		Sections []string
	}

	AgentSuggestInput struct {
		Run       model.RunPrincipal
		Days      int
		BudgetVND int64
		StartDate string
		MustVisit []string
		Avoid     []string
	}

	AgentSuggestOutput struct {
		Plan model.Plan
	}
)

type agentToolUsecase struct {
	faq   service.FAQService
	plans PlanUsecase
	// toolMaxDays bounds the days one tool call may ask for.
	toolMaxDays int
}

func NewAgentToolUsecase(faq service.FAQService, plans PlanUsecase, toolMaxDays int) AgentToolUsecase {
	return &agentToolUsecase{faq: faq, plans: plans, toolMaxDays: toolMaxDays}
}

// FAQ answers UC-05-0007 alternative 3.3 from the help and policy pages.
func (u *agentToolUsecase) FAQ(ctx context.Context, in *AgentFAQInput) (*AgentFAQOutput, error) {
	if in.Run.RequestID == "" || in.Run.TripID == "" {
		return nil, model.ErrAgentRunTokenInvalid
	}
	sections, err := u.faq.Search(ctx, strings.TrimSpace(in.Query))
	if err != nil {
		return nil, err
	}
	if len(sections) == 0 {
		return nil, model.ErrNotFound
	}
	return &AgentFAQOutput{Sections: sections}, nil
}

// SuggestItinerary runs the same use case as the button. The sender and the chuyến đi come
// from the run token, so a plan can only be made for the run's own trip.
func (u *agentToolUsecase) SuggestItinerary(ctx context.Context, in *AgentSuggestInput) (*AgentSuggestOutput, error) {
	if in.Run.RequestID == "" || in.Run.TripID == "" || in.Run.UserID == "" {
		return nil, model.ErrAgentRunTokenInvalid
	}
	days := in.Days
	if days <= 0 {
		days = u.toolMaxDays
	}
	out, err := u.plans.Suggest(ctx, &SuggestPlanInput{
		UserID: in.Run.UserID, TripID: in.Run.TripID, RequestID: in.Run.RequestID,
		Days: days, BudgetVND: in.BudgetVND, StartDate: in.StartDate,
		MustVisit: in.MustVisit, Avoid: in.Avoid,
	})
	if err != nil {
		return nil, err
	}
	return &AgentSuggestOutput{Plan: out.Plan}, nil
}
