package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type fakeMembers map[string]model.MemberRole

func (f fakeMembers) TripRole(_ context.Context, tripID, userID string) (model.MemberRole, error) {
	if userID == "broken" {
		return "", errors.New("db down")
	}
	if r, ok := f[userID]; ok && tripID == "t1" {
		return r, nil
	}
	return "", model.ErrNotFound
}

func as(p *model.Principal) gin.HandlerFunc {
	return func(c *gin.Context) {
		if p != nil {
			c.Request = c.Request.WithContext(model.WithPrincipal(c.Request.Context(), *p))
		}
	}
}

func status(t *testing.T, guard gin.HandlerFunc, p *model.Principal, path string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/trips"+common.PathTripID, as(p), guard, func(c *gin.Context) { c.Status(http.StatusNoContent) })
	r.GET("/admin", as(p), guard, func(c *gin.Context) { c.Status(http.StatusNoContent) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func TestRequireTripRole(t *testing.T) {
	members := fakeMembers{"lead": model.MemberLeader, "dep": model.MemberDeputy, "trav": model.MemberTraveler}
	needDeputy := middleware.RequireTripRole(members, model.MemberDeputy)
	tests := []struct {
		name string
		p    *model.Principal
		path string
		want int
	}{
		{"anonymous", nil, "/trips/t1", http.StatusUnauthorized},
		{"leader passes", &model.Principal{UserID: "lead"}, "/trips/t1", http.StatusNoContent},
		{"deputy passes", &model.Principal{UserID: "dep"}, "/trips/t1", http.StatusNoContent},
		{"traveler too low", &model.Principal{UserID: "trav"}, "/trips/t1", http.StatusForbidden},
		{"not a member", &model.Principal{UserID: "lead"}, "/trips/other", http.StatusForbidden},
		{"lookup fails", &model.Principal{UserID: "broken"}, "/trips/t1", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, status(t, needDeputy, tt.p, tt.path))
		})
	}
}

func TestRequireAdmin(t *testing.T) {
	guard := middleware.RequireAdmin(model.AdminSystem)
	assert.Equal(t, http.StatusUnauthorized, status(t, guard, nil, "/admin"))
	assert.Equal(t, http.StatusForbidden, status(t, guard, &model.Principal{UserID: "u"}, "/admin"))
	assert.Equal(t, http.StatusForbidden, status(t, guard, &model.Principal{UserID: "u", AdminRole: model.AdminBusiness}, "/admin"))
	assert.Equal(t, http.StatusNoContent, status(t, guard, &model.Principal{UserID: "u", AdminRole: model.AdminSystem}, "/admin"))
}
