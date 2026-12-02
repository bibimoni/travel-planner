package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func TestUC_01_0002_Basic_LoginWithEmailAndUsername(t *testing.T) {
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t, func(cfg *config.Config) {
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
	app := newTestApp(t, func(cfg *config.Config) {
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

func TestUC_01_0002_Extra_LoginFailureLimitIsAtomic(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.RateLimit.Login.Count = 3
		cfg.RateLimit.Login.IdentifierCount = 100
		cfg.RateLimit.Login.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "atomic-limit@example.com", Username: "atomic.limit", Password: "Password1", TermsVersion: testTermsVersion})

	const attempts = 12
	start := make(chan struct{})
	recorders := make([]*httptest.ResponseRecorder, attempts)
	var wg sync.WaitGroup
	for index := range recorders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			recorders[index] = postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
				"identifier": "atomic.limit", "password": "WrongPassword1",
			})
		}()
	}
	close(start)
	wg.Wait()

	statuses := map[int]int{}
	for _, recorder := range recorders {
		statuses[recorder.Code]++
	}
	assert.Equal(t, 3, statuses[http.StatusUnauthorized], "only the configured three reservations reach password comparison: %v", statuses)
	assert.Equal(t, attempts-3, statuses[http.StatusTooManyRequests], "all excess concurrent attempts are rejected before bcrypt: %v", statuses)
}

func TestUC_01_0002_Extra_LoginLimitIsolatesClientNetworks(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.RateLimit.Login.Count = 2
		cfg.RateLimit.Login.IdentifierCount = 10
		cfg.RateLimit.Login.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "network-limit@example.com", Username: "network.limit", Password: "Password1", TermsVersion: testTermsVersion})

	for attempt := 0; attempt < 2; attempt++ {
		recorder := postLoginFromIP(t, app, "203.0.113.10", "network.limit", "WrongPassword1")
		require.Equal(t, http.StatusUnauthorized, recorder.Code, recorder.Body.String())
	}
	assert.Equal(t, http.StatusTooManyRequests, postLoginFromIP(t, app, "203.0.113.10", "network.limit", "Password1").Code)
	victim := postLoginFromIP(t, app, "203.0.113.11", "network.limit", "Password1")
	assert.Equal(t, http.StatusOK, victim.Code, "another client network retains its own reservation budget: %s", victim.Body.String())
}

func TestUC_01_0002_Exception_LoginIdentifierLimitAcrossNetworks(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) {
		cfg.RateLimit.Login.Count = 2
		cfg.RateLimit.Login.IdentifierCount = 3
		cfg.RateLimit.Login.Window = time.Minute
	})
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "global-limit@example.com", Username: "global.limit", Password: "Password1", TermsVersion: testTermsVersion})

	for _, attempt := range []struct{ ip, password string }{
		{"203.0.113.20", "WrongPassword1"},
		{"203.0.113.20", "WrongPassword1"},
		{"203.0.113.21", "WrongPassword1"},
	} {
		recorder := postLoginFromIP(t, app, attempt.ip, "global.limit", attempt.password)
		require.Equal(t, http.StatusUnauthorized, recorder.Code, recorder.Body.String())
	}
	recorder := postLoginFromIP(t, app, "203.0.113.22", "global.limit", "Password1")
	assert.Equal(t, http.StatusTooManyRequests, recorder.Code, "the independent identifier threshold applies even from a fresh network")
	assert.Equal(t, "RATE_LIMITED", decodeAuthResponse(t, recorder).Code)
}

func postLoginFromIP(t *testing.T, app *testApp, ip, identifier, password string) *httptest.ResponseRecorder {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{"identifier": identifier, "password": password})
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(encoded))
	request.RemoteAddr = ip + ":12345"
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
}

func TestUC_01_0002_Exception_AccountLocked(t *testing.T) {
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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
	app := newTestApp(t)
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

func TestUC_01_0002_Extra_RefreshRotation(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "refresh@example.com", Username: "refresh.user", Password: "Password1", TermsVersion: testTermsVersion})
	loggedIn, originalCookie := loginForTest(t, app, "refresh.user")

	var recorder *httptest.ResponseRecorder
	var rotated authFlowResponse
	newCookie := originalCookie
	// JWT NumericDate values have second precision; rotate again if the first token shares that second.
	require.Eventually(t, func() bool {
		recorder = postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, newCookie)
		if recorder.Code != http.StatusOK {
			return false
		}
		rotated = decodeAuthResponse(t, recorder)
		newCookie = refreshCookie(t, recorder)
		return rotated.Data.AccessToken != loggedIn.Data.AccessToken
	}, 2*time.Second, 10*time.Millisecond)
	assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.NotEqual(t, originalCookie.Value, newCookie.Value)
	assert.NotEqual(t, loggedIn.Data.AccessToken, rotated.Data.AccessToken)
	assert.Equal(t, accessClaims(t, loggedIn.Data.AccessToken)["sub"], accessClaims(t, rotated.Data.AccessToken)["sub"])
	assert.Equal(t, accessClaims(t, loggedIn.Data.AccessToken)["sid"], accessClaims(t, rotated.Data.AccessToken)["sid"])
	assert.Equal(t, originalCookie.Expires.Unix(), newCookie.Expires.Unix(), "rotation preserves the original session expiry")
}

func TestUC_01_0002_Extra_RefreshReuseRevokesSession(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Auth.RefreshReuseGraceWindow = 0 })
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

func TestUC_01_0002_Extra_ConcurrentRefreshWithinGraceThenReuseOutsideWindow(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "parallel-refresh@example.com", Username: "parallel.refresh", Password: "Password1", TermsVersion: testTermsVersion})
	_, originalCookie := loginForTest(t, app, "parallel.refresh")

	start := make(chan struct{})
	recorders := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup
	for index := range recorders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			recorders[index] = postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, originalCookie)
		}()
	}
	close(start)
	wg.Wait()

	var currentCookie *http.Cookie
	cookieResponses := 0
	for _, recorder := range recorders {
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		cookies := recorder.Result().Cookies()
		if len(cookies) == 0 {
			continue
		}
		cookieResponses++
		require.Len(t, cookies, 1)
		require.Equal(t, common.RefreshCookieName, cookies[0].Name)
		currentCookie = cookies[0]
	}
	require.Equal(t, 1, cookieResponses, "only the winning refresh sets a cookie")
	require.NotNil(t, currentCookie)

	require.NoError(t, app.DB.Exec("UPDATE used_refresh_tokens SET rotated_at = now() - interval '2 minutes'").Error)
	winner := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, currentCookie)
	require.Equal(t, http.StatusOK, winner.Code, winner.Body.String(), "the winner's token stays usable after the grace window")
	currentCookie = refreshCookie(t, winner)
	alive := authorizedJSON(t, app, decodeAuthResponse(t, winner).Data.AccessToken, http.MethodGet, "/api/v1/me/sessions", nil)
	require.Equal(t, http.StatusOK, alive.Code, alive.Body.String())

	replayed := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, originalCookie)
	assert.Equal(t, http.StatusUnauthorized, replayed.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, replayed).Code)
	revoked := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, currentCookie)
	assert.Equal(t, http.StatusUnauthorized, revoked.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, revoked).Code)
}

func TestUC_01_0002_Extra_IdentifierPrefersEmailMatch(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "username-owner@example.com", Username: "shared@example.com", Password: "Password1", TermsVersion: testTermsVersion})
	emailUserID := seedAuthUser(t, app, authUserFixture{Email: "shared@example.com", Username: "email.owner", Password: "Password1", TermsVersion: testTermsVersion})

	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"identifier": "shared@example.com", "password": "Password1",
	})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, emailUserID, decodeAuthResponse(t, recorder).Data.User.ID)
}

func TestUC_01_0002_Extra_RefreshExpired(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Auth.RefreshTokenTTL = 20 * time.Millisecond })
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{Email: "refresh-expired@example.com", Username: "refresh.expired", Password: "Password1", TermsVersion: testTermsVersion})
	_, cookie := loginForTest(t, app, "refresh.expired")
	waitForTestExpiry(t, 20*time.Millisecond)
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/refresh", nil, cookie)
	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, "SESSION_REVOKED", decodeAuthResponse(t, recorder).Code)
}

func TestUC_01_0002_Exception_AuthenticateLockedAccount(t *testing.T) {
	app := newTestApp(t)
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
