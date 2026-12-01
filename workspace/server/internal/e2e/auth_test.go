package e2e

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

const testTermsVersion = "2026-12-01"

type authFlowResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AccessToken          string    `json:"access_token"`
		AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
		ReturnTo             string    `json:"return_to"`
		User                 struct {
			ID          string `json:"id"`
			Email       string `json:"email"`
			Username    string `json:"username"`
			DisplayName string `json:"display_name"`
		} `json:"user"`
	} `json:"data"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

func TestUC_01_0001_Basic_RegisterAndVerify(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)

	registered := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "traveler@example.com", "accepted_terms_version": testTermsVersion,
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
	assert.Equal(t, "traveler", auth.Data.User.Username)
	assert.Equal(t, "traveler", auth.Data.User.DisplayName)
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

func TestUC_01_0001_Exception_InvalidInput(t *testing.T) {
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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

func TestUC_01_0001_Alternative_GoogleAccountAttachesPassword(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "google@example.com", Username: "google.user", GoogleSub: "google-subject-1", TermsVersion: testTermsVersion,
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
	assert.Equal(t, "google.user", auth.Data.User.Username)
	var accounts int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM users WHERE email = ?", "google@example.com").Scan(&accounts).Error)
	assert.Equal(t, int64(1), accounts)
	var passwordHash string
	require.NoError(t, app.DB.Raw("SELECT password_hash FROM users WHERE user_id = ?", userID).Scan(&passwordHash).Error)
	assert.NotEmpty(t, passwordHash)
	assert.NotEqual(t, "Password1", passwordHash)
}

func TestUC_01_0001_Alternative_ReturnToInvitation(t *testing.T) {
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t, func(cfg *config.Config) { cfg.Auth.RegistrationCodeTTL = 20 * time.Millisecond })
	seedTerms(t, app, testTermsVersion)
	email := "expired@example.com"
	code := requestRegistrationCode(t, app, email)
	time.Sleep(50 * time.Millisecond)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t, func(cfg *config.Config) {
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
	app := newTestHarness(t, func(cfg *config.Config) {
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
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	email := "save-failure@example.com"
	code := requestRegistrationCode(t, app, email)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: email, Username: "conflicting.user", Password: "Existing1", TermsVersion: testTermsVersion,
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

func TestUC_01_0002_Basic_LoginWithEmailAndUsername(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "signin@example.com", Username: "signin.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	for _, identifier := range []string{"signin@example.com", "signin.user"} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
			"identifier": identifier, "password": "Password1",
		})
		assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		body := decodeAuthResponse(t, recorder)
		assert.True(t, body.Success)
		assert.Equal(t, userID, body.Data.User.ID)
		assert.Equal(t, userID, accessClaims(t, body.Data.AccessToken)["sub"])
		refreshCookie(t, recorder)
	}
}

func TestUC_01_0002_Exception_InvalidCredentials(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "secret@example.com", Username: "secret.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	var codes, messages []string
	for _, input := range []map[string]any{
		{"identifier": "unknown@example.com", "password": "Password1"},
		{"identifier": "secret@example.com", "password": "WrongPassword1"},
	} {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", input)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		body := decodeAuthResponse(t, recorder)
		assert.Equal(t, "INVALID_CREDENTIALS", body.Code)
		assert.Empty(t, recorder.Result().Cookies())
		codes = append(codes, body.Code)
		messages = append(messages, body.Message)
	}
	assert.Equal(t, codes[0], codes[1])
	assert.Equal(t, messages[0], messages[1])
	assert.Equal(t, "Thông tin đăng nhập không đúng", messages[0])
}

func TestUC_01_0002_Exception_LoginRateLimited(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) {
		cfg.RateLimit.Login.Count = 2
		cfg.RateLimit.Login.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "login-limit@example.com", Username: "login.limit", Password: "Password1", TermsVersion: testTermsVersion,
	})
	for attempt := 1; attempt <= 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
			map[string]any{"identifier": "login-limit@example.com", "password": "WrongPassword1"})
		require.Equal(t, "INVALID_CREDENTIALS", decodeAuthResponse(t, recorder).Code)
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": "login-limit@example.com", "password": "WrongPassword1"})
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
	assert.Equal(t, "RATE_LIMITED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0002_Exception_LoginRateLimitCountsOnlyFailures(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) {
		cfg.RateLimit.Login.Count = 2
		cfg.RateLimit.Login.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "failure-limit@example.com", Username: "failure.limit", Password: "Password1", TermsVersion: testTermsVersion,
	})
	for attempt := 0; attempt < 3; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
			map[string]any{"identifier": "failure-limit@example.com", "password": "Password1"})
		require.Equal(t, http.StatusOK, recorder.Code, "successful sign-ins must not consume failure quota: %s", recorder.Body.String())
	}
	for attempt := 0; attempt < 2; attempt++ {
		recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
			map[string]any{"identifier": "failure-limit@example.com", "password": "WrongPassword1"})
		require.Equal(t, http.StatusUnauthorized, recorder.Code, recorder.Body.String())
	}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": "failure-limit@example.com", "password": "Password1"})
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code, "the failure limit is checked before comparing the correct password")
	assert.Equal(t, "RATE_LIMITED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0002_Exception_AccountLocked(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "locked@example.com", Username: "locked.user", Password: "Password1", TermsVersion: testTermsVersion, Locked: true,
	})
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": "locked.user", "password": "WrongPassword1"})
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, "INVALID_CREDENTIALS", decodeAuthResponse(t, recorder).Code, "a wrong password reveals neither existence nor lock state")

	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": "locked.user", "password": "Password1"})
	assert.Equal(t, http.StatusForbidden, recorder.Code)
	assert.Equal(t, "ACCOUNT_LOCKED", decodeAuthResponse(t, recorder).Code)
	var sessions int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM login_sessions").Scan(&sessions).Error)
	assert.Zero(t, sessions)
}

func TestUC_01_0002_Alternative_AcceptUpdatedTerms(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	const newerTerms = "2027-01-01"
	seedTerms(t, app, newerTerms)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "terms@example.com", Username: "terms.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	input := map[string]any{"identifier": "terms.user", "password": "Password1"}
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", input)
	assert.Equal(t, http.StatusConflict, recorder.Code)
	assert.Equal(t, "TERMS_OUTDATED", decodeAuthResponse(t, recorder).Code)
	assert.Empty(t, recorder.Result().Cookies())

	input["accepted_terms_version"] = newerTerms
	recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/login", input)
	assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var acceptedAt time.Time
	require.NoError(t, app.DB.Raw("SELECT accepted_at FROM terms_acceptances WHERE user_id = ? AND terms_version = ?", userID, newerTerms).Scan(&acceptedAt).Error)
	assert.False(t, acceptedAt.IsZero())
}

func TestUC_01_0002_Exception_DeclineUpdatedTerms(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedTerms(t, app, "2027-01-01")
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "decline-terms@example.com", Username: "decline.terms", Password: "Password1", TermsVersion: testTermsVersion,
	})
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": "decline.terms", "password": "Password1"})
	assert.Equal(t, http.StatusConflict, recorder.Code)
	assert.Equal(t, "TERMS_OUTDATED", decodeAuthResponse(t, recorder).Code)
	var sessions int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM login_sessions WHERE user_id = ?", userID).Scan(&sessions).Error)
	assert.Zero(t, sessions, "not accepting the new terms opens no session")
}

func TestUC_01_0002_Alternative_ReturnToInvitation(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "invited-login@example.com", Username: "invited.login", Password: "Password1", TermsVersion: testTermsVersion,
	})
	const returnTo = "/invitations/invite-token-456"
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": "invited.login", "password": "Password1", "return_to": returnTo})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, returnTo, decodeAuthResponse(t, recorder).Data.ReturnTo)
}

func requestRegistrationCode(t *testing.T, app *testHarness, email string) string {
	t.Helper()
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": email, "accepted_terms_version": testTermsVersion,
	})
	require.Equal(t, http.StatusAccepted, recorder.Code, recorder.Body.String())
	messages := app.Mailer.Messages()
	require.NotEmpty(t, messages)
	return messages[len(messages)-1].Body
}

func differentCode(actual string) string {
	if actual != "000000" {
		return "000000"
	}
	return "111111"
}

func seedTerms(t *testing.T, app *testHarness, version string) {
	t.Helper()
	require.NoError(t, app.DB.Exec("INSERT INTO terms (version, content) VALUES (?, ?)", version, "test terms").Error)
}

func postJSON(t *testing.T, app *testHarness, method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeAuthResponse(t *testing.T, recorder *httptest.ResponseRecorder) authFlowResponse {
	t.Helper()
	var response authFlowResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	return response
}

func refreshCookie(t *testing.T, recorder *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "harmotrek_refresh" {
			assert.NotEmpty(t, cookie.Value)
			return cookie
		}
	}
	t.Fatal("refresh cookie not set")
	return nil
}

func accessClaims(t *testing.T, token string) map[string]any {
	t.Helper()
	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	decoded, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)
	var claims map[string]any
	require.NoError(t, json.Unmarshal(decoded, &claims))
	return claims
}

func TestAuthRefresh_Rotation(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "refresh@example.com", Username: "refresh.user", Password: "Password1", TermsVersion: testTermsVersion})
	loggedIn, originalCookie := loginForTest(t, app, "refresh.user")

	// JWT NumericDate values have second precision; move to a new second to observe renewal.
	time.Sleep(1100 * time.Millisecond)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, originalCookie)
	assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	rotated := decodeAuthResponse(t, recorder)
	newCookie := refreshCookie(t, recorder)
	assert.NotEqual(t, originalCookie.Value, newCookie.Value)
	assert.NotEqual(t, loggedIn.Data.AccessToken, rotated.Data.AccessToken)
	assert.Equal(t, accessClaims(t, loggedIn.Data.AccessToken)["sub"], accessClaims(t, rotated.Data.AccessToken)["sub"])
	assert.Equal(t, accessClaims(t, loggedIn.Data.AccessToken)["sid"], accessClaims(t, rotated.Data.AccessToken)["sid"])
	assert.Equal(t, originalCookie.Expires.Unix(), newCookie.Expires.Unix(), "rotation preserves the original session expiry")
}

func TestAuthRefresh_ReuseRevokesSession(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "reuse@example.com", Username: "reuse.user", Password: "Password1", TermsVersion: testTermsVersion})
	_, originalCookie := loginForTest(t, app, "reuse.user")
	rotatedRecorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, originalCookie)
	require.Equal(t, http.StatusOK, rotatedRecorder.Code, rotatedRecorder.Body.String())
	currentCookie := refreshCookie(t, rotatedRecorder)

	replayed := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, originalCookie)
	assert.Equal(t, http.StatusUnauthorized, replayed.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, replayed).Code)
	current := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, currentCookie)
	assert.Equal(t, http.StatusUnauthorized, current.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, current).Code, "the whole session is revoked after reuse")
}

func TestAuthRefresh_Expired(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) { cfg.Auth.RefreshTokenTTL = 20 * time.Millisecond })
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "refresh-expired@example.com", Username: "refresh.expired", Password: "Password1", TermsVersion: testTermsVersion})
	_, cookie := loginForTest(t, app, "refresh.expired")
	time.Sleep(50 * time.Millisecond)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, cookie)
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0005_Basic_Logout(t *testing.T) {
	app := newTestHarness(t)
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

func TestAuthenticate_LockedAccount(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "middleware@example.com", Username: "middleware.user", Password: "Password1", TermsVersion: testTermsVersion})

	unauthenticated := postJSON(t, app, http.MethodPost, "/api/v1/trips", map[string]any{"name": "Private trip"})
	assert.Equal(t, http.StatusUnauthorized, unauthenticated.Code)
	assert.Equal(t, "UNAUTHENTICATED", decodeAuthResponse(t, unauthenticated).Code)
	loggedIn, _ := loginForTest(t, app, "middleware.user")
	created := authorizedJSON(t, app, loggedIn.Data.AccessToken, http.MethodPost, "/api/v1/trips", map[string]any{"name": "Private trip"})
	assert.Equal(t, http.StatusCreated, created.Code, created.Body.String())

	require.NoError(t, app.DB.Exec("UPDATE users SET is_locked = true WHERE user_id = ?", loggedIn.Data.User.ID).Error)
	locked := authorizedJSON(t, app, loggedIn.Data.AccessToken, http.MethodPost, "/api/v1/trips", map[string]any{"name": "Locked trip"})
	assert.Equal(t, http.StatusForbidden, locked.Code)
	assert.Equal(t, "ACCOUNT_LOCKED", decodeAuthResponse(t, locked).Code)
}

func loginForTest(t *testing.T, app *testHarness, identifier string) (authFlowResponse, *http.Cookie) {
	t.Helper()
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"identifier": identifier, "password": "Password1"})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	return decodeAuthResponse(t, recorder), refreshCookie(t, recorder)
}

func authorizedJSON(t *testing.T, app *testHarness, token, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(method, path, bytes.NewReader(encoded))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
}

type authUserFixture struct {
	Email        string
	Username     string
	DisplayName  string
	Password     string
	GoogleSub    string
	TermsVersion string
	Locked       bool
}

func seedAuthUser(t *testing.T, app *testHarness, fixture authUserFixture) string {
	t.Helper()
	userID := uuid.NewString()
	referenceID := uuid.NewString()
	var passwordHash *string
	if fixture.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(fixture.Password), bcrypt.DefaultCost)
		require.NoError(t, err)
		encoded := string(hash)
		passwordHash = &encoded
	}
	var googleSub, googleLinkedAt any
	if fixture.GoogleSub != "" {
		googleSub = fixture.GoogleSub
		googleLinkedAt = time.Now()
	}
	displayName := fixture.DisplayName
	if displayName == "" {
		displayName = fixture.Username
	}
	tx := app.DB.Begin()
	require.NoError(t, tx.Error)
	require.NoError(t, tx.Exec(`INSERT INTO users
		(user_id, email, username, password_hash, type, email_verified_at, google_sub, google_linked_at, is_locked)
		VALUES (?, ?, ?, ?, 'traveler', now(), ?, ?, ?)`,
		userID, fixture.Email, fixture.Username, passwordHash, googleSub, googleLinkedAt, fixture.Locked).Error)
	require.NoError(t, tx.Exec("INSERT INTO reference_objects (ref_id) VALUES (?)", referenceID).Error)
	require.NoError(t, tx.Exec("INSERT INTO travelers (user_id, ref_id, display_name) VALUES (?, ?, ?)", userID, referenceID, displayName).Error)
	if fixture.TermsVersion != "" {
		require.NoError(t, tx.Exec("INSERT INTO terms_acceptances (user_id, terms_version) VALUES (?, ?)", userID, fixture.TermsVersion).Error)
	}
	require.NoError(t, tx.Commit().Error)
	return userID
}

func mapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}
