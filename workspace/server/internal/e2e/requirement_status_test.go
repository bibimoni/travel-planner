package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type declarationStatusList struct {
	MyStatus       string `json:"my_status"`
	ConfirmedCount int    `json:"confirmed_count"`
	Members        []struct {
		UserID      string `json:"user_id"`
		Status      string `json:"status"`
		Declaration *struct {
			BudgetMax   *int64 `json:"budget_max"`
			Constraints string `json:"constraints"`
		} `json:"declaration"`
	} `json:"members"`
}

func declarationStatuses(t *testing.T, app *testApp, who friendTestUser, tripID string) declarationStatusList {
	t.Helper()
	return read[declarationStatusList](t, expect(t, call(t, app, who, http.MethodGet, "/trips/"+tripID+"/requirements", nil), http.StatusOK, ""))
}

func TestUC_05_0010_Basic_StatusesAndSharedFields(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, member, trip := trio(t, app)
	declare := func(who friendTestUser, status string) {
		expect(t, call(t, app, who, http.MethodPut, "/trips/"+trip.ID+"/requirements/me", map[string]any{
			"budget_max": 2000000, "constraints": "Ít đi bộ", "shared_fields": []string{"budget_max"}, "status": status,
		}), http.StatusOK, "")
	}
	declare(deputy, "confirmed")
	declare(member, "draft")

	statuses := declarationStatuses(t, app, leader, trip.ID)

	assert.Equal(t, "none", statuses.MyStatus)
	assert.Equal(t, 1, statuses.ConfirmedCount)
	byPerson := map[string]int{}
	for i, entry := range statuses.Members {
		byPerson[entry.UserID] = i
	}
	confirmed, draft := statuses.Members[byPerson[deputy.id]], statuses.Members[byPerson[member.id]]
	assert.Equal(t, "confirmed", confirmed.Status)
	require.NotNil(t, confirmed.Declaration)
	assert.Equal(t, int64(2000000), *confirmed.Declaration.BudgetMax)
	assert.Empty(t, confirmed.Declaration.Constraints, "a field its owner did not share stays private")
	assert.Equal(t, "draft", draft.Status)
	assert.Nil(t, draft.Declaration)
}

func TestUC_05_0010_Basic_EveryFieldThatCanBeSharedIsShown(t *testing.T) {
	app := newGroupApp(t)
	leader, deputy, _, trip := trio(t, app)
	require.Equal(t, http.StatusOK, authorizedJSON(t, app, deputy.token, http.MethodPut, "/api/v1/me/preferences", map[string]any{
		"place_types": []string{"museum"}, "activities": []string{"hiking"}, "avoid": []string{"bar"}, "travel_pace": "relaxed",
	}).Code)
	expect(t, call(t, app, deputy, http.MethodPut, "/trips/"+trip.ID+"/requirements/me", map[string]any{
		"shared_fields": []string{"place_types", "activities", "avoid", "travel_pace"}, "status": "confirmed",
	}), http.StatusOK, "")

	seen := authorizedJSON(t, app, leader.token, http.MethodGet, "/api/v1/trips/"+trip.ID+"/requirements", nil)

	for _, value := range []string{`"museum"`, `"hiking"`, `"bar"`, `"relaxed"`} {
		assert.Contains(t, seen.Body.String(), value)
	}
}

// UC-05-0009 step 6: the nhóm hears that a declaration changed, not what changed.
func TestUC_05_0009_Extra_TheNhomIsToldAboutAnUpdate(t *testing.T) {
	app := newGroupApp(t)
	leader, trip := ownTrip(t, app)
	declare := func(budget int) {
		expect(t, call(t, app, leader, http.MethodPut, "/trips/"+trip.ID+"/requirements/me",
			map[string]any{"budget_max": budget, "status": "confirmed"}), http.StatusOK, "")
	}

	declare(2000000)
	declare(3000000)

	notices := app.Matrix.Notices(conversationOf(t, app, trip.ID))
	require.Len(t, notices, 2)
	assert.Contains(t, notices[0], "đã xác nhận khai báo (1/1).")
	assert.Contains(t, notices[1], "đã cập nhật khai báo.")
	assert.NotContains(t, notices[1], "3000000")
}

func TestUC_05_0010_Exception_JustRemoved(t *testing.T) {
	app := newGroupApp(t)
	leader, _, member, trip := trio(t, app)
	expect(t, removeMember(t, app, leader, trip.ID, member), http.StatusOK, "")

	expect(t, call(t, app, member, http.MethodGet, "/trips/"+trip.ID+"/requirements", nil), http.StatusNotFound, "TRIP_NOT_FOUND")
}
