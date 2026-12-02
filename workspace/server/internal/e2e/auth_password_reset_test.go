package e2e

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestUC_01_0004_Basic_ForgotAndResetPassword(t *testing.T) {
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t, func(cfg *config.Config) {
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t, func(cfg *config.Config) { cfg.Auth.ResetCodeTTL = 20 * time.Millisecond })
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "reset-expired@example.com", Username: "reset.expired", Password: "Password1", TermsVersion: testTermsVersion,
	})
	email := "reset-expired@example.com"
	code := requestPasswordResetCode(t, app, email)
	waitForTestExpiry(t, 20*time.Millisecond)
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
	app := newTestApp(t, func(cfg *config.Config) { cfg.Auth.AttemptLimit = 2 })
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
	app := newTestApp(t, func(cfg *config.Config) {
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

func TestUC_01_0004_Extra_NewCodeInvalidatesPrevious(t *testing.T) {
	app := newTestApp(t)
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

func TestUC_01_0004_Extra_StaleLoginCannotCreateSessionAfterReset(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{Email: "stale-login@example.com", Username: "stale.login", Password: "Password1", TermsVersion: testTermsVersion})
	code := requestPasswordResetCode(t, app, "stale-login@example.com")
	reset := postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
		"email": "stale-login@example.com", "code": code, "password": "NewPassword2",
	})
	require.Equal(t, http.StatusOK, reset.Code, reset.Body.String())

	sessions := service.NewSessionService(repository.NewLoginSessionRepository(app.DB), service.SessionConfig{RefreshTokenTTL: time.Hour})
	_, _, _, err := sessions.Start(context.Background(), userID, "stale login", 0)
	assert.ErrorIs(t, err, model.ErrInvalidCredentials)
	var sessionCount int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM login_sessions WHERE user_id = ?", userID).Scan(&sessionCount).Error)
	assert.Zero(t, sessionCount)
}

func TestUC_01_0004_Extra_ConcurrentResetCodeIsSingleUse(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "single-reset@example.com", Username: "single.reset", Password: "Password1", TermsVersion: testTermsVersion})
	email := "single-reset@example.com"
	code := requestPasswordResetCode(t, app, email)
	passwords := []string{"NewPassword2", "OtherPassword3"}

	start := make(chan struct{})
	recorders := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup
	for index := range recorders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			recorders[index] = postJSON(t, app, http.MethodPost, "/api/v1/auth/password/reset", map[string]any{
				"email": email, "code": code, "password": passwords[index],
			})
		}()
	}
	close(start)
	wg.Wait()

	successes := 0
	winningPassword := ""
	for index, recorder := range recorders {
		if recorder.Code == http.StatusOK {
			successes++
			winningPassword = passwords[index]
		} else {
			assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
			assert.Equal(t, "CODE_EXPIRED", decodeAuthResponse(t, recorder).Code)
		}
	}
	require.Equal(t, 1, successes)
	login := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "single.reset", "password": winningPassword,
	})
	assert.Equal(t, http.StatusOK, login.Code, login.Body.String())
}

func TestUC_01_0004_Extra_RevocationFailurePreservesHash(t *testing.T) {
	assertPasswordRevocationFailurePreservesHash(t, "reset")
}

func requestPasswordResetCode(t *testing.T, app *testApp, email string) string {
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
