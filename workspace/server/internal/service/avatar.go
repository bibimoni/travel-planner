package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"strings"

	"github.com/google/uuid"
	"github.com/rwcarlsen/goexif/exif"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/repository"
)

type AvatarConfig struct {
	OutputSide           int
	MaxAxis              int
	MaxPixels            int64
	MaxConcurrentDecodes int
}

func (s *userService) ReplaceAvatar(ctx context.Context, userID string, encoded []byte) (model.User, error) {
	current, err := s.users.ByID(ctx, userID)
	if err != nil {
		return model.User{}, err
	}
	processed, err := s.processAvatar(ctx, encoded)
	if err != nil {
		return model.User{}, err
	}
	key := "avatars/" + uuid.NewString() + ".jpg"
	if err := s.objects.Put(ctx, key, common.ContentTypeJPEG, bytes.NewReader(processed), int64(len(processed))); err != nil {
		return model.User{}, err
	}
	avatarURL := s.publicBasePath + "/" + key
	oldKey := s.avatarObjectKey(current.AvatarURL)
	err = s.users.SetAvatarURL(ctx, userID, current.AvatarURL, &avatarURL)
	if err != nil {
		if errors.Is(err, model.ErrConflict) || errors.Is(err, repository.ErrAvatarUpdateRejected) {
			s.deleteAvatarObject(ctx, key, "delete losing or rejected avatar")
		} else {
			// An uncertain commit may already point at the new key, so never delete it here.
			logger.Get(ctx).Error().Err(err).Str("key", key).Msg("retain avatar after uncertain database result")
		}
		return model.User{}, err
	}
	current.AvatarURL = &avatarURL
	s.deleteAvatarObject(ctx, oldKey, "delete replaced avatar")
	return current, nil
}

func (s *userService) RemoveAvatar(ctx context.Context, userID string) (model.User, error) {
	current, err := s.users.ByID(ctx, userID)
	if err != nil {
		return model.User{}, err
	}
	oldKey := s.avatarObjectKey(current.AvatarURL)
	if oldKey == "" {
		return current, nil
	}
	if err := s.users.SetAvatarURL(ctx, userID, current.AvatarURL, nil); err != nil {
		return model.User{}, err
	}
	current.AvatarURL = nil
	s.deleteAvatarObject(ctx, oldKey, "delete removed avatar")
	return current, nil
}

func (s *userService) deleteAvatarObject(ctx context.Context, key, message string) {
	if key == "" {
		return
	}
	if err := s.objects.Delete(context.WithoutCancel(ctx), key); err != nil {
		logger.Get(ctx).Error().Err(err).Str("key", key).Msg(message)
	}
}

func (s *userService) avatarObjectKey(avatarURL *string) string {
	if avatarURL == nil {
		return ""
	}
	key := strings.TrimPrefix(*avatarURL, s.publicBasePath+"/")
	if key == *avatarURL || !strings.HasPrefix(key, "avatars/") {
		return ""
	}
	return key
}

type avatarConfigDecoder func(io.Reader) (image.Config, string, error)
type avatarDecoder func(io.Reader) (image.Image, string, error)

func (s *userService) processAvatar(ctx context.Context, encoded []byte) ([]byte, error) {
	if s.avatarDecodeSlots != nil {
		select {
		case s.avatarDecodeSlots <- struct{}{}:
			defer func() { <-s.avatarDecodeSlots }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return processAvatar(encoded, s.avatar)
}

func processAvatar(encoded []byte, config AvatarConfig) ([]byte, error) {
	return processAvatarWithDecoders(encoded, config, image.DecodeConfig, image.Decode)
}

func processAvatarWithDecoders(encoded []byte, config AvatarConfig, decodeConfig avatarConfigDecoder, decode avatarDecoder) ([]byte, error) {
	expectedFormat := avatarMagicFormat(encoded)
	if expectedFormat == "" {
		return nil, model.ErrUnsupportedMedia
	}
	configuration, format, err := decodeConfig(bytes.NewReader(encoded))
	if err != nil || format != expectedFormat || !validAvatarDimensions(configuration.Width, configuration.Height, config) {
		return nil, model.ErrUnsupportedMedia
	}
	picture, format, err := decode(bytes.NewReader(encoded))
	if err != nil || format != expectedFormat {
		return nil, model.ErrUnsupportedMedia
	}
	if expectedFormat == "jpeg" {
		picture = orientAvatar(picture, avatarEXIFOrientation(encoded))
	}
	bounds := picture.Bounds()
	if !validAvatarDimensions(bounds.Dx(), bounds.Dy(), config) {
		return nil, model.ErrUnsupportedMedia
	}
	if max(bounds.Dx(), bounds.Dy()) > config.OutputSide {
		width, height := avatarOutputSize(bounds.Dx(), bounds.Dy(), config.OutputSide)
		resized := image.NewRGBA(image.Rect(0, 0, width, height))
		xdraw.CatmullRom.Scale(resized, resized.Bounds(), picture, bounds, xdraw.Over, nil)
		picture = resized
	}
	bounds = picture.Bounds()
	flattened := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	xdraw.Draw(flattened, flattened.Bounds(), image.NewUniform(color.White), image.Point{}, xdraw.Src)
	xdraw.Draw(flattened, flattened.Bounds(), picture, bounds.Min, xdraw.Over)
	picture = flattened
	var output bytes.Buffer
	if err := jpeg.Encode(&output, picture, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func avatarEXIFOrientation(encoded []byte) int {
	metadata, err := exif.Decode(bytes.NewReader(encoded))
	if err != nil {
		return 1
	}
	tag, err := metadata.Get(exif.Orientation)
	if err != nil {
		return 1
	}
	orientation, err := tag.Int(0)
	if err != nil || orientation < 1 || orientation > 8 {
		return 1
	}
	return orientation
}

func orientAvatar(picture image.Image, orientation int) image.Image {
	if orientation == 1 {
		return picture
	}
	bounds := picture.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	outWidth, outHeight := width, height
	if orientation >= 5 {
		outWidth, outHeight = height, width
	}
	oriented := image.NewNRGBA(image.Rect(0, 0, outWidth, outHeight))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var dstX, dstY int
			switch orientation {
			case 2:
				dstX, dstY = width-1-x, y
			case 3:
				dstX, dstY = width-1-x, height-1-y
			case 4:
				dstX, dstY = x, height-1-y
			case 5:
				dstX, dstY = y, x
			case 6:
				dstX, dstY = height-1-y, x
			case 7:
				dstX, dstY = height-1-y, width-1-x
			case 8:
				dstX, dstY = y, width-1-x
			}
			oriented.Set(dstX, dstY, picture.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return oriented
}

func avatarMagicFormat(encoded []byte) string {
	switch {
	case bytes.HasPrefix(encoded, []byte(model.AvatarJPEGSignature)):
		return "jpeg"
	case bytes.HasPrefix(encoded, []byte(model.AvatarPNGSignature)):
		return "png"
	case len(encoded) >= 12 && string(encoded[:4]) == model.AvatarWebPContainer && string(encoded[8:12]) == model.AvatarWebPFormat:
		return "webp"
	default:
		return ""
	}
}

func validAvatarDimensions(width, height int, config AvatarConfig) bool {
	return width > 0 && height > 0 && width <= config.MaxAxis && height <= config.MaxAxis &&
		int64(width)*int64(height) <= config.MaxPixels
}

func avatarOutputSize(width, height, outputSide int) (int, int) {
	if width >= height {
		return outputSide, max(1, height*outputSide/width)
	}
	return max(1, width*outputSide/height), outputSide
}
