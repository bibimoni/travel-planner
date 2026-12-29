package service

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

const coverPrefix = "covers/"

// CoverService stores trip cover photos; a trip only keeps the URL.
type CoverService interface {
	Store(ctx context.Context, encoded []byte) (string, error)
	// Valid accepts no cover or a URL that Store returned, never a foreign address.
	Valid(url string) bool
}

type coverService struct {
	objects        ObjectStore
	publicBasePath string
	image          AvatarConfig
	decodeSlots    chan struct{}
}

func NewCoverService(objects ObjectStore, publicBasePath string, image AvatarConfig) CoverService {
	return &coverService{objects: objects, publicBasePath: publicBasePath, image: image,
		decodeSlots: make(chan struct{}, max(1, image.MaxConcurrentDecodes))}
}

func (s *coverService) Store(ctx context.Context, encoded []byte) (string, error) {
	select {
	case s.decodeSlots <- struct{}{}:
		defer func() { <-s.decodeSlots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	// Same checks, EXIF rotation and JPEG re-encoding as an avatar, at a larger size.
	processed, err := processAvatar(encoded, s.image)
	if errors.Is(err, model.ErrUnsupportedMedia) {
		return "", model.ErrCoverUnsupported
	}
	if err != nil {
		return "", err
	}
	key := coverPrefix + uuid.NewString() + ".jpg"
	if err := s.objects.Put(ctx, key, common.ContentTypeJPEG, bytes.NewReader(processed), int64(len(processed))); err != nil {
		return "", err
	}
	return s.publicBasePath + "/" + key, nil
}

func (s *coverService) Valid(url string) bool {
	if url == "" {
		return true
	}
	name, ok := strings.CutPrefix(url, s.publicBasePath+"/"+coverPrefix)
	id, isJPEG := strings.CutSuffix(name, ".jpg")
	return ok && isJPEG && uuid.Validate(id) == nil
}
