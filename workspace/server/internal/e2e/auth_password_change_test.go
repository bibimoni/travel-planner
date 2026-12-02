package e2e

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestUC_01_0008_Basic_ChangePassword(t *testing.T) {
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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

func TestUC_01_0008_Exception_SaveFailureRollsBackPasswordAndSessionRevocation(t *testing.T) {
	app := newTestApp(t)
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
	otherActive := authorizedJSON(t, app, other.Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	assert.Equal(t, http.StatusOK, otherActive.Code, otherActive.Body.String())
	assert.Empty(t, app.Mailer.Messages())
}

func TestUC_01_0008_Exception_Unauthenticated(t *testing.T) {
	app := newTestApp(t)
	recorder := authorizedJSON(t, app, "", http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "Password1", "new_password": "NewPassword2",
	})
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, "UNAUTHENTICATED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0008_Extra_StaleChangeCannotOverwriteReset(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{Email: "stale-change@example.com", Username: "stale.change", Password: "Password1", TermsVersion: testTermsVersion})
	code := requestPasswordResetCode(t, app, "stale-change@example.com")
	reset := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": "stale-change@example.com", "code": code, "password": "ResetPassword2",
	})
	require.Equal(t, http.StatusOK, reset.Code, reset.Body.String())

	users := service.NewUserService(repository.NewUserRepository(app.DB, 50), app.Objects, "/storage", service.AvatarConfig{}, 1)
	err := users.SetPassword(context.Background(), userID, "stale-password-hash", 0, "")
	assert.ErrorIs(t, err, model.ErrInvalidCredentials)
	login := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "stale.change", "password": "ResetPassword2",
	})
	assert.Equal(t, http.StatusOK, login.Code, login.Body.String())
}

func TestUC_01_0008_Extra_NoticeFailureDoesNotUndoPasswordChange(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "notice-failure@example.com", Username: "notice.failure", Password: "Password1", TermsVersion: testTermsVersion})
	current, _ := loginForTest(t, app, "notice.failure")
	app.Mailer.SetError(errors.New("forced notice SMTP outage"))

	changed := authorizedJSON(t, app, current.Data.AccessToken, http.MethodPost, "/api/v1/me/password", map[string]any{
		"current_password": "Password1", "new_password": "NewPassword2",
	})
	require.Equal(t, http.StatusOK, changed.Code, changed.Body.String())
	login := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "notice.failure", "password": "NewPassword2",
	})
	assert.Equal(t, http.StatusOK, login.Code, login.Body.String())
}

func TestUC_01_0008_Extra_RevocationFailurePreservesHash(t *testing.T) {
	assertPasswordRevocationFailurePreservesHash(t, "change")
}
