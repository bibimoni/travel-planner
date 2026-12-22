package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

const trackingPath = "/me/tracking-settings"

type trackingSettings struct {
	GPS           bool `json:"gps"`
	Hints         bool `json:"hints"`
	RadiusM       int  `json:"radius_m"`
	RemindMinutes int  `json:"remind_minutes"`
}

var defaultTracking = trackingSettings{GPS: false, Hints: true, RadiusM: 100, RemindMinutes: 15}

func trackingOf(t *testing.T, app *testApp, who friendTestUser) trackingSettings {
	t.Helper()
	return read[trackingSettings](t, expect(t, call(t, app, who, http.MethodGet, trackingPath, nil), http.StatusOK, ""))
}

func saveTracking(t *testing.T, app *testApp, who friendTestUser, body any) groupReply {
	t.Helper()
	return call(t, app, who, http.MethodPut, trackingPath, body)
}

func TestUC_08_0002_Basic_SaveMySettings(t *testing.T) {
	app := newGroupApp(t)
	me, other := seedFriendUser(t, app, "track-me", "Hà"), seedFriendUser(t, app, "track-other", "Linh")
	assert.Equal(t, defaultTracking, trackingOf(t, app, me))
	chosen := trackingSettings{GPS: true, Hints: false, RadiusM: 300, RemindMinutes: 30}

	saved := read[trackingSettings](t, expect(t, saveTracking(t, app, me, chosen), http.StatusOK, ""))

	assert.Equal(t, chosen, saved)
	assert.Equal(t, chosen, trackingOf(t, app, me))
	assert.Equal(t, defaultTracking, trackingOf(t, app, other), "nobody else's settings move")
}

func TestUC_08_0002_Alternative_DeviceRefusesPositionThenDefaults(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "track-refused", "Hà")
	// 3.1 the device granted its position.
	expect(t, saveTracking(t, app, me, trackingSettings{GPS: true, Hints: false, RadiusM: 50, RemindMinutes: 10}), http.StatusOK, "")

	// 3.2 the device refuses it: the app saves the rest with GPS off.
	refused := trackingSettings{GPS: false, Hints: false, RadiusM: 50, RemindMinutes: 10}
	expect(t, saveTracking(t, app, me, refused), http.StatusOK, "")
	assert.Equal(t, refused, trackingOf(t, app, me))

	// 4.1 back to the defaults.
	expect(t, saveTracking(t, app, me, defaultTracking), http.StatusOK, "")
	assert.Equal(t, defaultTracking, trackingOf(t, app, me))
}

func TestUC_08_0002_Exception_ValueOutsideTheAllowedSet(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "track-invalid", "Hà")
	stored := trackingSettings{GPS: true, Hints: false, RadiusM: 300, RemindMinutes: 30}
	expect(t, saveTracking(t, app, me, stored), http.StatusOK, "")
	body := func(field string, value any) map[string]any {
		all := map[string]any{"gps": false, "hints": true, "radius_m": 50, "remind_minutes": 10}
		if value == nil {
			delete(all, field)
		} else {
			all[field] = value
		}
		return all
	}

	for _, refused := range []struct {
		field string
		value any
		rule  string
	}{
		{"radius_m", 51, "NOT_ALLOWED"}, {"radius_m", 0, "NOT_ALLOWED"}, {"radius_m", "50", "INVALID_TYPE"}, {"radius_m", nil, "REQUIRED"},
		{"remind_minutes", 20, "NOT_ALLOWED"}, {"remind_minutes", -10, "NOT_ALLOWED"}, {"remind_minutes", nil, "REQUIRED"},
		{"gps", nil, "REQUIRED"}, {"hints", nil, "REQUIRED"},
	} {
		reply := expect(t, saveTracking(t, app, me, body(refused.field, refused.value)), http.StatusUnprocessableEntity, "INVALID_INPUT")
		assert.Equal(t, map[string]string{refused.field: refused.rule}, reply.Errors)
	}

	assert.Equal(t, stored, trackingOf(t, app, me))
}

func TestUC_08_0002_Exception_SaveFails(t *testing.T) {
	app := newGroupApp(t)
	me := seedFriendUser(t, app, "track-save", "Hà")
	failWrites(t, app, "travelers", "UPDATE")

	expect(t, saveTracking(t, app, me, trackingSettings{GPS: true, RadiusM: 50, RemindMinutes: 10}),
		http.StatusInternalServerError, "INTERNAL_ERROR")

	// Closing the screen without a change, the exception at step 3, sends nothing either.
	assert.Equal(t, defaultTracking, trackingOf(t, app, me))
}

func TestUC_08_0002_Extra_SignedInOnly(t *testing.T) {
	app := newGroupApp(t)
	expect(t, call(t, app, friendTestUser{}, http.MethodGet, trackingPath, nil), http.StatusUnauthorized, "UNAUTHENTICATED")
	expect(t, saveTracking(t, app, friendTestUser{}, defaultTracking), http.StatusUnauthorized, "UNAUTHENTICATED")
}
