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
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
		{name: "jpeg with EXIF and lying client type", contents: jpegInput, declaredType: "text/plain", wantWidth: 512, wantHeightLimit: 512},
		{name: "png", contents: testPNG(t, 300, 700), declaredType: "image/gif", wantWidth: 219, wantHeightLimit: 512},
		{name: "webp", contents: webpInput, declaredType: "application/octet-stream", wantWidth: 3, wantHeightLimit: 2},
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
			assert.Equal(t, "image/jpeg", stored.ContentType)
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

func TestUC_02_0002_Exception_CancelLeavesProfileUnchanged(t *testing.T) {
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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
			recorder := putAvatar(t, app, login.Data.AccessToken, tc.contents, "image/jpeg")
			assert.Equal(t, http.StatusUnsupportedMediaType, recorder.Code, recorder.Body.String())
			assert.Equal(t, "UNSUPPORTED_MEDIA", decodeProfileResponse(t, recorder).Code)
		})
	}
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_AvatarTooLarge(t *testing.T) {
	app := newTestHarness(t, func(cfg *config.Config) { cfg.Storage.AvatarMaxBytes = 128 })
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "large-avatar@example.com", Username: "large.avatar", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "large.avatar")
	oldKey, oldURL := seedAvatar(t, app, userID)

	recorder := putAvatar(t, app, login.Data.AccessToken, bytes.Repeat([]byte{'x'}, 129), "image/jpeg")
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code, recorder.Body.String())
	assert.Equal(t, "FILE_TOO_LARGE", decodeProfileResponse(t, recorder).Code)
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_RejectsCompressedDimensionBomb(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "dimension-bomb@example.com", Username: "dimension.bomb", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "dimension.bomb")
	oldKey, oldURL := seedAvatar(t, app, userID)

	// This 45-byte PNG declares 10 billion pixels; its valid header must be checked before full decode.
	recorder := putAvatar(t, app, login.Data.AccessToken, pngWithDimensions(100_000, 100_000), "image/png")
	assert.Equal(t, http.StatusUnsupportedMediaType, recorder.Code, recorder.Body.String())
	assert.Equal(t, "UNSUPPORTED_MEDIA", decodeProfileResponse(t, recorder).Code)
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_ProfileSaveFailureKeepsOldData(t *testing.T) {
	app := newTestHarness(t)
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
	app := newTestHarness(t)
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

	recorder := putAvatar(t, app, login.Data.AccessToken, testJPEG(t, 20, 20), "image/jpeg")
	assert.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	assert.Equal(t, "INTERNAL_ERROR", decodeProfileResponse(t, recorder).Code)
	assert.Equal(t, []string{oldKey}, app.Objects.Keys(), "the failed replacement is removed and the old object survives")
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_AvatarUploadFailurePreservesOldObject(t *testing.T) {
	app := newTestHarness(t)
	seedTerms(t, app, testTermsVersion)
	userID := seedAuthUser(t, app, authUserFixture{
		Email: "avatar-upload@example.com", Username: "avatar.upload", Password: "Password1", TermsVersion: testTermsVersion,
	})
	login, _ := loginForTest(t, app, "avatar.upload")
	oldKey, oldURL := seedAvatar(t, app, userID)
	app.Objects.SetPutError(errors.New("forced object store failure"))

	recorder := putAvatar(t, app, login.Data.AccessToken, testJPEG(t, 20, 20), "image/jpeg")
	assert.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	assert.Equal(t, []string{oldKey}, app.Objects.Keys())
	assert.Equal(t, oldURL, *getProfile(t, app, login.Data.AccessToken).Data.AvatarURL)
}

func TestUC_02_0002_Exception_Unauthenticated(t *testing.T) {
	app := newTestHarness(t)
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

func getProfile(t *testing.T, app *testHarness, token string) profileFlowResponse {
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

func putAvatar(t *testing.T, app *testHarness, token string, contents []byte, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="avatar"; filename="avatar.jpg"`)
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write(contents)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	request := httptest.NewRequest(http.MethodPut, "/api/v1/me/avatar", &body)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", writer.FormDataContentType())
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
	configuration, format, err := image.DecodeConfig(bytes.NewReader(encoded))
	require.NoError(t, err)
	assert.Equal(t, "jpeg", format)
	assert.Equal(t, wantWidth, configuration.Width)
	assert.LessOrEqual(t, configuration.Width, 512)
	assert.LessOrEqual(t, configuration.Height, 512)
	assert.LessOrEqual(t, configuration.Height, heightLimit)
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

func seedAvatar(t *testing.T, app *testHarness, userID string) (key, avatarURL string) {
	t.Helper()
	key = "avatars/" + uuid.NewString() + ".jpg"
	avatarURL = "/storage/" + key
	require.NoError(t, app.Objects.Put(context.Background(), key, "image/jpeg", strings.NewReader("old avatar"), int64(len("old avatar"))))
	require.NoError(t, app.DB.Exec("UPDATE travelers SET avatar_url = ? WHERE user_id = ?", avatarURL, userID).Error)
	return key, avatarURL
}

func pngWithDimensions(width, height uint32) []byte {
	var encoded bytes.Buffer
	encoded.Write([]byte("\x89PNG\r\n\x1a\n"))
	binary.Write(&encoded, binary.BigEndian, uint32(13))
	encoded.WriteString("IHDR")
	binary.Write(&encoded, binary.BigEndian, width)
	binary.Write(&encoded, binary.BigEndian, height)
	encoded.Write([]byte{8, 2, 0, 0, 0})
	checksum := crc32.NewIEEE()
	checksum.Write(encoded.Bytes()[12:29])
	binary.Write(&encoded, binary.BigEndian, checksum.Sum32())
	encoded.Write([]byte{0, 0, 0, 0})
	encoded.WriteString("IEND")
	checksum.Reset()
	checksum.Write([]byte("IEND"))
	binary.Write(&encoded, binary.BigEndian, checksum.Sum32())
	return encoded.Bytes()
}
