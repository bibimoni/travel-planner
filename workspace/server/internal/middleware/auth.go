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
		if !found || !strings.EqualFold(scheme, common.AuthorizationSchemeBearer) || token == "" {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		userID, sessionID, err := tokens.VerifyAccessToken(token)
		if err != nil {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		ctx := c.Request.Context()
		principal, err := Authorize(ctx, sessions, users, userID, sessionID)
		if err != nil {
			response.Error(c, err)
			return
		}
		c.Request = c.Request.WithContext(model.WithPrincipal(ctx, principal))
		c.Next()
	}
}

// Authorize applies the account/session checks shared by initial authentication and stream heartbeats.
func Authorize(ctx context.Context, sessions SessionState, users AccountState, userID, sessionID string) (model.Principal, error) {
	user, err := users.ByID(ctx, userID)
	if errors.Is(err, model.ErrNotFound) {
		return model.Principal{}, model.ErrUnauthenticated
	}
	if err != nil {
		return model.Principal{}, err
	}
	if user.Locked {
		return model.Principal{}, model.ErrAccountLocked
	}
	session, err := sessions.Active(ctx, sessionID)
	if err != nil {
		return model.Principal{}, err
	}
	if session.UserID != userID {
		return model.Principal{}, model.ErrUnauthenticated
	}
	return model.Principal{UserID: userID, SessionID: sessionID, AdminRole: user.AdminRole}, nil
}

func StillAuthorized(sessions SessionState, users AccountState) func(context.Context) error {
	return func(ctx context.Context) error {
		principal, ok := model.PrincipalFrom(ctx)
		if !ok {
			return model.ErrUnauthenticated
		}
		_, err := Authorize(ctx, sessions, users, principal.UserID, principal.SessionID)
		return err
	}
}
