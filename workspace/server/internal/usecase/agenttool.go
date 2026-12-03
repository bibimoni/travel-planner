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
}

type (
	AgentFAQInput struct {
		Run   model.RunPrincipal
		Query string
	}

	AgentFAQOutput struct {
		Sections []string
	}
)

type agentToolUsecase struct {
	faq service.FAQService
}

func NewAgentToolUsecase(faq service.FAQService) AgentToolUsecase {
	return &agentToolUsecase{faq: faq}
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
