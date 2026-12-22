package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestNotificationListQueryBinding(t *testing.T) {
	c := notificationQueryContext(t, "/notifications?page=2&page_size=7&unread=true")

	input, err := toNotificationListInput(c)

	require.NoError(t, err)
	assert.Equal(t, "user-1", input.UserID)
	assert.Equal(t, 2, input.Page)
	assert.Equal(t, 7, input.PageSize)
	assert.True(t, input.UnreadOnly)
}

func TestNotificationListQueryErrors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		query    string
		field    string
		wantRule model.Rule
	}{
		{name: "page format", query: "page=abc", field: "page", wantRule: model.RuleFormat},
		{name: "page size format", query: "page_size=abc", field: "page_size", wantRule: model.RuleFormat},
		{name: "unread format", query: "unread=maybe", field: "unread", wantRule: model.RuleFormat},
		{name: "negative page", query: "page=-1", field: "page", wantRule: model.RuleInvalid},
		{name: "negative page size", query: "page_size=-1", field: "page_size", wantRule: model.RuleInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := notificationQueryContext(t, "/notifications?"+tc.query)

			_, err := toNotificationListInput(c)
			err = inputError(err)

			var fields model.InvalidFields
			require.ErrorAs(t, err, &fields)
			assert.Equal(t, tc.wantRule, fields[tc.field])
		})
	}
}

func notificationQueryContext(t *testing.T, target string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	ctx := model.WithPrincipal(context.Background(), model.Principal{UserID: "user-1", SessionID: "session-1"})
	c.Request = c.Request.WithContext(ctx)
	return c
}
