package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUC_07_0003_Basic_DeleteOneAlternativeOnly(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "delete-one", "Linh")
	worker.answerFeasible(suggestedPlan{}, suggestedPlan{})
	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "plan_count": 2, "budget_vnd": 1500000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	envelope := suggested.envelope(t)
	require.Len(t, envelope.Data.Plans, 2)
	first, second := envelope.Data.Plans[0].ID, envelope.Data.Plans[1].ID
	for _, id := range []string{first, second} {
		require.Equal(t, http.StatusOK, keepPlanRaw(t, app, member, id, nil).Code)
	}

	deleted := authorizedJSON(t, app, member.token, http.MethodDelete,
		"/api/v1/trips/"+member.tripID+"/plans/"+second, nil)
	require.Equal(t, http.StatusNoContent, deleted.Code, deleted.Body.String())
	listed := authorizedJSON(t, app, member.token, http.MethodGet, "/api/v1/trips/"+member.tripID+"/plans", nil)
	require.Equal(t, http.StatusOK, listed.Code)
	var list planEnvelope
	decodeTestJSON(t, listed, &list)
	require.Len(t, list.Data.Plans, 1)
	assert.Equal(t, first, list.Data.Plans[0].ID, "deleting one alternative leaves the other kept")

	var firstDeleted, secondDeleted *string
	require.NoError(t, app.DB.Raw("SELECT deleted_at FROM itinerary_plans WHERE itinerary_id = ?", first).Scan(&firstDeleted).Error)
	require.NoError(t, app.DB.Raw("SELECT deleted_at FROM itinerary_plans WHERE itinerary_id = ?", second).Scan(&secondDeleted).Error)
	assert.Nil(t, firstDeleted)
	assert.NotNil(t, secondDeleted, "soft deletion preserves the row")
	assert.Equal(t, http.StatusOK, authorizedJSON(t, app, member.token, http.MethodGet,
		"/api/v1/trips/"+member.tripID+"/plans/"+first, nil).Code)
	assert.Equal(t, http.StatusNotFound, authorizedJSON(t, app, member.token, http.MethodGet,
		"/api/v1/trips/"+member.tripID+"/plans/"+second, nil).Code)
	assert.Equal(t, http.StatusNotFound, authorizedJSON(t, app, member.token, http.MethodDelete,
		"/api/v1/trips/"+member.tripID+"/plans/"+second, nil).Code, "an already deleted plan is gone")
}

func TestUC_07_0003_Alternative_ModeratorDeletesAndNotifiesOwner(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "delete-owner", "Chủ")
	deputy := addTripMember(t, app, leader, "delete-deputy", "Phó")
	worker.answerFeasible()
	plan := planToKeep(t, app, leader).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)
	require.NoError(t, app.DB.Exec("UPDATE group_members SET role = 'deputy' WHERE group_id = ? AND user_id = ? AND left_at IS NULL", leader.groupID, deputy.id).Error)

	deleted := authorizedJSON(t, app, deputy.token, http.MethodDelete,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID, nil)
	require.Equal(t, http.StatusNoContent, deleted.Code, deleted.Body.String())
	var eventType, body string
	require.NoError(t, app.DB.Raw("SELECT type, body FROM notifications WHERE user_id = ?", leader.id).Row().Scan(&eventType, &body))
	assert.Equal(t, "plan.deleted", eventType)
	assert.Contains(t, body, "Phó", "the owner learns who deleted their plan")
}

func TestUC_07_0003_Exception_PermissionScheduledAndEnded(t *testing.T) {
	app, _, worker := newPlanApp(t)
	leader := seedRequestUser(t, app, "delete-rules", "An")
	member := addTripMember(t, app, leader, "delete-rules-member", "Bình")
	worker.answerFeasible()
	plan := planToKeep(t, app, leader).Data
	require.Equal(t, http.StatusOK, keepPlanRaw(t, app, leader, plan.ID, nil).Code)

	forbidden := authorizedJSON(t, app, member.token, http.MethodDelete,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID, nil)
	assert.Equal(t, http.StatusForbidden, forbidden.Code)
	require.NoError(t, app.DB.Exec("UPDATE trips SET schedule_id = ? WHERE trip_id = ?", plan.ID, leader.tripID).Error)
	scheduled := authorizedJSON(t, app, leader.token, http.MethodDelete,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID, nil)
	assert.Equal(t, http.StatusConflict, scheduled.Code)
	assert.Equal(t, "PLAN_SCHEDULED", decodeAuthResponse(t, scheduled).Code)
	var deletedAt *string
	require.NoError(t, app.DB.Raw("SELECT deleted_at FROM itinerary_plans WHERE itinerary_id = ?", plan.ID).Scan(&deletedAt).Error)
	assert.Nil(t, deletedAt, "both refusals leave the plan untouched")

	require.NoError(t, app.DB.Exec("UPDATE trips SET schedule_id = NULL, status = 'ended', ended_at = now() WHERE trip_id = ?", leader.tripID).Error)
	ended := authorizedJSON(t, app, leader.token, http.MethodDelete,
		"/api/v1/trips/"+leader.tripID+"/plans/"+plan.ID, nil)
	assert.Equal(t, http.StatusConflict, ended.Code)
	assert.Equal(t, "TRIP_ENDED", decodeAuthResponse(t, ended).Code)
}
