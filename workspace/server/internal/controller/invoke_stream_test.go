package controller

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushes int
}

func (r *flushRecorder) Flush() {
	r.flushes++
	r.ResponseRecorder.Flush()
}

func serveStream(handler gin.HandlerFunc, writer http.ResponseWriter, request *http.Request) {
	c, _ := gin.CreateTestContext(writer)
	c.Request = request
	handler(c)
}

func TestInvokeStreamFramesAndClosesWithOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	events := make(chan int, 2)
	events <- 1
	events <- 2
	close(events)
	type input struct{ value int }
	handler := InvokeStream(
		func(*gin.Context) (*input, error) { return &input{value: 7}, nil },
		func(_ context.Context, in *input) (<-chan int, error) {
			assert.Equal(t, 7, in.value)
			return events, nil
		},
		func(event int) (string, any) {
			return "number", struct {
				ID int `json:"id"`
			}{ID: event}
		},
		StreamOptions{HeartbeatInterval: time.Hour},
	)
	recorder := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}

	serveStream(handler, recorder, httptest.NewRequest(http.MethodGet, "/stream", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, common.ContentTypeEventStream, recorder.Header().Get(common.HeaderContentType))
	assert.Equal(t, common.CacheControlNoCache, recorder.Header().Get(common.HeaderCacheControl))
	assert.Equal(t, common.AccelBufferingOff, recorder.Header().Get(common.HeaderAccelBuffering))
	assert.Equal(t, "event: number\ndata: {\"id\":1}\n\nevent: number\ndata: {\"id\":2}\n\n", recorder.Body.String())
	assert.Equal(t, 3, recorder.flushes, "headers and each event are flushed")
}

func TestInvokeStreamInputAndRunErrorsPrecedeStreaming(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name       string
		getInput   func(*gin.Context) (*struct{}, error)
		run        func(context.Context, *struct{}) (<-chan int, error)
		wantStatus int
		wantCode   string
	}{
		{
			name: "input",
			getInput: func(*gin.Context) (*struct{}, error) {
				return nil, model.InvalidFields{"page": model.RuleFormat}
			},
			run: func(context.Context, *struct{}) (<-chan int, error) {
				t.Fatal("run must not execute after an input error")
				return nil, nil
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "INVALID_INPUT",
		},
		{
			name:     "run",
			getInput: func(*gin.Context) (*struct{}, error) { return &struct{}{}, nil },
			run: func(context.Context, *struct{}) (<-chan int, error) {
				return nil, model.ErrAccountLocked
			},
			wantStatus: http.StatusForbidden,
			wantCode:   "ACCOUNT_LOCKED",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := InvokeStream(tc.getInput, tc.run, func(int) (string, any) { return "event", nil },
				StreamOptions{HeartbeatInterval: time.Hour})
			recorder := httptest.NewRecorder()

			serveStream(handler, recorder, httptest.NewRequest(http.MethodGet, "/stream", nil))

			assert.Equal(t, tc.wantStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), `"code":"`+tc.wantCode+`"`)
			assert.NotEqual(t, common.ContentTypeEventStream, recorder.Header().Get(common.HeaderContentType))
			assert.NotContains(t, recorder.Body.String(), "event:")
		})
	}
}

func TestInvokeStreamHeartbeat(t *testing.T) {
	authorized := func(context.Context) error { return nil }
	response, reader, cancel := openTestStream(t, StreamOptions{HeartbeatInterval: 5 * time.Millisecond, StillAuthorized: authorized})
	defer cancel()
	defer response.Body.Close()

	assert.Equal(t, ": heartbeat\n\n", readTestSSEBlock(t, reader))
}

func TestInvokeStreamStopsWhenAuthorizationIsLost(t *testing.T) {
	var checks atomic.Int32
	options := StreamOptions{HeartbeatInterval: 5 * time.Millisecond, StillAuthorized: func(context.Context) error {
		if checks.Add(1) == 1 {
			return nil
		}
		return model.ErrSessionRevoked
	}}
	response, reader, cancel := openTestStream(t, options)
	defer cancel()
	defer response.Body.Close()

	assert.Equal(t, ": heartbeat\n\n", readTestSSEBlock(t, reader))
	_, err := reader.ReadString('\n')
	require.ErrorIs(t, err, io.EOF)
	assert.Equal(t, int32(2), checks.Load())
}

func TestInvokeStreamStopsOnDisconnect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	started := make(chan struct{})
	handler := InvokeStream(
		func(*gin.Context) (*struct{}, error) { return &struct{}{}, nil },
		func(context.Context, *struct{}) (<-chan int, error) {
			close(started)
			return make(chan int), nil
		},
		func(int) (string, any) { return "event", nil },
		StreamOptions{HeartbeatInterval: time.Hour},
	)
	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodGet, "/stream", nil).WithContext(ctx)
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		serveStream(handler, recorder, request)
		close(done)
	}()

	<-started
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream did not stop after client disconnect")
	}
}

func openTestStream(t *testing.T, options StreamOptions) (*http.Response, *bufio.Reader, context.CancelFunc) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	handler := InvokeStream(
		func(*gin.Context) (*struct{}, error) { return &struct{}{}, nil },
		func(context.Context, *struct{}) (<-chan int, error) { return make(chan int), nil },
		func(int) (string, any) { return "event", nil }, options,
	)
	router := gin.New()
	router.GET("/stream", handler)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/stream", nil)
	require.NoError(t, err)
	response, err := server.Client().Do(request)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode)
	return response, bufio.NewReader(response.Body), cancel
}

func readTestSSEBlock(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	var block strings.Builder
	for {
		line, err := reader.ReadString('\n')
		require.NoError(t, err)
		block.WriteString(line)
		if line == "\n" {
			return block.String()
		}
	}
}
