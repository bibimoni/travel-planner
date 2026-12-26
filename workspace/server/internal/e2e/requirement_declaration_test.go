package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUC_05_0008_Basic_DeclareOwnRequirements covers a first confirmed declaration: global
// sở thích pre-fills only the trip copy, every declared field is saved, and the profile is untouched.
func TestUC_05_0008_Basic_DeclareOwnRequirements(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declare-basic", "Lan")
	required := seedDeclarationPlace(t, app, "Bảo tàng bắt buộc")
	preferred := seedDeclarationPlace(t, app, "Bảo tàng yêu thích")
	putPreferences(t, app, member.token, map[string]any{
		"free_text":   "Thích bảo tàng và cà phê yên tĩnh",
		"place_types": []string{"museum"}, "activities": []string{"photography"},
		"avoid": []string{"nightlife"}, "travel_pace": "relaxed",
	})

	body := fullDeclaration(required, preferred)
	saved := putDeclaration(t, app, member, body)
	assert.Equal(t, member.id, saved.Data.UserID)
	assert.Equal(t, member.tripID, saved.Data.TripID)
	assert.Equal(t, "2027-01-10", saved.Data.Dates[0].StartDate)
	assert.Equal(t, int64(2_000_000), *saved.Data.BudgetMax)
	assert.Equal(t, "Ít đi cầu thang", saved.Data.Constraints)
	assert.Equal(t, "Đau gối, chịu nóng kém", saved.Data.Condition)
	assert.Equal(t, []string{required}, saved.Data.RequiredPlaceIDs)
	assert.Equal(t, []string{preferred}, saved.Data.PreferredPlaceIDs)
	assert.Equal(t, []string{"budget_max"}, saved.Data.SharedFields)
	assert.Equal(t, []string{"museum"}, saved.Data.PlaceTypes)
	assert.Equal(t, []string{"photography"}, saved.Data.Activities)
	assert.Equal(t, []string{"nightlife"}, saved.Data.Avoid)
	assert.Equal(t, "relaxed", saved.Data.TravelPace)
	assert.Equal(t, "confirmed", saved.Data.Status)
	assert.NotNil(t, saved.Data.ConfirmedAt)

	stored := storedDeclaration(t, app, member)
	assert.Equal(t, saved.Data.Constraints, stored.Data.Constraints)
	assert.Equal(t, saved.Data.Condition, stored.Data.Condition)
	var profileText string
	require.NoError(t, app.DB.Raw("SELECT preference_text FROM preference_profiles WHERE user_id = ?", member.id).
		Scan(&profileText).Error)
	assert.Equal(t, "Thích bảo tàng và cà phê yên tĩnh", profileText, "declaring never rewrites global sở thích")
	assert.Equal(t, []embeddingEvent{{Kind: "preference", UserID: member.id},
		{Kind: "requirement", UserID: member.id, TripID: member.tripID}}, app.Embeddings.events())
}

// TestUC_05_0008_Alternative_NoProfileAndDraft covers 2.1 and 5.2: missing profile data stays
// empty, and a draft is saved without being confirmed for planning.
func TestUC_05_0008_Alternative_NoProfileAndDraft(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declare-draft", "Mai")

	saved := putDeclaration(t, app, member, map[string]any{"status": "draft"})
	assert.Equal(t, "draft", saved.Data.Status)
	assert.Nil(t, saved.Data.ConfirmedAt)
	assert.Nil(t, saved.Data.BudgetMax)
	assert.Empty(t, saved.Data.Dates)
	assert.NotNil(t, saved.Data.Dates)
	assert.Empty(t, saved.Data.PlaceTypes)
	assert.Empty(t, saved.Data.Activities)
	assert.Empty(t, saved.Data.Avoid)
	assert.Empty(t, saved.Data.TravelPace)
	assert.Empty(t, saved.Data.Condition)
	var profiles int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM preference_profiles WHERE user_id = ?", member.id).Scan(&profiles).Error)
	assert.Zero(t, profiles, "a declaration does not invent a global profile")
	assert.Empty(t, app.Embeddings.events(), "empty draft text has nothing to embed")
}

// TestUC_05_0008_Alternative_DraftDoesNotFeedPlanning proves 5.2 through the real solver queue:
// the current global profile is used while the trip declaration is only a draft.
func TestUC_05_0008_Alternative_DraftDoesNotFeedPlanning(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "declare-draft-plan", "Nháp")
	putPreferences(t, app, member.token, map[string]any{"place_types": []string{"museum"}, "travel_pace": "relaxed"})
	putDeclaration(t, app, member, map[string]any{"status": "draft", "condition": "Bản nháp chưa dùng"})
	putPreferences(t, app, member.token, map[string]any{"place_types": []string{"art"}, "travel_pace": "fast"})
	worker.answerFeasible()

	suggested := suggestByButton(t, app, member, map[string]any{
		"days": 2, "budget_vnd": 1_200_000, "start_date": "2026-12-20",
	})
	require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
	instance := enqueuedInstance(t, worker)
	limits := instance["party"].(map[string]any)["fatigue_limit"].(map[string]any)
	assert.InDelta(t, 1571.6, limits[member.id], 1e-9, "the draft's relaxed pace is not used")
	for _, raw := range instance["places"].([]any) {
		place := raw.(map[string]any)
		if place["kind"] != "base" {
			assert.InDelta(t, 1.0, place["values"].(map[string]any)[member.id], 1e-9,
				"keyword bonuses stay neutral; the profile fallback is visible in travel pace")
		}
	}
}

// TestUC_05_0008_Alternative_DraftPlaceChoicesDoNotFeedPlanning proves both new place-choice
// paths obey the same confirmed-only rule as the rest of a declaration, through real Gin routes.
func TestUC_05_0008_Alternative_DraftPlaceChoicesDoNotFeedPlanning(t *testing.T) {
	app, _, worker := newPlanApp(t)
	member := seedRequestUser(t, app, "declare-draft-choices", "Nháp")
	requiredID := placeIDNamed(t, app, "Đoan Môn")
	preferredID := placeIDNamed(t, app, "Tháp Bút")
	putDeclaration(t, app, member, map[string]any{
		"status": "draft", "required_place_ids": []string{requiredID}, "preferred_place_ids": []string{preferredID},
	})
	worker.answerFeasible()

	assertChoices := func(mandatory bool, preferredValue float64) {
		t.Helper()
		suggested := suggestByButton(t, app, member, map[string]any{
			"days": 2, "budget_vnd": 1_200_000, "start_date": "2026-12-20",
		})
		require.Equal(t, http.StatusOK, suggested.code(), suggested.body())
		foundRequired, foundPreferred := false, false
		for _, raw := range enqueuedInstance(t, worker)["places"].([]any) {
			place := raw.(map[string]any)
			switch place["id"] {
			case requiredID:
				foundRequired = true
				assert.Equal(t, mandatory, place["mandatory"], "only a confirmed required choice is group-mandatory")
			case preferredID:
				foundPreferred = true
				assert.InDelta(t, preferredValue, place["values"].(map[string]any)[member.id], 1e-9,
					"only a confirmed preferred choice gets preferred_factor")
			}
		}
		require.True(t, foundRequired)
		require.True(t, foundPreferred)
	}

	assertChoices(false, 1.0)
	putDeclaration(t, app, member, map[string]any{"status": "confirmed"})
	assertChoices(true, 2.0)
}

// TestUC_05_0008_Alternative_CommandAndFormShareOneDeclaration covers 1.1: both clients write
// the same owner/trip key rather than separate tab and /khai-bao records.
func TestUC_05_0008_Alternative_CommandAndFormShareOneDeclaration(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declare-command", "Trang")
	putDeclaration(t, app, member, map[string]any{"status": "draft", "constraints": "Bản nháp từ biểu mẫu"})

	fromCommand := putDeclaration(t, app, member, map[string]any{
		"constraints": "Nội dung từ /khai-bao", "status": "confirmed",
	})
	assert.Equal(t, "Nội dung từ /khai-bao", fromCommand.Data.Constraints)
	requireDeclarationCount(t, app, member, 1)
}

// TestUC_05_0008_Exception_CancelSavesNothing is the client-side cancel step: no PUT means
// no declaration and no partial rows.
func TestUC_05_0008_Exception_CancelSavesNothing(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declare-cancel", "Huy")
	_ = fullDeclaration() // The client discards this reviewed body instead of sending it.
	requireDeclarationCount(t, app, member, 0)
}

// TestUC_05_0008_Exception_InvalidDeclarationSavesNothing covers step 6 validation failures.
func TestUC_05_0008_Exception_InvalidDeclarationSavesNothing(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declare-invalid", "Vũ")
	placeID := seedDeclarationPlace(t, app, "Địa điểm hợp lệ")
	for _, tc := range []struct {
		name, field string
		body        map[string]any
	}{
		{name: "negative budget", field: "budget_max", body: map[string]any{"budget_max": -1}},
		{name: "reversed dates", field: "dates", body: map[string]any{"dates": []map[string]any{{"start_date": "2027-01-11", "end_date": "2027-01-10"}}}},
		{name: "malformed date", field: "dates", body: map[string]any{"dates": []map[string]any{{"start_date": "10/01/2027", "end_date": "2027-01-11"}}}},
		{name: "unknown place", field: "required_place_ids", body: map[string]any{"required_place_ids": []string{"11111111-1111-1111-1111-111111111111"}}},
		{name: "required and preferred overlap", field: "preferred_place_ids", body: map[string]any{"required_place_ids": []string{placeID}, "preferred_place_ids": []string{placeID}}},
		{name: "unknown status", field: "status", body: map[string]any{"status": "published"}},
		{name: "unknown shared field", field: "shared_fields", body: map[string]any{"shared_fields": []string{"secret"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := fullDeclaration()
			for key, value := range tc.body {
				body[key] = value
			}
			recorder := putDeclarationRaw(t, app, member, body)
			assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
			var response requirementEnvelope
			decodeTestJSON(t, recorder, &response)
			assert.Equal(t, "INVALID_INPUT", response.Code)
			assert.Contains(t, response.Errors, tc.field)
			requireDeclarationCount(t, app, member, 0)
		})
	}
}

// TestUC_05_0008_Exception_SaveFailureCanRetry covers a failed first save: the transaction
// leaves no declaration or child rows and the same reviewed data can be retried.
func TestUC_05_0008_Exception_SaveFailureCanRetry(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declare-save-error", "Đức")
	placeID := seedDeclarationPlace(t, app, "Địa điểm thử lại")
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_declaration_insert() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'injected declaration failure'; END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_declaration_insert BEFORE INSERT ON personal_requirements
		FOR EACH ROW EXECUTE FUNCTION fail_declaration_insert()`).Error)

	body := fullDeclaration(placeID)
	failed := putDeclarationRaw(t, app, member, body)
	assert.Equal(t, http.StatusInternalServerError, failed.Code, failed.Body.String())
	requireDeclarationCount(t, app, member, 0)
	var places int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM personal_requirement_places WHERE user_id = ? AND trip_id = ?",
		member.id, member.tripID).Scan(&places).Error)
	assert.Zero(t, places)
	assert.Empty(t, app.Embeddings.events(), "a rolled-back save never enqueues")

	require.NoError(t, app.DB.Exec("DROP TRIGGER fail_declaration_insert ON personal_requirements").Error)
	assert.Equal(t, "confirmed", putDeclaration(t, app, member, body).Data.Status)
}

// TestUC_05_0009_Basic_UpdateOwnDeclaration covers pre-filling the existing declaration,
// applying only changed fields, and leaving global sở thích and the effective itinerary alone.
func TestUC_05_0009_Basic_UpdateOwnDeclaration(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "update-basic", "Ngọc")
	putPreferences(t, app, member.token, map[string]any{"free_text": "Sở thích toàn cục", "travel_pace": "relaxed"})
	putDeclaration(t, app, member, fullDeclaration())

	updated := putDeclaration(t, app, member, map[string]any{
		"budget_max": int64(1_500_000), "condition": "Gối đã đỡ hơn", "shared_fields": []string{"condition"},
	})
	assert.Equal(t, int64(1_500_000), *updated.Data.BudgetMax)
	assert.Equal(t, "Gối đã đỡ hơn", updated.Data.Condition)
	assert.Equal(t, "Ít đi cầu thang", updated.Data.Constraints, "omitted fields retain the old declaration")
	assert.Equal(t, "2027-01-10", updated.Data.Dates[0].StartDate)
	assert.Equal(t, "relaxed", updated.Data.TravelPace)
	assert.Equal(t, "confirmed", updated.Data.Status)
	requireDeclarationCount(t, app, member, 1)
	var profileText string
	var scheduleID *string
	require.NoError(t, app.DB.Raw("SELECT preference_text FROM preference_profiles WHERE user_id = ?", member.id).Scan(&profileText).Error)
	require.NoError(t, app.DB.Raw("SELECT schedule_id FROM trips WHERE trip_id = ?", member.tripID).Row().Scan(&scheduleID))
	assert.Equal(t, "Sở thích toàn cục", profileText)
	assert.Nil(t, scheduleID)
}

// TestUC_05_0009_Alternative_ClearDeclaredValues covers 3.1, including explicit JSON null
// for a scalar and empty strings/lists for the other values.
func TestUC_05_0009_Alternative_ClearDeclaredValues(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "update-clear", "Tú")
	required := seedDeclarationPlace(t, app, "Bắt buộc cũ")
	preferred := seedDeclarationPlace(t, app, "Ưa thích cũ")
	putDeclaration(t, app, member, fullDeclaration(required, preferred))

	cleared := putDeclaration(t, app, member, map[string]any{
		"dates": []any{}, "budget_max": nil, "constraints": "", "condition": "",
		"required_place_ids": []string{}, "preferred_place_ids": []string{}, "shared_fields": []string{},
	})
	assert.Empty(t, cleared.Data.Dates)
	assert.Nil(t, cleared.Data.BudgetMax)
	assert.Empty(t, cleared.Data.Constraints)
	assert.Empty(t, cleared.Data.Condition)
	assert.Empty(t, cleared.Data.RequiredPlaceIDs)
	assert.Empty(t, cleared.Data.PreferredPlaceIDs)
	assert.Empty(t, cleared.Data.SharedFields)
	stored := storedDeclaration(t, app, member)
	assert.Nil(t, stored.Data.BudgetMax)
	assert.Empty(t, stored.Data.Condition)
	assert.Empty(t, stored.Data.RequiredPlaceIDs)
}

// TestUC_05_0009_Alternative_OnlySharingChanges covers 3.2: changing visibility needs no
// text reinterpretation and preserves every value.
func TestUC_05_0009_Alternative_OnlySharingChanges(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "update-sharing", "Yến")
	before := putDeclaration(t, app, member, fullDeclaration())

	after := putDeclaration(t, app, member, map[string]any{"shared_fields": []string{"condition", "constraints"}})
	assert.Equal(t, before.Data.Condition, after.Data.Condition)
	assert.Equal(t, before.Data.Constraints, after.Data.Constraints)
	assert.Equal(t, before.Data.BudgetMax, after.Data.BudgetMax)
	assert.Equal(t, before.Data.Dates, after.Data.Dates)
	assert.ElementsMatch(t, []string{"condition", "constraints"}, after.Data.SharedFields)
	assert.Len(t, app.Embeddings.events(), 1, "sharing alone does not re-interpret or re-embed text")
}

// TestUC_05_0009_Exception_InvalidUpdatePreservesOldDeclaration covers the step-6 exception.
func TestUC_05_0009_Exception_InvalidUpdatePreservesOldDeclaration(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "update-invalid", "Bình")
	before := putDeclaration(t, app, member, fullDeclaration())

	failed := putDeclarationRaw(t, app, member, map[string]any{"budget_max": -100, "constraints": "Không được lưu"})
	assert.Equal(t, http.StatusUnprocessableEntity, failed.Code, failed.Body.String())
	after := storedDeclaration(t, app, member)
	assert.Equal(t, before.Data.BudgetMax, after.Data.BudgetMax)
	assert.Equal(t, before.Data.Constraints, after.Data.Constraints)
}

// TestUC_05_0009_Exception_CancelPreservesOldDeclaration is the update-side cancel flow.
func TestUC_05_0009_Exception_CancelPreservesOldDeclaration(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "update-cancel", "Cường")
	before := putDeclaration(t, app, member, fullDeclaration())
	// The edited body is discarded by the client; no request is sent.
	after := storedDeclaration(t, app, member)
	assert.Equal(t, before.Data.Constraints, after.Data.Constraints)
	assert.Equal(t, before.Data.Condition, after.Data.Condition)
	assert.Equal(t, before.Data.BudgetMax, after.Data.BudgetMax)
}

// TestUC_05_0009_Exception_SaveFailureRollsBackWholeUpdate covers a database failure at step 6.
func TestUC_05_0009_Exception_SaveFailureRollsBackWholeUpdate(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "update-save-error", "Dung")
	required := seedDeclarationPlace(t, app, "Địa điểm cũ")
	other := seedDeclarationPlace(t, app, "Địa điểm mới")
	putDeclaration(t, app, member, fullDeclaration(required))
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_declaration_update() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.budget_max IS DISTINCT FROM OLD.budget_max THEN RAISE EXCEPTION 'injected update failure'; END IF;
			RETURN NEW;
		END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_declaration_update BEFORE UPDATE ON personal_requirements
		FOR EACH ROW EXECUTE FUNCTION fail_declaration_update()`).Error)

	failed := putDeclarationRaw(t, app, member, map[string]any{
		"budget_max": int64(3_000_000), "required_place_ids": []string{other}, "condition": "Không được lưu",
	})
	assert.Equal(t, http.StatusInternalServerError, failed.Code, failed.Body.String())
	stored := storedDeclaration(t, app, member)
	assert.Equal(t, int64(2_000_000), *stored.Data.BudgetMax)
	assert.Equal(t, []string{required}, stored.Data.RequiredPlaceIDs)
	assert.Equal(t, "Đau gối, chịu nóng kém", stored.Data.Condition)
}

// TestUC_05_0008_Extra_OnlyOwnerAndActiveMembersCanWrite proves /me is owner-scoped even
// for a leader, while outsiders and removed members cannot reach the declaration.
func TestUC_05_0008_Extra_OnlyOwnerAndActiveMembersCanWrite(t *testing.T) {
	app := newDeclarationApp(t)
	leader := seedRequestUser(t, app, "declare-owner", "Chủ nhóm")
	member := addTripMember(t, app, leader, "declare-other", "Thành viên")
	putDeclaration(t, app, member, fullDeclaration())

	// A body cannot redirect another member's write to the leader's row.
	leaderBody := map[string]any{"user_id": member.id, "condition": "Tình trạng của trưởng nhóm", "status": "confirmed"}
	putDeclaration(t, app, leader, leaderBody)
	assert.Equal(t, "Đau gối, chịu nóng kém", storedDeclaration(t, app, member).Data.Condition)
	assert.Equal(t, "Tình trạng của trưởng nhóm", storedDeclaration(t, app, leader).Data.Condition)

	outsider := seedFriendUser(t, app, "declare-outsider", "Người ngoài")
	refused := authorizedJSON(t, app, outsider.token, http.MethodPut, declarationPath(member), fullDeclaration())
	assert.Equal(t, http.StatusNotFound, refused.Code)
	assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, refused).Code)
	require.NoError(t, app.DB.Exec(`UPDATE group_members SET left_at = greatest(joined_at, now())
		WHERE group_id = ? AND user_id = ? AND left_at IS NULL`, member.groupID, member.id).Error)
	removed := putDeclarationRaw(t, app, member, map[string]any{"condition": "Không được lưu"})
	assert.Equal(t, http.StatusNotFound, removed.Code)
	assert.Equal(t, "Đau gối, chịu nóng kém", storedDeclaration(t, app, member).Data.Condition)
}

// TestUC_05_0008_Exception_EndedOrArchivedTripIsReadOnly covers both read-only lifecycle states.
func TestUC_05_0008_Exception_EndedOrArchivedTripIsReadOnly(t *testing.T) {
	for _, state := range []string{"ended", "archived"} {
		t.Run(state, func(t *testing.T) {
			app := newDeclarationApp(t)
			member := seedRequestUser(t, app, "declare-"+state, "Thành viên")
			putDeclaration(t, app, member, fullDeclaration())
			if state == "ended" {
				require.NoError(t, app.DB.Exec("UPDATE trips SET status = 'ended', ended_at = now() WHERE trip_id = ?", member.tripID).Error)
			} else {
				require.NoError(t, app.DB.Exec("UPDATE trips SET archived_at = now() WHERE trip_id = ?", member.tripID).Error)
			}
			refused := putDeclarationRaw(t, app, member, map[string]any{"condition": "Không được lưu"})
			assert.Equal(t, http.StatusConflict, refused.Code, refused.Body.String())
			assert.Equal(t, "TRIP_ENDED", decodeAuthResponse(t, refused).Code)
			assert.Equal(t, "Đau gối, chịu nóng kém", storedDeclaration(t, app, member).Data.Condition)
		})
	}
}

// TestUC_05_0008_Extra_ConditionIsTripScoped keeps tình trạng out of the global profile and
// out of the same member's other chuyến đi.
func TestUC_05_0008_Extra_ConditionIsTripScoped(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "condition-scope", "Linh")
	putDeclaration(t, app, member, map[string]any{"condition": "Chỉ đau gối ở chuyến này", "status": "confirmed"})
	created := authorizedJSON(t, app, member.token, http.MethodPost, "/api/v1/trips", map[string]any{"name": "Chuyến khác"})
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var other requestEnvelope
	decodeTestJSON(t, created, &other)

	otherTrip := member
	otherTrip.tripID = other.Data.ID
	second := putDeclaration(t, app, otherTrip, map[string]any{"status": "draft"})
	assert.Empty(t, second.Data.Condition, "another trip starts without this trip's tình trạng")
	var conditions int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM personal_requirements WHERE user_id = ? AND condition_text IS NOT NULL", member.id).
		Scan(&conditions).Error)
	assert.Equal(t, int64(1), conditions)
	putDeclaration(t, app, member, map[string]any{"condition": "Đã thay đổi"})
	assert.Empty(t, storedDeclaration(t, app, otherTrip).Data.Condition)
	var profiles int64
	require.NoError(t, app.DB.Raw("SELECT count(*) FROM preference_profiles WHERE user_id = ?", member.id).Scan(&profiles).Error)
	assert.Zero(t, profiles)
	assert.NotEmpty(t, other.Data.ID)
}

func TestDeclarationMigrationAddsTextAndDefaultSetting(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "declaration-migration", "Mặc định")
	var columns []string
	require.NoError(t, app.DB.Raw(`SELECT column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND ((table_name = 'personal_requirements' AND column_name = 'condition_text')
		OR (table_name = 'preference_profiles' AND column_name = 'preference_text')
		OR (table_name = 'travelers' AND column_name = 'confirm_plan_parameters'))`).Scan(&columns).Error)
	assert.ElementsMatch(t, []string{"condition_text", "preference_text", "confirm_plan_parameters"}, columns)
	var defaultValue string
	require.NoError(t, app.DB.Raw(`SELECT column_default FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'travelers' AND column_name = 'confirm_plan_parameters'`).
		Scan(&defaultValue).Error)
	assert.Equal(t, "true", defaultValue)
	var enabled bool
	require.NoError(t, app.DB.Raw("SELECT confirm_plan_parameters FROM travelers WHERE user_id = ?", member.id).Scan(&enabled).Error)
	assert.True(t, enabled, "existing and new travelers confirm plan parameters by default")
}
