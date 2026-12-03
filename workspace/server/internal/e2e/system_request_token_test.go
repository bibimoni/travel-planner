package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/middleware"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// The run token is the only credential a Harness run may use, so every way it can be
// wrong is checked through the real route: another run, another chuyến đi, a tool the
// token does not carry, a token past its life, a run that already ended, and a user
// token where only a run token belongs.

// tokenFor signs a run token directly, the way Gin does before calling the Harness.
func tokenFor(t *testing.T, app *testApp, requestID, tripID string, tools []string, ttl service.RunTokenConfig) string {
	t.Helper()
	tokens := service.NewRunTokenService(ttl, app.Requests)
	run := service.RunToken{RequestID: requestID, UserID: app.lastSenderID, TripID: tripID, Tools: tools}
	signed, err := tokens.Sign(t.Context(), run)
	require.NoError(t, err)
	return signed
}

func TestUC_05_0007_Extra_RunTokenOnlyWorksForItsOwnRun(t *testing.T) {
	app, _ := newRequestApp(t)
	member := seedRequestUser(t, app, "token-run", "Bảo")
	other := seedRequestUser(t, app, "token-run-2", "Cường")

	// A real completed run, so a valid token for it can be forged and then rejected
	// because the run is no longer processing.
	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	requestID := requestIDFromRunStarted(t, sent)
	require.Equal(t, "completed", waitForRequest(t, app, member, requestID))

	config := service.RunTokenConfig{Secret: app.TokenSecret, TTL: app.TokenTTL}
	app.lastSenderID = member.id
	valid := tokenFor(t, app, requestID, member.tripID, []string{middleware.AgentToolFAQ}, config)

	t.Run("a token for a run that already ended is refused", func(t *testing.T) {
		status, code := probeAgentFAQ(t, app, valid)
		assert.Equal(t, http.StatusUnauthorized, status)
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})

	t.Run("a token for an unknown run is refused", func(t *testing.T) {
		stale := tokenFor(t, app, "11111111-1111-1111-1111-111111111111", member.tripID,
			[]string{middleware.AgentToolFAQ}, config)
		status, code := probeAgentFAQ(t, app, stale)
		assert.Equal(t, http.StatusUnauthorized, status)
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})

	t.Run("a token for another trip does not borrow this trip's tools", func(t *testing.T) {
		foreign := tokenFor(t, app, requestID, other.tripID, []string{middleware.AgentToolFAQ}, config)
		status, code := probeAgentFAQ(t, app, foreign)
		assert.Equal(t, http.StatusUnauthorized, status, "the run is not processing, whatever the trip")
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})

	t.Run("a token naming a tool the route does not serve is forbidden", func(t *testing.T) {
		// The faq route needs the faq tool; a token that only allows suggest_itinerary
		// is a valid run token, so the refusal is FORBIDDEN and not a bad token.
		withoutFAQ := tokenFor(t, app, requestID, member.tripID, []string{middleware.AgentToolSuggestItinerary}, config)
		status, code := probeAgentFAQ(t, app, withoutFAQ)
		assert.Equal(t, http.StatusForbidden, status)
		assert.Equal(t, "FORBIDDEN", code)
	})

	t.Run("an expired token is refused even with a valid signature", func(t *testing.T) {
		expired := tokenExpiringAt(t, app, requestID, member.tripID, time.Now().Add(-time.Minute))
		status, code := probeAgentFAQ(t, app, expired)
		assert.Equal(t, http.StatusUnauthorized, status)
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})

	t.Run("a token signed with another secret is refused", func(t *testing.T) {
		forged := tokenFor(t, app, requestID, member.tripID, []string{middleware.AgentToolFAQ},
			service.RunTokenConfig{Secret: "not-the-gin-secret", TTL: config.TTL})
		status, code := probeAgentFAQ(t, app, forged)
		assert.Equal(t, http.StatusUnauthorized, status)
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})

	t.Run("a user token is never accepted on an agent route", func(t *testing.T) {
		status, code := probeAgentFAQ(t, app, member.token)
		assert.Equal(t, http.StatusUnauthorized, status)
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})

	t.Run("no token at all is refused", func(t *testing.T) {
		status, code := probeAgentFAQ(t, app, "")
		assert.Equal(t, http.StatusUnauthorized, status)
		assert.Equal(t, "RUN_TOKEN_INVALID", code)
	})
}

// TestUC_05_0007_Extra_RunTokenWorksDuringItsRun is the positive twin of the cases
// above: a token works for its own run, its own trip and its own tool.
func TestUC_05_0007_Extra_RunTokenWorksDuringItsRun(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "token-live", "Dũng")
	var seen int
	var status int
	var code string
	harness.setScript(func(ctx harnessContext) string {
		seen++
		status, code = probeAgentFAQ(t, harness.app, ctx.Token)
		return runStarted(ctx.RunID) + textMessage("answer", "ok") + runFinished(ctx.RunID)
	})

	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	require.Equal(t, 1, seen)
	assert.Equal(t, http.StatusOK, status, "the token works while its run is processing (%s)", code)

	// The same token stops working the moment the run ends.
	token := harness.lastRun(t).Token
	after := waitForRequest(t, app, member, requestIDFromRunStarted(t, sent))
	require.Equal(t, "completed", after)
	status, code = probeAgentFAQ(t, app, token)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Equal(t, "RUN_TOKEN_INVALID", code)
}

// tokenExpiringAt signs a run token whose expiry the caller chooses, so the expiry check
// is exercised with a signature Gin itself would accept.
func tokenExpiringAt(t *testing.T, app *testApp, requestID, tripID string, expiresAt time.Time) string {
	t.Helper()
	claims := jwt.MapClaims{
		"rid": requestID, "tid": tripID, "tools": []string{middleware.AgentToolFAQ},
		"sub": app.lastSenderID, "iat": time.Now().Add(-2 * time.Minute).Unix(), "exp": expiresAt.Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(app.TokenSecret))
	require.NoError(t, err)
	require.NotEmpty(t, uuid.MustParse(tripID))
	return signed
}

// TestUC_05_0007_Extra_RunTokenBindsSenderAndTripDuringALiveRun is the case the earlier
// suite missed: every token below is validly signed and names a run that really is
// processing, so only checking the request id would let all of them through.
func TestUC_05_0007_Extra_RunTokenBindsSenderAndTripDuringALiveRun(t *testing.T) {
	app, harness := newRequestApp(t)
	member := seedRequestUser(t, app, "token-live-owner", "Hạnh")
	other := seedRequestUser(t, app, "token-live-other", "Kiên")

	// The Harness probes the agent route while its run is still open, with tokens it
	// minted by swapping the identity of the live run.
	probing := make(chan probeResult, 4)
	harness.setScript(func(ctx harnessContext) string {
		ownStatus, ownCode := probeAgentFAQ(t, harness.app, ctx.Token)
		probing <- probeResult{"own run", ownStatus, ownCode}

		swappedSender := forgeRunToken(t, app, ctx.RunID, member.tripID, other.id)
		senderStatus, senderCode := probeAgentFAQ(t, harness.app, swappedSender)
		probing <- probeResult{"other sender", senderStatus, senderCode}

		swappedTrip := forgeRunToken(t, app, ctx.RunID, other.tripID, member.id)
		tripStatus, tripCode := probeAgentFAQ(t, harness.app, swappedTrip)
		probing <- probeResult{"other trip", tripStatus, tripCode}

		// Both wrong at once, the shape a leaked token takes when only the id is checked.
		both := forgeRunToken(t, app, ctx.RunID, other.tripID, other.id)
		foreignStatus, foreignCode := probeAgentFAQ(t, harness.app, both)
		probing <- probeResult{"other sender and trip", foreignStatus, foreignCode}

		return runStarted(ctx.RunID) + textMessage("answer", "ok") + runFinished(ctx.RunID)
	})

	sent := sendRequest(t, app, member.token, member.tripID, runAgentInput("", "Câu hỏi"))
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	require.Equal(t, "completed", waitForRequest(t, app, member, requestIDFromRunStarted(t, sent)))
	close(probing)

	results := map[string]probeResult{}
	for result := range probing {
		results[result.name] = result
	}
	require.Len(t, results, 4)
	assert.Equal(t, probeResult{"own run", http.StatusOK, ""}, results["own run"],
		"the run's own token must still work while it is processing")
	for _, name := range []string{"other sender", "other trip", "other sender and trip"} {
		result := results[name]
		assert.Equal(t, http.StatusUnauthorized, result.status, "%s must be refused, got %q", name, result.code)
		assert.Equal(t, "RUN_TOKEN_INVALID", result.code, name)
	}
}

// probeResult is one agent-route answer observed from inside a run.
type probeResult struct {
	name   string
	status int
	code   string
}

// forgeRunToken signs a token that claims a different sender or trip for an existing run.
func forgeRunToken(t *testing.T, app *testApp, requestID, tripID, senderID string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"rid": requestID, "tid": tripID, "tools": []string{middleware.AgentToolFAQ},
		"sub": senderID, "iat": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(5 * time.Minute).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(app.TokenSecret))
	require.NoError(t, err)
	require.NotEmpty(t, uuid.MustParse(tripID))
	require.NotEmpty(t, uuid.MustParse(senderID))
	return signed
}
