package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

type groupReply struct {
	Status int
	Code   string
	Errors map[string]string
	Data   json.RawMessage
}

type groupTrip struct {
	ID            string `json:"id"`
	GroupID       string `json:"group_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Status        string `json:"status"`
	Role          string `json:"role"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	Archived      bool   `json:"archived"`
	Revision      string `json:"revision"`
	ScheduleID    string `json:"schedule_id"`
	DestinationID string `json:"destination_id"`
	MemberCount   int    `json:"member_count"`
	Members       []struct {
		UserID string `json:"user_id"`
		Role   string `json:"role"`
	} `json:"members"`
}

type groupInvite struct {
	ID            string    `json:"id"`
	InviteIDs     []string  `json:"invite_ids"`
	Token         string    `json:"token"`
	TripID        string    `json:"trip_id"`
	TripName      string    `json:"trip_name"`
	ExpiresAt     time.Time `json:"expires_at"`
	AlreadyMember bool      `json:"already_member"`
	Inviter       struct {
		UserID string `json:"user_id"`
	} `json:"inviter"`
	Invited    []string `json:"invited"`
	Recipients []struct {
		UserID string `json:"user_id"`
	} `json:"recipients"`
	Skipped []struct {
		UserID string `json:"user_id"`
		Reason string `json:"reason"`
	} `json:"skipped"`
}

func newGroupApp(t *testing.T, adjust ...func(*config.Config)) *testApp {
	t.Helper()
	app := newTestApp(t, adjust...)
	seedTerms(t, app, testTermsVersion)
	return app
}

func withMaxMembers(limit int) func(*config.Config) {
	return func(cfg *config.Config) { cfg.Groups.MaxMembers = limit }
}

func call(t *testing.T, app *testApp, who friendTestUser, method, path string, body any) groupReply {
	t.Helper()
	recorder := authorizedJSON(t, app, who.token, method, "/api/v1"+path, body)
	var envelope struct {
		Code   string            `json:"code"`
		Errors map[string]string `json:"errors"`
		Data   json.RawMessage   `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), recorder.Body.String())
	return groupReply{Status: recorder.Code, Code: envelope.Code, Errors: envelope.Errors, Data: envelope.Data}
}

func expect(t *testing.T, reply groupReply, status int, code string) groupReply {
	t.Helper()
	require.Equal(t, status, reply.Status, "%s %v", reply.Code, reply.Errors)
	assert.Equal(t, code, reply.Code)
	return reply
}

func read[T any](t *testing.T, reply groupReply) T {
	t.Helper()
	var out T
	require.NoError(t, json.Unmarshal(reply.Data, &out), string(reply.Data))
	return out
}

func createGroupTrip(t *testing.T, app *testApp, leader friendTestUser, name string) groupTrip {
	t.Helper()
	return read[groupTrip](t, expect(t, call(t, app, leader, http.MethodPost, "/trips", map[string]any{"name": name}), http.StatusCreated, ""))
}

func openTrip(t *testing.T, app *testApp, who friendTestUser, tripID string) groupTrip {
	t.Helper()
	return read[groupTrip](t, expect(t, call(t, app, who, http.MethodGet, "/trips/"+tripID, nil), http.StatusOK, ""))
}

func listTrips(t *testing.T, app *testApp, who friendTestUser, body any) []groupTrip {
	t.Helper()
	return read[[]groupTrip](t, expect(t, call(t, app, who, "QUERY", "/trips", body), http.StatusOK, ""))
}

func inviteTo(t *testing.T, app *testApp, inviter friendTestUser, tripID string, people ...friendTestUser) groupReply {
	t.Helper()
	ids := []string{}
	for _, p := range people {
		ids = append(ids, p.id)
	}
	return call(t, app, inviter, http.MethodPost, "/trips/"+tripID+"/invitations", map[string]any{"user_ids": ids})
}

func answer(t *testing.T, app *testApp, who friendTestUser, inviteID, verb string) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/invitations/"+inviteID+"/"+verb, nil)
}

// joinTrip invites a person and lets them accept, the way the app does it.
func joinTrip(t *testing.T, app *testApp, leader friendTestUser, tripID string, who friendTestUser) {
	t.Helper()
	sent := read[groupInvite](t, expect(t, inviteTo(t, app, leader, tripID, who), http.StatusCreated, ""))
	expect(t, answer(t, app, who, sent.InviteIDs[0], "accept"), http.StatusOK, "")
}

func setRole(t *testing.T, app *testApp, actor friendTestUser, tripID string, who friendTestUser, role string) groupReply {
	t.Helper()
	return call(t, app, actor, http.MethodPost, "/trips/"+tripID+"/members/"+who.id+"/role", map[string]any{"role": role})
}

func endTrip(t *testing.T, app *testApp, leader friendTestUser, tripID string) {
	t.Helper()
	expect(t, call(t, app, leader, http.MethodPost, "/trips/"+tripID+"/end", nil), http.StatusOK, "")
}

// trio is one trip with a Trưởng nhóm, a Phó nhóm and a Khách du lịch.
func trio(t *testing.T, app *testApp) (leader, deputy, member friendTestUser, trip groupTrip) {
	t.Helper()
	leader = seedFriendUser(t, app, "leader", "An")
	deputy = seedFriendUser(t, app, "deputy", "Bình")
	member = seedFriendUser(t, app, "member", "Chi")
	trip = createGroupTrip(t, app, leader, "Đà Lạt")
	joinTrip(t, app, leader, trip.ID, deputy)
	joinTrip(t, app, leader, trip.ID, member)
	expect(t, setRole(t, app, leader, trip.ID, deputy, "deputy"), http.StatusOK, "")
	return leader, deputy, member, trip
}

// failWrites makes every write of one kind to a table fail, to play a storage error.
func failWrites(t *testing.T, app *testApp, table, operation string) {
	t.Helper()
	require.NoError(t, app.DB.Exec(`CREATE OR REPLACE FUNCTION fail_write() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'forced write failure'; END $$`).Error)
	require.NoError(t, app.DB.Exec("CREATE TRIGGER fail_write BEFORE "+operation+" ON "+table+
		" FOR EACH ROW EXECUTE FUNCTION fail_write()").Error)
}

func countRows(t *testing.T, app *testApp, query string, args ...any) int64 {
	t.Helper()
	var count int64
	require.NoError(t, app.DB.Raw(query, args...).Scan(&count).Error)
	return count
}
