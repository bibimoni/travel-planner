package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// RunTokenVerifier is the slice of service.RunTokenService the agent routes use.
type RunTokenVerifier interface {
	// Open verifies the token, checks it allows this tool, and confirms its run is still
	// processing for the token's own sender in the token's own chuyến đi.
	Open(ctx context.Context, token, tool string) (model.RunPrincipal, error)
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
		run, err := tokens.Open(ctx, token, tool)
		if err != nil {
			response.Error(c, err)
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
