package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
)

func preflight(p middleware.CORSPolicy, origin string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.CORS(p))
	r.GET("/x", func(c *gin.Context) {})
	req := httptest.NewRequest(http.MethodOptions, "/x", nil)
	req.Header.Set(common.HeaderOrigin, origin)
	req.Header.Set(common.HeaderAccessControlRequestMethod, http.MethodGet)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCORS(t *testing.T) {
	dev := preflight(middleware.CORSPolicy{AllowAnyOrigin: true}, "http://anything.test")
	assert.Equal(t, "http://anything.test", dev.Header().Get(common.HeaderAccessControlAllowOrigin), "dev mode echoes any origin")

	prod := middleware.CORSPolicy{AllowedOrigins: []string{"https://harmotrek.app"}}
	assert.Equal(t, "https://harmotrek.app", preflight(prod, "https://harmotrek.app").Header().Get(common.HeaderAccessControlAllowOrigin))
	assert.Equal(t, http.StatusForbidden, preflight(prod, "https://evil.test").Code)
	assert.Contains(t, preflight(prod, "https://harmotrek.app").Header().Get(common.HeaderAccessControlAllowMethods), common.MethodQuery)
}
