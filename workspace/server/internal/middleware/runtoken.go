package middleware

import (
	"context"
	"crypto/subtle"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// RunTokenVerifier is the slice of service.RunTokenService the Harness routes use.
type RunTokenVerifier interface {
	// Verify checks the signature and the claims, without asking about the run's state:
	// a run's own route learns the state from its handler, which is the checkpoint.
	Verify(ctx context.Context, token string) (model.RunPrincipal, error)
	// Open verifies the token, checks it allows this tool, and confirms its run is still
	// processing for the token's own sender in the token's own chuyến đi.
	Open(ctx context.Context, token, tool string) (model.RunPrincipal, error)
}

// RequireServiceToken guards the claim route: only the Harness, holding the secret Gin and
// the Harness share, may take runs out of the queue.
func RequireServiceToken(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c)
		// The comparison is constant-time: a wrong token must not leak its length.
		if !ok || expected == "" || subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
			response.Error(c, model.ErrHarnessTokenInvalid)
			return
		}
		c.Next()
	}
}

// RequireRunToken guards a run's own routes: the run token proves which run it is, and
// nothing else about the run is taken from the body. The path id must be the token's run,
// so a token cannot open, read or report on any other run.
func RequireRunToken(tokens RunTokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		token, ok := bearerToken(c)
		if !ok {
			response.Error(c, model.ErrAgentRunTokenInvalid)
			return
		}
		run, err := tokens.Verify(ctx, token)
		if err != nil {
			response.Error(c, err)
			return
		}
		if id := c.Param(common.ParamRunID); id != "" && id != run.RequestID {
			// A token names exactly one run; answering "run gone" keeps the two
			// indistinguishable to a caller holding a token for something else.
			response.Error(c, model.ErrRunGone)
			return
		}
		c.Request = c.Request.WithContext(model.WithRunPrincipal(ctx, model.RunPrincipal{
			RequestID: run.RequestID, UserID: run.UserID, TripID: run.TripID, Tools: run.Tools,
		}))
		c.Next()
	}
}

// RequireRunTool guards an agent tool route with the run token that allows that tool.
func RequireRunTool(tokens RunTokenVerifier, tool string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		token, ok := bearerToken(c)
		if !ok {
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

func bearerToken(c *gin.Context) (string, bool) {
	scheme, token, found := strings.Cut(c.GetHeader(common.HeaderAuthorization), " ")
	if !found || !strings.EqualFold(scheme, common.AuthorizationSchemeBearer) || token == "" {
		return "", false
	}
	return token, true
}

// These are the tool names a run token may carry.
const (
	AgentToolFAQ              = "faq"
	AgentToolSuggestItinerary = "suggest_itinerary"
	AgentToolSearchPlaces     = "search_places"
	AgentToolDraftTrip        = "draft_trip"
	AgentToolAdjustItinerary  = "adjust_itinerary"
)
