package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func leave(t *testing.T, app *testApp, who friendTestUser, tripID string) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPost, "/trips/"+tripID+"/leave", nil)
}

func TestUC_03_0003_Basic_LeaveAndJoinAgain(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)

	expect(t, leave(t, app, member, trip.ID), http.StatusOK, "")
	assert.Empty(t, listTrips(t, app, member, nil))
	assert.NotContains(t, chatRoom(t, app, trip.ID).Members, member.id)

	joinTrip(t, app, leader, trip.ID, member)
	assert.Equal(t, int64(2), countRows(t, app, "SELECT count(*) FROM group_members WHERE group_id = ? AND user_id = ?", trip.GroupID, member.id))
	assert.Len(t, listMembers(t, app, member, trip.ID), 3)
	assert.Equal(t, member.displayName, chatRoom(t, app, trip.ID).Members[member.id])
}

func TestUC_03_0003_Exception_LeaderMustHandOverFirst(t *testing.T) {
	app := newGroupApp(t)
	leader, _, _, trip := trio(t, app)

	expect(t, leave(t, app, leader, trip.ID), http.StatusConflict, "LEADER_MUST_HAND_OVER")
}

func TestUC_03_0003_Exception_OnlyMemberArchivesInstead(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "alone", "An")
	trip := createGroupTrip(t, app, me, "Huế")

	expect(t, leave(t, app, me, trip.ID), http.StatusConflict, "LAST_MEMBER_MUST_ARCHIVE")
}

// Cancelling the confirmation sends nothing; membership is what it was.
func TestUC_03_0003_Exception_CancelKeepsMembership(t *testing.T) {
	app := newGroupApp(t)
	_, _, member, trip := trio(t, app)

	assert.Len(t, listMembers(t, app, member, trip.ID), 3)
}

// TestUC_03_0003_Alternative_AFinalizedItineraryIsReckonedAgain is flow 4.2, and 3.2 of UC-03-0004.
func TestUC_03_0003_Alternative_AFinalizedItineraryIsReckonedAgain(t *testing.T) {
	for name, depart := range map[string]func(*testing.T, *testApp, requestUser, requestUser) groupReply{
		"leaves": func(t *testing.T, app *testApp, _, leaver requestUser) groupReply {
			return leave(t, app, leaver.asFriend(), leaver.tripID)
		},
		"is removed": func(t *testing.T, app *testApp, leader, leaver requestUser) groupReply {
			return removeMember(t, app, leader.asFriend(), leader.tripID, leaver.asFriend())
		},
	} {
		t.Run(name, func(t *testing.T) {
			app, _, worker := newPlanApp(t)
			leader := seedRequestUser(t, app, "reckon", "Lan")
			leaver := addTripMember(t, app, leader, "reckon-leaver", "Vũ")
			short := addTripMember(t, app, leader, "reckon-short", "Hà")
			worker.answerFeasible()
			plan := finalizedPlan(t, app, leader, 10)
			// Shared: two days of lodging at 300,000 (the second has no stop) and a 60,000 fee of a place that has
			// closed since. That is 220,000 each for three people and 330,000 for two.
			require.NoError(t, app.DB.Exec("UPDATE itinerary_items SET est_cost = CASE seq_no WHEN 1 THEN 60000 ELSE 0 END WHERE itinerary_id = ?", plan.Data.ID).Error)
			require.NoError(t, app.DB.Exec(`UPDATE places SET operating_status = 'closed', osm_tags = osm_tags || '{"fee_kind":"shared"}'
				WHERE place_id = (SELECT place_id FROM itinerary_items WHERE itinerary_id = ? AND seq_no = 1)`, plan.Data.ID).Error)
			for member, budget := range map[requestUser]int{leader: 5000000, leaver: 5000000, short: 250000} {
				putDeclaration(t, app, member, map[string]any{"budget_max": budget, "status": "confirmed"})
			}

			expect(t, depart(t, app, leader, leaver), http.StatusOK, "")

			room := conversationOf(t, app, leader.tripID)
			require.Eventually(t, func() bool {
				return strings.Contains(strings.Join(app.Matrix.Notices(room), "\n"), "đã tính lại chi phí")
			}, 30*time.Second, 200*time.Millisecond)
			body := func(user requestUser, kind string) (found string) {
				require.NoError(t, app.DB.Raw("SELECT body FROM notifications WHERE user_id = ? AND type = ?", user.id, kind).Scan(&found).Error)
				return found
			}
			told := body(leader, "plan.recalculated")
			assert.Contains(t, told, "từ 220.000 thành 330.000 đồng")
			assert.Contains(t, told, "1 thành viên phải đổi khai báo")
			assert.Contains(t, body(short, "requirement.budget_too_low"), "ngân sách 250.000 đồng")
			assert.Empty(t, body(leader, "requirement.budget_too_low"))
			assert.Empty(t, body(short, "plan.recalculated"))
			assert.Equal(t, plan.Data.ID, openTrip(t, app, leader.asFriend(), leader.tripID).ScheduleID, "the lịch trình stays")
		})
	}
}

func TestUC_03_0003_Extra_LeavingAFinalizedTripWithoutADeclarationReckonsNothing(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "reckon-none", "Lan")
	leaver := addTripMember(t, app, leader, "reckon-none-leaver", "Vũ")
	worker.answerFeasible()
	finalizedPlan(t, app, leader, 10)

	expect(t, leave(t, app, leaver.asFriend(), leader.tripID), http.StatusOK, "")

	assert.Never(t, func() bool { return notificationCountOfType(t, app, leader.id, "plan.recalculated") > 0 }, 2*time.Second, 200*time.Millisecond)
}
