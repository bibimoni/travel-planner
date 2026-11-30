package middleware

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/response"
)

type MembershipLookup interface {
	TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error)
}

func RequireAdmin(roles ...model.AdminRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := model.PrincipalFrom(c.Request.Context())
		if !ok {
			response.Error(c, fmt.Errorf("%w: %s", model.ErrUnauthenticated, common.MsgLoginRequired))
			return
		}
		if !slices.Contains(roles, p.AdminRole) {
			response.Error(c, fmt.Errorf("%w: %s", model.ErrForbidden, common.MsgNoPermission))
			return
		}
		c.Next()
	}
}

func RequireTripRole(members MembershipLookup, min model.MemberRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		p, ok := model.PrincipalFrom(ctx)
		if !ok {
			response.Error(c, fmt.Errorf("%w: %s", model.ErrUnauthenticated, common.MsgLoginRequired))
			return
		}
		role, err := members.TripRole(ctx, c.Param(common.ParamTripID), p.UserID)
		switch {
		case errors.Is(err, model.ErrNotFound):
			response.Error(c, fmt.Errorf("%w: %s", model.ErrForbidden, common.MsgNoPermission))
			return
		case err != nil:
			response.Error(c, err)
			return
		case !role.AtLeast(min):
			response.Error(c, fmt.Errorf("%w: %s", model.ErrForbidden, common.MsgNoPermission))
			return
		}
		c.Next()
	}
}
