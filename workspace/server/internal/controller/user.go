package controller

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type UserController struct {
	uc                      usecase.UserUsecase
	avatarMaxSize           int64
	avatarMultipartOverhead int64
}

type UserControllerOptions struct {
	Usecase                 usecase.UserUsecase
	AvatarMaxSize           int64
	AvatarMultipartOverhead int64
}

func NewUserController(options UserControllerOptions) *UserController {
	return &UserController{uc: options.Usecase, avatarMaxSize: options.AvatarMaxSize,
		avatarMultipartOverhead: options.AvatarMultipartOverhead}
}

// ViewProfile implements UC-02-0002.
//
//	@Summary	View the caller's basic profile
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=profileResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me [get]
func (uc *UserController) ViewProfile() gin.HandlerFunc {
	return Invoke(toUserProfileInput, uc.uc.ViewProfile, writeProfile)
}

// EditProfile implements UC-02-0002.
//
//	@Summary	Edit username, display name and phone
//	@Tags		account
//	@Accept		json
//	@Produce	json
//	@Param		body	body		profileEditRequest	true	"Profile fields to change"
//	@Success	200		{object}	response.OKBody{data=profileResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	409		{object}	response.ErrorBody	"USERNAME_TAKEN"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me [patch]
func (uc *UserController) EditProfile() gin.HandlerFunc {
	return Invoke(toUserProfileEditInput, uc.uc.EditProfile, writeProfile)
}

// ReplaceAvatar implements UC-02-0002.
//
//	@Summary	Upload and replace the caller's avatar
//	@Tags		account
//	@Accept		multipart/form-data
//	@Produce	json
//	@Param		avatar	formData	file	true	"JPG, PNG or WebP image"
//	@Success	200		{object}	response.OKBody{data=profileResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	413		{object}	response.ErrorBody	"FILE_TOO_LARGE"
//	@Failure	415		{object}	response.ErrorBody	"UNSUPPORTED_MEDIA"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; errors.avatar: REQUIRED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me/avatar [put]
func (uc *UserController) ReplaceAvatar() gin.HandlerFunc {
	return Invoke(uc.toAvatarInput, uc.uc.ReplaceAvatar, writeProfile)
}

// RemoveAvatar implements UC-02-0002.
//
//	@Summary	Remove the caller's avatar
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=profileResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me/avatar [delete]
func (uc *UserController) RemoveAvatar() gin.HandlerFunc {
	return Invoke(toUserProfileInput, uc.uc.RemoveAvatar, writeProfile)
}

type profileEditRequest struct {
	Username    *string `json:"username"`
	DisplayName *string `json:"display_name"`
	Phone       *string `json:"phone"`
}

func toUserProfileInput(c *gin.Context) (*usecase.UserProfileInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.UserProfileInput{UserID: principal.UserID}, nil
}

func toUserProfileEditInput(c *gin.Context) (*usecase.UserProfileEditInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	var request profileEditRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.UserProfileEditInput{UserID: principal.UserID, Username: request.Username,
		DisplayName: request.DisplayName, Phone: request.Phone}, nil
}

func (uc *UserController) toAvatarInput(c *gin.Context) (*usecase.UserAvatarInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, uc.avatarMaxSize+uc.avatarMultipartOverhead)
	header, err := c.FormFile("avatar")
	if err != nil {
		return nil, avatarRequestError(err)
	}
	contents, err := readAvatar(header, uc.avatarMaxSize)
	if c.Request.MultipartForm != nil {
		_ = c.Request.MultipartForm.RemoveAll()
	}
	if err != nil {
		return nil, avatarRequestError(err)
	}
	return &usecase.UserAvatarInput{UserID: principal.UserID, Bytes: contents}, nil
}

func readAvatar(header *multipart.FileHeader, maxSize int64) ([]byte, error) {
	if maxSize <= 0 || header.Size > maxSize {
		return nil, model.ErrFileTooLarge
	}
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	contents, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(contents)) > maxSize {
		return nil, model.ErrFileTooLarge
	}
	return contents, nil
}

func avatarRequestError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) || errors.Is(err, model.ErrFileTooLarge) {
		return model.ErrFileTooLarge
	}
	if errors.Is(err, http.ErrMissingFile) {
		return model.InvalidFields{"avatar": model.RuleRequired}
	}
	return fmt.Errorf("read avatar multipart request: %w: %w", model.ErrMalformed, err)
}

type profileResponse struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	Phone       *string `json:"phone"`
	AvatarURL   *string `json:"avatar_url"`
}

func writeProfile(c *gin.Context, out *usecase.UserProfileOutput) {
	response.OK(c, profileResponse{ID: out.User.ID, Email: out.User.Email, Username: out.User.Username,
		DisplayName: out.User.DisplayName, Phone: out.User.Phone, AvatarURL: out.User.AvatarURL})
}
