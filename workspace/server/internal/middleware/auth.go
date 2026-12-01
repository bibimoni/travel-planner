package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type AccessTokenVerifier interface {
	VerifyAccessToken(token string) (userID, sessionID string, err error)
}

type SessionState interface {
	Active(ctx context.Context, sessionID string) (model.LoginSession, error)
}

type AccountState interface {
	ByID(ctx context.Context, userID string) (model.User, error)
}

func Authenticate(tokens AccessTokenVerifier, sessions SessionState, users AccountState) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, found := strings.Cut(c.GetHeader(common.HeaderAuthorization), " ")
		if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		userID, sessionID, err := tokens.VerifyAccessToken(token)
		if err != nil {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		ctx := c.Request.Context()
		user, err := users.ByID(ctx, userID)
		if errors.Is(err, model.ErrNotFound) {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		if err != nil {
			response.Error(c, err)
			return
		}
		if user.Locked {
			response.Error(c, model.ErrAccountLocked)
			return
		}
		session, err := sessions.Active(ctx, sessionID)
		if err != nil {
			response.Error(c, err)
			return
		}
		if session.UserID != userID {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		c.Request = c.Request.WithContext(model.WithPrincipal(ctx, model.Principal{UserID: userID, SessionID: sessionID, AdminRole: user.AdminRole}))
		c.Next()
	}
}
