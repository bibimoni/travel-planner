package service

import (
	"context"
	"errors"
	"image"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestAvatarDecodeSemaphoreAppliesBackpressure(t *testing.T) {
	slots := make(chan struct{}, 1)
	slots <- struct{}{}
	service := userService{avatarDecodeSlots: slots}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := service.processAvatar(ctx, []byte("not an image"))
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestAvatarDimensionGuardSkipsFullDecode(t *testing.T) {
	for _, dimensions := range []image.Point{{X: 10_001, Y: 1}, {X: 6_000, Y: 5_000}} {
		fullDecodeCalled := false
		_, err := processAvatarWithDecoders(
			[]byte("\x89PNG\r\n\x1a\n tiny compressed header"),
			AvatarConfig{OutputSide: 512, MaxAxis: 10_000, MaxPixels: 25_000_000},
			func(io.Reader) (image.Config, string, error) {
				return image.Config{Width: dimensions.X, Height: dimensions.Y}, "png", nil
			},
			func(io.Reader) (image.Image, string, error) {
				fullDecodeCalled = true
				return nil, "", errors.New("full decoder must not run")
			},
		)
		require.ErrorIs(t, err, model.ErrUnsupportedMedia)
		assert.False(t, fullDecodeCalled, "dimensions are rejected from DecodeConfig before pixel allocation")
	}
}
