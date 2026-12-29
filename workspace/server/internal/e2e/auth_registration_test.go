package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func TestUC_01_0001_Basic_RegisterAndVerify(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)

	// Step 2: the client shows the current terms and sends back the version it showed.
	terms := currentTerms(t, app)
	assert.Equal(t, testTermsVersion, terms.Version)
	assert.Equal(t, "test terms", terms.Content)

	registered := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "Traveler@example.com", "accepted_terms_version": terms.Version,
	})
	assert.Equal(t, http.StatusAccepted, registered.Code)
	require.Len(t, app.Mailer.Messages(), 1)
	code := app.Mailer.Messages()[0].Body
	assert.Regexp(t, `^[0-9]{6}$`, code)
	var accounts int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM users WHERE email = ?", "traveler@example.com").Scan(&accounts).Error)
	assert.Zero(t, accounts, "the account does not exist before code and password verification")

	verified := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": "traveler@example.com", "code": code, "password": "Password1", "password_confirmation": "Password1",
	})
	assert.Equal(t, http.StatusCreated, verified.Code, verified.Body.String())
	auth := decodeAuthResponse(t, verified)
	require.True(t, auth.Success)
	assert.Equal(t, "traveler@example.com", auth.Data.User.Email)
	assert.Equal(t, "Traveler", auth.Data.User.DisplayName, "registration keeps the local part as entered")
	assert.NotEmpty(t, auth.Data.AccessToken)
	assert.True(t, auth.Data.AccessTokenExpiresAt.After(time.Now()))
	claims := accessClaims(t, auth.Data.AccessToken)
	assert.Equal(t, auth.Data.User.ID, claims["sub"])
	assert.NotEmpty(t, claims["sid"])
	assert.Subset(t, []string{"sub", "sid", "exp", "iat"}, mapKeys(claims))

	cookie := refreshCookie(t, verified)
	assert.Equal(t, "/api/v1/auth", cookie.Path)
	assert.True(t, cookie.HttpOnly)
	assert.False(t, cookie.Secure, "development HTTP")
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Greater(t, time.Until(cookie.Expires), 24*time.Hour)

	var acceptedAt time.Time
	var passwordHash string
	require.NoError(t, app.DB.Raw(`SELECT ta.accepted_at, u.password_hash
		FROM users u JOIN terms_acceptances ta ON ta.user_id = u.user_id
		WHERE u.email = ? AND ta.terms_version = ?`, "traveler@example.com", testTermsVersion).
		Row().Scan(&acceptedAt, &passwordHash))
	assert.False(t, acceptedAt.IsZero())
	assert.NotEqual(t, "Password1", passwordHash)
	assert.NotEmpty(t, passwordHash)
}

func TestUC_01_0001_Extra_NameReachesTheChat(t *testing.T) {
	app := newGroupApp(t)
	verify := func(email string) (authFlowResponse, string) {
		code := requestRegistrationCode(t, app, email)
		reply, logs := callLogged(t, app, friendTestUser{}, http.MethodPost, "/auth/register/verify",
			map[string]any{"email": email, "code": code, "password": "Password1"})
		expect(t, reply, http.StatusCreated, "")
		var out authFlowResponse
		require.NoError(t, json.Unmarshal(reply.Data, &out.Data))
		return out, logs
	}

	lan, _ := verify("Lan@example.com")
	assert.Equal(t, "Lan", app.Matrix.ProfileName(lan.Data.User.ID))

	matrixDown(app)
	minh, logs := verify("Minh@example.com")
	assert.NotEmpty(t, minh.Data.AccessToken, "chat trouble does not block the account")
	assertMatrixFailureLogged(t, logs)
}

func TestUC_01_0001_Extra_CurrentTermsIsLatestVersion(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, "2026-11-30")
	seedTerms(t, app, testTermsVersion)

	terms := currentTerms(t, app)
	assert.Equal(t, testTermsVersion, terms.Version, "the newest version is the one registration accepts")

	registered := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "latest-terms@example.com", "accepted_terms_version": terms.Version,
	})
	assert.Equal(t, http.StatusAccepted, registered.Code, registered.Body.String())
}

func TestUC_01_0001_Exception_InvalidInput(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)

	for _, tc := range []struct {
		name  string
		email string
		terms string
		field string
	}{
		{name: "invalid email", email: "not-an-email", terms: testTermsVersion, field: "email"},
		{name: "terms not accepted", email: "new@example.com", field: "accepted_terms_version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
				"email": tc.email, "accepted_terms_version": tc.terms,
			})
			assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			body := decodeAuthResponse(t, recorder)
			assert.Equal(t, "INVALID_INPUT", body.Code)
			assert.Contains(t, body.Errors, tc.field)
			assert.Empty(t, app.Mailer.Messages())
		})
	}
}

func TestUC_01_0001_Exception_EmailTaken(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "used@example.com", "accepted_terms_version": testTermsVersion,
	})
	require.Equal(t, http.StatusAccepted, recorder.Code)
	code := app.Mailer.Messages()[0].Body
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": "used@example.com", "code": code, "password": "Password1",
	})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())

	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "USED@example.com", "accepted_terms_version": testTermsVersion,
	})
	assert.Equal(t, http.StatusConflict, recorder.Code, recorder.Body.String())
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "EMAIL_TAKEN", body.Code)
	assert.Equal(t, "Email đã được sử dụng", body.Message)
	assert.Len(t, app.Mailer.Messages(), 1, "no code is sent for an existing password account")
}

func TestUC_01_0001_Exception_TermsOutdatedAtRegister(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	const email = "current-terms@example.com"
	for _, version := range []string{"2026-11-30", "2027-01-01"} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"email": email, "accepted_terms_version": version,
		})
		assert.Equal(t, http.StatusConflict, recorder.Code, "non-current terms must be rejected before a code is stored: %s", recorder.Body.String())
		assert.Equal(t, "TERMS_OUTDATED", decodeAuthResponse(t, recorder).Code)
	}
	assert.Empty(t, app.Mailer.Messages())

	registered := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": email, "accepted_terms_version": testTermsVersion,
	})
	require.Equal(t, http.StatusAccepted, registered.Code, registered.Body.String())
	require.Len(t, app.Mailer.Messages(), 1)
	verified := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": app.Mailer.Messages()[0].Body, "password": "Password1",
	})
	require.Equal(t, http.StatusCreated, verified.Code, verified.Body.String())
}

func TestUC_01_0001_Exception_TermsOutdatedAtVerification(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	const email = "terms-changed@example.com"
	code := requestRegistrationCode(t, app, email)
	seedTerms(t, app, "2027-01-01")

	verify := func() *httptest.ResponseRecorder {
		return postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
			"email": email, "code": code, "password": "Password1",
		})
	}
	recorder := verify()
	assert.Equal(t, http.StatusConflict, recorder.Code, recorder.Body.String())
	assert.Equal(t, "TERMS_OUTDATED", decodeAuthResponse(t, recorder).Code)
	var accounts int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM users WHERE email = ?", email).Scan(&accounts).Error)
	assert.Zero(t, accounts)
	assert.Empty(t, recorder.Result().Cookies())

	require.NoError(t, app.DB.Exec("DELETE FROM terms WHERE version = ?", "2027-01-01").Error)
	recorder = verify()
	assert.Equal(t, http.StatusCreated, recorder.Code, "a stale-terms rejection leaves the valid code usable: %s", recorder.Body.String())
}

func TestUC_01_0001_Alternative_GoogleAccountAttachesPassword(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "google@example.com", GoogleSub: "google-subject-1", TermsVersion: testTermsVersion,
	})

	registered := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "google@example.com", "accepted_terms_version": testTermsVersion,
	})
	require.Equal(t, http.StatusAccepted, registered.Code, registered.Body.String())
	code := app.Mailer.Messages()[0].Body
	verified := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": "google@example.com", "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, verified.Code, verified.Body.String())
	auth := decodeAuthResponse(t, verified)
	assert.Equal(t, userID, auth.Data.User.ID)
	var accounts int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM users WHERE email = ?", "google@example.com").Scan(&accounts).Error)
	assert.Equal(t, int64(1), accounts)
	var passwordHash string
	require.NoError(t, app.DB.Raw("SELECT password_hash FROM users WHERE user_id = ?", userID).Scan(&passwordHash).Error)
	assert.NotEmpty(t, passwordHash)
	assert.NotEqual(t, "Password1", passwordHash)
}

func TestUC_01_0001_Alternative_ReturnToInvitation(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	const returnTo = "/invitations/invite-token-123"
	registered := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "invited@example.com", "accepted_terms_version": testTermsVersion, "return_to": returnTo,
	})
	require.Equal(t, http.StatusAccepted, registered.Code, registered.Body.String())
	verified := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": "invited@example.com", "code": app.Mailer.Messages()[0].Body, "password": "Password1",
	})
	require.Equal(t, http.StatusCreated, verified.Code, verified.Body.String())
	assert.Equal(t, returnTo, decodeAuthResponse(t, verified).Data.ReturnTo)
}

func TestUC_01_0001_Exception_PasswordRules(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	code := requestRegistrationCode(t, app, "password@example.com")
	for _, password := range []string{"Short1", "password1", "Password"} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
			"email": "password@example.com", "code": code, "password": password,
		})
		assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
		body := decodeAuthResponse(t, recorder)
		assert.Equal(t, "INVALID_INPUT", body.Code)
		assert.Equal(t, "INVALID_FORMAT", body.Errors["password"])
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": "password@example.com", "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code, "rejected attempts leave the code usable")
}

func TestUC_01_0001_Exception_PasswordTooLong(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	email := "long-password@example.com"
	code := requestRegistrationCode(t, app, email)
	longPassword := strings.Repeat("A", 71) + "a1" // 73 bytes, with an uppercase letter and a digit.
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": longPassword,
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "INVALID_INPUT", body.Code)
	assert.Equal(t, "INVALID_FORMAT", body.Errors["password"])

	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code, "the rejected long password does not consume the code")
}

func TestUC_01_0001_Exception_PasswordConfirmationMismatch(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	code := requestRegistrationCode(t, app, "confirm@example.com")
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": "confirm@example.com", "code": code, "password": "Password1", "password_confirmation": "Password2",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "INVALID_INPUT", body.Code)
	assert.Contains(t, body.Errors, "password_confirmation")
}

func TestUC_01_0001_Exception_CodeInvalid(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	email := "wrong-code@example.com"
	code := requestRegistrationCode(t, app, email)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": differentCode(code), "password": "Password1",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, "CODE_INVALID", decodeAuthResponse(t, recorder).Code)
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code, "a wrong attempt can be corrected")
}

func TestUC_01_0001_Exception_AttemptsExhausted(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	email := "attempts@example.com"
	code := requestRegistrationCode(t, app, email)
	wrongCode := differentCode(code)
	for attempt := 1; attempt <= 5; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
			"email": email, "code": wrongCode, "password": "Password1",
		})
		wantCode := "CODE_INVALID"
		if attempt == 5 {
			wantCode = "CODE_EXPIRED"
		}
		assert.Equal(t, wantCode, decodeAuthResponse(t, recorder).Code)
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, "CODE_EXPIRED", decodeAuthResponse(t, recorder).Code)
	code = requestRegistrationCode(t, app, email)
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code, "a new code works after exhaustion")
}

func TestUC_01_0001_Exception_CodeExpired(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Auth.RegistrationCodeTTL = 20 * time.Millisecond })
	seedTerms(t, app, testTermsVersion)
	email := "expired@example.com"
	code := requestRegistrationCode(t, app, email)
	waitForTestExpiry(t, 20*time.Millisecond)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, "CODE_EXPIRED", decodeAuthResponse(t, recorder).Code)
	code = requestRegistrationCode(t, app, email)
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code, "requesting a new code is the recovery path")
}

func TestUC_01_0001_Alternative_ResendCode(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	email := "resend@example.com"
	firstCode := requestRegistrationCode(t, app, email)
	secondCode := requestRegistrationCode(t, app, email)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": firstCode, "password": "Password1",
	})
	assert.NotEqual(t, http.StatusCreated, recorder.Code, "the previous code no longer works")
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": secondCode, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code)
}

func TestUC_01_0001_Exception_RegisterRateLimited(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.RateLimit.Register.Count = 2
		cfg.RateLimit.Register.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	for attempt := 1; attempt <= 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
			"email": "limited@example.com", "accepted_terms_version": testTermsVersion,
		})
		require.Equal(t, http.StatusAccepted, recorder.Code)
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "limited@example.com", "accepted_terms_version": testTermsVersion,
	})
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "RATE_LIMITED", body.Code)
	assert.Equal(t, "Bạn thử lại sau vài phút", body.Message)
	assert.Len(t, app.Mailer.Messages(), 2, "a limited attempt sends no e-mail")
}

func TestUC_01_0001_Exception_VerifyRateLimited(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.RateLimit.RegisterVerify.Count = 2
		cfg.RateLimit.RegisterVerify.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	email := "verify-limited@example.com"
	code := differentCode(requestRegistrationCode(t, app, email))
	for attempt := 1; attempt <= 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify",
			map[string]any{"email": email, "code": code, "password": "Password1"})
		require.Equal(t, "CODE_INVALID", decodeAuthResponse(t, recorder).Code)
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify",
		map[string]any{"email": email, "code": code, "password": "Password1"})
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	assert.Equal(t, "RATE_LIMITED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0001_Exception_SaveFailurePreservesCode(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	email := "save-failure@example.com"
	code := requestRegistrationCode(t, app, email)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: email, Password: "Existing1", TermsVersion: testTermsVersion,
	})
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusConflict, recorder.Code)
	assert.Equal(t, "EMAIL_TAKEN", decodeAuthResponse(t, recorder).Code)

	var referenceID string
	require.NoError(t, app.DB.Raw("SELECT ref_id FROM travelers WHERE user_id = ?", userID).Scan(&referenceID).Error)
	require.NoError(t, app.DB.Exec("DELETE FROM terms_acceptances WHERE user_id = ?", userID).Error)
	require.NoError(t, app.DB.Exec("DELETE FROM travelers WHERE user_id = ?", userID).Error)
	require.NoError(t, app.DB.Exec("DELETE FROM users WHERE user_id = ?", userID).Error)
	require.NoError(t, app.DB.Exec("DELETE FROM reference_objects WHERE ref_id = ?", referenceID).Error)
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1",
	})
	assert.Equal(t, http.StatusCreated, recorder.Code, "the same code remains usable after the save failure clears")
}

func TestUC_01_0001_Extra_CodeCheckKeepsCodeForVerify(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	email := "register-code-check@example.com"
	code := requestRegistrationCode(t, app, email)

	wrong := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/code", map[string]any{
		"email": email, "code": differentCode(code),
	})
	assert.Equal(t, http.StatusUnprocessableEntity, wrong.Code)
	assert.Equal(t, "CODE_INVALID", decodeAuthResponse(t, wrong).Code)

	ok := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/code", map[string]any{"email": email, "code": code})
	assert.Equal(t, http.StatusOK, ok.Code)
	verify := postJSON(t, app, http.MethodPost, "/api/v1/auth/register/verify", map[string]any{
		"email": email, "code": code, "password": "Password1", "password_confirmation": "Password1",
	})
	assert.Equal(t, http.StatusCreated, verify.Code, "the check did not use the code up")
}
