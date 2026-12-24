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
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	matrixAdmin      = "harmotrek-server"
	matrixLoginType  = "org.matrix.login.jwt"
	matrixClientPath = "/_matrix/client/v3"
	synapseAdminPath = "/_synapse/admin"
	createRoomPath   = matrixClientPath + "/createRoom"
)

type MatrixConfig struct {
	BaseURL, ServerName, JWTSecret, RegistrationSecret string
	LoginTokenTTL                                      time.Duration
	// RequestTimeout bounds one call of this adapter, all its requests and retries included.
	RequestTimeout time.Duration
	MaxAttempts    int
	// RetryWait precedes the second attempt and doubles before each later one.
	RetryWait time.Duration
}

type Matrix struct {
	config MatrixConfig
	client *http.Client
	// signIn holds one slot guarding adminToken; unlike a mutex, waiting for it can time out.
	signIn     chan struct{}
	adminToken string
}

func NewMatrix(cfg MatrixConfig) *Matrix {
	return &Matrix{config: cfg, client: &http.Client{}, signIn: make(chan struct{}, 1)}
}

// limit gives one call its time limit; the caller still sees the failure, so it may also cancel.
func (m *Matrix) limit(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, m.config.RequestTimeout)
}

// detach is limit for a side effect of a committed change: it must finish even when the caller has left.
func (m *Matrix) detach(ctx context.Context) (context.Context, context.CancelFunc) {
	return m.limit(context.WithoutCancel(ctx))
}

type matrixResponse struct {
	RoomID      string   `json:"room_id"`
	Nonce       string   `json:"nonce"`
	Creator     string   `json:"creator"`
	AccessToken string   `json:"access_token"`
	Members     []string `json:"members"`
	Chunk       []struct {
		StateKey string `json:"state_key"`
		Content  struct {
			Membership  string `json:"membership"`
			DisplayName string `json:"displayname"`
		} `json:"content"`
	} `json:"chunk"`
	DisplayName string `json:"displayname"`
	raw         []byte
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

// passing tells trouble that may be over on the next try from an answer that will not change.
func passing(err error) bool {
	var failure matrixFailure
	if errors.As(err, &failure) {
		return failure.status == http.StatusTooManyRequests || failure.status >= http.StatusInternalServerError
	}
	var network net.Error
	return errors.As(err, &network) || errors.Is(err, io.ErrUnexpectedEOF)
}

func (m *Matrix) request(ctx context.Context, method, path, token string, body any) (matrixResponse, error) {
	var input []byte
	if body != nil {
		var err error
		if input, err = json.Marshal(body); err != nil {
			return matrixResponse{}, err
		}
	}
	wait := m.config.RetryWait
	for attempt := 1; ; attempt++ {
		result, err := m.send(ctx, method, path, token, input)
		// A lost reply to createRoom may hide a created room, so repeating it could leave a second one.
		if err == nil || !passing(err) || attempt >= m.config.MaxAttempts || path == createRoomPath {
			return result, err
		}
		select {
		case <-ctx.Done():
			return result, err
		case <-time.After(wait):
		}
		wait *= 2
	}
}

func (m *Matrix) send(ctx context.Context, method, path, token string, body []byte) (matrixResponse, error) {
	var result matrixResponse
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(m.config.BaseURL, "/")+path, bytes.NewReader(body))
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
	if result.raw, err = io.ReadAll(resp.Body); err != nil {
		return result, err
	}
	err = json.Unmarshal(result.raw, &result)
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
	select {
	case m.signIn <- struct{}{}:
		defer func() { <-m.signIn }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if m.adminToken != "" && m.adminToken != staleToken {
		return m.adminToken, nil
	}
	token, err := m.sign(matrixAdmin)
	if err != nil {
		return "", err
	}
	// Registration must precede the first JWT login, which can auto-create a non-admin.
	if m.adminToken == "" {
		if err := m.registerAdmin(ctx); err != nil && !matrixCode(err, "M_USER_IN_USE") {
			return "", err
		}
	}
	session, err := m.request(ctx, http.MethodPost, matrixClientPath+"/login", "", map[string]string{
		"type": matrixLoginType, "token": token, "device_id": "HARMOTREK_SERVER",
	})
	if err != nil {
		return "", err
	}
	if session.AccessToken == "" {
		return "", errors.New("matrix admin login returned no access token")
	}
	m.adminToken = session.AccessToken
	// Synapse limits its admins too: about ten room changes, then one in five seconds. Zero lifts the limit.
	// It only makes changes slower, so it may not fail them nor use up their time.
	lifting, cancel := context.WithTimeout(ctx, m.config.RequestTimeout/2)
	defer cancel()
	_, err = m.request(lifting, http.MethodPost, synapseAdminPath+"/v1/users/"+url.PathEscape(m.userID(matrixAdmin))+"/override_ratelimit",
		session.AccessToken, map[string]int{"messages_per_second": 0, "burst_count": 0})
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg("lift the message limit of the server's Matrix user, tried again at its next sign-in")
	}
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

// ensureUser creates the Matrix user if needed; an empty name leaves the current one alone.
func (m *Matrix) ensureUser(ctx context.Context, user service.ChatMember) error {
	if user.DisplayName != "" {
		// Synapse counts every name write against the person's own message rate limit, even an unchanged one.
		current, err := m.adminRequest(ctx, http.MethodGet, m.userPath(user.UserID), nil)
		if err == nil && current.DisplayName == user.DisplayName {
			return nil
		}
		if err != nil && !matrixStatus(err, http.StatusNotFound) {
			return err
		}
	}
	return m.putUser(ctx, user)
}

func (m *Matrix) userPath(userID string) string {
	return synapseAdminPath + "/v2/users/" + url.PathEscape(m.userID(userID))
}

func (m *Matrix) putUser(ctx context.Context, user service.ChatMember) error {
	if _, err := uuid.Parse(user.UserID); err != nil {
		return err
	}
	body := map[string]string{}
	if user.DisplayName != "" {
		body["displayname"] = user.DisplayName
	}
	_, err := m.adminRequest(ctx, http.MethodPut, m.userPath(user.UserID), body)
	return err
}

func (m *Matrix) IssueLoginToken(ctx context.Context, userID string) (string, error) {
	ctx, cancel := m.limit(ctx)
	defer cancel()
	if err := m.ensureUser(ctx, service.ChatMember{UserID: userID}); err != nil {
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
	result, err := m.adminRequest(ctx, http.MethodPost, createRoomPath, body)
	if err == nil && result.RoomID == "" {
		err = errors.New("matrix created a room without an ID")
	}
	return result.RoomID, err
}

func (m *Matrix) CreateRoom(ctx context.Context, name string) (string, error) {
	ctx, cancel := m.limit(ctx)
	defer cancel()
	return m.createRoom(ctx, name, "")
}

func (m *Matrix) roomInfo(ctx context.Context, roomID string) (matrixResponse, error) {
	return m.adminRequest(ctx, http.MethodGet, synapseAdminPath+"/v1/rooms/"+url.PathEscape(roomID), nil)
}

// checkOwner refuses a room the server's own user did not create, since others can create rooms and aliases too.
func (m *Matrix) checkOwner(ctx context.Context, roomID string) error {
	info, err := m.roomInfo(ctx, roomID)
	if err == nil && info.Creator != m.userID(matrixAdmin) {
		return fmt.Errorf("matrix room %s is not owned by HarmoTrek", roomID)
	}
	return err
}

// roomAlias lets trips created with stub room IDs share one real room on retries.
func roomAlias(conversationID string) string {
	return fmt.Sprintf("trip-%x", sha256.Sum256([]byte(conversationID)))
}

// findRoom looks for the room by its id, then by its alias: "" when nobody has opened the conversation yet.
func (m *Matrix) findRoom(ctx context.Context, conversationID string) (string, error) {
	err := m.checkOwner(ctx, conversationID)
	if err == nil {
		return conversationID, nil
	}
	if !matrixStatus(err, http.StatusNotFound) {
		return "", err
	}
	alias := "#" + roomAlias(conversationID) + ":" + m.config.ServerName
	room, err := m.adminRequest(ctx, http.MethodGet, matrixClientPath+"/directory/room/"+url.PathEscape(alias), nil)
	if matrixStatus(err, http.StatusNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if err := m.checkOwner(ctx, room.RoomID); err != nil {
		return "", err
	}
	return room.RoomID, nil
}

// resolveRoom is findRoom that creates a missing room.
func (m *Matrix) resolveRoom(ctx context.Context, trip service.MatrixRoom) (string, error) {
	roomID, err := m.findRoom(ctx, trip.ConversationID)
	if err != nil || roomID != "" {
		return roomID, err
	}
	roomID, err = m.createRoom(ctx, trip.Name, roomAlias(trip.ConversationID))
	if !matrixCode(err, "M_ROOM_IN_USE") {
		return roomID, err
	}
	// Somebody else opened the chat in the meantime.
	found, findErr := m.findRoom(ctx, trip.ConversationID)
	if findErr != nil || found == "" {
		return "", errors.Join(err, findErr)
	}
	return found, nil
}

func (m *Matrix) JoinRoom(ctx context.Context, trip service.MatrixRoom, userID string) (string, error) {
	ctx, cancel := m.limit(ctx)
	defer cancel()
	if err := m.ensureUser(ctx, service.ChatMember{UserID: userID}); err != nil {
		return "", err
	}
	roomID, err := m.resolveRoom(ctx, trip)
	if err != nil {
		return "", err
	}
	if trip.ReadOnly {
		if err := m.setReadOnly(ctx, roomID, true); err != nil {
			return "", err
		}
	}
	if err := m.join(ctx, roomID, userID); err != nil {
		return "", err
	}
	return roomID, nil
}

func (m *Matrix) join(ctx context.Context, roomID, userID string) error {
	mxid := m.userID(userID)
	_, err := m.adminRequest(ctx, http.MethodPost, synapseAdminPath+"/v1/join/"+url.PathEscape(roomID), map[string]string{
		"user_id": mxid,
	})
	// Synapse refuses an invite when the user already joined, including on refresh.
	if matrixStatus(err, http.StatusForbidden) {
		room, lookupErr := m.adminRequest(ctx, http.MethodGet, synapseAdminPath+"/v1/rooms/"+url.PathEscape(roomID)+"/members", nil)
		if lookupErr == nil && slices.Contains(room.Members, mxid) {
			return nil
		}
	}
	return err
}

func (m *Matrix) SendNotice(ctx context.Context, trip service.MatrixRoom, eventID, text string) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	roomID, err := m.resolveRoom(ctx, trip)
	if err != nil {
		return err
	}
	_, err = m.adminRequest(ctx, http.MethodPut, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/send/m.room.message/"+url.PathEscape(eventID), map[string]string{
		"msgtype": "m.notice", "body": text,
	})
	return err
}

func (m *Matrix) setReadOnly(ctx context.Context, roomID string, readOnly bool) error {
	path := matrixClientPath + "/rooms/" + url.PathEscape(roomID) + "/state/m.room.power_levels"
	current, err := m.adminRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	// Change one level and keep the rest: whether "users" may list the creator depends on the room version.
	levels := map[string]any{}
	if err := json.Unmarshal(current.raw, &levels); err != nil {
		return err
	}
	levels["events_default"] = 0
	if readOnly {
		levels["events_default"] = 100
	}
	_, err = m.adminRequest(ctx, http.MethodPut, path, levels)
	return err
}

func (m *Matrix) RoomRenamed(ctx context.Context, conversationID, name string) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	return m.rename(ctx, roomID, name)
}

func (m *Matrix) rename(ctx context.Context, roomID, name string) error {
	_, err := m.adminRequest(ctx, http.MethodPut, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/state/m.room.name", map[string]string{"name": name})
	return err
}

// MemberJoined skips a room nobody created yet; JoinRoom creates it when the chat is opened.
func (m *Matrix) MemberJoined(ctx context.Context, conversationID string, member service.ChatMember) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	if err := m.ensureUser(ctx, member); err != nil {
		return err
	}
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	return m.join(ctx, roomID, member.UserID)
}

func (m *Matrix) SetProfileName(ctx context.Context, user service.ChatMember) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	return m.ensureUser(ctx, user)
}

func (m *Matrix) DeleteRoom(ctx context.Context, conversationID string) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	_, err = m.adminRequest(ctx, http.MethodDelete, synapseAdminPath+"/v1/rooms/"+url.PathEscape(roomID), map[string]bool{"purge": true})
	return err
}

// ReconcileRoom removes people before anything else, and one failure does not stop the other repairs.
func (m *Matrix) ReconcileRoom(ctx context.Context, room service.MatrixRoom, members []service.ChatMember) error {
	ctx, cancel := m.limit(ctx)
	defer cancel()
	roomID, err := m.findRoom(ctx, room.ConversationID)
	if err != nil || roomID == "" {
		return err
	}
	// The client API also lists open invites, which would let a removed person back in.
	current, err := m.adminRequest(ctx, http.MethodGet, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/members", nil)
	if err != nil {
		return err
	}
	keep := map[string]bool{m.userID(matrixAdmin): true}
	for _, member := range members {
		keep[m.userID(member.UserID)] = true
	}
	joined := map[string]string{}
	var errs []error
	for _, person := range current.Chunk {
		membership := person.Content.Membership
		if membership == "join" {
			joined[person.StateKey] = person.Content.DisplayName
		}
		if !keep[person.StateKey] && (membership == "join" || membership == "invite") {
			errs = append(errs, m.kick(ctx, roomID, person.StateKey))
		}
	}
	errs = append(errs, m.setReadOnly(ctx, roomID, room.ReadOnly), m.rename(ctx, roomID, room.Name))
	for _, member := range members {
		shown, inside := joined[m.userID(member.UserID)]
		if inside && shown == member.DisplayName {
			continue
		}
		// The profile can be right while this room still shows an old name, so write it regardless.
		err := m.putUser(ctx, member)
		if err == nil && !inside {
			err = m.join(ctx, roomID, member.UserID)
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// MemberRemoved takes the person out of the room, so they stop receiving its messages.
func (m *Matrix) MemberRemoved(ctx context.Context, conversationID, userID string) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	return m.kick(ctx, roomID, m.userID(userID))
}

func (m *Matrix) kick(ctx context.Context, roomID, mxid string) error {
	_, err := m.adminRequest(ctx, http.MethodPost, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/kick", map[string]string{"user_id": mxid})
	if !matrixStatus(err, http.StatusForbidden) {
		return err
	}
	// Synapse answers 403 both for someone who is not there and for a removal it refuses.
	room, lookupErr := m.adminRequest(ctx, http.MethodGet, matrixClientPath+"/rooms/"+url.PathEscape(roomID)+"/members", nil)
	if lookupErr != nil {
		return errors.Join(err, lookupErr)
	}
	for _, person := range room.Chunk {
		if person.StateKey == mxid && (person.Content.Membership == "join" || person.Content.Membership == "invite") {
			return err
		}
	}
	return nil
}

func (m *Matrix) RoomClosed(ctx context.Context, conversationID string) error {
	ctx, cancel := m.detach(ctx)
	defer cancel()
	roomID, err := m.findRoom(ctx, conversationID)
	if err != nil || roomID == "" {
		return err
	}
	return m.setReadOnly(ctx, roomID, true)
}
