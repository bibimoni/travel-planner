package middleware

import (
	"context"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// RunTokenVerifier is the slice of service.RunTokenService the agent routes use.
type RunTokenVerifier interface {
	VerifyRunToken(ctx context.Context, token string) (model.RunPrincipal, error)
	// RequestStillProcessing reports whether the run behind a token is still open.
	RequestStillProcessing(ctx context.Context, requestID string) (bool, error)
}

// RequireRunToken guards /agent/*: only a run token is accepted, never a user token,
// and only while its run is still processing. User and trip come from the token alone.
func RequireRunToken(tokens RunTokenVerifier, tool string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		scheme, token, found := strings.Cut(c.GetHeader(common.HeaderAuthorization), " ")
		if !found || !strings.EqualFold(scheme, common.AuthorizationSchemeBearer) || token == "" {
			response.Error(c, model.ErrAgentRunTokenInvalid)
			return
		}
		run, err := tokens.VerifyRunToken(ctx, token)
		if err != nil {
			response.Error(c, model.ErrAgentRunTokenInvalid)
			return
		}
		if !slices.Contains(run.Tools, tool) {
			response.Error(c, model.ErrForbidden)
			return
		}
		processing, err := tokens.RequestStillProcessing(ctx, run.RequestID)
		if err != nil {
			response.Error(c, err)
			return
		}
		if !processing {
			response.Error(c, model.ErrAgentRunTokenInvalid)
			return
		}
		c.Request = c.Request.WithContext(model.WithRunPrincipal(ctx, run))
		c.Next()
	}
}

// AgentToolFAQ and AgentToolSuggestItinerary are the tool names a run token may carry.
const (
	AgentToolFAQ              = "faq"
	AgentToolSuggestItinerary = "suggest_itinerary"
)
