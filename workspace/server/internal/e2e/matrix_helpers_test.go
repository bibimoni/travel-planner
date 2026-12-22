package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const testRequestID = "matrix-test-request"

// matrixDown makes the named Matrix calls fail, or every call when none is named.
func matrixDown(app *testApp, calls ...string) {
	app.Matrix.FailWhen(func(call, _ string) error {
		if len(calls) == 0 || slices.Contains(calls, call) {
			return errors.New("synapse is down")
		}
		return nil
	})
}

func conversationOf(t *testing.T, app *testApp, tripID string) string {
	t.Helper()
	var id string
	require.NoError(t, app.DB.Raw(`SELECT c.conversation_id FROM conversations c JOIN trips t ON t.group_id = c.group_id
		WHERE t.trip_id = ?`, tripID).Scan(&id).Error)
	return id
}

func chatRoom(t *testing.T, app *testApp, tripID string) service.StubRoom {
	t.Helper()
	room, ok := app.Matrix.Room(conversationOf(t, app, tripID))
	require.True(t, ok, "the trip has no room")
	return room
}

// callLogged is call with a known request id; it also returns what the server logged.
func callLogged(t *testing.T, app *testApp, who friendTestUser, method, path string, body any) (groupReply, string) {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	var logs bytes.Buffer
	request := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(encoded))
	request = request.WithContext(logger.WithContext(request.Context(), zerolog.New(&logs)))
	request.Header.Set(common.HeaderContentType, common.ContentTypeJSON)
	request.Header.Set(common.HeaderRequestID, testRequestID)
	if who.token != "" {
		request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+who.token)
	}
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	reply := groupReply{Status: recorder.Code}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &reply), recorder.Body.String())
	return reply, logs.String()
}

func assertMatrixFailureLogged(t *testing.T, logs string) {
	t.Helper()
	for line := range strings.Lines(logs) {
		if strings.Contains(line, "synapse is down") {
			assert.Contains(t, line, `"request_id":"`+testRequestID+`"`)
			return
		}
	}
	t.Errorf("no Matrix failure in the log:\n%s", logs)
}

func openChat(t *testing.T, app *testApp, who friendTestUser, tripID string) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/trips/"+tripID+"/matrix/join", nil)
}
