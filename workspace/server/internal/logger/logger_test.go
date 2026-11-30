package logger_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
)

func TestGet(t *testing.T) {
	ctx := context.Background()
	assert.NotNil(t, logger.Get(ctx), "never nil, even without a logger in ctx")

	var buf bytes.Buffer
	ctx = logger.WithContext(ctx, zerolog.New(&buf).With().Str("request_id", "r1").Logger())
	logger.Get(ctx).Info().Msg("hi")
	assert.Contains(t, buf.String(), `"request_id":"r1"`)
}
