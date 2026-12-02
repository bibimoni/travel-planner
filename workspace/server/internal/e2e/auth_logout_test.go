package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_01_0005_Basic_Logout(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "logout@example.com", Username: "logout.user", Password: "Password1", TermsVersion: testTermsVersion})
	loggedIn, cookie := loginForTest(t, app, "logout.user")
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/logout", nil, cookie)
	assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var cleared bool
	for _, cookie := range recorder.Result().Cookies() {
		cleared = cleared || cookie.Name == "harmotrek_refresh" && cookie.Value == "" && cookie.MaxAge < 0
	}
	assert.True(t, cleared, "logout clears the browser refresh cookie")

	refreshed := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, cookie)
	assert.Equal(t, http.StatusUnauthorized, refreshed.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, refreshed).Code)
	protected := authorizedJSON(t, app, loggedIn.Data.AccessToken, http.MethodPost, "/api/v1/trips", map[string]any{"name": "Revoked trip"})
	assert.Equal(t, http.StatusUnauthorized, protected.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, protected).Code)
}

func TestUC_01_0005_Extra_LogoutWithRotatedTokenRevokesCurrentSession(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "logout-rotated@example.com", Username: "logout.rotated", Password: "Password1", TermsVersion: testTermsVersion})
	_, originalCookie := loginForTest(t, app, "logout.rotated")
	rotated := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, originalCookie)
	require.Equal(t, http.StatusOK, rotated.Code, rotated.Body.String())
	currentCookie := refreshCookie(t, rotated)

	loggedOut := postJSON(t, app, http.MethodPost, "/api/v1/auth/logout", nil, originalCookie)
	assert.Equal(t, http.StatusOK, loggedOut.Code, loggedOut.Body.String())
	refreshed := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, currentCookie)
	assert.Equal(t, http.StatusUnauthorized, refreshed.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, refreshed).Code)
}

type sessionListResponse struct {
	Success bool `json:"success"`
	Data    []struct {
		ID         string    `json:"id"`
		DeviceInfo string    `json:"device_info"`
		CreatedAt  time.Time `json:"created_at"`
		ExpiresAt  time.Time `json:"expires_at"`
		Current    bool      `json:"current"`
	} `json:"data"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func TestUC_01_0005_Basic_ListAndEndOtherSession(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "sessions@example.com", Username: "sessions.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginWithDeviceForTest(t, app, "sessions.user", "Password1", "Laptop browser")
	other, otherCookie := loginWithDeviceForTest(t, app, "sessions.user", "Password1", "Phone browser")
	currentSID := accessClaimString(t, current.Data.AccessToken, "sid")
	otherSID := accessClaimString(t, other.Data.AccessToken, "sid")

	listed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	require.Equal(t, http.StatusOK, listed.Code, listed.Body.String())
	sessions := decodeSessionList(t, listed)
	require.Len(t, sessions.Data, 2)
	byID := map[string]int{}
	for i, session := range sessions.Data {
		byID[session.ID] = i
		assert.NotEmpty(t, session.DeviceInfo)
		assert.False(t, session.CreatedAt.IsZero())
		assert.True(t, session.ExpiresAt.After(time.Now()))
		assert.Equal(t, session.ID == currentSID, session.Current)
	}
	assert.Equal(t, "Laptop browser", sessions.Data[byID[currentSID]].DeviceInfo)
	assert.Equal(t, "Phone browser", sessions.Data[byID[otherSID]].DeviceInfo)

	ended := authorizedJSON(t, app, current.Data.AccessToken, http.MethodDelete, "/api/v1/me/sessions/"+otherSID, nil)
	assert.Equal(t, http.StatusOK, ended.Code, ended.Body.String())
	revoked := authorizedJSON(t, app, other.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusUnauthorized, revoked.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, revoked).Code)
	refreshed := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, otherCookie)
	assert.Equal(t, http.StatusUnauthorized, refreshed.Code)
	listed = authorizedJSON(t, app, current.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	require.Equal(t, http.StatusOK, listed.Code)
	sessions = decodeSessionList(t, listed)
	require.Len(t, sessions.Data, 1)
	assert.Equal(t, currentSID, sessions.Data[0].ID)
}

func TestUC_01_0005_Extra_SessionListOmitsExpired(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "active-sessions@example.com", Username: "active.sessions", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginForTest(t, app, "active.sessions")
	expired, _ := loginForTest(t, app, "active.sessions")
	expiredSID := accessClaimString(t, expired.Data.AccessToken, "sid")
	require.NoError(t, app.DB.Exec("UPDATE login_sessions SET expires_at = ? WHERE session_id = ?", time.Now().Add(-time.Minute), expiredSID).Error)

	listed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	require.Equal(t, http.StatusOK, listed.Code, listed.Body.String())
	sessions := decodeSessionList(t, listed)
	require.Len(t, sessions.Data, 1)
	assert.Equal(t, accessClaimString(t, current.Data.AccessToken, "sid"), sessions.Data[0].ID)
}

func TestUC_01_0005_Extra_EndCurrentSession(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "end-current@example.com", Username: "end.current", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginForTest(t, app, "end.current")
	currentSID := accessClaimString(t, current.Data.AccessToken, "sid")
	ended := authorizedJSON(t, app, current.Data.AccessToken, http.MethodDelete, "/api/v1/me/sessions/"+currentSID, nil)
	assert.Equal(t, http.StatusOK, ended.Code, ended.Body.String())
	revoked := authorizedJSON(t, app, current.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusUnauthorized, revoked.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, revoked).Code)
}

func TestUC_01_0005_Extra_CannotEndAnotherUsersSession(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "owner@example.com", Username: "session.owner", Password: "Password1", TermsVersion: testTermsVersion,
	})
	seedAuthUser(t, app, authUserFixture{
		Email: "attacker@example.com", Username: "session.attacker", Password: "Password1", TermsVersion: testTermsVersion,
	})
	owner, _ := loginForTest(t, app, "session.owner")
	attacker, _ := loginForTest(t, app, "session.attacker")
	ownerSID := accessClaimString(t, owner.Data.AccessToken, "sid")

	ended := authorizedJSON(t, app, attacker.Data.AccessToken, http.MethodDelete, "/api/v1/me/sessions/"+ownerSID, nil)
	assert.Equal(t, http.StatusNotFound, ended.Code, ended.Body.String())
	assert.Equal(t, "NOT_FOUND", decodeAuthResponse(t, ended).Code)
	stillActive := authorizedJSON(t, app, owner.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusOK, stillActive.Code, stillActive.Body.String())
}

func TestUC_01_0005_Exception_UnauthenticatedSessionRoutes(t *testing.T) {
	app := newTestApp(t)
	for _, tc := range []struct{ method, path string }{
		{method: http.MethodGet, path: "/api/v1/me/sessions"},
		{method: http.MethodDelete, path: "/api/v1/me/sessions/" + uuid.NewString()},
	} {
		recorder := authorizedJSON(t, app, "", tc.method, tc.path, nil)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		assert.Equal(t, "UNAUTHENTICATED", decodeAuthResponse(t, recorder).Code)
	}
}

func TestUC_01_0005_Exception_OfflineLogoutRetriesOnReconnect(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "offline-logout@example.com", Username: "offline.logout", Password: "Password1", TermsVersion: testTermsVersion,
	})
	_, pendingCookie := loginForTest(t, app, "offline.logout")

	// The lost request never reaches the server; the client retains only its pending revocation.
	reconnectedLogin, _ := loginForTest(t, app, "offline.logout")
	retried := postJSON(t, app, http.MethodPost, "/api/v1/auth/logout", nil, pendingCookie)
	assert.Equal(t, http.StatusOK, retried.Code, retried.Body.String())
	oldSession := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, pendingCookie)
	assert.Equal(t, http.StatusUnauthorized, oldSession.Code)
	currentSession := authorizedJSON(t, app, reconnectedLogin.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusOK, currentSession.Code, "account data and other sessions survive the retry")
}

func decodeSessionList(t *testing.T, recorder *httptest.ResponseRecorder) sessionListResponse {
	t.Helper()
	var response sessionListResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	return response
}
