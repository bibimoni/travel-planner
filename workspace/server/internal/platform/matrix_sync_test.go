package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

const (
	testServerUser = "@harmotrek-server:harmotrek.local"
	lanID          = "be1fef5a-7b83-45b6-8bbc-d1693140d97d"
	minhID         = "0d5c6b0e-52f1-4c39-9a43-6c1f1f6f2a11"
	lanMXID        = "@" + lanID + ":harmotrek.local"
	minhMXID       = "@" + minhID + ":harmotrek.local"
)

type synapseRoom struct {
	creator    string
	name       string
	membership map[string]string
	names      map[string]string
	readOnly   bool
	levels     map[string]any
}

// Room version 12, Synapse's default, refuses power levels that list the creator.
func v12Levels() map[string]any {
	return map[string]any{"users": map[string]any{}, "events_default": 0.0, "state_default": 100.0, "invite": 100.0}
}

// imitationSynapse keeps the state Synapse would, and can break any request through trouble.
type imitationSynapse struct {
	mu    sync.Mutex
	rooms map[string]*synapseRoom
	// aliases maps a full alias to its room id.
	aliases  map[string]string
	profiles map[string]string
	calls    map[string]int
	// trouble answers in place of Synapse when it returns true; attempt counts from 1 per route.
	trouble func(w http.ResponseWriter, r *http.Request, attempt int) bool
}

func newSynapse(t *testing.T, adjust ...func(*MatrixConfig)) (*imitationSynapse, *Matrix) {
	t.Helper()
	s := &imitationSynapse{rooms: map[string]*synapseRoom{}, aliases: map[string]string{}, profiles: map[string]string{}, calls: map[string]int{}}
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, status int, body any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
	refuse := func(w http.ResponseWriter, status int, code string) {
		reply(w, status, map[string]string{"errcode": code})
	}
	inRoom := func(handle func(w http.ResponseWriter, room *synapseRoom, body map[string]any)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			room := s.rooms[r.PathValue("room")]
			if room == nil {
				refuse(w, http.StatusNotFound, "M_NOT_FOUND")
				return
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			handle(w, room, body)
		}
	}
	mux.HandleFunc("GET /_synapse/admin/v1/register", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, 200, map[string]string{"nonce": "once"})
	})
	mux.HandleFunc("POST /_synapse/admin/v1/register", func(w http.ResponseWriter, _ *http.Request) {
		refuse(w, 400, "M_USER_IN_USE")
	})
	mux.HandleFunc("POST /_matrix/client/v3/login", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, 200, map[string]string{"access_token": "server-token"})
	})
	mux.HandleFunc(overrideRoute, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, testServerUser, r.PathValue("user"))
		reply(w, 200, map[string]int{"messages_per_second": 0, "burst_count": 0})
	})
	mux.HandleFunc("PUT /_synapse/admin/v2/users/{user}", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			DisplayName *string `json:"displayname"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		user := r.PathValue("user")
		if body.DisplayName != nil {
			s.profiles[user] = *body.DisplayName
		} else if _, known := s.profiles[user]; !known {
			s.profiles[user] = strings.TrimPrefix(strings.Split(user, ":")[0], "@")
		}
		for _, room := range s.rooms {
			if room.membership[user] == "join" {
				room.names[user] = s.profiles[user]
			}
		}
		reply(w, 200, map[string]string{})
	})
	mux.HandleFunc("GET /_synapse/admin/v2/users/{user}", func(w http.ResponseWriter, r *http.Request) {
		name, known := s.profiles[r.PathValue("user")]
		if !known {
			refuse(w, 404, "M_NOT_FOUND")
			return
		}
		reply(w, 200, map[string]string{"displayname": name})
	})
	mux.HandleFunc("POST /_matrix/client/v3/createRoom", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name  string `json:"name"`
			Alias string `json:"room_alias_name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := "!room" + string(rune('a'+len(s.rooms))) + ":harmotrek.local"
		if body.Alias != "" {
			alias := "#" + body.Alias + ":harmotrek.local"
			if s.aliases[alias] != "" {
				refuse(w, 400, "M_ROOM_IN_USE")
				return
			}
			s.aliases[alias] = id
		}
		s.rooms[id] = &synapseRoom{creator: testServerUser, name: body.Name, levels: v12Levels(), names: map[string]string{}, membership: map[string]string{testServerUser: "join"}}
		reply(w, 200, map[string]string{"room_id": id})
	})
	mux.HandleFunc("GET /_matrix/client/v3/directory/room/{alias}", func(w http.ResponseWriter, r *http.Request) {
		id := s.aliases[r.PathValue("alias")]
		if id == "" {
			refuse(w, 404, "M_NOT_FOUND")
			return
		}
		reply(w, 200, map[string]string{"room_id": id})
	})
	mux.HandleFunc("GET /_synapse/admin/v1/rooms/{room}", inRoom(func(w http.ResponseWriter, room *synapseRoom, _ map[string]any) {
		reply(w, 200, map[string]string{"creator": room.creator})
	}))
	mux.HandleFunc("GET /_synapse/admin/v1/rooms/{room}/members", inRoom(func(w http.ResponseWriter, room *synapseRoom, _ map[string]any) {
		joined := []string{}
		for user, membership := range room.membership {
			if membership == "join" {
				joined = append(joined, user)
			}
		}
		reply(w, 200, map[string]any{"members": joined})
	}))
	mux.HandleFunc("GET /_matrix/client/v3/rooms/{room}/members", inRoom(func(w http.ResponseWriter, room *synapseRoom, _ map[string]any) {
		events := []any{}
		for user, membership := range room.membership {
			events = append(events, map[string]any{"state_key": user, "content": map[string]string{"membership": membership, "displayname": room.names[user]}})
		}
		reply(w, 200, map[string]any{"chunk": events})
	}))
	mux.HandleFunc("POST /_synapse/admin/v1/join/{room}", inRoom(func(w http.ResponseWriter, room *synapseRoom, body map[string]any) {
		user := body["user_id"].(string)
		if _, known := s.profiles[user]; !known {
			refuse(w, 404, "M_NOT_FOUND")
		} else if room.membership[user] == "join" {
			refuse(w, 403, "M_FORBIDDEN")
		} else {
			room.membership[user], room.names[user] = "join", s.profiles[user]
			reply(w, 200, map[string]string{})
		}
	}))
	mux.HandleFunc("POST /_matrix/client/v3/rooms/{room}/kick", inRoom(func(w http.ResponseWriter, room *synapseRoom, body map[string]any) {
		user := body["user_id"].(string)
		if room.membership[user] != "join" && room.membership[user] != "invite" {
			refuse(w, 403, "M_FORBIDDEN")
			return
		}
		room.membership[user] = "leave"
		reply(w, 200, map[string]string{})
	}))
	mux.HandleFunc("PUT /_matrix/client/v3/rooms/{room}/state/m.room.name", inRoom(func(w http.ResponseWriter, room *synapseRoom, body map[string]any) {
		room.name = body["name"].(string)
		reply(w, 200, map[string]string{})
	}))
	mux.HandleFunc("PUT /_matrix/client/v3/rooms/{room}/state/m.room.power_levels", inRoom(func(w http.ResponseWriter, room *synapseRoom, body map[string]any) {
		if users, _ := body["users"].(map[string]any); users[testServerUser] != nil {
			refuse(w, 400, "M_UNKNOWN")
			return
		}
		room.levels, room.readOnly = body, body["events_default"].(float64) > 0
		reply(w, 200, map[string]string{})
	}))
	mux.HandleFunc("PUT /_matrix/client/v3/rooms/{room}/send/m.room.message/{event}", inRoom(func(w http.ResponseWriter, _ *synapseRoom, _ map[string]any) {
		reply(w, 200, map[string]string{})
	}))
	mux.HandleFunc("GET /_matrix/client/v3/rooms/{room}/state/m.room.power_levels", inRoom(func(w http.ResponseWriter, room *synapseRoom, _ map[string]any) {
		reply(w, 200, room.levels)
	}))
	mux.HandleFunc("DELETE /_synapse/admin/v1/rooms/{room}", func(w http.ResponseWriter, r *http.Request) {
		delete(s.rooms, r.PathValue("room"))
		reply(w, 200, map[string]any{"kicked_users": []string{}})
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		_, route := mux.Handler(r)
		s.calls[route]++
		attempt, trouble := s.calls[route], s.trouble
		s.mu.Unlock()
		if trouble != nil && trouble(w, r, attempt) {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	cfg := MatrixConfig{BaseURL: server.URL, ServerName: "harmotrek.local", JWTSecret: "test-synapse-jwt-secret",
		RegistrationSecret: "test-registration-secret", LoginTokenTTL: time.Minute, RequestTimeout: 5 * time.Second,
		MaxAttempts: 3, RetryWait: time.Millisecond}
	for _, change := range adjust {
		change(&cfg)
	}
	return s, NewMatrix(cfg)
}

// inside maps everyone joined to the room, except the server's user, to their display name.
func (s *imitationSynapse) inside(roomID string) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	people := map[string]string{}
	for user, membership := range s.rooms[roomID].membership {
		if membership == "join" && user != testServerUser {
			people[user] = s.rooms[roomID].names[user]
		}
	}
	return people
}

func newTripRoom(t *testing.T, client *Matrix) string {
	t.Helper()
	id, err := client.CreateRoom(t.Context(), "Đà Lạt")
	require.NoError(t, err)
	return id
}

func TestMatrixMemberJoinsUnderTheirNameAndCanComeBack(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}

	require.NoError(t, client.MemberJoined(t.Context(), room, lan))
	assert.Equal(t, map[string]string{lanMXID: "Lan"}, synapse.inside(room))
	require.NoError(t, client.MemberJoined(t.Context(), room, lan), "joining twice is harmless")

	require.NoError(t, client.MemberRemoved(t.Context(), room, lanID))
	assert.Empty(t, synapse.inside(room))

	require.NoError(t, client.MemberJoined(t.Context(), room, lan))
	assert.Equal(t, map[string]string{lanMXID: "Lan"}, synapse.inside(room))
}

func TestMatrixRenamesPersonWithoutTouchingTheirRooms(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	require.NoError(t, client.MemberJoined(t.Context(), room, service.ChatMember{UserID: lanID, DisplayName: "Lan"}))

	require.NoError(t, client.SetProfileName(t.Context(), service.ChatMember{UserID: lanID, DisplayName: "Lan Anh"}))
	assert.Equal(t, map[string]string{lanMXID: "Lan Anh"}, synapse.inside(room))

	_, err := client.IssueLoginToken(t.Context(), lanID)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{lanMXID: "Lan Anh"}, synapse.inside(room), "signing in keeps the name")
}

// Synapse answers 403 both for someone who is not there and for a removal it refuses.
func TestMatrixReportsARefusedRemoval(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	require.NoError(t, client.MemberRemoved(t.Context(), room, lanID), "she was never in the room")

	synapse.breakOn("/kick", refuseWith(http.StatusForbidden))
	for _, membership := range []string{"join", "invite"} {
		synapse.rooms[room].membership[lanMXID] = membership
		require.ErrorContains(t, client.MemberRemoved(t.Context(), room, lanID), "403", membership)
	}
	synapse.rooms[room].membership[lanMXID] = "leave"
	require.NoError(t, client.MemberRemoved(t.Context(), room, lanID), "she already left")
}

func TestMatrixReportsARemovalItCannotCheck(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	synapse.breakOn("/members", refuseWith(http.StatusForbidden))

	require.Error(t, client.MemberRemoved(t.Context(), room, lanID))
}

// A trip stored before Synapse existed has a room id Synapse never heard of; its real room is found by alias.
func TestMatrixTripWithoutARoomGetsOneWhenTheChatIsOpened(t *testing.T) {
	synapse, client := newSynapse(t)
	trip := service.MatrixRoom{ConversationID: "!stub:harmotrek.local", Name: "Đà Lạt"}

	room, err := client.JoinRoom(t.Context(), trip, lanID)
	require.NoError(t, err)
	again, err := client.JoinRoom(t.Context(), trip, minhID)
	require.NoError(t, err)
	assert.Equal(t, room, again)
	assert.Len(t, synapse.rooms, 1)

	require.NoError(t, client.MemberRemoved(t.Context(), trip.ConversationID, minhID))
	assert.Len(t, synapse.inside(room), 1)
	require.NoError(t, client.RoomRenamed(t.Context(), trip.ConversationID, "Huế"))
	assert.Equal(t, "Huế", synapse.rooms[room].name)
}

func TestMatrixTwoPeopleOpeningAMissingRoomShareOne(t *testing.T) {
	synapse, client := newSynapse(t)
	trip := service.MatrixRoom{ConversationID: "!stub:harmotrek.local", Name: "Đà Lạt"}
	first := ""
	// The other person creates the room between this one's search and creation.
	synapse.breakOn("/createRoom", func(_ http.ResponseWriter, attempt int) bool {
		if attempt == 1 {
			var err error
			first, err = client.JoinRoom(context.Background(), trip, minhID)
			assert.NoError(t, err)
		}
		return false
	})

	room, err := client.JoinRoom(t.Context(), trip, lanID)

	require.NoError(t, err)
	assert.Equal(t, first, room)
	assert.Len(t, synapse.rooms, 1)
}

func TestMatrixNeverTouchesARoomSomeoneElseCreated(t *testing.T) {
	const foreign = "!foreign:harmotrek.local"
	alias := roomAlias("!stub:harmotrek.local")
	for name, conversationID := range map[string]string{"by room id": foreign, "by alias": "!stub:harmotrek.local"} {
		t.Run(name, func(t *testing.T) {
			synapse, client := newSynapse(t)
			synapse.aliases["#"+alias+":harmotrek.local"] = foreign
			theirs := &synapseRoom{creator: minhMXID, name: "Của Minh", levels: v12Levels(), names: map[string]string{},
				membership: map[string]string{minhMXID: "join", lanMXID: "join"}}
			synapse.rooms[foreign] = theirs
			trip := service.MatrixRoom{ConversationID: conversationID, Name: "Đà Lạt", ReadOnly: true}
			lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}

			_, err := client.JoinRoom(t.Context(), trip, lanID)
			require.Error(t, err)
			require.Error(t, client.MemberJoined(t.Context(), conversationID, lan))
			require.Error(t, client.MemberRemoved(t.Context(), conversationID, lanID))
			require.Error(t, client.RoomRenamed(t.Context(), conversationID, "Huế"))
			require.Error(t, client.RoomClosed(t.Context(), conversationID))
			require.Error(t, client.SendNotice(t.Context(), trip, "event", "Xin chào"))
			require.Error(t, client.ReconcileRoom(t.Context(), trip, []service.ChatMember{lan}))
			require.Error(t, client.DeleteRoom(t.Context(), conversationID))

			assert.Same(t, theirs, synapse.rooms[foreign])
			assert.Len(t, synapse.rooms, 1)
			assert.Equal(t, "Của Minh", theirs.name)
			assert.False(t, theirs.readOnly)
			assert.Equal(t, map[string]string{minhMXID: "join", lanMXID: "join"}, theirs.membership)
		})
	}
}

func TestMatrixDeletesRoomOnlyOnce(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)

	require.NoError(t, client.DeleteRoom(t.Context(), room))
	assert.Empty(t, synapse.rooms)
	require.NoError(t, client.DeleteRoom(t.Context(), room), "an absent room is already deleted")
}

func TestMatrixReconcileRepairsAllDrift(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	const strangerMXID = "@7a1f2f5e-93b5-4a53-8f0a-0f7ff0d6a001:harmotrek.local"
	const invitedMXID = "@7a1f2f5e-93b5-4a53-8f0a-0f7ff0d6a002:harmotrek.local"
	require.NoError(t, client.MemberJoined(t.Context(), room, service.ChatMember{UserID: lanID, DisplayName: "old name"}))
	drifted := synapse.rooms[room]
	drifted.membership[strangerMXID] = "join"
	drifted.membership[invitedMXID] = "invite"
	members := []service.ChatMember{{UserID: lanID, DisplayName: "Lan"}, {UserID: minhID, DisplayName: "Minh"}}

	for _, readOnly := range []bool{true, true, false, false} {
		require.NoError(t, client.ReconcileRoom(t.Context(),
			service.MatrixRoom{ConversationID: room, Name: "Đà Lạt 2026", ReadOnly: readOnly}, members))
		assert.Equal(t, map[string]string{lanMXID: "Lan", minhMXID: "Minh"}, synapse.inside(room))
		assert.Equal(t, "leave", drifted.membership[invitedMXID], "a leftover invite is a way back in")
		assert.Equal(t, "join", drifted.membership[testServerUser])
		assert.Equal(t, "Đà Lạt 2026", drifted.name)
		assert.Equal(t, readOnly, drifted.readOnly)
	}
}

// By default Synapse lets a user change rooms about ten times and then once in five seconds, admins included.
func TestMatrixServerUserIsNotRateLimited(t *testing.T) {
	synapse, client := newSynapse(t)
	synapse.breakOn("/state/m.room.name", func(w http.ResponseWriter, _ int) bool {
		if synapse.requests(overrideRoute) > 0 {
			return false
		}
		w.WriteHeader(http.StatusTooManyRequests)
		return true
	})
	room := newTripRoom(t, client)

	require.NoError(t, client.RoomRenamed(t.Context(), room, "Huế"))
	require.NoError(t, client.RoomRenamed(t.Context(), room, "Sa Pa"))

	assert.Equal(t, "Sa Pa", synapse.rooms[room].name)
	assert.Equal(t, 1, synapse.requests(overrideRoute), "once per sign-in")
}

func TestMatrixSignsInEvenIfTheLimitCannotBeLifted(t *testing.T) {
	for name, hang := range map[string]bool{"refused": false, "silent": true} {
		t.Run(name, func(t *testing.T) {
			synapse, client := newSynapse(t, func(cfg *MatrixConfig) { cfg.RequestTimeout = 400 * time.Millisecond })
			release := make(chan struct{})
			t.Cleanup(func() { close(release) })
			var expired atomic.Bool
			synapse.mu.Lock()
			synapse.trouble = func(w http.ResponseWriter, r *http.Request, _ int) bool {
				switch {
				case strings.HasSuffix(r.URL.Path, "/override_ratelimit"):
					if hang {
						<-release
					}
					return refuseWith(http.StatusForbidden)(w, 0)
				case strings.HasSuffix(r.URL.Path, "/createRoom") && expired.CompareAndSwap(true, false):
					return refuseWith(http.StatusUnauthorized)(w, 0)
				}
				return false
			}
			synapse.mu.Unlock()
			var logs bytes.Buffer
			ctx := logger.WithContext(t.Context(), zerolog.New(&logs))

			_, err := client.CreateRoom(ctx, "Đà Lạt")
			require.NoError(t, err)
			assert.Contains(t, logs.String(), "message limit")
			assert.NotContains(t, logs.String(), "server-token")
			_, err = client.CreateRoom(ctx, "Huế")
			require.NoError(t, err)
			assert.Equal(t, 1, synapse.requests(overrideRoute), "once per sign-in")

			expired.Store(true)
			_, err = client.CreateRoom(ctx, "Sa Pa")
			require.NoError(t, err)
			assert.Equal(t, 2, synapse.requests(overrideRoute), "tried again at the next sign-in")
		})
	}
}

func TestMatrixReconcileSkipsRoomNeverCreated(t *testing.T) {
	synapse, client := newSynapse(t)

	require.NoError(t, client.ReconcileRoom(t.Context(), service.MatrixRoom{ConversationID: "!never:harmotrek.local", Name: "Đà Lạt"},
		[]service.ChatMember{{UserID: lanID, DisplayName: "Lan"}}))

	assert.Empty(t, synapse.rooms)
}

func TestMatrixReconcileGoesOnPastOneBrokenMember(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	require.NoError(t, client.MemberJoined(t.Context(), room, service.ChatMember{UserID: lanID, DisplayName: "Lan"}))

	err := client.ReconcileRoom(t.Context(), service.MatrixRoom{ConversationID: room, Name: "Đà Lạt", ReadOnly: true},
		[]service.ChatMember{{UserID: "not-an-account"}, {UserID: minhID, DisplayName: "Minh"}})

	require.Error(t, err)
	assert.Equal(t, map[string]string{minhMXID: "Minh"}, synapse.inside(room))
	assert.True(t, synapse.rooms[room].readOnly)
}

const (
	kickRoute   = "POST /_matrix/client/v3/rooms/{room}/kick"
	renameRoute = "PUT /_matrix/client/v3/rooms/{room}/state/m.room.name"
	userRoute   = "PUT /_synapse/admin/v2/users/{user}"
	createRoute = "POST /_matrix/client/v3/createRoom"
	// overrideRoute lifts Synapse's message limit for one user.
	overrideRoute = "POST /_synapse/admin/v1/users/{user}/override_ratelimit"
)

func (s *imitationSynapse) requests(route string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[route]
}

// breakOn runs trouble for requests whose path ends in suffix.
func (s *imitationSynapse) breakOn(suffix string, trouble func(w http.ResponseWriter, attempt int) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.trouble = func(w http.ResponseWriter, r *http.Request, attempt int) bool {
		return strings.HasSuffix(r.URL.Path, suffix) && trouble(w, attempt)
	}
}

func refuseWith(status int) func(http.ResponseWriter, int) bool {
	return func(w http.ResponseWriter, _ int) bool {
		w.WriteHeader(status)
		return true
	}
}

func TestMatrixRetriesPassingTrouble(t *testing.T) {
	for name, fail := range map[string]func(http.ResponseWriter){
		"lost connection": func(http.ResponseWriter) { panic(http.ErrAbortHandler) },
		"cut-off answer": func(w http.ResponseWriter) {
			w.Header().Set("Content-Length", "50")
			_, _ = w.Write([]byte(`{"room_id":`))
		},
		"429": func(w http.ResponseWriter) { w.WriteHeader(http.StatusTooManyRequests) },
		"500": func(w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) },
		"503": func(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) },
	} {
		t.Run(name, func(t *testing.T) {
			synapse, client := newSynapse(t)
			room := newTripRoom(t, client)
			require.NoError(t, client.MemberJoined(t.Context(), room, service.ChatMember{UserID: lanID, DisplayName: "Lan"}))
			synapse.breakOn("/kick", func(w http.ResponseWriter, attempt int) bool {
				if attempt < 3 {
					fail(w)
				}
				return attempt < 3
			})

			require.NoError(t, client.MemberRemoved(t.Context(), room, lanID))

			assert.Empty(t, synapse.inside(room))
		})
	}
}

func TestMatrixWaitsLongerBeforeEachRetryThenGivesUp(t *testing.T) {
	synapse, client := newSynapse(t, func(cfg *MatrixConfig) { cfg.MaxAttempts, cfg.RetryWait = 4, 10*time.Millisecond })
	room := newTripRoom(t, client)
	var at []time.Time
	synapse.breakOn("/kick", func(w http.ResponseWriter, _ int) bool {
		at = append(at, time.Now())
		w.WriteHeader(http.StatusServiceUnavailable)
		return true
	})

	require.Error(t, client.MemberRemoved(t.Context(), room, lanID))

	require.Len(t, at, 4)
	for i, wait := range []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 40 * time.Millisecond} {
		assert.GreaterOrEqual(t, at[i+1].Sub(at[i]), wait)
	}
}

func TestMatrixDoesNotRepeatARefusedRequest(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound} {
		synapse, client := newSynapse(t)
		room := newTripRoom(t, client)
		synapse.breakOn("/m.room.name", refuseWith(status))

		require.Error(t, client.RoomRenamed(t.Context(), room, "Huế"))

		assert.Equal(t, 1, synapse.requests(renameRoute), status)
	}
}

func TestMatrixNeverRepeatsRoomCreation(t *testing.T) {
	synapse, client := newSynapse(t)
	synapse.breakOn("/createRoom", refuseWith(http.StatusServiceUnavailable))

	_, err := client.CreateRoom(t.Context(), "Đà Lạt")

	require.Error(t, err)
	assert.Equal(t, 1, synapse.requests(createRoute))
}

func TestMatrixFinishesSideEffectsForACallerWhoLeft(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	left, cancel := context.WithCancel(t.Context())
	cancel()
	lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}

	require.NoError(t, client.MemberJoined(left, room, lan))
	require.NoError(t, client.SetProfileName(left, service.ChatMember{UserID: lanID, DisplayName: "Lan Anh"}))
	assert.Equal(t, map[string]string{lanMXID: "Lan Anh"}, synapse.inside(room))
	require.NoError(t, client.RoomRenamed(left, room, "Huế"))
	assert.Equal(t, "Huế", synapse.rooms[room].name)
	require.NoError(t, client.RoomClosed(left, room))
	assert.True(t, synapse.rooms[room].readOnly)
	require.NoError(t, client.MemberRemoved(left, room, lanID))
	assert.Empty(t, synapse.inside(room))
	require.NoError(t, client.SendNotice(left, service.MatrixRoom{ConversationID: room}, "event", "Xin chào"))
	require.NoError(t, client.DeleteRoom(left, room))
	assert.Empty(t, synapse.rooms)
}

func TestMatrixReconcileStopsWithItsCaller(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	stopped, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, client.ReconcileRoom(stopped, service.MatrixRoom{ConversationID: room, Name: "Huế"}, nil), context.Canceled)

	assert.Equal(t, "Đà Lạt", synapse.rooms[room].name)
}

func TestMatrixGivesUpAtTheTimeLimit(t *testing.T) {
	const limit = 60 * time.Millisecond
	room := service.MatrixRoom{ConversationID: "!trip:harmotrek.local", Name: "Đà Lạt"}
	lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}
	calls := map[string]func(*Matrix, context.Context) error{
		"login token":  func(m *Matrix, ctx context.Context) error { _, err := m.IssueLoginToken(ctx, lanID); return err },
		"open chat":    func(m *Matrix, ctx context.Context) error { _, err := m.JoinRoom(ctx, room, lanID); return err },
		"create room":  func(m *Matrix, ctx context.Context) error { _, err := m.CreateRoom(ctx, "Đà Lạt"); return err },
		"join":         func(m *Matrix, ctx context.Context) error { return m.MemberJoined(ctx, room.ConversationID, lan) },
		"remove":       func(m *Matrix, ctx context.Context) error { return m.MemberRemoved(ctx, room.ConversationID, lanID) },
		"rename":       func(m *Matrix, ctx context.Context) error { return m.RoomRenamed(ctx, room.ConversationID, "Huế") },
		"close":        func(m *Matrix, ctx context.Context) error { return m.RoomClosed(ctx, room.ConversationID) },
		"profile name": func(m *Matrix, ctx context.Context) error { return m.SetProfileName(ctx, lan) },
		"delete":       func(m *Matrix, ctx context.Context) error { return m.DeleteRoom(ctx, room.ConversationID) },
		"notice":       func(m *Matrix, ctx context.Context) error { return m.SendNotice(ctx, room, "event", "Xin chào") },
		"reconcile":    func(m *Matrix, ctx context.Context) error { return m.ReconcileRoom(ctx, room, nil) },
	}
	for name, call := range calls {
		for trouble, hang := range map[string]bool{"silent": true, "refusing": false} {
			t.Run(name+"/"+trouble, func(t *testing.T) {
				t.Parallel()
				synapse, client := newSynapse(t, func(cfg *MatrixConfig) { cfg.RequestTimeout, cfg.MaxAttempts = limit, 1000 })
				release := make(chan struct{})
				t.Cleanup(func() { close(release) })
				synapse.breakOn("", func(w http.ResponseWriter, _ int) bool {
					if hang {
						<-release
					}
					w.WriteHeader(http.StatusServiceUnavailable)
					return true
				})

				started := time.Now()
				require.Error(t, call(client, t.Context()))
				assert.Less(t, time.Since(started), 10*limit)
			})
		}
	}
}

func TestMatrixWaitingForAnotherSignInRespectsTheCaller(t *testing.T) {
	synapse, client := newSynapse(t)
	release, signingIn := make(chan struct{}), make(chan struct{})
	synapse.breakOn("/login", func(http.ResponseWriter, int) bool {
		close(signingIn)
		<-release
		return false
	})
	first := make(chan error, 1)
	go func() {
		first <- client.SetProfileName(context.Background(), service.ChatMember{UserID: lanID, DisplayName: "Lan"})
	}()
	<-signingIn
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	second := make(chan error, 1)
	go func() { _, err := client.IssueLoginToken(ctx, minhID); second <- err }()

	select {
	case err := <-second:
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	case <-time.After(2 * time.Second):
		t.Error("the second caller waited for the first one's sign-in")
	}
	close(release)
	require.NoError(t, <-first)
}

func TestMatrixClosingARoomKeepsItsOtherPowerLevels(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)

	require.NoError(t, client.RoomClosed(t.Context(), room))

	want := v12Levels()
	want["events_default"] = 100.0
	assert.Equal(t, want, synapse.rooms[room].levels)
}

// Synapse counts every name write against that person's own message rate limit, even an unchanged one.
func TestMatrixDoesNotRewriteAnUnchangedName(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}
	require.NoError(t, client.MemberJoined(t.Context(), room, lan))
	writes := synapse.requests(userRoute)

	require.NoError(t, client.SetProfileName(t.Context(), lan))
	require.NoError(t, client.ReconcileRoom(t.Context(), service.MatrixRoom{ConversationID: room, Name: "Đà Lạt"}, []service.ChatMember{lan}))

	assert.Equal(t, writes, synapse.requests(userRoute))
}

// Synapse can store the new profile name and still fail to show it in a room.
func TestMatrixReconcileRepairsANameStaleOnlyInTheRoom(t *testing.T) {
	synapse, client := newSynapse(t)
	room := newTripRoom(t, client)
	lan := service.ChatMember{UserID: lanID, DisplayName: "Lan"}
	require.NoError(t, client.MemberJoined(t.Context(), room, lan))
	synapse.rooms[room].names[lanMXID] = "old name"

	require.NoError(t, client.ReconcileRoom(t.Context(), service.MatrixRoom{ConversationID: room, Name: "Đà Lạt"}, []service.ChatMember{lan}))

	assert.Equal(t, map[string]string{lanMXID: "Lan"}, synapse.inside(room))
}
