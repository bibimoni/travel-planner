package e2e

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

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

func TestUC_01_0004_Basic_ForgotAndResetPassword(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "recover@example.com", Username: "recover.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	first, firstCookie := loginForTest(t, app, "recover.user")
	second, secondCookie := loginForTest(t, app, "recover.user")

	code := requestPasswordResetCode(t, app, "RECOVER@example.com")
	assert.Regexp(t, `^[0-9]{6}$`, code)
	messages := app.Mailer.Messages()
	require.Len(t, messages, 1)
	assert.Equal(t, "recover@example.com", messages[0].To)

	reset := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": "recover@example.com", "code": code, "password": "NewPassword2", "password_confirmation": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, reset.Code, reset.Body.String())
	assert.Empty(t, reset.Result().Cookies(), "reset does not create a replacement session")
	for _, token := range []string{first.Data.AccessToken, second.Data.AccessToken} {
		recorder := authorizedJSON(t, app, token, http.MethodGet, "/api/v1/me/sessions", nil)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, recorder).Code)
	}
	for _, cookie := range []*http.Cookie{firstCookie, secondCookie} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, cookie)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, recorder).Code)
	}
	oldPassword := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "recover.user", "password": "Password1",
	})
	assert.Equal(t, http.StatusUnauthorized, oldPassword.Code)
	newPassword := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "recover.user", "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, newPassword.Code, newPassword.Body.String())
	assert.Equal(t, userID, decodeAuthResponse(t, newPassword).Data.User.ID)

	reused := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": "recover@example.com", "code": code, "password": "AnotherPassword3",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, reused.Code)
	assert.Equal(t, "CODE_EXPIRED", decodeAuthResponse(t, reused).Code)
}

func TestUC_01_0004_Exception_AccountWithoutPasswordGetsNoCode(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "google-only@example.com", Username: "google.only", GoogleSub: "google-only-subject", TermsVersion: testTermsVersion,
	})

	var responses []string
	for _, email := range []string{"unknown@example.com", "google-only@example.com"} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/forgot", map[string]any{"email": email})
		assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		responses = append(responses, recorder.Body.String())
	}
	assert.JSONEq(t, responses[0], responses[1], "unknown and passwordless accounts are indistinguishable")
	app.Auth.Wait()
	assert.Empty(t, app.Mailer.Messages())
}

func TestUC_01_0004_Exception_ForgotSMTPFailureKeepsUniformResponse(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-smtp-failure@example.com", Username: "reset.smtp.failure", Password: "Password1", TermsVersion: testTermsVersion,
	})
	app.Mailer.SetError(errors.New("forced SMTP outage"))

	existing := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/forgot",
		map[string]any{"email": "reset-smtp-failure@example.com"})
	unknown := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/forgot",
		map[string]any{"email": "unknown-reset-smtp@example.com"})
	assert.Equal(t, http.StatusOK, existing.Code, existing.Body.String())
	assert.Equal(t, http.StatusOK, unknown.Code, unknown.Body.String())
	assert.JSONEq(t, unknown.Body.String(), existing.Body.String())
	app.Auth.Wait()
	assert.Empty(t, app.Mailer.Messages())
}

func TestUC_01_0004_Exception_ForgotRateLimited(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) {
		cfg.RateLimit.Forgot.Count = 2
		cfg.RateLimit.Forgot.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "forgot-limit@example.com", Username: "forgot.limit", Password: "Password1", TermsVersion: testTermsVersion,
	})
	for attempt := 0; attempt < 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/forgot",
			map[string]any{"email": "forgot-limit@example.com"})
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/forgot",
		map[string]any{"email": "forgot-limit@example.com"})
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "RATE_LIMITED", body.Code)
	assert.Equal(t, "Bạn thử lại sau vài phút", body.Message)
	app.Auth.Wait()
	assert.Len(t, app.Mailer.Messages(), 2, "a rate-limited request sends no code")
}

func TestUC_01_0004_Exception_PasswordRules(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-rules@example.com", Username: "reset.rules", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-rules@example.com"
	code := requestPasswordResetCode(t, app, email)
	longPassword := strings.Repeat("A", 71) + "a1"
	for _, password := range []string{"Short1", "password1", "Password", longPassword} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
			"email": email, "code": code, "password": password,
		})
		assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code, password)
		body := decodeAuthResponse(t, recorder)
		assert.Equal(t, "INVALID_INPUT", body.Code)
		assert.Equal(t, "INVALID_FORMAT", body.Errors["password"])
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, recorder.Code, "rejected passwords leave the reset code usable")
}

func TestUC_01_0004_Exception_PasswordConfirmationMismatch(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-confirm@example.com", Username: "reset.confirm", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-confirm@example.com"
	code := requestPasswordResetCode(t, app, email)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2", "password_confirmation": "DifferentPassword3",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "INVALID_INPUT", body.Code)
	assert.Contains(t, body.Errors, "password_confirmation")
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2", "password_confirmation": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, recorder.Code, "the mismatch does not consume the code")
}

func TestUC_01_0004_Exception_CodeInvalid(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-wrong-code@example.com", Username: "reset.wrong.code", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-wrong-code@example.com"
	code := requestPasswordResetCode(t, app, email)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": differentCode(code), "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, "CODE_INVALID", decodeAuthResponse(t, recorder).Code)
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, recorder.Code, "a wrong attempt can be corrected")
}

func TestUC_01_0004_Exception_CodeExpired(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) { cfg.Auth.ResetCodeTTL = 20 * time.Millisecond })
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-expired@example.com", Username: "reset.expired", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-expired@example.com"
	code := requestPasswordResetCode(t, app, email)
	time.Sleep(50 * time.Millisecond)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, "CODE_EXPIRED", decodeAuthResponse(t, recorder).Code)
	code = requestPasswordResetCode(t, app, email)
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, recorder.Code, "requesting another code is the recovery path")
}

func TestUC_01_0004_Exception_AttemptsExhausted(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) { cfg.Auth.AttemptLimit = 2 })
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-attempts@example.com", Username: "reset.attempts", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-attempts@example.com"
	code := requestPasswordResetCode(t, app, email)
	wrongCode := differentCode(code)
	for attempt := 1; attempt <= 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
			"email": email, "code": wrongCode, "password": "NewPassword2",
		})
		want := "CODE_INVALID"
		if attempt == 2 {
			want = "CODE_EXPIRED"
		}
		assert.Equal(t, want, decodeAuthResponse(t, recorder).Code)
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2",
	})
	assert.Equal(t, "CODE_EXPIRED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0004_Exception_ResetRateLimited(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) {
		cfg.RateLimit.Reset.Count = 2
		cfg.RateLimit.Reset.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-limit@example.com", Username: "reset.limit", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-limit@example.com"
	code := differentCode(requestPasswordResetCode(t, app, email))
	for attempt := 0; attempt < 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
			"email": email, "code": code, "password": "NewPassword2",
		})
		require.Equal(t, "CODE_INVALID", decodeAuthResponse(t, recorder).Code)
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": code, "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	assert.Equal(t, "RATE_LIMITED", decodeAuthResponse(t, recorder).Code)
}

func TestPasswordReset_NewCodeInvalidatesPrevious(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-resend@example.com", Username: "reset.resend", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-resend@example.com"
	firstCode := requestPasswordResetCode(t, app, email)
	secondCode := requestPasswordResetCode(t, app, email)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": firstCode, "password": "NewPassword2",
	})
	assert.Equal(t, "CODE_INVALID", decodeAuthResponse(t, recorder).Code, "an incorrect old code only spends an attempt on the new code")
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": email, "code": secondCode, "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestUC_01_0005_Basic_ListAndEndOtherSession(t *testing.T) {
	app := newTestHarness(t)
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

func TestUC_01_0005_SessionListOmitsExpired(t *testing.T) {
	app := newTestHarness(t)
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

func TestUC_01_0005_EndCurrentSession(t *testing.T) {
	app := newTestHarness(t)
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

func TestUC_01_0005_CannotEndAnotherUsersSession(t *testing.T) {
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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

func TestUC_01_0008_Basic_ChangePassword(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "change@example.com", Username: "change.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, currentCookie := loginForTest(t, app, "change.user")
	other, otherCookie := loginForTest(t, app, "change.user")

	changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "Password1", "new_password": "NewPassword2", "password_confirmation": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, changed.Code, changed.Body.String())
	messages := app.Mailer.Messages()
	require.Len(t, messages, 1)
	assert.Equal(t, "change@example.com", messages[0].To)
	assert.NotEmpty(t, messages[0].Subject)
	assert.NotEmpty(t, messages[0].Body)
	assert.NotContains(t, messages[0].Body, "NewPassword2")

	otherAccess := authorizedJSON(t, app, other.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusUnauthorized, otherAccess.Code)
	otherRefresh := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, otherCookie)
	assert.Equal(t, http.StatusUnauthorized, otherRefresh.Code)
	currentAccess := authorizedJSON(t, app, current.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusOK, currentAccess.Code, currentAccess.Body.String())
	currentRefresh := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, currentCookie)
	assert.Equal(t, http.StatusOK, currentRefresh.Code, currentRefresh.Body.String())
	oldPassword := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "change.user", "password": "Password1",
	})
	assert.Equal(t, http.StatusUnauthorized, oldPassword.Code)
	newPassword := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "change.user", "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, newPassword.Code, newPassword.Body.String())
}

func TestUC_01_0008_Alternative_GoogleOnlySetsPassword(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "set-password@example.com", Username: "set.password", Password: "Temporary1", GoogleSub: "set-password-subject", TermsVersion: testTermsVersion,
	})
	current, _ := loginWithDeviceForTest(t, app, "set.password", "Temporary1", "Google session")
	require.NoError(t, app.DB.Exec("UPDATE users SET password_hash = NULL WHERE user_id = ?", userID).Error)

	changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
		"new_password": "NewPassword2", "password_confirmation": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, changed.Code, changed.Body.String())
	newPassword := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "set.password", "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, newPassword.Code, newPassword.Body.String())
	assert.Equal(t, userID, decodeAuthResponse(t, newPassword).Data.User.ID)
	assert.Len(t, app.Mailer.Messages(), 1)
}

func TestUC_01_0008_Exception_CancelLeavesPasswordAndSessions(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "cancel-change@example.com", Username: "cancel.change", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginForTest(t, app, "cancel.change")
	other, _ := loginForTest(t, app, "cancel.change")

	// Cancellation is client-side: no mutation request is sent.
	for _, token := range []string{current.Data.AccessToken, other.Data.AccessToken} {
		active := authorizedJSON(t, app, token, http.MethodGet, "/api/v1/me/sessions", nil)
		assert.Equal(t, http.StatusOK, active.Code)
	}
	login := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "cancel.change", "password": "Password1",
	})
	assert.Equal(t, http.StatusOK, login.Code)
	assert.Empty(t, app.Mailer.Messages())
}

func TestUC_01_0008_Exception_CurrentPasswordWrong(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "wrong-current@example.com", Username: "wrong.current", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginForTest(t, app, "wrong.current")
	other, _ := loginForTest(t, app, "wrong.current")
	changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "WrongPassword2", "new_password": "NewPassword3",
	})
	assert.Equal(t, http.StatusUnauthorized, changed.Code, changed.Body.String())
	assert.Equal(t, "INVALID_CREDENTIALS", decodeAuthResponse(t, changed).Code)
	for _, token := range []string{current.Data.AccessToken, other.Data.AccessToken} {
		active := authorizedJSON(t, app, token, http.MethodGet, "/api/v1/me/sessions", nil)
		assert.Equal(t, http.StatusOK, active.Code)
	}
	assert.Empty(t, app.Mailer.Messages())
}

func TestUC_01_0008_Exception_NewPasswordRules(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "change-rules@example.com", Username: "change.rules", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginForTest(t, app, "change.rules")
	longPassword := strings.Repeat("A", 71) + "a1"
	for _, password := range []string{"Short1", "password1", "Password", longPassword} {
		changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
			"current_password": "Password1", "new_password": password,
		})
		assert.Equal(t, http.StatusUnprocessableEntity, changed.Code, password)
		body := decodeAuthResponse(t, changed)
		assert.Equal(t, "INVALID_INPUT", body.Code)
		assert.Equal(t, "INVALID_FORMAT", body.Errors["new_password"])
	}
	changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "Password1", "new_password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, changed.Code, changed.Body.String())
}

func TestUC_01_0008_Exception_SaveFailureKeepsPasswordAfterSessionRevocation(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "save-change@example.com", Username: "save.change", Password: "Password1", TermsVersion: testTermsVersion,
	})
	current, _ := loginForTest(t, app, "save.change")
	other, _ := loginForTest(t, app, "save.change")
	var oldHash string
	require.NoError(t, app.DB.Raw("SELECT password_hash FROM users WHERE user_id = ?", userID).Scan(&oldHash).Error)
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_password_change() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.password_hash IS DISTINCT FROM OLD.password_hash THEN
				RAISE EXCEPTION 'forced password save failure';
			END IF;
			RETURN NEW;
		END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_password_change BEFORE UPDATE ON users
		FOR EACH ROW EXECUTE FUNCTION fail_password_change()`).Error)

	changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "Password1", "new_password": "NewPassword2",
	})
	assert.Equal(t, http.StatusInternalServerError, changed.Code, changed.Body.String())
	assert.Equal(t, "INTERNAL_ERROR", decodeAuthResponse(t, changed).Code)
	var storedHash string
	require.NoError(t, app.DB.Raw("SELECT password_hash FROM users WHERE user_id = ?", userID).Scan(&storedHash).Error)
	assert.Equal(t, oldHash, storedHash)
	active := authorizedJSON(t, app, current.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusOK, active.Code, active.Body.String())
	revoked := authorizedJSON(t, app, other.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusUnauthorized, revoked.Code, revoked.Body.String())
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, revoked).Code)
	assert.Empty(t, app.Mailer.Messages())
}

func TestPasswordMutation_RevocationFailurePreservesHash(t *testing.T) {
	for _, flow := range []string{"reset", "change"} {
		t.Run(flow, func(t *testing.T) {
			app := newTestHarness(t)
			seedTerms(t, app, testTermsVersion)
			email := flow + "-revocation@example.com"
			userID := seedAuthUser(t, app, authUserFixture{
				Email: email, Username: "revocation." + flow, Password: "Password1", TermsVersion: testTermsVersion,
			})
			current, _ := loginForTest(t, app, "revocation."+flow)
			loginForTest(t, app, "revocation."+flow)
			var oldHash string
			require.NoError(t, app.DB.Raw("SELECT password_hash FROM users WHERE user_id = ?", userID).Scan(&oldHash).Error)
			code := ""
			if flow == "reset" {
				code = requestPasswordResetCode(t, app, email)
			}
			messageCount := len(app.Mailer.Messages())
			require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_session_revocation() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN
					IF NEW.revoked_at IS DISTINCT FROM OLD.revoked_at AND NEW.revoked_at IS NOT NULL THEN
						RAISE EXCEPTION 'forced session revocation failure';
					END IF;
					RETURN NEW;
				END $$`).Error)
			require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_session_revocation BEFORE UPDATE ON login_sessions
				FOR EACH ROW EXECUTE FUNCTION fail_session_revocation()`).Error)

			var recorder *httptest.ResponseRecorder
			if flow == "reset" {
				recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
					"email": email, "code": code, "password": "NewPassword2",
				})
			} else {
				recorder = authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
					"current_password": "Password1", "new_password": "NewPassword2",
				})
			}
			assert.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
			assert.Equal(t, "INTERNAL_ERROR", decodeAuthResponse(t, recorder).Code)
			var storedHash string
			require.NoError(t, app.DB.Raw("SELECT password_hash FROM users WHERE user_id = ?", userID).Scan(&storedHash).Error)
			assert.Equal(t, oldHash, storedHash)
			assert.Len(t, app.Mailer.Messages(), messageCount, "a failed mutation sends no notice")
		})
	}
}

func TestUC_01_0008_Exception_Unauthenticated(t *testing.T) {
	app := newTestHarness(t)
	recorder := authorizedJSON(t, app, "", http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "Password1", "new_password": "NewPassword2",
	})
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, "UNAUTHENTICATED", decodeAuthResponse(t, recorder).Code)
}

func requestPasswordResetCode(t *testing.T, app *testHarness, email string) string {
	t.Helper()
	messageCount := len(app.Mailer.Messages())
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/forgot", map[string]any{"email": email})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var code string
	require.Eventually(t, func() bool {
		messages := app.Mailer.Messages()
		if len(messages) == messageCount {
			return false
		}
		code = messages[len(messages)-1].Body
		return true
	}, 3*time.Second, 5*time.Millisecond)
	assert.Regexp(t, `^[0-9]{6}$`, code)
	return code
}

func loginWithDeviceForTest(t *testing.T, app *testHarness, identifier, password, device string) (authFlowResponse, *http.Cookie) {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{"identifier": identifier, "password": password})
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(string(encoded)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", device)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	return decodeAuthResponse(t, recorder), refreshCookie(t, recorder)
}

func accessClaimString(t *testing.T, token, claim string) string {
	t.Helper()
	value, ok := accessClaims(t, token)[claim].(string)
	require.True(t, ok)
	require.NotEmpty(t, value)
	return value
}

func decodeSessionList(t *testing.T, recorder *httptest.ResponseRecorder) sessionListResponse {
	t.Helper()
	var response sessionListResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	return response
}
