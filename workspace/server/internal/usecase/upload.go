package usecase

import (
	"context"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type UploadUsecase interface {
	UploadCover(ctx context.Context, in *UploadCoverInput) (*UploadOutput, error)
}

type (
	UploadCoverInput struct{ Bytes []byte }
	UploadOutput     struct{ URL string }
)

type uploadUsecase struct{ covers service.CoverService }

func NewUploadUsecase(covers service.CoverService) UploadUsecase {
	return &uploadUsecase{covers: covers}
}

// UploadCover is the cover step of UC-05-0002 and UC-03-0001.
func (u *uploadUsecase) UploadCover(ctx context.Context, in *UploadCoverInput) (*UploadOutput, error) {
	url, err := u.covers.Store(ctx, in.Bytes)
	if err != nil {
		return nil, err
	}
	return &UploadOutput{URL: url}, nil
}
