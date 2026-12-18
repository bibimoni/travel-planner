package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

type groupMember struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

func listMembers(t *testing.T, app *testApp, who friendTestUser, tripID string) []groupMember {
	t.Helper()
	return read[[]groupMember](t, expect(t, call(t, app, who, http.MethodGet, "/trips/"+tripID+"/members", nil), http.StatusOK, ""))
}

func TestUC_03_0002_Basic_MembersWithRoles(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)

	members := listMembers(t, app, member, trip.ID)

	assert.Equal(t, []groupMember{{leader.id, "An", "leader"}, {deputy.id, "Bình", "deputy"}, {member.id, "Chi", "member"}}, members)
}

func TestUC_03_0002_Exception_JustRemoved(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusOK, "")

	expect(t, call(t, app, member, http.MethodGet, "/trips/"+trip.ID+"/members", nil), http.StatusNotFound, "TRIP_NOT_FOUND")
}
