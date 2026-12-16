package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUC_02_0001_Basic_SaveAndEditPreferences exercises the settings API the onboarding
// client uses, including a later partial edit which leaves the other answers intact.
func TestUC_02_0001_Basic_SaveAndEditPreferences(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "preferences-basic", "Hà")

	saved := putPreferences(t, app, member.token, map[string]any{
		"free_text": "  Thích di sản, đi bộ chậm  ", "place_types": []string{"museum", "museum"},
		"activities": []string{"photography"}, "avoid": []string{"crowded"}, "travel_pace": "relaxed",
	})
	assert.Equal(t, "Thích di sản, đi bộ chậm", saved.Data.FreeText)
	assert.Equal(t, []string{"museum"}, saved.Data.PlaceTypes)
	assert.Equal(t, []string{"photography"}, saved.Data.Activities)
	assert.Equal(t, []string{"crowded"}, saved.Data.Avoid)
	assert.Equal(t, "relaxed", saved.Data.TravelPace)
	assert.NotNil(t, saved.Data.RespondedAt)

	updated := putPreferences(t, app, member.token, map[string]any{"free_text": "Thích cà phê yên tĩnh"})
	assert.Equal(t, "Thích cà phê yên tĩnh", updated.Data.FreeText)
	assert.Equal(t, saved.Data.PlaceTypes, updated.Data.PlaceTypes)
	assert.Equal(t, saved.Data.Activities, updated.Data.Activities)
	assert.Equal(t, saved.Data.Avoid, updated.Data.Avoid)
	assert.Equal(t, saved.Data.TravelPace, updated.Data.TravelPace)

	cleared := putPreferences(t, app, member.token, map[string]any{
		"place_types": []string{}, "activities": []string{}, "avoid": []string{}, "travel_pace": "",
	})
	assert.Empty(t, cleared.Data.PlaceTypes)
	assert.Empty(t, cleared.Data.Activities)
	assert.Empty(t, cleared.Data.Avoid)
	assert.Empty(t, cleared.Data.TravelPace)
	assert.Equal(t, "Thích cà phê yên tĩnh", cleared.Data.FreeText)
	assert.Equal(t, []embeddingEvent{{Kind: "preference", UserID: member.id},
		{Kind: "preference", UserID: member.id}}, app.Embeddings.events(),
		"only the two free-text changes enqueue; keyword and pace edits do not")
}

// TestUC_02_0001_Alternative_SkipEveryQuestion covers the empty-profile alternative flow.
func TestUC_02_0001_Alternative_SkipEveryQuestion(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "preferences-empty", "Bỏ qua")
	saved := putPreferences(t, app, member.token, map[string]any{})
	assert.Empty(t, saved.Data.FreeText)
	assert.NotNil(t, saved.Data.PlaceTypes)
	assert.Empty(t, saved.Data.PlaceTypes)
	assert.NotNil(t, saved.Data.Activities)
	assert.Empty(t, saved.Data.Activities)
	assert.NotNil(t, saved.Data.Avoid)
	assert.Empty(t, saved.Data.Avoid)
	assert.NotNil(t, saved.Data.RespondedAt)
	assert.Empty(t, app.Embeddings.events())
}

func TestUC_02_0001_Exception_InvalidPacePreservesProfile(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "preferences-invalid", "Hợp lệ")
	putPreferences(t, app, member.token, map[string]any{"free_text": "Bản cũ", "travel_pace": "normal"})

	recorder := putPreferencesRaw(t, app, member.token, map[string]any{"free_text": "Không được lưu", "travel_pace": "supersonic"})
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	body := decodeAuthResponse(t, recorder)
	assert.Equal(t, "INVALID_INPUT", body.Code)
	assert.Contains(t, body.Errors, "travel_pace")
	var text, pace string
	require.NoError(t, app.DB.Raw("SELECT preference_text, travel_pace FROM preference_profiles WHERE user_id = ?", member.id).
		Row().Scan(&text, &pace))
	assert.Equal(t, "Bản cũ", text)
	assert.Equal(t, "normal", pace)
}

// TestUC_02_0001_Exception_SaveFailurePreservesReviewedProfile covers a failed profile write:
// its scalar and multi-valued answers roll back together and can be retried.
func TestUC_02_0001_Exception_SaveFailurePreservesReviewedProfile(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "preferences-save-error", "Lưu")
	putPreferences(t, app, member.token, map[string]any{"free_text": "Bản cũ", "place_types": []string{"museum"}})
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_preference_save() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.preference_text IS DISTINCT FROM OLD.preference_text THEN RAISE EXCEPTION 'injected preference failure'; END IF;
			RETURN NEW;
		END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_preference_save BEFORE UPDATE ON preference_profiles
		FOR EACH ROW EXECUTE FUNCTION fail_preference_save()`).Error)

	failed := putPreferencesRaw(t, app, member.token, map[string]any{"free_text": "Bản mới", "place_types": []string{"park"}})
	assert.Equal(t, http.StatusInternalServerError, failed.Code, failed.Body.String())
	var text string
	var placeTypes []string
	require.NoError(t, app.DB.Raw("SELECT preference_text FROM preference_profiles WHERE user_id = ?", member.id).Scan(&text).Error)
	require.NoError(t, app.DB.Raw("SELECT place_type FROM preference_place_types WHERE user_id = ?", member.id).Scan(&placeTypes).Error)
	assert.Equal(t, "Bản cũ", text)
	assert.Equal(t, []string{"museum"}, placeTypes)
	assert.Len(t, app.Embeddings.events(), 1, "a failed preference change never enqueues")

	require.NoError(t, app.DB.Exec("DROP TRIGGER fail_preference_save ON preference_profiles").Error)
	assert.Equal(t, "Bản mới", putPreferences(t, app, member.token, map[string]any{"free_text": "Bản mới"}).Data.FreeText)
}

func TestUC_02_0001_Extra_PreferencesBelongOnlyToTheirOwner(t *testing.T) {
	app := newDeclarationApp(t)
	first := seedRequestUser(t, app, "preferences-owner-a", "A")
	second := seedRequestUser(t, app, "preferences-owner-b", "B")
	putPreferences(t, app, first.token, map[string]any{"free_text": "Riêng của A"})
	putPreferences(t, app, second.token, map[string]any{"free_text": "Riêng của B", "user_id": first.id})

	var firstText, secondText string
	require.NoError(t, app.DB.Raw("SELECT preference_text FROM preference_profiles WHERE user_id = ?", first.id).Scan(&firstText).Error)
	require.NoError(t, app.DB.Raw("SELECT preference_text FROM preference_profiles WHERE user_id = ?", second.id).Scan(&secondText).Error)
	assert.Equal(t, "Riêng của A", firstText)
	assert.Equal(t, "Riêng của B", secondText)
	unauthenticated := putPreferencesRaw(t, app, "", map[string]any{})
	assert.Equal(t, http.StatusUnauthorized, unauthenticated.Code)
}

func TestUC_02_0001_Extra_ConfirmPlanParametersDefaultAndUpdate(t *testing.T) {
	app := newDeclarationApp(t)
	member := seedRequestUser(t, app, "settings-confirm", "Xác nhận")

	disabled := putSettingsRaw(t, app, member.token, map[string]any{"confirm_plan_parameters": false})
	require.Equal(t, http.StatusOK, disabled.Code, disabled.Body.String())
	var response preferenceEnvelope
	decodeTestJSON(t, disabled, &response)
	require.NotNil(t, response.Data.ConfirmPlanParameters)
	assert.False(t, *response.Data.ConfirmPlanParameters)
	var stored bool
	require.NoError(t, app.DB.Raw("SELECT confirm_plan_parameters FROM travelers WHERE user_id = ?", member.id).Scan(&stored).Error)
	assert.False(t, stored)

	enabled := putSettingsRaw(t, app, member.token, map[string]any{"confirm_plan_parameters": true})
	require.Equal(t, http.StatusOK, enabled.Code, enabled.Body.String())
	require.NoError(t, app.DB.Raw("SELECT confirm_plan_parameters FROM travelers WHERE user_id = ?", member.id).Scan(&stored).Error)
	assert.True(t, stored)

	missing := putSettingsRaw(t, app, member.token, map[string]any{})
	assert.Equal(t, http.StatusUnprocessableEntity, missing.Code, missing.Body.String())
	assert.Equal(t, "REQUIRED", decodeAuthResponse(t, missing).Errors["confirm_plan_parameters"])
}
