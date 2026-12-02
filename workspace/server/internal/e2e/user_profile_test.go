package e2e

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

type profileFlowResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID          string  `json:"id"`
		Email       string  `json:"email"`
		Username    string  `json:"username"`
		DisplayName string  `json:"display_name"`
		Phone       *string `json:"phone"`
		AvatarURL   *string `json:"avatar_url"`
	} `json:"data"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

func TestUC_02_0002_Basic_ViewAndEditProfile(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "profile@example.com", Username: "profile.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	phone := "+84 912 345 678"
	require.NoError(t, app.DB.Exec("UPDATE users SET phone = ? WHERE user_id = ?", phone, userID).Error)
	require.NoError(t, app.DB.Exec(`INSERT INTO preference_profiles (user_id, personal_limits, travel_pace)
		VALUES (?, 'No stairs', 'relaxed')`, userID).Error)
	login, _ := loginForTest(t, app, "profile.user")

	viewed := authorizedJSON(t, app, login.Data.AccessToken, http.MethodGet, "/api/v1/me", nil)
	require.Equal(t, http.StatusOK, viewed.Code, viewed.Body.String())
	profile := decodeProfileResponse(t, viewed)
	assert.True(t, profile.Success)
	assert.Equal(t, userID, profile.Data.ID)
	assert.Equal(t, "profile@example.com", profile.Data.Email)
	assert.Equal(t, "profile.user", profile.Data.Username)
	assert.Equal(t, "profile.user", profile.Data.DisplayName)
	require.NotNil(t, profile.Data.Phone)
	assert.Equal(t, phone, *profile.Data.Phone)
	assert.Nil(t, profile.Data.AvatarURL)

	updated := authorizedJSON(t, app, login.Data.AccessToken, http.MethodPatch, "/api/v1/me", map[string]any{
		"username": "traveler_2026.new", "display_name": "Nguyễn Khánh", "phone": "0912 345 678",
	})
	require.Equal(t, http.StatusOK, updated.Code, updated.Body.String())
	profile = decodeProfileResponse(t, updated)
	assert.Equal(t, "traveler_2026.new", profile.Data.Username)
	assert.Equal(t, "Nguyễn Khánh", profile.Data.DisplayName)
	require.NotNil(t, profile.Data.Phone)
	assert.Equal(t, "0912 345 678", *profile.Data.Phone)

	cleared := authorizedJSON(t, app, login.Data.AccessToken, http.MethodPatch, "/api/v1/me", map[string]any{"phone": ""})
	require.Equal(t, http.StatusOK, cleared.Code, cleared.Body.String())
	assert.Nil(t, decodeProfileResponse(t, cleared).Data.Phone)
	var limits, pace string
	require.NoError(t, app.DB.Raw("SELECT personal_limits, travel_pace FROM preference_profiles WHERE user_id = ?", userID).
		Row().Scan(&limits, &pace))
	assert.Equal(t, "No stairs", limits)
	assert.Equal(t, "relaxed", pace, "editing basic information leaves preference data untouched")
}

func TestUC_02_0002_Basic_UploadReplaceAndRemoveAvatar(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "avatar@example.com", Username: "avatar.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "avatar.user")
	token := login.Data.AccessToken

	jpegInput := withEXIF(testJPEG(t, 900, 600))
	webpInput, err := base64.StdEncoding.DecodeString("UklGRjYAAABXRUJQVlA4ICoAAACwAQCdASoDAAIAAgA0JaACdLoABGaAAP7udn/3BmfV2OH9zcW5+hQAAAA=")
	require.NoError(t, err)
	for _, upload := range []struct {
		name            string
		contents        []byte
		declaredType    string
		wantWidth       int
		wantHeightLimit int
	}{
		{name: "jpeg with EXIF and lying client type", contents: jpegInput, declaredType: common.ContentTypePlainText, wantWidth: 512, wantHeightLimit: 512},
		{name: "png", contents: testPNG(t, 300, 700), declaredType: common.ContentTypeGIF, wantWidth: 219, wantHeightLimit: 512},
		{name: "webp", contents: webpInput, declaredType: common.ContentTypeOctetStream, wantWidth: 3, wantHeightLimit: 2},
	} {
		t.Run(upload.name, func(t *testing.T) {
			var oldKey string
			if current := getProfile(t, app, token); current.Data.AvatarURL != nil {
				oldKey = objectKeyFromURL(t, *current.Data.AvatarURL)
			}
			recorder := putAvatar(t, app, token, upload.contents, upload.declaredType)
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			profile := decodeProfileResponse(t, recorder)
			require.NotNil(t, profile.Data.AvatarURL)
			assert.Regexp(t, `^/storage/avatars/[0-9a-f-]{36}\.jpg$`, *profile.Data.AvatarURL)
			newKey := objectKeyFromURL(t, *profile.Data.AvatarURL)
			assert.NotEqual(t, oldKey, newKey, "each upload gets a fresh cache-busting public URL")
			if oldKey != "" {
				_, exists := app.Objects.Object(oldKey)
				assert.False(t, exists, "the replaced object is deleted")
			}
			stored, exists := app.Objects.Object(newKey)
			require.True(t, exists)
			assert.Equal(t, common.ContentTypeJPEG, stored.ContentType)
			assertStoredJPEG(t, stored.Body, upload.wantWidth, upload.wantHeightLimit)
			viewed := getProfile(t, app, token)
			assert.Equal(t, *profile.Data.AvatarURL, *viewed.Data.AvatarURL)
		})
	}

	current := getProfile(t, app, token)
	lastKey := objectKeyFromURL(t, *current.Data.AvatarURL)
	removed := authorizedJSON(t, app, token, http.MethodDelete, "/api/v1/me/avatar", nil)
	require.Equal(t, http.StatusOK, removed.Code, removed.Body.String())
	assert.Nil(t, decodeProfileResponse(t, removed).Data.AvatarURL)
	_, exists := app.Objects.Object(lastKey)
	assert.False(t, exists)
	assert.Nil(t, getProfile(t, app, token).Data.AvatarURL)
	var displayName string
	require.NoError(t, app.DB.Raw("SELECT display_name FROM travelers WHERE user_id = ?", userID).Scan(&displayName).Error)
	assert.Equal(t, "avatar.user", displayName)

	idempotent := authorizedJSON(t, app, token, http.MethodDelete, "/api/v1/me/avatar", nil)
	assert.Equal(t, http.StatusOK, idempotent.Code, idempotent.Body.String())
}

func TestUC_02_0002_Extra_ConcurrentAvatarUploadDeletesLoser(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{Email: "avatar-race@example.com", Username: "avatar.race", Password: "Password1", TermsVersion: testTermsVersion})
	login, _ := loginForTest(t, app, "avatar.race")
	seedAvatar(t, app, userID)
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	app.Objects.SetPutBarrier(started, release)

	recorders := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup
	for index := range recorders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			recorders[index] = putAvatar(t, app, login.Data.AccessToken, testJPEG(t, 20+index, 20), common.ContentTypeJPEG)
		}()
	}
	<-started
	<-started
	close(release)
	wg.Wait()

	statuses := map[int]int{}
	for _, recorder := range recorders {
		statuses[recorder.Code]++
	}
	assert.Equal(t, 1, statuses[http.StatusOK], recorderBodies(recorders))
	assert.Equal(t, 1, statuses[http.StatusConflict], recorderBodies(recorders))
	current := getProfile(t, app, login.Data.AccessToken)
	require.NotNil(t, current.Data.AvatarURL)
	keys := app.Objects.Keys()
	require.Len(t, keys, 1, "the replaced object and losing upload must both be removed")
	assert.Equal(t, objectKeyFromURL(t, *current.Data.AvatarURL), keys[0], "the winning object and stored URL agree")
}

func recorderBodies(recorders []*httptest.ResponseRecorder) string {
	bodies := make([]string, len(recorders))
	for index, recorder := range recorders {
		bodies[index] = recorder.Body.String()
	}
	return strings.Join(bodies, " | ")
}

func TestAvatarNginxBodyLimitMatchesConfiguredAvatarSize(t *testing.T) {
	contents, err := os.ReadFile("../../../../config/nginx/conf.d/harmotrek.conf")
	require.NoError(t, err)
	assert.Contains(t, string(contents), "location = /api/v1/me/avatar")
	assert.Contains(t, string(contents), "client_max_body_size 5314752;", "5 MiB avatar plus 64 KiB multipart overhead")
}

func TestUC_02_0002_Basic_AvatarOrientationAndWhiteBackground(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "avatar-pixels@example.com", Username: "avatar.pixels", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "avatar.pixels")

	t.Run("applies EXIF orientation before encoding", func(t *testing.T) {
		source := image.NewRGBA(image.Rect(0, 0, 8, 4))
		draw.Draw(source, image.Rect(0, 0, 4, 4), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
		draw.Draw(source, image.Rect(4, 0, 8, 4), image.NewUniform(color.RGBA{B: 255, A: 255}), image.Point{}, draw.Src)
		var encoded bytes.Buffer
		require.NoError(t, jpeg.Encode(&encoded, source, &jpeg.Options{Quality: 100}))
		stored := uploadAvatarBytes(t, app, login.Data.AccessToken, withEXIFOrientation(encoded.Bytes(), 6))
		picture, _, err := image.Decode(bytes.NewReader(stored))
		require.NoError(t, err)
		assert.Equal(t, image.Rect(0, 0, 4, 8), picture.Bounds())
		assertStoredJPEG(t, stored, 4, 8)
		assertPixelNear(t, picture, 2, 1, color.NRGBA{R: 255, A: 255})
		assertPixelNear(t, picture, 2, 6, color.NRGBA{B: 255, A: 255})
	})

	t.Run("flattens transparency onto white", func(t *testing.T) {
		source := image.NewNRGBA(image.Rect(0, 0, 2, 1))
		source.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 0})
		source.SetNRGBA(1, 0, color.NRGBA{R: 200, A: 128})
		var encoded bytes.Buffer
		require.NoError(t, png.Encode(&encoded, source))
		stored := uploadAvatarBytes(t, app, login.Data.AccessToken, encoded.Bytes())
		picture, _, err := image.Decode(bytes.NewReader(stored))
		require.NoError(t, err)
		assertStoredJPEG(t, stored, 2, 1)
		assertPixelNear(t, picture, 0, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		assertPixelNear(t, picture, 1, 0, color.NRGBA{R: 227, G: 127, B: 127, A: 255})
	})
}

func TestUC_02_0002_Exception_CancelLeavesProfileUnchanged(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "cancel-profile@example.com", Username: "cancel.profile", DisplayName: "Original Name",
		Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "cancel.profile")

	// Closing the editor is client-side: no PATCH, PUT or DELETE request is sent.
	profile := getProfile(t, app, login.Data.AccessToken)
	assert.Equal(t, "cancel.profile", profile.Data.Username)
	assert.Equal(t, "Original Name", profile.Data.DisplayName)
	assert.Empty(t, app.Objects.Keys())
}

func TestUC_02_0002_Exception_InvalidProfileFields(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "invalid-profile@example.com", Username: "invalid.profile", DisplayName: "Original Name",
		Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "invalid.profile")

	for _, tc := range []struct {
		name  string
		input map[string]any
		field string
		rule  string
	}{
		{name: "empty display name", input: map[string]any{"display_name": ""}, field: "display_name", rule: "REQUIRED"},
		{name: "blank display name", input: map[string]any{"display_name": " \t "}, field: "display_name", rule: "REQUIRED"},
		{name: "long display name", input: map[string]any{"display_name": strings.Repeat("a", 81)}, field: "display_name", rule: "TOO_LONG"},
		{name: "short username", input: map[string]any{"username": "ab"}, field: "username", rule: "TOO_SHORT"},
		{name: "long username", input: map[string]any{"username": strings.Repeat("a", 31)}, field: "username", rule: "TOO_LONG"},
		{name: "uppercase username", input: map[string]any{"username": "Invalid.Name"}, field: "username", rule: "INVALID_FORMAT"},
		{name: "username punctuation", input: map[string]any{"username": "invalid-name"}, field: "username", rule: "INVALID_FORMAT"},
		{name: "username accents", input: map[string]any{"username": "khánh"}, field: "username", rule: "INVALID_FORMAT"},
		{name: "phone", input: map[string]any{"phone": "123-not-a-phone"}, field: "phone", rule: "INVALID_FORMAT"},
		{name: "phone with spaces instead of digits", input: map[string]any{"phone": "0        1"}, field: "phone", rule: "INVALID_FORMAT"},
		{name: "phone with repeated grouping spaces", input: map[string]any{"phone": "0912  345 678"}, field: "phone", rule: "INVALID_FORMAT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := authorizedJSON(t, app, login.Data.AccessToken, http.MethodPatch, "/api/v1/me", tc.input)
			assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
			body := decodeProfileResponse(t, recorder)
			assert.Equal(t, "INVALID_INPUT", body.Code)
			assert.Equal(t, tc.rule, body.Errors[tc.field])
		})
	}
	unchanged := getProfile(t, app, login.Data.AccessToken)
	assert.Equal(t, "invalid.profile", unchanged.Data.Username)
	assert.Equal(t, "Original Name", unchanged.Data.DisplayName)
}

func TestUC_02_0002_Exception_UsernameTakenCaseInsensitive(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	seedAuthUser(t, app, authUserFixture{
		Email: "legacy@example.com", Username: "Taken.Name", Password: "Password1", TermsVersion: testTermsVersion,
	})
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "unique@example.com", Username: "unique.user", DisplayName: "Original Name",
		Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "unique.user")

	recorder := authorizedJSON(t, app, login.Data.AccessToken, http.MethodPatch, "/api/v1/me", map[string]any{
		"username": "taken.name", "display_name": "Must Not Save",
	})
	assert.Equal(t, http.StatusConflict, recorder.Code, recorder.Body.String())
	assert.Equal(t, "USERNAME_TAKEN", decodeProfileResponse(t, recorder).Code)
	var username, displayName string
	require.NoError(t, app.DB.Raw(`SELECT u.username, t.display_name FROM users u
		JOIN travelers t ON t.user_id = u.user_id WHERE u.user_id = ?`, userID).Row().Scan(&username, &displayName))
	assert.Equal(t, "unique.user", username)
	assert.Equal(t, "Original Name", displayName, "a uniqueness conflict does not partially save other fields")
}

func TestUC_02_0002_Exception_UnsupportedOrSpoofedAvatar(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "spoof@example.com", Username: "spoof.user", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "spoof.user")
	oldKey, oldURL := seedAvatar(t, app, userID)

	for _, tc := range []struct {
		name     string
		contents []byte
	}{
		{name: "GIF declared as JPEG", contents: []byte("GIF89a not a jpeg")},
		{name: "text declared as PNG", contents: []byte("this is not an image")},
		{name: "JPEG magic with corrupt decoder input", contents: []byte{0xff, 0xd8, 0xff, 0xe0, 0, 16, 'x'}},
		{name: "PNG magic with corrupt decoder input", contents: []byte("\x89PNG\r\n\x1a\n corrupt")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := putAvatar(t, app, login.Data.AccessToken, tc.contents, common.ContentTypeJPEG)
			assert.Equal(t, http.StatusUnsupportedMediaType, recorder.Code, recorder.Body.String())
			assert.Equal(t, "UNSUPPORTED_MEDIA", decodeProfileResponse(t, recorder).Code)
		})
	}
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_AvatarTooLarge(t *testing.T) {
	app := newTestApp(t, func(cfg *config.Config) { cfg.Storage.AvatarMaxBytes = 128 })
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "large-avatar@example.com", Username: "large.avatar", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "large.avatar")
	oldKey, oldURL := seedAvatar(t, app, userID)

	recorder := putAvatar(t, app, login.Data.AccessToken, bytes.Repeat([]byte{'x'}, 129), common.ContentTypeJPEG)
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code, recorder.Body.String())
	assert.Equal(t, "FILE_TOO_LARGE", decodeProfileResponse(t, recorder).Code)
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_RejectsCompressedDimensionBomb(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "dimension-bomb@example.com", Username: "dimension.bomb", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "dimension.bomb")
	oldKey, oldURL := seedAvatar(t, app, userID)

	// This tiny compressed PNG declares 10 billion pixels; its valid header must be checked before full decode.
	recorder := putAvatar(t, app, login.Data.AccessToken, pngWithDimensions(100_000, 100_000), common.ContentTypePNG)
	assert.Equal(t, http.StatusUnsupportedMediaType, recorder.Code, recorder.Body.String())
	assert.Equal(t, "UNSUPPORTED_MEDIA", decodeProfileResponse(t, recorder).Code)
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_ProfileSaveFailureKeepsOldData(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "profile-save@example.com", Username: "profile.save", DisplayName: "Original Name",
		Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "profile.save")
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_profile_save() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.username IS DISTINCT FROM OLD.username THEN RAISE EXCEPTION 'forced profile save failure'; END IF;
			RETURN NEW;
		END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_profile_save BEFORE UPDATE ON users
		FOR EACH ROW EXECUTE FUNCTION fail_profile_save()`).Error)

	recorder := authorizedJSON(t, app, login.Data.AccessToken, http.MethodPatch, "/api/v1/me", map[string]any{
		"username": "new.profile", "display_name": "Must Not Save",
	})
	assert.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	assert.Equal(t, "INTERNAL_ERROR", decodeProfileResponse(t, recorder).Code)
	var username, displayName string
	require.NoError(t, app.DB.Raw(`SELECT u.username, t.display_name FROM users u
		JOIN travelers t ON t.user_id = u.user_id WHERE u.user_id = ?`, userID).Row().Scan(&username, &displayName))
	assert.Equal(t, "profile.save", username)
	assert.Equal(t, "Original Name", displayName)
}

func TestUC_02_0002_Exception_AvatarSaveFailurePreservesOldObject(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "avatar-save@example.com", Username: "avatar.save", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "avatar.save")
	oldKey, oldURL := seedAvatar(t, app, userID)
	require.NoError(t, app.DB.Exec(`CREATE FUNCTION fail_avatar_save() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.avatar_url IS DISTINCT FROM OLD.avatar_url THEN RAISE EXCEPTION 'forced avatar save failure'; END IF;
			RETURN NEW;
		END $$`).Error)
	require.NoError(t, app.DB.Exec(`CREATE TRIGGER fail_avatar_save BEFORE UPDATE ON travelers
		FOR EACH ROW EXECUTE FUNCTION fail_avatar_save()`).Error)

	recorder := putAvatar(t, app, login.Data.AccessToken, testJPEG(t, 20, 20), common.ContentTypeJPEG)
	assert.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	assert.Equal(t, "INTERNAL_ERROR", decodeProfileResponse(t, recorder).Code)
	assert.Equal(t, []string{oldKey}, app.Objects.Keys(), "the failed replacement is removed and the old object survives")
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_AvatarUploadFailurePreservesOldObject(t *testing.T) {
	app := newTestApp(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "avatar-upload@example.com", Username: "avatar.upload", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "avatar.upload")
	oldKey, oldURL := seedAvatar(t, app, userID)
	app.Objects.SetPutError(errors.New("forced object store failure"))

	recorder := putAvatar(t, app, login.Data.AccessToken, testJPEG(t, 20, 20), common.ContentTypeJPEG)
	assert.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_Unauthenticated(t *testing.T) {
	app := newTestApp(t)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/me"},
		{http.MethodPatch, "/api/v1/me"},
		{http.MethodPut, "/api/v1/me/avatar"},
		{http.MethodDelete, "/api/v1/me/avatar"},
	} {
		recorder := authorizedJSON(t, app, "", tc.method, tc.path, nil)
		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		assert.Equal(t, "UNAUTHENTICATED", decodeProfileResponse(t, recorder).Code)
	}
}

func uploadAvatarBytes(t *testing.T, app *testApp, token string, contents []byte) []byte {
	t.Helper()
	recorder := putAvatar(t, app, token, contents, common.ContentTypeJPEG)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	profile := decodeProfileResponse(t, recorder)
	require.NotNil(t, profile.Data.AvatarURL)
	stored, exists := app.Objects.Object(objectKeyFromURL(t, *profile.Data.AvatarURL))
	require.True(t, exists)
	return stored.Body
}

func assertPixelNear(t *testing.T, picture image.Image, x, y int, want color.NRGBA) {
	t.Helper()
	got := color.NRGBAModel.Convert(picture.At(x, y)).(color.NRGBA)
	const tolerance = 35
	for _, channel := range []struct {
		name string
		got  uint8
		want uint8
	}{{"red", got.R, want.R}, {"green", got.G, want.G}, {"blue", got.B, want.B}} {
		difference := int(channel.got) - int(channel.want)
		if difference < 0 {
			difference = -difference
		}
		assert.LessOrEqual(t, difference, tolerance, "%s at (%d,%d): got %#v want %#v", channel.name, x, y, got, want)
	}
}

func getProfile(t *testing.T, app *testApp, token string) profileFlowResponse {
	t.Helper()
	recorder := authorizedJSON(t, app, token, http.MethodGet, "/api/v1/me", nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	return decodeProfileResponse(t, recorder)
}

func decodeProfileResponse(t *testing.T, recorder *httptest.ResponseRecorder) profileFlowResponse {
	t.Helper()
	var response profileFlowResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	return response
}

func putAvatar(t *testing.T, app *testApp, token string, contents []byte, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set(common.HeaderContentDisposition, `form-data; name="avatar"; filename="avatar.jpg"`)
	header.Set(common.HeaderContentType, contentType)
	part, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write(contents)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	request := httptest.NewRequest(http.MethodPut, "/api/v1/me/avatar", &body)
	request.Header.Set(common.HeaderAuthorization, common.AuthorizationSchemeBearer+" "+token)
	request.Header.Set(common.HeaderContentType, writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, request)
	return recorder
}

func testJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			picture.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var encoded bytes.Buffer
	require.NoError(t, jpeg.Encode(&encoded, picture, &jpeg.Options{Quality: 90}))
	return encoded.Bytes()
}

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(picture, picture.Bounds(), image.NewUniform(color.RGBA{R: 20, G: 100, B: 200, A: 255}), image.Point{}, draw.Src)
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, picture))
	return encoded.Bytes()
}

func withEXIFOrientation(encoded []byte, orientation uint16) []byte {
	payload := make([]byte, 6+26)
	copy(payload, "Exif\x00\x00")
	tiff := payload[6:]
	copy(tiff, "II")
	binary.LittleEndian.PutUint16(tiff[2:4], 42)
	binary.LittleEndian.PutUint32(tiff[4:8], 8)
	binary.LittleEndian.PutUint16(tiff[8:10], 1)
	entry := tiff[10:22]
	binary.LittleEndian.PutUint16(entry[0:2], 0x0112)
	binary.LittleEndian.PutUint16(entry[2:4], 3)
	binary.LittleEndian.PutUint32(entry[4:8], 1)
	binary.LittleEndian.PutUint16(entry[8:10], orientation)
	segment := []byte{0xff, 0xe1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	segment = append(segment, payload...)
	result := append([]byte{}, encoded[:2]...)
	result = append(result, segment...)
	return append(result, encoded[2:]...)
}

func withEXIF(encoded []byte) []byte {
	payload := []byte("Exif\x00\x00GPS latitude=10.000 longitude=106.000")
	segment := []byte{0xff, 0xe1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	segment = append(segment, payload...)
	result := append([]byte{}, encoded[:2]...)
	result = append(result, segment...)
	return append(result, encoded[2:]...)
}

func assertStoredJPEG(t *testing.T, encoded []byte, wantWidth, heightLimit int) {
	t.Helper()
	picture, format, err := image.Decode(bytes.NewReader(encoded))
	require.NoError(t, err)
	assert.Equal(t, "jpeg", format)
	bounds := picture.Bounds()
	assert.Equal(t, wantWidth, bounds.Dx())
	assert.LessOrEqual(t, bounds.Dx(), 512)
	assert.LessOrEqual(t, bounds.Dy(), 512)
	assert.LessOrEqual(t, bounds.Dy(), heightLimit)
	assert.NotContains(t, string(encoded), "Exif")
	assert.NotContains(t, string(encoded), "GPS latitude")
	for offset := 2; offset+4 <= len(encoded) && encoded[offset] == 0xff; {
		marker := encoded[offset+1]
		if marker == 0xda {
			break
		}
		length := int(binary.BigEndian.Uint16(encoded[offset+2 : offset+4]))
		require.GreaterOrEqual(t, length, 2)
		if marker != 0xe0 {
			assert.False(t, marker >= 0xe1 && marker <= 0xef || marker == 0xfe,
				"stored JPEG must not contain EXIF, XMP or other application/comment metadata")
		}
		offset += 2 + length
	}
}

func objectKeyFromURL(t *testing.T, avatarURL string) string {
	t.Helper()
	key := strings.TrimPrefix(avatarURL, "/storage/")
	require.NotEqual(t, avatarURL, key)
	return key
}

func seedAvatar(t *testing.T, app *testApp, userID string) (key, avatarURL string) {
	t.Helper()
	key = "avatars/" + uuid.NewString() + ".jpg"
	avatarURL = "/storage/" + key
	require.NoError(t, app.Objects.Put(context.Background(), key, common.ContentTypeJPEG, strings.NewReader("old avatar"), int64(len("old avatar"))))
	require.NoError(t, app.DB.Exec("UPDATE travelers SET avatar_url = ? WHERE user_id = ?", avatarURL, userID).Error)
	return key, avatarURL
}

func pngWithDimensions(width, height uint32) []byte {
	var encoded bytes.Buffer
	_ = png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	contents := encoded.Bytes()
	binary.BigEndian.PutUint32(contents[16:20], width)
	binary.BigEndian.PutUint32(contents[20:24], height)
	binary.BigEndian.PutUint32(contents[29:33], crc32.ChecksumIEEE(contents[12:29]))
	return contents
}
