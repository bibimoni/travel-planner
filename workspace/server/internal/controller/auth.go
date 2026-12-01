package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/common/response"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

type AuthController struct {
	uc            usecase.AuthUsecase
	secureCookies bool
}

func NewAuthController(uc usecase.AuthUsecase, secureCookies bool) *AuthController {
	return &AuthController{uc: uc, secureCookies: secureCookies}
}

// Register implements UC-01-0001.
//
//	@Summary	Send a registration verification code
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		registerRequest	true	"E-mail and accepted terms"
//	@Success	202		{object}	response.OKBody
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	409		{object}	response.ErrorBody	"EMAIL_TAKEN; TERMS_OUTDATED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	429		{object}	response.ErrorBody	"RATE_LIMITED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/register [post]
func (ac *AuthController) Register() gin.HandlerFunc {
	return Invoke(toRegisterInput, func(ctx context.Context, in *usecase.RegisterInput) (*struct{}, error) {
		return &struct{}{}, ac.uc.Register(ctx, in)
	}, func(c *gin.Context, _ *struct{}) { response.Accepted(c, nil) })
}

// VerifyRegistration implements UC-01-0001.
//
//	@Summary	Verify e-mail and create a password account
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		registerVerifyRequest	true	"Code and password"
//	@Success	201		{object}	response.OKBody{data=authResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	409		{object}	response.ErrorBody	"EMAIL_TAKEN"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; CODE_INVALID; CODE_EXPIRED"
//	@Failure	429		{object}	response.ErrorBody	"RATE_LIMITED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/register/verify [post]
func (ac *AuthController) VerifyRegistration() gin.HandlerFunc {
	return Invoke(toRegisterVerifyInput, ac.uc.VerifyRegistration, ac.writeAuth(response.Created))
}

// ForgotPassword implements UC-01-0004.
//
//	@Summary	Send a password reset code when the account has a password
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		forgotPasswordRequest	true	"Account e-mail"
//	@Success	200		{object}	response.OKBody
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	429		{object}	response.ErrorBody	"RATE_LIMITED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/password/forgot [post]
func (ac *AuthController) ForgotPassword() gin.HandlerFunc {
	return Invoke(toForgotPasswordInput, func(ctx context.Context, in *usecase.ForgotPasswordInput) (*struct{}, error) {
		return &struct{}{}, ac.uc.ForgotPassword(ctx, in)
	}, func(c *gin.Context, _ *struct{}) { response.OK(c, nil) })
}

// ResetPassword implements UC-01-0004.
//
//	@Summary	Reset a password and revoke every login session
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		resetPasswordRequest	true	"Reset code and new password"
//	@Success	200		{object}	response.OKBody
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT; CODE_INVALID; CODE_EXPIRED"
//	@Failure	429		{object}	response.ErrorBody	"RATE_LIMITED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/password/reset [post]
func (ac *AuthController) ResetPassword() gin.HandlerFunc {
	return Invoke(toResetPasswordInput, func(ctx context.Context, in *usecase.ResetPasswordInput) (*struct{}, error) {
		return &struct{}{}, ac.uc.ResetPassword(ctx, in)
	}, func(c *gin.Context, _ *struct{}) { response.OK(c, nil) })
}

// ChangePassword implements UC-01-0008.
//
//	@Summary	Change or set a password and revoke other sessions
//	@Tags		account
//	@Accept		json
//	@Produce	json
//	@Param		body	body		changePasswordRequest	true	"Current and new password"
//	@Success	200		{object}	response.OKBody
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED; INVALID_CREDENTIALS"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me/password [post]
func (ac *AuthController) ChangePassword() gin.HandlerFunc {
	return Invoke(toChangePasswordInput, func(ctx context.Context, in *usecase.ChangePasswordInput) (*struct{}, error) {
		return &struct{}{}, ac.uc.ChangePassword(ctx, in)
	}, func(c *gin.Context, _ *struct{}) { response.OK(c, nil) })
}

// ListSessions lists the active sessions from UC-01-0005.
//
//	@Summary	List active login sessions
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=[]sessionResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me/sessions [get]
func (ac *AuthController) ListSessions() gin.HandlerFunc {
	return Invoke(toSessionListInput, ac.uc.ListSessions, func(c *gin.Context, out *usecase.SessionListOutput) {
		sessions := make([]sessionResponse, len(out.Sessions))
		for i, session := range out.Sessions {
			sessions[i] = sessionResponse{ID: session.ID, DeviceInfo: session.DeviceInfo,
				CreatedAt: session.CreatedAt, ExpiresAt: session.ExpiresAt, Current: session.ID == out.CurrentSessionID}
		}
		response.OK(c, sessions)
	})
}

// EndSession ends one session from UC-01-0005.
//
//	@Summary	End one of the caller's login sessions
//	@Tags		account
//	@Produce	json
//	@Param		session_id	path		string	true	"Session ID"
//	@Success	200			{object}	response.OKBody
//	@Failure	401			{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403			{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	404			{object}	response.ErrorBody	"NOT_FOUND"
//	@Failure	422			{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	500			{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/me/sessions/{session_id} [delete]
func (ac *AuthController) EndSession() gin.HandlerFunc {
	return Invoke(toSessionEndInput, func(ctx context.Context, in *usecase.SessionEndInput) (*struct{}, error) {
		return &struct{}{}, ac.uc.EndSession(ctx, in)
	}, func(c *gin.Context, _ *struct{}) { response.OK(c, nil) })
}

// Refresh rotates a session from UC-01-0002.
//
//	@Summary	Rotate refresh token and renew access token
//	@Tags		auth
//	@Produce	json
//	@Success	200	{object}	response.OKBody{data=authResponse}
//	@Failure	401	{object}	response.ErrorBody	"UNAUTHENTICATED; SESSION_REVOKED"
//	@Failure	403	{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/refresh [post]
func (ac *AuthController) Refresh() gin.HandlerFunc {
	return Invoke(func(c *gin.Context) (*usecase.RefreshInput, error) {
		token, _ := c.Cookie(common.RefreshCookieName)
		return &usecase.RefreshInput{RefreshToken: token}, nil
	}, ac.uc.Refresh, ac.writeAuth(response.OK))
}

// Logout implements UC-01-0005.
//
//	@Summary	End the current login session
//	@Tags		auth
//	@Produce	json
//	@Success	200	{object}	response.OKBody
//	@Failure	500	{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/logout [post]
func (ac *AuthController) Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(common.RefreshCookieName)
		if err := ac.uc.Logout(c.Request.Context(), &usecase.LogoutInput{RefreshToken: token}); err != nil {
			response.Error(c, err)
			return
		}
		http.SetCookie(c.Writer, &http.Cookie{
			Name: common.RefreshCookieName, Value: "", Path: common.PathAPIv1 + common.PathAuth,
			MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: true, Secure: ac.secureCookies, SameSite: http.SameSiteLaxMode,
		})
		response.OK(c, nil)
	}
}

// Login implements UC-01-0002.
//
//	@Summary	Sign in with e-mail or username
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		loginRequest	true	"Credentials"
//	@Success	200		{object}	response.OKBody{data=authResponse}
//	@Failure	400		{object}	response.ErrorBody	"MALFORMED_REQUEST"
//	@Failure	401		{object}	response.ErrorBody	"INVALID_CREDENTIALS"
//	@Failure	403		{object}	response.ErrorBody	"ACCOUNT_LOCKED"
//	@Failure	409		{object}	response.ErrorBody	"TERMS_OUTDATED"
//	@Failure	422		{object}	response.ErrorBody	"INVALID_INPUT"
//	@Failure	429		{object}	response.ErrorBody	"RATE_LIMITED"
//	@Failure	500		{object}	response.ErrorBody	"INTERNAL_ERROR"
//	@Router		/api/v1/auth/login [post]
func (ac *AuthController) Login() gin.HandlerFunc {
	return Invoke(toLoginInput, ac.uc.Login, ac.writeAuth(response.OK))
}

type loginRequest struct {
	Identifier           string `json:"identifier" binding:"required"`
	Password             string `json:"password" binding:"required"`
	AcceptedTermsVersion string `json:"accepted_terms_version"`
	ReturnTo             string `json:"return_to"`
}

func toLoginInput(c *gin.Context) (*usecase.LoginInput, error) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.LoginInput{Identifier: request.Identifier, Password: request.Password,
		AcceptedTermsVersion: request.AcceptedTermsVersion, ReturnTo: request.ReturnTo,
		DeviceInfo: c.Request.UserAgent()}, nil
}

type registerRequest struct {
	Email                string `json:"email" binding:"required,email"`
	AcceptedTermsVersion string `json:"accepted_terms_version" binding:"required"`
	ReturnTo             string `json:"return_to"`
}

func toRegisterInput(c *gin.Context) (*usecase.RegisterInput, error) {
	var request registerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.RegisterInput{Email: request.Email, AcceptedTermsVersion: request.AcceptedTermsVersion, ReturnTo: request.ReturnTo}, nil
}

type registerVerifyRequest struct {
	Email                string `json:"email" binding:"required,email"`
	Code                 string `json:"code" binding:"required,len=6"`
	Password             string `json:"password" binding:"required"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func toRegisterVerifyInput(c *gin.Context) (*usecase.RegisterVerifyInput, error) {
	var request registerVerifyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.RegisterVerifyInput{Email: request.Email, Code: request.Code,
		Password: request.Password, PasswordConfirmation: request.PasswordConfirmation,
		DeviceInfo: c.Request.UserAgent()}, nil
}

type forgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func toForgotPasswordInput(c *gin.Context) (*usecase.ForgotPasswordInput, error) {
	var request forgotPasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.ForgotPasswordInput{Email: request.Email}, nil
}

type resetPasswordRequest struct {
	Email                string `json:"email" binding:"required,email"`
	Code                 string `json:"code" binding:"required,len=6"`
	Password             string `json:"password" binding:"required"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func toResetPasswordInput(c *gin.Context) (*usecase.ResetPasswordInput, error) {
	var request resetPasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	return &usecase.ResetPasswordInput{Email: request.Email, Code: request.Code,
		Password: request.Password, PasswordConfirmation: request.PasswordConfirmation}, nil
}

type changePasswordRequest struct {
	CurrentPassword      string `json:"current_password"`
	NewPassword          string `json:"new_password" binding:"required"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func toChangePasswordInput(c *gin.Context) (*usecase.ChangePasswordInput, error) {
	var request changePasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return nil, err
	}
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.ChangePasswordInput{UserID: principal.UserID, SessionID: principal.SessionID,
		CurrentPassword: request.CurrentPassword, NewPassword: request.NewPassword,
		PasswordConfirmation: request.PasswordConfirmation}, nil
}

func toSessionListInput(c *gin.Context) (*usecase.SessionListInput, error) {
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.SessionListInput{UserID: principal.UserID, SessionID: principal.SessionID}, nil
}

func toSessionEndInput(c *gin.Context) (*usecase.SessionEndInput, error) {
	var request struct {
		SessionID string `uri:"session_id" binding:"required,uuid"`
	}
	if err := c.ShouldBindUri(&request); err != nil {
		return nil, err
	}
	principal, err := authPrincipal(c)
	if err != nil {
		return nil, err
	}
	return &usecase.SessionEndInput{UserID: principal.UserID, SessionID: request.SessionID}, nil
}

func authPrincipal(c *gin.Context) (model.Principal, error) {
	principal, ok := model.PrincipalFrom(c.Request.Context())
	if !ok {
		return model.Principal{}, model.ErrUnauthenticated
	}
	return principal, nil
}

type sessionResponse struct {
	ID         string    `json:"id"`
	DeviceInfo string    `json:"device_info"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Current    bool      `json:"current"`
}

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

type authResponse struct {
	AccessToken          string       `json:"access_token"`
	AccessTokenExpiresAt time.Time    `json:"access_token_expires_at"`
	ReturnTo             string       `json:"return_to,omitempty"`
	User                 userResponse `json:"user"`
}

func (ac *AuthController) writeAuth(write func(*gin.Context, any)) func(*gin.Context, *usecase.AuthOutput) {
	return func(c *gin.Context, out *usecase.AuthOutput) {
		c.SetSameSite(http.SameSiteLaxMode)
		http.SetCookie(c.Writer, &http.Cookie{
			Name: common.RefreshCookieName, Value: out.RefreshToken, Path: common.PathAPIv1 + common.PathAuth,
			Expires: out.RefreshTokenExpiresAt, MaxAge: max(0, int(time.Until(out.RefreshTokenExpiresAt).Seconds())),
			HttpOnly: true, Secure: ac.secureCookies, SameSite: http.SameSiteLaxMode,
		})
		write(c, authResponse{AccessToken: out.AccessToken, AccessTokenExpiresAt: out.AccessTokenExpiresAt,
			ReturnTo: out.ReturnTo, User: presentUser(out.User)})
	}
}

func presentUser(user model.User) userResponse {
	return userResponse{ID: user.ID, Email: user.Email, Username: user.Username, DisplayName: user.DisplayName}
}
