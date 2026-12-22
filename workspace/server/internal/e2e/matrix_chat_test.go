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

// An account whose name never reached Matrix is repaired by signing in to the chat.
func TestUC_05_0006_Extra_SigningInCorrectsTheName(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")

	expect(t, call(t, app, me, http.MethodPost, "/matrix/login-token", nil), http.StatusOK, "")

	assert.Equal(t, "Lan", app.Matrix.ProfileName(me.id))
}

func TestUC_05_0006_Extra_ChatOpensEvenIfTheNameCannotBeSent(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")
	trip := createGroupTrip(t, app, me, "Huế")
	matrixDown(app, "SetProfileName")

	for _, path := range []string{"/matrix/login-token", "/trips/" + trip.ID + "/matrix/join"} {
		reply, logs := callLogged(t, app, me, http.MethodPost, path, nil)
		expect(t, reply, http.StatusOK, "")
		assertMatrixFailureLogged(t, logs)
	}
}

func TestUC_05_0006_Exception_MatrixDown(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "older", "Lan")
	trip := createGroupTrip(t, app, me, "Huế")
	matrixDown(app)

	expect(t, call(t, app, me, http.MethodPost, "/matrix/login-token", nil), http.StatusServiceUnavailable, "UNAVAILABLE")
	expect(t, openChat(t, app, me, trip.ID), http.StatusServiceUnavailable, "UNAVAILABLE")
}
