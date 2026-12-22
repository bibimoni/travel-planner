package middleware

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
)

// BenchmarkScenario copies the k6 scenario header onto the active HTTP server span so
// span metrics can separate read and suggest runs without restarting Prometheus.
func BenchmarkScenario() gin.HandlerFunc {
	return func(c *gin.Context) {
		if scenario := c.GetHeader("X-Bench-Scenario"); scenario != "" {
			ctx := logger.WithScenario(c.Request.Context(), scenario)
			c.Request = c.Request.WithContext(ctx)
			trace.SpanFromContext(ctx).SetAttributes(
				attribute.String("bench.scenario", scenario),
			)
		}
		c.Next()
	}
}
