package service

import (
	"errors"
	"image"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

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
