package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/config"
)

func TestHTTPServerBaseContextFollowsSignalContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server := newHTTPServer(config.Config{Server: config.Server{Host: "127.0.0.1", Port: 8080}}, http.NewServeMux(), ctx)
	require.NotNil(t, server.BaseContext)
	base := server.BaseContext(nil)
	cancel()
	<-base.Done()
	assert.ErrorIs(t, base.Err(), context.Canceled)
}
