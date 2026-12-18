package controller

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

const purposeTripCover = "trip_cover"

type UploadController struct {
	uc       usecase.UploadUsecase
	maxSize  int64
	overhead int64
}

func NewUploadController(uc usecase.UploadUsecase, maxSize, overhead int64) *UploadController {
	return &UploadController{uc: uc, maxSize: maxSize, overhead: overhead}
}

// UploadImage stores the cover photo of UC-05-0002 and UC-03-0001.
//
//	@Summary	Upload an image and get its public URL
//	@Tags		uploads
//	@Accept		multipart/form-data
//	@Produce	json
//	@Param		file	formData	file	true	"JPG, PNG or WebP image"
//	@Param		purpose	formData	string	true	"What the image is for"	Enums(trip_cover)
//	@Success	201		{object}	response.OKBody{data=uploadResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	413		{object}	response.ErrorBody	"FILE_TOO_LARGE"
//	@Failure	415		{object}	response.ErrorBody	"UNSUPPORTED_MEDIA"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.file: REQUIRED, errors.purpose: NOT_ALLOWED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Security	BearerAuth
//	@Router		/api/v1/uploads/images [post]
func (uc *UploadController) UploadImage() gin.HandlerFunc {
	return Invoke(uc.toUploadInput, uc.uc.UploadCover, writeUpload)
}

type uploadResponse struct {
	URL string `json:"url"`
}

func (uc *UploadController) toUploadInput(c *gin.Context) (*usecase.UploadCoverInput, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, uc.maxSize+uc.overhead)
	header, err := c.FormFile("file")
	if err != nil {
		return nil, coverRequestError(err)
	}
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()
	if c.PostForm("purpose") != purposeTripCover {
		return nil, model.InvalidFields{"purpose": model.RuleNotAllowed}
	}
	contents, err := readAvatar(header, uc.maxSize)
	if err != nil {
		return nil, coverRequestError(err)
	}
	return &usecase.UploadCoverInput{Bytes: contents}, nil
}

func coverRequestError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) || errors.Is(err, model.ErrFileTooLarge) {
		return model.ErrCoverTooLarge
	}
	if errors.Is(err, http.ErrMissingFile) {
		return model.InvalidFields{"file": model.RuleRequired}
	}
	return fmt.Errorf("read upload request: %w: %w", model.ErrMalformed, err)
}

func writeUpload(c *gin.Context, out *usecase.UploadOutput) {
	response.Created(c, uploadResponse{URL: out.URL})
}
