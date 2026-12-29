package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type planParameterValueBody struct {
	Value  any    `json:"value"`
	Source string `json:"source"`
}

type planParameterPlaceBody struct {
	PlaceID string `json:"place_id"`
	Name    string `json:"name"`
	Source  string `json:"source"`
}

type planParameterNoteBody struct {
	Field  string `json:"field"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type planParameterMemberBody struct {
	UserID            string                            `json:"user_id"`
	Name              string                            `json:"name"`
	Role              string                            `json:"role"`
	DeclarationStatus string                            `json:"declaration_status"`
	Source            string                            `json:"source"`
	Fields            map[string]planParameterValueBody `json:"fields"`
	Notes             []planParameterNoteBody           `json:"notes"`
}

type planConditionEffectBody struct {
	Kind  string `json:"kind"`
	Level string `json:"level"`
	Text  string `json:"text"`
}

type planConditionBody struct {
	MemberID   string                    `json:"member_id"`
	MemberName string                    `json:"member_name"`
	Quote      string                    `json:"quote"`
	Label      string                    `json:"label"`
	Effects    []planConditionEffectBody `json:"effects"`
}

type planParameterMessageBody struct {
	Text     string `json:"text"`
	Quote    string `json:"quote"`
	MemberID string `json:"member_id"`
	PlaceID  string `json:"place_id"`
}

type planParametersBody struct {
	Status          string                            `json:"status"`
	Members         []planParameterMemberBody         `json:"members"`
	Fields          map[string]planParameterValueBody `json:"fields"`
	RequiredPlaces  []planParameterPlaceBody          `json:"required_places"`
	PreferredPlaces []planParameterPlaceBody          `json:"preferred_places"`
	Conditions      []planConditionBody               `json:"conditions"`
	Warnings        []planParameterMessageBody        `json:"warnings"`
	Unapplied       []planParameterMessageBody        `json:"unapplied"`
	Conflicts       []planParameterMessageBody        `json:"conflicts"`
	MissingFields   []string                          `json:"missing_fields"`
}

type planParametersEnvelope struct {
	Success bool               `json:"success"`
	Code    string             `json:"code"`
	Data    planParametersBody `json:"data"`
}

func planParametersPath(user requestUser) string {
	return "/api/v1/trips/" + user.tripID + "/plan-parameters"
}

func getPlanParameters(t *testing.T, app *testApp, user requestUser) planParametersEnvelope {
	t.Helper()
	recorder := authorizedJSON(t, app, user.token, http.MethodGet, planParametersPath(user), nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var envelope planParametersEnvelope
	decodeTestJSON(t, recorder, &envelope)
	require.True(t, envelope.Success)
	return envelope
}

func memberParameters(t *testing.T, body planParametersBody, userID string) planParameterMemberBody {
	t.Helper()
	for _, member := range body.Members {
		if member.UserID == userID {
			return member
		}
	}
	t.Fatalf("member %s is absent from %#v", userID, body.Members)
	return planParameterMemberBody{}
}

func assertParameter(t *testing.T, fields map[string]planParameterValueBody, name, source string, value any) {
	t.Helper()
	field, ok := fields[name]
	require.True(t, ok, "missing parameter %s in %#v", name, fields)
	assert.Equal(t, source, field.Source, name)
	assert.Equal(t, value, field.Value, name)
}

func noteFields(member planParameterMemberBody) map[string]planParameterNoteBody {
	result := map[string]planParameterNoteBody{}
	for _, note := range member.Notes {
		result[note.Field] = note
	}
	return result
}

// TestUC_05_0010_Basic_ViewMergedPlanParameters covers the group parameter view: confirmed
// declarations beat profiles, profiles fill members without confirmed declarations, and the
// group scalar/place values carry their own source.
func TestUC_05_0010_Basic_ViewMergedPlanParameters(t *testing.T) {
	app, _, _ := newPlanApp(t)
	leader := seedRequestUser(t, app, "parameters-leader", "An")
	member := addTripMember(t, app, leader, "parameters-member", "Bình")
	draft := addTripMember(t, app, leader, "parameters-draft", "Chi")
	profileOnly := addTripMember(t, app, leader, "parameters-profile", "Dung")
	requiredLeader := placeIDNamed(t, app, "Đoan Môn")
	requiredMember := placeIDNamed(t, app, "Nhà hát Lớn")
	preferredLeader := placeIDNamed(t, app, "Tháp Bút")

	putPreferences(t, app, leader.token, map[string]any{
		"free_text": "Sở thích cũ của trưởng nhóm", "place_types": []string{"museum"}, "travel_pace": "fast",
	})
	leaderDeclaration := fullDeclaration(requiredLeader, preferredLeader)
	leaderDeclaration["budget_max"] = int64(2_000_000)
	leaderDeclaration["dates"] = []map[string]any{{"start_date": "2027-01-10", "end_date": "2027-01-15"}}
	leaderDeclaration["shared_fields"] = []string{"required_place_ids", "preferred_place_ids"}
	putDeclaration(t, app, leader, leaderDeclaration)
	// UC-05-0008 copies these profile fields but does not expose them in its PUT body.
	require.NoError(t, app.DB.Exec("UPDATE personal_requirements SET travel_pace = 'relaxed' WHERE user_id = ? AND trip_id = ?", leader.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec("DELETE FROM personal_requirement_place_types WHERE user_id = ? AND trip_id = ?", leader.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_place_types (user_id, trip_id, place_type) VALUES (?, ?, 'history')`, leader.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_activities (user_id, trip_id, activity) VALUES (?, ?, 'walking')`, leader.id, leader.tripID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO personal_requirement_avoid_items (user_id, trip_id, avoid_item) VALUES (?, ?, 'crowded')`, leader.id, leader.tripID).Error)

	putPreferences(t, app, member.token, map[string]any{"free_text": "Hồ sơ không được dùng", "travel_pace": "fast"})
	memberDeclaration := fullDeclaration(requiredMember)
	memberDeclaration["budget_max"] = int64(1_200_000)
	memberDeclaration["dates"] = []map[string]any{{"start_date": "2027-01-12", "end_date": "2027-01-20"}}
	memberDeclaration["condition"] = "Chịu nóng kém"
	memberDeclaration["constraints"] = "Nghỉ giữa buổi"
	memberDeclaration["preferred_place_ids"] = []string{preferredLeader}
	putDeclaration(t, app, member, memberDeclaration)

	putPreferences(t, app, draft.token, map[string]any{
		"free_text": "Ghi chú hồ sơ của bản nháp", "place_types": []string{"art"}, "travel_pace": "normal",
	})
	putDeclaration(t, app, draft, map[string]any{
		"status": "draft", "budget_max": int64(1), "travel_pace": "fast", "condition": "Không được dùng",
		"required_place_ids": []string{requiredMember},
		"dates":              []map[string]any{{"start_date": "2027-02-01", "end_date": "2027-02-02"}},
	})
	putPreferences(t, app, profileOnly.token, map[string]any{
		"free_text": "Thích cà phê yên tĩnh", "place_types": []string{"cafe"},
		"activities": []string{"photography"}, "avoid": []string{"nightlife"}, "travel_pace": "relaxed",
	})

	body := getPlanParameters(t, app, member).Data
	assert.Equal(t, "needs_review", body.Status)
	assert.Empty(t, body.MissingFields)
	require.Len(t, body.Members, 4)
	for name, field := range body.Fields {
		assert.NotEmpty(t, field.Source, "every top-level value has a source: %s", name)
	}
	assertParameter(t, body.Fields, "budget_vnd", "member_requirement", float64(1_200_000))
	assertParameter(t, body.Fields, "start_date", "member_requirement", "2027-01-12")
	assertParameter(t, body.Fields, "end_date", "member_requirement", "2027-01-15")
	assertParameter(t, body.Fields, "days", "member_requirement", float64(4))
	assertParameter(t, body.Fields, "plan_count", "default", float64(1))
	assertParameter(t, body.Fields, "max_leg_minutes", "default", nil)
	require.Len(t, body.RequiredPlaces, 2)
	assert.ElementsMatch(t, []string{requiredLeader, requiredMember}, []string{body.RequiredPlaces[0].PlaceID, body.RequiredPlaces[1].PlaceID})
	for _, place := range append(body.RequiredPlaces, body.PreferredPlaces...) {
		assert.Equal(t, "member_requirement", place.Source)
		assert.NotEmpty(t, place.Name)
	}
	require.Len(t, body.PreferredPlaces, 1, "duplicate preferred choices combine into one place")
	assert.Equal(t, preferredLeader, body.PreferredPlaces[0].PlaceID)

	// Each member reads their own private values; the others see only what was shared.
	own := func(user requestUser) planParameterMemberBody {
		return memberParameters(t, getPlanParameters(t, app, user).Data, user.id)
	}
	for _, other := range []requestUser{leader, profileOnly} {
		hidden := memberParameters(t, body, other.id)
		assert.Empty(t, hidden.Fields)
		for _, private := range []string{"condition", "constraints", "preference"} {
			assert.NotContains(t, noteFields(hidden), private)
		}
	}

	leaderView := own(leader)
	assert.Equal(t, "confirmed", leaderView.DeclarationStatus)
	assert.Equal(t, "member_requirement", leaderView.Source)
	assertParameter(t, leaderView.Fields, "place_types", "member_requirement", []any{"history"})
	assertParameter(t, leaderView.Fields, "activities", "member_requirement", []any{"walking"})
	assertParameter(t, leaderView.Fields, "avoid", "member_requirement", []any{"crowded"})
	assertParameter(t, leaderView.Fields, "travel_pace", "member_requirement", "relaxed")
	assert.Equal(t, "Đau gối, chịu nóng kém", noteFields(leaderView)["condition"].Value)
	assert.Equal(t, "member_requirement", noteFields(leaderView)["condition"].Source)
	assert.Equal(t, "Ít đi cầu thang", noteFields(leaderView)["constraints"].Value)
	assert.NotContains(t, noteFields(leaderView), "preference", "a trip declaration does not leak the old profile note")

	memberView := own(member)
	assert.Equal(t, "Chịu nóng kém", noteFields(memberView)["condition"].Value)
	assert.Equal(t, "Nghỉ giữa buổi", noteFields(memberView)["constraints"].Value)

	draftView := own(draft)
	assert.Equal(t, "draft", draftView.DeclarationStatus)
	assert.Equal(t, "preference", draftView.Source)
	assertParameter(t, draftView.Fields, "travel_pace", "preference", "normal")
	require.Len(t, draftView.Notes, 1, "neither draft text nor a profile note replaces a draft declaration")
	assert.Equal(t, "preference_processing", draftView.Notes[0].Field)
	assert.Equal(t, "sở thích của @Chi đang được xử lý", draftView.Notes[0].Value)

	profileView := own(profileOnly)
	assert.Equal(t, "none", profileView.DeclarationStatus)
	assert.Equal(t, "preference", profileView.Source)
	assertParameter(t, profileView.Fields, "place_types", "preference", []any{"cafe"})
	assertParameter(t, profileView.Fields, "activities", "preference", []any{"photography"})
	assertParameter(t, profileView.Fields, "avoid", "preference", []any{"nightlife"})
	assertParameter(t, profileView.Fields, "travel_pace", "preference", "relaxed")
	assert.Equal(t, "Thích cà phê yên tĩnh", noteFields(profileView)["preference"].Value)
	assert.Equal(t, "preference", noteFields(profileView)["preference"].Source)
}

// TestUC_07_0001_Extra_ParametersShowOnlyWhatOthersShared is step 3: the values are in the scope that was shared.
func TestUC_07_0001_Extra_ParametersShowOnlyWhatOthersShared(t *testing.T) {
	app, _, _ := newPlanApp(t)
	reader := seedRequestUser(t, app, "private-reader", "An")
	declared := addTripMember(t, app, reader, "private-declared", "Bình")
	profileOnly := addTripMember(t, app, reader, "private-profile", "Dung")
	putPreferences(t, app, declared.token, map[string]any{"free_text": "", "place_types": []string{"museum"}, "travel_pace": "fast"})
	declaration := fullDeclaration(placeIDNamed(t, app, "Tháp Bút"), placeIDNamed(t, app, "Đoan Môn"))
	declaration["shared_fields"] = []string{"constraints"}
	putDeclaration(t, app, declared, declaration)
	putPreferences(t, app, profileOnly.token, map[string]any{"free_text": "Thích cà phê yên tĩnh", "place_types": []string{"cafe"}})

	body := getPlanParameters(t, app, reader).Data

	view := memberParameters(t, body, declared.id)
	assert.Equal(t, "Ít đi cầu thang", noteFields(view)["constraints"].Value)
	assert.NotContains(t, noteFields(view), "condition")
	assert.Empty(t, view.Fields)
	assert.Empty(t, body.RequiredPlaces)
	assert.Empty(t, body.PreferredPlaces)
	assertParameter(t, body.Fields, "budget_vnd", "member_requirement", float64(2_000_000))
	other := memberParameters(t, body, profileOnly.id)
	assert.NotContains(t, noteFields(other), "preference")
	assert.Empty(t, other.Fields)
}

// TestUC_05_0010_Alternative_MissingAndFallbackDates covers unavailable scalar defaults,
// the trip's own dated fallback, and disjoint member availability (which must not silently
// fall back to dates that contradict a declaration).
func TestUC_05_0010_Alternative_MissingAndFallbackDates(t *testing.T) {
	t.Run("none is missing", func(t *testing.T) {
		app := newDeclarationApp(t)
		member := seedRequestUser(t, app, "parameters-none", "Chưa khai")
		body := getPlanParameters(t, app, member).Data
		assert.Equal(t, "needs_input", body.Status)
		assert.ElementsMatch(t, []string{"days", "start_date", "budget_vnd"}, body.MissingFields)
		assertParameter(t, body.Fields, "days", "default", nil)
		assertParameter(t, body.Fields, "start_date", "default", nil)
		assertParameter(t, body.Fields, "end_date", "default", nil)
		assertParameter(t, body.Fields, "budget_vnd", "default", nil)
		view := memberParameters(t, body, member.id)
		assert.Equal(t, "none", view.DeclarationStatus)
		assert.Equal(t, "default", view.Source)
		assertParameter(t, view.Fields, "travel_pace", "default", "")
	})

	t.Run("trip dates supply inclusive days", func(t *testing.T) {
		app := newDeclarationApp(t)
		member := seedRequestUser(t, app, "parameters-trip-dates", "Ngày chuyến")
		require.NoError(t, app.DB.Exec("UPDATE trips SET start_date = '2027-01-10', end_date = '2027-01-12' WHERE trip_id = ?", member.tripID).Error)
		body := getPlanParameters(t, app, member).Data
		assert.ElementsMatch(t, []string{"budget_vnd"}, body.MissingFields)
		assertParameter(t, body.Fields, "start_date", "trip", "2027-01-10")
		assertParameter(t, body.Fields, "end_date", "trip", "2027-01-12")
		assertParameter(t, body.Fields, "days", "trip", float64(3))
	})

	t.Run("disjoint declarations stay missing", func(t *testing.T) {
		app := newDeclarationApp(t)
		leader := seedRequestUser(t, app, "parameters-disjoint", "Một")
		member := addTripMember(t, app, leader, "parameters-disjoint-two", "Hai")
		require.NoError(t, app.DB.Exec("UPDATE trips SET start_date = '2027-01-01', end_date = '2027-01-31' WHERE trip_id = ?", leader.tripID).Error)
		first := fullDeclaration()
		first["dates"] = []map[string]any{{"start_date": "2027-01-01", "end_date": "2027-01-05"}}
		putDeclaration(t, app, leader, first)
		second := fullDeclaration()
		second["dates"] = []map[string]any{{"start_date": "2027-01-10", "end_date": "2027-01-15"}}
		putDeclaration(t, app, member, second)

		body := getPlanParameters(t, app, member).Data
		assert.ElementsMatch(t, []string{"days", "start_date"}, body.MissingFields)
		assert.NotContains(t, body.MissingFields, "budget_vnd", "a budget from any member answers the group budget")
		assertParameter(t, body.Fields, "days", "default", nil)
		assertParameter(t, body.Fields, "start_date", "default", nil)
		assertParameter(t, body.Fields, "end_date", "default", nil)
	})
}

func TestUC_05_0010_Alternative_EmptyProfileHasNothingToProcess(t *testing.T) {
	app := newDeclarationApp(t)
	empty := seedRequestUser(t, app, "parameters-empty-profile", "Trống")
	whitespace := addTripMember(t, app, empty, "parameters-whitespace-profile", "Khoảng trắng")

	for _, profile := range []struct {
		user requestUser
		text string
	}{
		{empty, ""},
		{whitespace, " \n\t "},
	} {
		saved := putPreferences(t, app, profile.user.token, map[string]any{"free_text": profile.text})
		require.NotNil(t, saved.Data.RespondedAt)
	}

	body := getPlanParameters(t, app, empty).Data
	for _, user := range []requestUser{empty, whitespace} {
		assert.NotContains(t, noteFields(memberParameters(t, body, user.id)), "preference_processing")
	}
}

// TestUC_05_0010_Exception_OnlyActiveMembersCanRead proves the view never becomes a public
// declaration feed and that a removed member loses access immediately.
func TestUC_05_0010_Exception_OnlyActiveMembersCanRead(t *testing.T) {
	app := newDeclarationApp(t)
	leader := seedRequestUser(t, app, "parameters-read-leader", "Chủ nhóm")
	member := addTripMember(t, app, leader, "parameters-read-member", "Thành viên")
	outsider := seedFriendUser(t, app, "parameters-read-outsider", "Outsider")

	ok := authorizedJSON(t, app, member.token, http.MethodGet, planParametersPath(leader), nil)
	assert.Equal(t, http.StatusOK, ok.Code, ok.Body.String())
	refused := authorizedJSON(t, app, outsider.token, http.MethodGet, planParametersPath(leader), nil)
	assert.Equal(t, http.StatusNotFound, refused.Code)
	assert.Equal(t, "TRIP_NOT_FOUND", decodeAuthResponse(t, refused).Code)
	unauthenticated := authorizedJSON(t, app, "", http.MethodGet, planParametersPath(leader), nil)
	assert.Equal(t, http.StatusUnauthorized, unauthenticated.Code)

	require.NoError(t, app.DB.Exec(`UPDATE group_members SET left_at = greatest(joined_at, now())
		WHERE group_id = ? AND user_id = ? AND left_at IS NULL`, leader.groupID, member.id).Error)
	removed := authorizedJSON(t, app, member.token, http.MethodGet, planParametersPath(leader), nil)
	assert.Equal(t, http.StatusNotFound, removed.Code)
}

func toolPlanParameters(t *testing.T, answer *planResponse) planParametersBody {
	t.Helper()
	var envelope planParametersEnvelope
	require.NoError(t, json.Unmarshal([]byte(answer.toolReply), &envelope), answer.toolReply)
	return envelope.Data
}
