package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
)

type CORSPolicy struct {
	AllowAnyOrigin bool
	AllowedOrigins []string
	MaxAge         time.Duration
}

func CORS(p CORSPolicy) gin.HandlerFunc {
	cfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", common.MethodQuery},
		AllowHeaders:     []string{common.HeaderOrigin, common.HeaderContentType, common.HeaderAuthorization, common.HeaderRequestID},
		ExposeHeaders:    []string{common.HeaderRequestID},
		AllowCredentials: true,
		MaxAge:           p.MaxAge,
	}
	if p.AllowAnyOrigin {
		cfg.AllowOriginFunc = func(string) bool { return true }
	} else {
		cfg.AllowOrigins = p.AllowedOrigins
	}
	return cors.New(cfg)
}
