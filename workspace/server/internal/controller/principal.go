package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func authPrincipal(c *gin.Context) (model.Principal, error) {
	principal, ok := model.PrincipalFrom(c.Request.Context())
	if !ok {
		return model.Principal{}, model.ErrUnauthenticated
	}
	return principal, nil
}
