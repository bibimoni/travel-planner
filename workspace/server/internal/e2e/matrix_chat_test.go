package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_05_0006_Basic_OpenMatrixConversation(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	member := seedRequestUser(t, app, "matrix-member", "Thành viên")
	outsider := seedRequestUser(t, app, "matrix-outsider", "Người ngoài")
	request := func(path, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1"+path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, req)
		return rec
	}
	loginPath := "/matrix/login-token"
	assert.Equal(t, http.StatusUnauthorized, request(loginPath, "").Code)
	login := request(loginPath, member.token)
	require.Equal(t, http.StatusOK, login.Code, login.Body.String())
	assert.Equal(t, "no-store", login.Header().Get("Cache-Control"))
	assert.JSONEq(t, `{"success":true,"data":{"token":"test-login-token"}}`, login.Body.String())

	joinPath := "/trips/" + member.tripID + "/matrix/join"
	assert.Equal(t, http.StatusNotFound, request(joinPath, outsider.token).Code)
	first := request(joinPath, member.token)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	var joined struct {
		Data struct {
			RoomID   string `json:"room_id"`
			ReadOnly bool   `json:"read_only"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(first.Body.Bytes(), &joined))
	assert.NotEmpty(t, joined.Data.RoomID)
	assert.False(t, joined.Data.ReadOnly)
	assert.JSONEq(t, first.Body.String(), request(joinPath, member.token).Body.String())
}
