package platform

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	matrixAdmin      = "harmotrek-server"
	matrixLoginType  = "org.matrix.login.jwt"
	matrixClientPath = "/_matrix/client/v3"
	synapseAdminPath = "/_synapse/admin"
)

type MatrixConfig struct {
	BaseURL, ServerName, JWTSecret, RegistrationSecret string
	LoginTokenTTL, RequestTimeout                      time.Duration
}

type Matrix struct {
	config     MatrixConfig
	client     *http.Client
	mu         sync.Mutex
	adminToken string
}

func NewMatrix(cfg MatrixConfig) *Matrix {
	return &Matrix{config: cfg, client: &http.Client{Timeout: cfg.RequestTimeout}}
}

type matrixResponse struct {
	RoomID      string   `json:"room_id"`
	Nonce       string   `json:"nonce"`
	Creator     string   `json:"creator"`
	AccessToken string   `json:"access_token"`
	Members     []string `json:"members"`
}

type matrixFailure struct {
	status int
	Code   string `json:"errcode"`
}

func (e matrixFailure) Error() string {
	return fmt.Sprintf("matrix returned %d (%s)", e.status, e.Code)
}

func matrixStatus(err error, status int) bool {
	var failure matrixFailure
	return errors.As(err, &failure) && failure.status == status
}

func matrixCode(err error, code string) bool {
	var failure matrixFailure
	return errors.As(err, &failure) && failure.Code == code
}

func (m *Matrix) request(ctx context.Context, method, path, token string, body any) (matrixResponse, error) {
	var result matrixResponse
	var input bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&input).Encode(body); err != nil {
			return result, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(m.config.BaseURL, "/")+path, &input)
	if err != nil {
		return result, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		failure := matrixFailure{status: resp.StatusCode}
		_ = json.NewDecoder(resp.Body).Decode(&failure)
		return result, failure
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}

func (m *Matrix) userID(localpart string) string {
	return "@" + localpart + ":" + m.config.ServerName
}

func (m *Matrix) sign(localpart string) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: localpart, IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.config.LoginTokenTTL)),
	})
	return token.SignedString([]byte(m.config.JWTSecret))
}

// The one server-owned user is bootstrapped with Synapse's shared-secret registration.
func (m *Matrix) admin(ctx context.Context, staleToken string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.adminToken != "" && m.adminToken != staleToken {
		return m.adminToken, nil
	}
	token, err := m.sign(matrixAdmin)
	if err != nil {
		return "", err
	}
	login := func() (matrixResponse, error) {
		return m.request(ctx, http.MethodPost, matrixClientPath+"/login", "", map[string]string{
			"type": matrixLoginType, "token": token, "device_id": "HARMOTREK_SERVER",
		})
	}
	// Registration must precede the first JWT login, which can auto-create a non-admin.
	if m.adminToken == "" {
		if err := m.registerAdmin(ctx); err != nil && !matrixCode(err, "M_USER_IN_USE") {
			return "", err
		}
	}
	session, err := login()
	if err != nil {
		return "", err
	}
	if session.AccessToken == "" {
		return "", errors.New("matrix admin login returned no access token")
	}
	m.adminToken = session.AccessToken
	return session.AccessToken, nil
}

func (m *Matrix) registerAdmin(ctx context.Context) error {
	path := synapseAdminPath + "/v1/register"
	result, err := m.request(ctx, http.MethodGet, path, "", nil)
	if err != nil {
		return err
	}
	password := uuid.NewString()
	mac := hmac.New(sha1.New, []byte(m.config.RegistrationSecret)) // Synapse registration protocol.
	_, _ = mac.Write([]byte(strings.Join([]string{result.Nonce, matrixAdmin, password, "admin"}, "\x00")))
	_, err = m.request(ctx, http.MethodPost, path, "", map[string]any{
		"nonce": result.Nonce, "username": matrixAdmin, "password": password, "admin": true,
		"mac": hex.EncodeToString(mac.Sum(nil)),
	})
	return err
}

func (m *Matrix) adminRequest(ctx context.Context, method, path string, body any) (matrixResponse, error) {
	token, err := m.admin(ctx, "")
	if err != nil {
		return matrixResponse{}, err
	}
	result, err := m.request(ctx, method, path, token, body)
	if !matrixStatus(err, http.StatusUnauthorized) {
		return result, err
	}
	token, err = m.admin(ctx, token)
	if err != nil {
		return result, err
	}
	return m.request(ctx, method, path, token, body)
}

func (m *Matrix) ensureUser(ctx context.Context, userID string) error {
	if _, err := uuid.Parse(userID); err != nil {
		return err
	}
	_, err := m.adminRequest(ctx, http.MethodPut, synapseAdminPath+"/v2/users/"+url.PathEscape(m.userID(userID)), struct{}{})
	return err
}

func (m *Matrix) IssueLoginToken(ctx context.Context, userID string) (string, error) {
	if err := m.ensureUser(ctx, userID); err != nil {
		return "", err
	}
	return m.sign(userID)
}

func (m *Matrix) createRoom(ctx context.Context, name, alias string) (string, error) {
	body := map[string]any{
		"name": name, "preset": "private_chat", "visibility": "private",
		"creation_content": map[string]bool{"m.federate": false},
		"power_level_content_override": map[string]int{
			"state_default": 100, "invite": 100, "kick": 100, "ban": 100, "redact": 100,
		},
		"initial_state": []any{
			map[string]any{"type": "m.room.guest_access", "state_key": "", "content": map[string]string{"guest_access": "forbidden"}},
		},
	}
	if alias != "" {
		body["room_alias_name"] = alias
	}
	result, err := m.adminRequest(ctx, http.MethodPost, matrixClientPath+"/createRoom", body)
	if err == nil && result.RoomID == "" {
		err = errors.New("matrix created a room without an ID")
	}
	return result.RoomID, err
}

func (m *Matrix) CreateRoom(ctx context.Context, name string) (string, error) {
	return m.createRoom(ctx, name, "")
}

func (m *Matrix) roomInfo(ctx context.Context, roomID string) (matrixResponse, error) {
	return m.adminRequest(ctx, http.MethodGet, synapseAdminPath+"/v1/rooms/"+url.PathEscape(roomID), nil)
}

// A deterministic alias lets trips created with stub room IDs share one real room on retries.
func (m *Matrix) resolveRoom(ctx context.Context, trip service.MatrixRoom) (string, error) {
	info, err := m.roomInfo(ctx, trip.ConversationID)
	if err == nil && info.Creator == m.userID(matrixAdmin) {
		return trip.ConversationID, nil
	}
	if !matrixStatus(err, http.StatusNotFound) {
		if err == nil {
			err = errors.New("matrix room is not owned by HarmoTrek")
		}
		return "", err
	}
	hash := sha256.Sum256([]byte(trip.ConversationID))
	alias := fmt.Sprintf("trip-%x", hash)
	roomID, err := m.createRoom(ctx, trip.Name, alias)
	if !matrixCode(err, "M_ROOM_IN_USE") {
		return roomID, err
	}
	path := matrixClientPath + "/directory/room/" + url.PathEscape("#"+alias+":"+m.config.ServerName)
	room, err := m.adminRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	info, err = m.roomInfo(ctx, room.RoomID)
	if err != nil {
		return "", err
	}
	if info.Creator != m.userID(matrixAdmin) {
		return "", errors.New("matrix alias is not owned by HarmoTrek")
	}
	return room.RoomID, nil
}

func (m *Matrix) JoinRoom(ctx context.Context, trip service.MatrixRoom, userID string) (string, error) {
	if err := m.ensureUser(ctx, userID); err != nil {
		return "", err
	}
	roomID, err := m.resolveRoom(ctx, trip)
	if err != nil {
		return "", err
	}
	if trip.ReadOnly {
		if err := m.lockRoom(ctx, roomID); err != nil {
			return "", err
		}
	}
	mxid := m.userID(userID)
	_, err = m.adminRequest(ctx, http.MethodPost, synapseAdminPath+"/v1/join/"+url.PathEscape(roomID), map[string]string{
		"user_id": mxid,
	})
	// Synapse refuses an invite when the user already joined, including on refresh.
	if matrixStatus(err, http.StatusForbidden) {
		room, lookupErr := m.adminRequest(ctx, http.MethodGet, synapseAdminPath+"/v1/rooms/"+url.PathEscape(roomID)+"/members", nil)
		if lookupErr == nil && slices.Contains(room.Members, mxid) {
			return roomID, nil
		}
	}
	if err != nil {
		return "", err
	}
	return roomID, nil
}

func (m *Matrix) SendNotice(ctx context.Context, trip service.MatrixRoom, eventID, text string) error {
	roomID, err := m.resolveRoom(ctx, trip)
	if err != nil {
		return err
	}
	_, err = m.adminRequest(ctx, http.MethodPut, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/send/m.room.message/"+url.PathEscape(eventID), map[string]string{
		"msgtype": "m.notice", "body": text,
	})
	return err
}

func (m *Matrix) lockRoom(ctx context.Context, roomID string) error {
	path := matrixClientPath + "/rooms/" + url.PathEscape(roomID) + "/state/m.room.power_levels"
	_, err := m.adminRequest(ctx, http.MethodPut, path, map[string]any{
		"events_default": 100, "state_default": 100,
		"invite": 100, "kick": 100, "ban": 100, "redact": 100,
		"users": map[string]int{m.userID(matrixAdmin): 100},
	})
	return err
}

// findRoom is resolveRoom without creating: "" when nobody has opened the conversation yet.
func (m *Matrix) findRoom(ctx context.Context, conversationID string) (string, error) {
	info, err := m.roomInfo(ctx, conversationID)
	if err == nil && info.Creator == m.userID(matrixAdmin) {
		return conversationID, nil
	}
	if err != nil && !matrixStatus(err, http.StatusNotFound) {
		return "", err
	}
	alias := fmt.Sprintf("#trip-%x:%s", sha256.Sum256([]byte(conversationID)), m.config.ServerName)
	room, err := m.adminRequest(ctx, http.MethodGet, matrixClientPath+"/directory/room/"+url.PathEscape(alias), nil)
	if matrixStatus(err, http.StatusNotFound) {
		return "", nil
	}
	return room.RoomID, err
}

func (m *Matrix) RoomRenamed(ctx context.Context, conversationID, name string) error {
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	_, err = m.adminRequest(ctx, http.MethodPut, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/state/m.room.name", map[string]string{"name": name})
	return err
}

// MemberJoined has nothing to do: a member enters the room through JoinRoom when opening the chat.
func (m *Matrix) MemberJoined(context.Context, string, string) error { return nil }

// MemberRemoved takes the person out of the room, so they stop receiving its messages.
func (m *Matrix) MemberRemoved(ctx context.Context, conversationID, userID string) error {
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	_, err = m.adminRequest(ctx, http.MethodPost, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/kick", map[string]string{"user_id": m.userID(userID)})
	// Synapse answers 403 for someone who never joined.
	if matrixStatus(err, http.StatusForbidden) {
		return nil
	}
	return err
}

func (m *Matrix) RoomClosed(ctx context.Context, conversationID string) error {
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	return m.lockRoom(ctx, roomID)
}
