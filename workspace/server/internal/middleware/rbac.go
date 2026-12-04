package middleware

import (
	"context"
	"errors"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type MembershipLookup interface {
	TripRole(ctx context.Context, tripID, userID string) (model.MemberRole, error)
}

func RequireAdmin(roles ...model.AdminRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := model.PrincipalFrom(c.Request.Context())
		if !ok {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		if !slices.Contains(roles, p.AdminRole) {
			response.Error(c, model.ErrForbidden)
			return
		}
		c.Next()
	}
}

// RequireMember admits every active member of a chuyến đi, whatever their role.
func RequireMember(members MembershipLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		p, ok := model.PrincipalFrom(ctx)
		if !ok {
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		_, err := members.TripRole(ctx, c.Param(common.ParamTripID), p.UserID)
		switch {
		// The trip's own "not found" keeps a private chuyến đi invisible to non-members (NFR-03).
		case errors.Is(err, model.ErrNotFound):
			response.Error(c, model.ErrTripNotFound)
			return
		case err != nil:
			response.Error(c, err)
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
			response.Error(c, model.ErrUnauthenticated)
			return
		}
		role, err := members.TripRole(ctx, c.Param(common.ParamTripID), p.UserID)
		switch {
		case errors.Is(err, model.ErrNotFound):
			response.Error(c, model.ErrForbidden)
			return
		case err != nil:
			response.Error(c, err)
			return
		case !role.AtLeast(min):
			response.Error(c, model.ErrForbidden)
			return
		}
		c.Next()
	}
}
