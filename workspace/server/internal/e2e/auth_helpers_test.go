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

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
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
			DisplayName string `json:"display_name"`
		} `json:"user"`
	} `json:"data"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

type authUserFixture struct {
	Email        string
	DisplayName  string
	Password     string
	GoogleSub    string
	TermsVersion string
	Locked       bool
}

func requestRegistrationCode(t *testing.T, app *testApp, email string) string {
	t.Helper()
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": email, "accepted_terms_version": testTermsVersion,
	})
	require.Equal(t, http.StatusAccepted, recorder.Code, recorder.Body.String())
	messages := app.Mailer.Messages()
	require.NotEmpty(t, messages)
	return messages[len(messages)-1].Body
}

func waitForTestExpiry(t *testing.T, ttl time.Duration) {
	t.Helper()
	expiresAt := time.Now().Add(2 * ttl)
	require.Eventually(t, func() bool { return !time.Now().Before(expiresAt) }, time.Second, time.Millisecond)
}

func differentCode(actual string) string {
	if actual != "000000" {
		return "000000"
	}
	return "111111"
}

func seedTerms(t *testing.T, app *testApp, version string) {
	t.Helper()
	require.NoError(t, app.DB.Exec("INSERT INTO terms (version, content) VALUES (?, ?)", version, "test terms").Error)
}

type termsBody struct {
	Version string `json:"version"`
	Content string `json:"content"`
}

func currentTerms(t *testing.T, app *testApp) termsBody {
	t.Helper()
	recorder := postJSON(t, app, http.MethodGet, "/api/v1/terms/current", nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var body struct {
		Success bool      `json:"success"`
		Data    termsBody `json:"data"`
	}
	decodeTestJSON(t, recorder, &body)
	require.True(t, body.Success)
	return body.Data
}

func postJSON(t *testing.T, app *testApp, method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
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
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeTestJSON(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), target), recorder.Body.String())
}

func decodeAuthResponse(t *testing.T, recorder *httptest.ResponseRecorder) authFlowResponse {
	t.Helper()
	var response authFlowResponse
	decodeTestJSON(t, recorder, &response)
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

func loginForTest(t *testing.T, app *testApp, email string) (authFlowResponse, *http.Cookie) {
	t.Helper()
	recorder := postJSON(t, app, http.MethodPost, "/api/v1/auth/login",
		map[string]any{"email": email, "password": "Password1"})
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	return decodeAuthResponse(t, recorder), refreshCookie(t, recorder)
}

func authorizedJSON(t *testing.T, app *testApp, token, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(method, path, bytes.NewReader(encoded))
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
}

func seedAuthUser(t *testing.T, app *testApp, fixture authUserFixture) string {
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
		displayName = fixture.Email[:strings.LastIndex(fixture.Email, "@")]
	}
	tx := app.DB.Begin()
	require.NoError(t, tx.Error)
	require.NoError(t, tx.Exec(`INSERT INTO users
		(user_id, email, password_hash, type, email_verified_at, google_sub, google_linked_at, is_locked)
		VALUES (?, ?, ?, 'traveler', now(), ?, ?, ?)`,
		userID, fixture.Email, passwordHash, googleSub, googleLinkedAt, fixture.Locked).Error)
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

func loginWithDeviceForTest(t *testing.T, app *testApp, email, password, device string) (authFlowResponse, *http.Cookie) {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{"email": email, "password": password})
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(string(encoded)))
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	request.Header.Set(common.HeaderUserAgent, device)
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

func assertPasswordRevocationFailurePreservesHash(t *testing.T, flow string) {
	for _, flow := range []string{flow} {
		t.Run(flow, func(t *testing.T) {
			app := newTestApp(t)
			seedTerms(t, app, testTermsVersion)
			email := flow + "-revocation@example.com"
			userID := seedAuthUser(t, app, authUserFixture{
				Email: email, Password: "Password1", TermsVersion: testTermsVersion,
			})
			current, _ := loginForTest(t, app, email)
			loginForTest(t, app, email)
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
